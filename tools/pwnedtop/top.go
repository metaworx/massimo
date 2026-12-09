// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"bytes"
	"cmp"
	"container/heap"
	"fmt"
	"slices"
)

// rank orders two entries, the commoner first: the higher count, and of
// two with the same count the hash that comes first.
func rank(a, b entry) int {
	if c := cmp.Compare(b.count, a.count); c != 0 {
		return c
	}
	return bytes.Compare(a.hash[:], b.hash[:])
}

// topList keeps the size commonest of the entries added to it, as a
// min-heap: the least common of them at the root, the first to go. What it
// keeps does not depend on the order they are added in.
type topList struct {
	size    int
	entries []entry
}

func newTopList(size int) *topList { return &topList{size: size} }

// Len, Less, Swap, Push and Pop are heap.Interface's.
func (t *topList) Len() int           { return len(t.entries) }
func (t *topList) Less(i, j int) bool { return rank(t.entries[i], t.entries[j]) > 0 }
func (t *topList) Swap(i, j int)      { t.entries[i], t.entries[j] = t.entries[j], t.entries[i] }

// Push is for container/heap; use add.
func (t *topList) Push(x any) { t.entries = append(t.entries, x.(entry)) }

// Pop is for container/heap.
func (t *topList) Pop() any {
	e := t.entries[len(t.entries)-1]
	t.entries = t.entries[:len(t.entries)-1]
	return e
}

// add takes e in where it is among the size commonest so far.
func (t *topList) add(e entry) {
	switch {
	case len(t.entries) < t.size:
		heap.Push(t, e)
	case rank(e, t.entries[0]) < 0:
		t.entries[0] = e
		heap.Fix(t, 0)
	}
}

// cut is the file: the n commonest hashes, each cut to size bytes, sorted,
// each once; and the count of the n-th. Where two hashes are one when cut,
// the next commonest takes the free place, which the list's slack beyond n
// holds.
func (t *topList) cut(n, size int) (data []byte, nth uint64, err error) {
	ranked := slices.Clone(t.entries)
	slices.SortFunc(ranked, rank)
	seen := make(map[string]bool, n)
	cuts := make([]string, 0, n)
	for _, e := range ranked {
		c := string(e.hash[:size])
		if seen[c] {
			continue
		}
		seen[c] = true
		cuts = append(cuts, c)
		if nth = e.count; len(cuts) == n {
			break
		}
	}
	if len(cuts) < n {
		return nil, 0, fmt.Errorf("the scan gave %d of the %d different hashes of %d bytes asked for", len(cuts), n, size)
	}
	slices.Sort(cuts)
	data = make([]byte, 0, n*size)
	for _, c := range cuts {
		data = append(data, c...)
	}
	return data, nth, nil
}
