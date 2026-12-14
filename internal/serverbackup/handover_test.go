// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package serverbackup

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/certs"
)

// statementsFile signs a hand-over statement naming node in dir, as a
// first start with the box's CA does, and returns the file that holds it
// alone.
func statementsFile(t *testing.T, dir, node string) []byte {
	t.Helper()
	p := certs.HandoverPath(dir)
	if err := os.Remove(p); err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	certPath, keyPath := certs.SelfSignedPaths(dir)
	if _, err := certs.Generate(certPath, keyPath, []string{"localhost"}, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := certs.HandOver(dir, node, []byte("a CA key"), slog.New(slog.DiscardHandler), time.Now()); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// Every backup of a box with hand-over statements holds them, and a
// restore puts them on a box of the same node that has none, whatever
// else it takes; a box of another node and one with its own keep theirs.
func TestRestoreHandover(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	old := testStore(t)
	statementsFile(t, old.Dir(), old.NodeID())
	k, err := GenerateKey(KindX25519)
	if err != nil {
		t.Fatal(err)
	}
	k.Recipient.Label = "safe"
	path, m := write(t, old, Inputs{}, k.Recipient)
	if m.Files.TLS != 0 {
		t.Errorf("the statements count among the TLS files: %d", m.Files.TLS)
	}
	key := k.File(time.Now())
	// A statement that names a node which is not the box's after the
	// restore (the tests' stores share their node id).
	statementsFile(t, old.Dir(), "00000000-0000-7000-8000-00000000000f")
	foreign, _ := write(t, old, Inputs{}, k.Recipient)

	for _, c := range []struct {
		name     string
		path     string
		identity bool
		own      bool
		want     bool
	}{
		{name: "the same node", path: path, identity: true, want: true},
		{name: "another node", path: foreign},
		{name: "a box with its own", path: path, identity: true, own: true},
	} {
		t.Run(c.name, func(t *testing.T) {
			side := newRestoreSide(t)
			dir := side.c.Store.Dir()
			var own []byte
			if c.own {
				own = statementsFile(t, dir, "its own")
			}
			o := RestoreOptions{File: c.path, Key: key, Scopes: []string{ScopeSettings}, Identity: c.identity}
			p, err := side.c.Plan(ctx, o)
			if err != nil || p.Refused != "" {
				t.Fatalf("plan: %v %q", err, p.Refused)
			}
			planned := slices.ContainsFunc(p.Files, func(f PlannedFile) bool { return f.Role == RoleHandover })
			if planned != c.want {
				t.Errorf("planned %v, want %v", planned, c.want)
			}
			if _, err := side.c.Restore(ctx, o); err != nil {
				t.Fatal(err)
			}
			list, err := certs.Statements(dir)
			if err != nil {
				t.Fatal(err)
			}
			switch {
			case c.want:
				if len(list) != 1 || !strings.Contains(list[0].Text, old.NodeID()) {
					t.Errorf("statements %+v", list)
				}
			case c.own:
				if b, _ := os.ReadFile(certs.HandoverPath(dir)); string(b) != string(own) {
					t.Errorf("the box's own: %s", b)
				}
			case len(list) != 0:
				t.Errorf("statements %+v", list)
			}
		})
	}
}

// The key of the server's own certificate is no key file of the box: a
// restore that replaces it keeps no copy; the owner's files keep theirs.
func TestRestoreIssuedKeyKeepsNoCopy(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	_, path, key := oldBox(t)
	for name, issued := range map[string]bool{"the server's own": true, "the owner's": false} {
		t.Run(name, func(t *testing.T) {
			side := newRestoreSide(t)
			side.place.KeyIssued = issued
			if err := os.MkdirAll(side.place.ACMEDir, 0o700); err != nil {
				t.Fatal(err)
			}
			for _, p := range []string{side.place.Cert, side.place.Key} {
				writeFile(t, p, "in place\n")
			}
			if _, err := side.c.Restore(ctx, RestoreOptions{File: path, Key: key, TLS: true, TLSPlace: side.place}); err != nil {
				t.Fatal(err)
			}
			if b, _ := os.ReadFile(side.place.Key); string(b) != "a key\n" {
				t.Errorf("key %q", b)
			}
			if b, _ := os.ReadFile(side.place.Cert + BeforeRestoreSuffix); string(b) != "in place\n" {
				t.Errorf("the certificate replaced: %q", b)
			}
			_, err := os.Stat(side.place.Key + BeforeRestoreSuffix)
			if kept := err == nil; kept == issued {
				t.Errorf("a copy of the key replaced: %v", kept)
			}
		})
	}
}
