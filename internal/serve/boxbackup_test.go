// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package serve

import (
	"bytes"
	"context"
	"crypto/x509"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/certs"
	"go.metaworx.ch/massimo/internal/serverbackup"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// A backup of a box without -key-in-backups holds no private key of the
// box's CA or certificate; restored onto a new box with the key file
// named, the box issues a new certificate under the same CA and serves
// the old box's hand-over statement (AP ServerTrust, Block 4).
func TestBoxBackupRoundTrip(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	o := TLS{Mode: "self-signed"}
	const listen = "192.168.1.10:8443"

	old := storekit.Open(t, "")
	oldDir := old.Dir()
	oldCert, oldKey := certs.SelfSignedPaths(oldDir)
	if _, err := certs.Generate(oldCert, oldKey, []string{"localhost"}, time.Now()); err != nil {
		t.Fatal(err)
	}
	src, err := tlsSource(o, listen, oldDir, boxIdentity{key: old.CAKey(), node: old.NodeID()}, quietLog())
	if err != nil {
		t.Fatal(err)
	}
	statements := src.(*certs.Box).Statements()
	if len(statements) != 1 {
		t.Fatalf("statements %+v", statements)
	}
	boxCert, boxKey := certs.BoxPaths(oldDir)
	leaf, err := os.ReadFile(boxCert)
	if err != nil {
		t.Fatal(err)
	}
	key, err := os.ReadFile(boxKey)
	if err != nil {
		t.Fatal(err)
	}

	k, err := serverbackup.GenerateKey(serverbackup.KindX25519)
	if err != nil {
		t.Fatal(err)
	}
	k.Recipient.Label = "safe"
	out := filepath.Join(t.TempDir(), "backup.zip")
	if _, err := serverbackup.Write(ctx, serverbackup.Inputs{Store: old, TLSFiles: BackupTLSFiles(o, oldDir, false), Trigger: serverbackup.TriggerManual},
		[]serverbackup.Recipient{k.Recipient}, out); err != nil {
		t.Fatal(err)
	}
	keyFile := k.File(time.Now())
	ids, err := serverbackup.ParseIdentities(keyFile)
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		t.Fatal(err)
	}
	payload := filepath.Join(t.TempDir(), "payload")
	if _, err := serverbackup.Open(f, fi.Size(), ids, payload); err != nil {
		t.Fatal(err)
	}
	caKey, err := x509.MarshalECPrivateKey(old.CAKey())
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]bool{}
	if err := filepath.WalkDir(payload, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		found[filepath.Base(p)] = true
		for what, secret := range map[string][]byte{"a PEM private key": []byte("PRIVATE KEY"), "the box certificate's key": key,
			"the CA's key": caKey, "the CA's scalar": caKey[7:39]} {
			if bytes.Contains(b, secret) {
				t.Errorf("%s of the backup holds %s", filepath.Base(p), what)
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if !found["handover.json"] || found["box.key"] || found["identity.key"] {
		t.Errorf("the backup holds %v", found)
	}

	// A new box, on a new disk, with the kept key file.
	fresh := storekit.Open(t, "")
	dir := fresh.Dir()
	c := &serverbackup.Catalogue{Store: fresh, Version: "v0.0.0-test", Log: quietLog()}
	identityKey, err := os.ReadFile(store.IdentityKeyPath(oldDir))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Restore(ctx, serverbackup.RestoreOptions{File: out, Key: keyFile, Scopes: []string{serverbackup.ScopeAll}, Identity: true,
		IdentityKey: identityKey, TLSPlace: RestoreTLSPlace(o, dir), NoBackupFirst: true}); err != nil {
		t.Fatal(err)
	}
	ca, err := store.ReadCAKey(dir)
	if err != nil || !ca.Equal(old.CAKey()) {
		t.Fatalf("the restored key: %v", err)
	}
	src, err = tlsSource(o, listen, dir, boxIdentity{key: ca, node: old.NodeID()}, quietLog())
	if err != nil {
		t.Fatal(err)
	}
	box := src.(*certs.Box)
	newCert, newKey := certs.BoxPaths(dir)
	if b, err := os.ReadFile(newKey); err != nil || bytes.Equal(b, key) {
		t.Errorf("the restored box's certificate key: %v", err)
	}
	if b, err := os.ReadFile(newCert); err != nil || bytes.Equal(b, leaf) {
		t.Errorf("the restored box's certificate: %v", err)
	}
	if got := box.Statements(); len(got) != 1 || got[0] != statements[0] {
		t.Errorf("statements %+v", got)
	}
}
