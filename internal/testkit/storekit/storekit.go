// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// Package storekit is the test kit's store: the migrations run once per
// test binary, into a template, and every test opens a copy of it in
// place of a store the migrations make again. Under the race detector
// a fresh store costs most of a second, much of it under the one lock
// of SQLite's allocator, so the tests that open one wait for each
// other; a copy costs a few milliseconds. It is a package of its own
// because it needs the store, whose tests import the kit; the template's
// half that needs no store is the kit's (testkit.FileTemplate,
// testkit.WriteNew), on which the store's own tests build their
// template too (internal/store's template_test.go).
//
// Only test files import the package (testkit's
// TestOnlyTestsImportTheKit). docs/testing.md says when a test opens a
// fresh store instead.
package storekit

import (
	"context"
	"crypto/rand"
	"database/sql"
	"fmt"
	"log/slog"
	"path/filepath"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

// version is the massimo version the template's migrations record, and
// the one each copy is opened with.
const version = "test"

// quiet is the log of the template's store and of each copy's.
var quiet = slog.New(slog.DiscardHandler)

// Open opens the store of dir, of a new temporary directory where dir is
// "", and closes it at the test's end. Where dir has no massimo.db, its
// file is first a copy of the template. Open makes identity.key and
// opaque.key in dir, and the record of the keys, as for a fresh store;
// node.id and tenant.id, which the file holds, are the template's in
// every copy.
func Open(t testing.TB, dir string) *store.Store {
	t.Helper()
	return OpenAt(t, dir, nil)
}

// Box is Open of a store with a node id of its own, as another
// installation has one: for a test of two boxes, since a restore tells
// this box's backups from another's by the node id, which Open's copies
// share.
func Box(t testing.TB, dir string) *store.Store {
	t.Helper()
	if dir == "" {
		dir = t.TempDir()
	}
	st := Open(t, dir)
	var b [6]byte
	rand.Read(b[:])
	if err := st.SetSetting(context.Background(), store.NodeIDKey, fmt.Sprintf("00000000-0000-7000-8000-%x", b)); err != nil {
		t.Fatal(err)
	}
	st.Close()
	// the store holds its node id from its open
	return Open(t, dir)
}

// OpenAt is Open with the store's clock now (nil for the real one), for
// a test that moves the store's time on where the product counts days
// from the times it wrote, as the idle limit of API keys does (AP
// KeyLife, Block 3): a testkit.Clock's Now, moved on by its Add. Only
// the store's own times follow it; a server's stay the real ones.
func OpenAt(t testing.TB, dir string, now func() time.Time) *store.Store {
	t.Helper()
	if dir == "" {
		dir = t.TempDir()
	}
	b, err := template()
	if err == nil {
		err = testkit.WriteNew(store.Path(dir), b)
	}
	if err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(dir, store.Options{Version: version, Logger: quiet, Now: now})
	if err != nil {
		t.Fatal(err)
	}
	// Not t.Cleanup: a finished test keeps the closures it ran, and with
	// them the store and its event buffer of half a megabyte (testkit.Cleanup).
	testkit.Cleanup(t, func() { st.Close() })
	return st
}

// Raw opens a second connection to the file of st, past the store, as
// another process holds one: for a test that writes what the store never
// writes, or holds the file's lock while the store works. It waits for a
// lock as the store does, and is closed at the test's end.
func Raw(t testing.TB, st *store.Store) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(st.File())+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

// Events returns the log's rows of st that q matches, as Store.Events
// does, once the store's writer has written every event handed to it so
// far (Store.FlushEvents): the line of a call that returned is among
// them. A read without the flush misses it for up to a second, the
// writer's wait for more, and a count read so before an action takes in
// the lines of the action before it, which the writer writes meanwhile
// (AP SteadyTests, Block 31). A store without a writer, read-only or
// stopped, is read at once. It fails the test on an error.
func Events(t testing.TB, st *store.Store, q store.EventQuery) []store.Event {
	t.Helper()
	if err := st.FlushEvents(t.Context()); err != nil {
		t.Fatal(err)
	}
	evs, err := st.Events(t.Context(), q)
	if err != nil {
		t.Fatal(err)
	}
	return evs
}

// template is the template's file, made once per test binary.
var template = testkit.FileTemplate(store.FileName, build, check)

// build makes the template: a store the migrations make, closed, which
// brings the WAL into the file.
func build(dir string) error {
	// Without keys: a copy makes its own, and a record of the keys that
	// the template held would name keys no copy has.
	st, err := store.Open(dir, store.Options{Version: version, Logger: quiet, NoKeys: true})
	if err != nil {
		return err
	}
	return st.Close()
}

// check refuses a template that is not at this binary's schema version,
// which every copy's open would migrate.
func check(dir string) error {
	ro, err := store.OpenReadOnly(dir, store.Options{Logger: quiet})
	if err != nil {
		return fmt.Errorf("no migrated store: %w", err)
	}
	defer ro.Close()
	if v, _ := ro.SchemaVersion(); v != store.SchemaVersion() {
		return fmt.Errorf("at schema version %d, not this binary's %d", v, store.SchemaVersion())
	}
	return nil
}
