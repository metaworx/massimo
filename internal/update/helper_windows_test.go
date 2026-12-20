// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

//go:build windows

package update

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/testkit"
)

// A request written while the helper reads the last one: the helper's
// handle, opened as TakeRequest opens it, refuses a rename over the file
// on Windows until it is closed, a few milliseconds later, and the
// server answered the second POST /api/v1/update with 500.
func TestWriteRequestWhileTheHelperReadsIt(t *testing.T) {
	p := filepath.Join(t.TempDir(), "update-request")
	if err := WriteRequest(p, "alpha"); err != nil {
		t.Fatal(err)
	}
	f, err := openNoFollow(p)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	// Built by hand, not through Scale: a feeder of the test's own, the held
	// handle closes 150 ms after the start while WriteRequest retries its
	// rename for the product's 5 s.
	closed := time.AfterFunc(150*time.Millisecond, func() { f.Close() })
	defer closed.Stop()
	if err := WriteRequest(p, "beta"); err != nil {
		t.Fatalf("the request written while the helper reads the last one: %v", err)
	}
	if b, err := os.ReadFile(p); err != nil || string(b) != "beta\n" {
		t.Fatalf("the request holds %q, %v", b, err)
	}
}

// The request taken while the server renames the next one over it, as a
// second POST /api/v1/update does: Windows refused the helper's open, and
// the update failed with "being used by another process".
func TestTakeRequestWhileTheNextOneIsWritten(t *testing.T) {
	p := filepath.Join(t.TempDir(), "update-request")
	if err := WriteRequest(p, "alpha"); err != nil {
		t.Fatal(err)
	}
	// Built by hand, not through Scale: a feeder of the test's own, the hold
	// lets go 150 ms after the start while TakeRequest retries.
	time.AfterFunc(150*time.Millisecond, testkit.HoldAsRename(t, p))
	channel, ok, err := TakeRequest(p)
	if err != nil || !ok || channel != "alpha" {
		t.Fatalf("the request taken while the next one is written: %q, %v, %v", channel, ok, err)
	}
}

// The status read while the helper renames the next one over it.
func TestReadStatusWhileTheNextOneIsWritten(t *testing.T) {
	p := filepath.Join(t.TempDir(), "status.json")
	if err := WriteStatus(p, Status{State: "installing"}); err != nil {
		t.Fatal(err)
	}
	// Built by hand, not through Scale: a feeder of the test's own, the hold
	// lets go 150 ms after the start while ReadStatus retries.
	time.AfterFunc(150*time.Millisecond, testkit.HoldAsRename(t, p))
	if st, err := ReadStatus(p); err != nil || st.State != "installing" {
		t.Fatalf("the status read while the next one is written: %q, %v", st.State, err)
	}
}
