// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package serve

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"go.metaworx.ch/massimo/internal/certs"
	"go.metaworx.ch/massimo/internal/serverbackup"
)

// A server backup carries the TLS files of the mode serve was started
// with, each with its role, those there now alone.
func TestBackupTLSFiles(t *testing.T) {
	t.Parallel()
	data := t.TempDir()
	write := func(p string) string {
		t.Helper()
		os.MkdirAll(filepath.Dir(p), 0o700)
		if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	cert, key := write(filepath.Join(data, "own", "cert.pem")), write(filepath.Join(data, "own", "key.pem"))
	// The owner's files travel whether the option is set or not.
	for _, keys := range []bool{false, true} {
		if got := BackupTLSFiles(TLS{Cert: cert, Key: key}, data, keys); !slices.Equal(got, []serverbackup.TLSFile{{Role: serverbackup.RoleTLSCert, Path: cert}, {Role: serverbackup.RoleTLSKey, Path: key}}) {
			t.Fatalf("files %v", got)
		}
	}
	if got := BackupTLSFiles(TLS{Mode: "self-signed"}, data, true); len(got) != 0 {
		t.Fatalf("self-signed before its pair: %v", got)
	}
	// The server's own certificate and key travel with the option alone
	// (AP ServerTrust, D20-D): the pair of the build before until the box
	// certificate is there.
	sc, sk := certs.SelfSignedPaths(data)
	write(sc)
	write(sk)
	if got := BackupTLSFiles(TLS{Mode: "self-signed"}, data, true); len(got) != 2 || got[0].Path != sc || got[1].Role != serverbackup.RoleTLSKey {
		t.Fatalf("self-signed %v", got)
	}
	bc, bk := certs.BoxPaths(data)
	write(bc)
	write(bk)
	write(certs.CAPath(data))
	if got := BackupTLSFiles(TLS{Mode: "self-signed"}, data, true); !slices.Equal(got, []serverbackup.TLSFile{{Role: serverbackup.RoleTLSCert, Path: bc}, {Role: serverbackup.RoleTLSKey, Path: bk}}) {
		t.Fatalf("box certificate %v", got)
	}
	if got := BackupTLSFiles(TLS{Mode: "self-signed"}, data, false); len(got) != 0 {
		t.Fatalf("without the option %v", got)
	}
	if got := RestoreTLSPlace(TLS{Mode: "self-signed"}, data); got.Cert != bc || got.Key != bk {
		t.Fatalf("restore place %+v", got)
	}
	dir, _ := certs.ACMEPaths(data, "")
	acct, crt, k := write(filepath.Join(dir, certs.AccountKeyFile)), write(filepath.Join(dir, "box.example.pem")), write(filepath.Join(dir, "box.example.key"))
	write(filepath.Join(dir, ".tmp-123"))
	got := BackupTLSFiles(TLS{Mode: "acme"}, data, false)
	want := []serverbackup.TLSFile{{Role: serverbackup.RoleACMEAccount, Path: acct}, {Role: serverbackup.RoleACMEKey, Path: k}, {Role: serverbackup.RoleACMECert, Path: crt}}
	if !slices.Equal(got, want) {
		t.Fatalf("acme %v, want %v", got, want)
	}
	if got := BackupTLSFiles(TLS{}, data, false); got != nil {
		t.Fatalf("off %v", got)
	}
}
