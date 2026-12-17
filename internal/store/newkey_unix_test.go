// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

//go:build unix

package store

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"go.metaworx.ch/massimo/internal/certs"
)

// The store's owner can plant links in the data directory, and a process
// of root's would follow them: as root, no other user's store gets a new
// key, and one that stopped half-way is left to its owner.
func TestNewKeyRefusedAsRoot(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	k := makeKeyed(t)
	if os.Getuid() == 0 {
		for _, p := range []string{k.dir, Path(k.dir)} {
			if err := os.Chown(p, 65534, 65534); err != nil {
				t.Fatal(err)
			}
		}
	}
	root := Options{Version: "test", Logger: quiet(), euid: func() int { return 0 }}
	s, err := OpenAlone(k.dir, root)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.NewKey(ctx)
	s.Close()
	if !errors.Is(err, ErrNewKeyUser) {
		t.Fatalf("new key as root: %v", err)
	}
	if _, err := os.Stat(filepath.Join(k.dir, newKeyFileName)); err == nil || !bytes.Equal(readKey(t, IdentityKeyPath(k.dir)), k.key) {
		t.Fatal("root changed the key")
	}

	// a stop after the store's commit, as the owner or as anybody who
	// writes the store can plant it
	if _, err := newKeyAt(t, k.dir, "committed"); !errors.Is(err, errStop) {
		t.Fatalf("new key: %v", err)
	}
	if s, err := Open(k.dir, root); !errors.Is(err, ErrNewKeyUser) {
		if err == nil {
			s.Close()
		}
		t.Errorf("an open as root: %v", err)
	}
	for _, gone := range []string{certs.HandoverPath(k.dir), IdentityKeyPath(k.dir) + retiredSuffix} {
		if _, err := os.Lstat(gone); err == nil {
			t.Errorf("root wrote %s", gone)
		}
	}
	if !bytes.Equal(readKey(t, IdentityKeyPath(k.dir)), k.key) {
		t.Error("root moved the key files")
	}
	// the owner's open finishes it
	openFresh(t, k.dir).Close()
	checkNewKey(t, k)
}

// chownLike changes the owner of the name it is given, never of what a
// link put there points to.
func TestChownLikeFollowsNoLink(t *testing.T) {
	t.Parallel()
	other := -1
	groups, err := os.Getgroups()
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range groups {
		if g != os.Getgid() {
			other = g
		}
	}
	if os.Getuid() == 0 {
		other = 65534
	}
	if other < 0 {
		t.Skip("no second group to give a file")
	}
	dir := t.TempDir()
	target, ref, link := filepath.Join(dir, "target"), filepath.Join(dir, "ref"), filepath.Join(dir, "link")
	for _, p := range []string{target, ref} {
		if err := os.WriteFile(p, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Chown(ref, -1, other); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	chownLike(link, ref)
	fi, err := os.Stat(target)
	if err != nil {
		t.Fatal(err)
	}
	if gid := int(fi.Sys().(*syscall.Stat_t).Gid); gid == other {
		t.Error("the link's target got the reference's group")
	}
}
