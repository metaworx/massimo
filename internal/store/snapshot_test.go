// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/testkit"
)

// A snapshot taken while a writer writes is whole: it opens as a store,
// and its counts are its own rows, some of the writer's and none half.
func TestSnapshotWhileAWriterWrites(t *testing.T) {
	t.Parallel()
	s := open(t, t.TempDir())
	ctx := context.Background()
	c, err := s.AddCube(ctx, Cube{Serial: "KEQ0000000", Configured: true}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SyncRooms(ctx, c.ID, []uint8{1, 2}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddUser(ctx, User{Name: "anna", Role: RoleOperator}, "", 0); err != nil {
		t.Fatal(err)
	}
	req, err := s.AddIntegrationRequest(ctx, haRequest(instanceA), "AAAAAA")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.ApproveIntegration(ctx, req.UUID, nil, "", 0); err != nil {
		t.Fatal(err)
	}
	var audit0 int
	s.db.QueryRow(`SELECT count(*) FROM audit`).Scan(&audit0)

	const writes = 200
	var wg sync.WaitGroup
	wg.Add(1)
	started := make(chan struct{})
	go func() {
		defer wg.Done()
		for i := range writes {
			if _, err := s.Audit(ctx, AuditEntry{Action: "test.write"}); err != nil {
				t.Error(err)
				return
			}
			if i == 10 {
				close(started)
			}
		}
	}()
	<-started
	dst := filepath.Join(t.TempDir(), "snapshot.db")
	sn, err := s.Snapshot(ctx, dst)
	wg.Wait()
	if err != nil {
		t.Fatal(err)
	}
	if sn.Schema != SchemaVersion() || sn.MinReader < 1 {
		t.Fatalf("schema %d, min_reader %d", sn.Schema, sn.MinReader)
	}
	// anna; the integration's own users are not counted.
	got := sn.Counts
	if got.Users != 1 || got.Integrations != 1 || got.Cubes != 1 || got.Rooms != 2 || got.Log != 0 {
		t.Fatalf("counts %+v", got)
	}
	if got.Audit < audit0+11 || got.Audit > audit0+writes {
		t.Fatalf("audit %d, from %d with %d written", got.Audit, audit0, writes)
	}
	if fi, err := os.Stat(dst); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("the snapshot: %v %v", fi, err)
	}
	if left, _ := filepath.Glob(dst + "-*"); len(left) != 0 {
		t.Fatalf("beside the snapshot: %v", left)
	}

	// The copy is a store of its own, with the rows it counted.
	if err := os.Rename(dst, Path(filepath.Dir(dst))); err != nil {
		t.Fatal(err)
	}
	cp, err := OpenReadOnly(filepath.Dir(dst), Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer cp.Close()
	in, err := cp.Info(ctx)
	if err != nil || in.Counts["audit"] != got.Audit || in.Counts["cubes"] != 1 || in.NodeID != s.NodeID() {
		t.Fatalf("the copy: %+v %v", in, err)
	}
	if _, err := s.Snapshot(ctx, filepath.Join(filepath.Dir(dst), FileName)); err == nil {
		t.Fatal("a snapshot over an existing file")
	}
}

// A snapshot holds the lines the events writer had not yet written. Where
// the writer cannot write them, the snapshot is made without them, with a
// warning.
func TestSnapshotHoldsPendingEvents(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	log, logged := testkit.LogWatch(nil)
	s, err := Open(copied(t), Options{Version: "test", Logger: log})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	startWriter(t, s)
	s.AddEvent(ev(0, time.Now(), "change", "", 1))
	sn, err := s.Snapshot(ctx, filepath.Join(t.TempDir(), "snapshot.db"))
	if err != nil || sn.Counts.Log != 1 {
		t.Fatalf("%d lines in the snapshot, want the pending one: %v", sn.Counts.Log, err)
	}

	// a log the writer's insert does not fit, which a snapshot still copies
	if _, err := s.db.ExecContext(ctx, `ALTER TABLE log RENAME COLUMN device TO radio`); err != nil {
		t.Fatal(err)
	}
	from := logged.Mark()
	s.AddEvent(ev(0, time.Now(), "change", "", 2))
	sn, err = s.Snapshot(ctx, filepath.Join(t.TempDir(), "snapshot.db"))
	if err != nil || sn.Counts.Log != 1 {
		t.Fatalf("a snapshot whose pending line cannot be written: %d lines, %v", sn.Counts.Log, err)
	}
	logged.Has(t, from, "the warning of the lines left out", testkit.MsgAt(slog.LevelWarn, "store: snapshot: the log's pending events not written"))
}

// A node's signature verifies with its public key, this box's as read
// from identity.key, and with no other key or message.
func TestVerifyNode(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	s := open(t, dir)
	msg := []byte(`{"format":1}`)
	sig, err := s.Sign(msg)
	if err != nil {
		t.Fatal(err)
	}
	keys, err := ReadNodeKeys(context.Background(), dir)
	if err != nil || len(keys) == 0 || !keys[0].Equal(s.NodePublicKey()) {
		t.Fatalf("read %x, the store's %x: %v", keys, s.NodePublicKey(), err)
	}
	pub := keys[0]
	if !VerifyNode(msg, sig, pub) {
		t.Fatal("the node's own signature")
	}
	other, _, _ := ed25519.GenerateKey(rand.Reader)
	changed := append([]byte(nil), msg...)
	changed[2] ^= 1
	for name, ok := range map[string]bool{
		"another key":     VerifyNode(msg, sig, other),
		"a changed byte":  VerifyNode(changed, sig, pub),
		"a short key":     VerifyNode(msg, sig, pub[:16]),
		"a short sig":     VerifyNode(msg, sig[:10], pub),
		"no key, no sig":  VerifyNode(msg, nil, nil),
		"another message": VerifyNode([]byte("x"), sig, pub),
	} {
		if ok {
			t.Errorf("%s verified", name)
		}
	}
	if _, err := ReadNodeKeys(context.Background(), t.TempDir()); err == nil {
		t.Fatal("a directory without a key file")
	}
}
