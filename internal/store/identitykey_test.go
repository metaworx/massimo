// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
)

// setKey writes the key file's text into dir as both key files, as
// opaque.key and identity.key lie beside each other.
func setKey(t testing.TB, dir string, text []byte) {
	t.Helper()
	key, err := ParseIdentityKey(text)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(IdentityKeyPath(dir), EncodeIdentityKey(key), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(OpaqueKeyPath(dir), EncodeOpaqueKey(key), 0o600); err != nil {
		t.Fatal(err)
	}
}

// anotherKey leaves dir with another box's key and no record of the
// keys, as a store whose key file was lost is left by an admin who put
// another there and removed the record, which the start would refuse
// otherwise: for a test of the secrets that do not open, and of the
// key found again. It returns the text of the key file it replaced.
func anotherKey(t *testing.T, dir string) []byte {
	t.Helper()
	old, err := os.ReadFile(IdentityKeyPath(dir))
	if err != nil {
		t.Fatal(err)
	}
	setKey(t, dir, EncodeIdentityKey(NewIdentityKey()))
	dropRecord(t, dir)
	return old
}

// dropRecord removes the record of the keys from the store of dir,
// opened beside the store.
func dropRecord(t testing.TB, dir string) {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(Path(dir)))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`DELETE FROM settings WHERE key = ?`, KeyRecordKey); err != nil {
		t.Fatal(err)
	}
}

// putKey writes a new key file into dir, as a restore of the key file
// would, for a test that opens a store of a dump that holds users.
func putKey(t testing.TB, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(IdentityKeyPath(dir), EncodeIdentityKey(NewIdentityKey()), 0o600); err != nil {
		t.Fatal(err)
	}
}
