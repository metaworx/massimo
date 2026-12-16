// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package certs

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"io/fs"
	"math/big"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/safefile"
	"go.metaworx.ch/massimo/internal/testkit"
)

// oldPair writes the self-signed pair of a box of the build before and
// returns its certificate.
func oldPair(t *testing.T, certPath, keyPath string) *x509.Certificate {
	t.Helper()
	if _, err := Generate(certPath, keyPath, []string{"sample-box.local", "localhost"}, time.Now()); err != nil {
		t.Fatal(err)
	}
	c, _, err := Load("self-signed", certPath, keyPath)
	if err != nil {
		t.Fatal(err)
	}
	leaf, err := x509.ParseCertificate(c.Certificate[0])
	if err != nil {
		t.Fatal(err)
	}
	return leaf
}

// holds checks a statement as the app does: signed by the key of the
// certificate it names, which is the one pinned, naming the node and the
// CA.
func holds(t *testing.T, s Statement, pinned *x509.Certificate, caPublic []byte) {
	t.Helper()
	lines := strings.Split(s.Text, "\n")
	if len(lines) != 6 || s.Text != StatementText("certificate", testNode, Fingerprint(pinned.Raw), caPublic, lines[5]) {
		t.Fatalf("text %q", s.Text)
	}
	if _, err := time.Parse("2006-01-02", lines[5]); err != nil {
		t.Errorf("day %q", lines[5])
	}
	der, err := base64.StdEncoding.DecodeString(s.Certificate)
	if err != nil || !bytes.Equal(der, pinned.Raw) {
		t.Fatalf("certificate: %v", err)
	}
	// As a second implementation would, not by the package's own check.
	sig, err := base64.StdEncoding.DecodeString(s.Signature)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(s.Text))
	pub, ok := pinned.PublicKey.(*ecdsa.PublicKey)
	if !ok || !ecdsa.VerifyASN1(pub, sum[:], sig) {
		t.Fatal("the signature does not verify with the pinned certificate's key")
	}
}

func gone(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("%s is still there: %v", filepath.Base(path), err)
	}
}

func spkiOf(t *testing.T, o BoxOptions) []byte {
	t.Helper()
	b, err := x509.MarshalPKIXPublicKey(&o.Key.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestHandOver(t *testing.T) {
	dir := t.TempDir()
	o := boxOptions(dir, newKey(t))
	certPath, keyPath := SelfSignedPaths(dir)
	old := oldPair(t, certPath, keyPath)
	// What an interrupted write of the key left goes with it.
	left := filepath.Join(filepath.Dir(keyPath), ".self-signed.key.123")
	if err := os.WriteFile(left, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	b := openBox(t, o)
	got := b.Statements()
	if len(got) != 1 {
		t.Fatalf("statements %+v", got)
	}
	holds(t, got[0], old, spkiOf(t, o))
	gone(t, keyPath)
	gone(t, left)
	if _, err := os.Stat(certPath); err != nil {
		t.Errorf("the old certificate is not kept: %v", err)
	}
	leaf, ca := served(t, b)
	if bytes.Equal(leaf.Raw, old.Raw) || verify(leaf, ca, "sample-box.local") != nil {
		t.Error("the certificate served is not the CA's")
	}
	// The next start serves the same statement.
	again := openBox(t, o).Statements()
	if len(again) != 1 || again[0] != got[0] {
		t.Errorf("after a restart %+v", again)
	}
}

// A crash at any step leaves either the old key, with which the next
// start signs, or the statement, after which it deletes the key.
func TestHandOverInterrupted(t *testing.T) {
	t.Run("the statement is not stored", func(t *testing.T) {
		testkit.Swapping(t)
		dir := t.TempDir()
		o := boxOptions(dir, newKey(t))
		certPath, keyPath := SelfSignedPaths(dir)
		old := oldPair(t, certPath, keyPath)
		boom := errors.New("disk full")
		writeStatements = func(string, []byte, safefile.Options) error { return boom }
		defer func() { writeStatements = safefile.Write }()
		if _, err := OpenBox(o); !errors.Is(err, boom) {
			t.Fatalf("open: %v", err)
		}
		if _, err := os.Stat(keyPath); err != nil {
			t.Fatalf("the key was deleted without a stored statement: %v", err)
		}
		writeStatements = safefile.Write
		got := openBox(t, o).Statements()
		if len(got) != 1 {
			t.Fatalf("statements %+v", got)
		}
		holds(t, got[0], old, spkiOf(t, o))
		gone(t, keyPath)
	})
	t.Run("the key is not deleted", func(t *testing.T) {
		dir := t.TempDir()
		o := boxOptions(dir, newKey(t))
		certPath, keyPath := SelfSignedPaths(dir)
		oldPair(t, certPath, keyPath)
		key, err := os.ReadFile(keyPath)
		if err != nil {
			t.Fatal(err)
		}
		first := openBox(t, o).Statements()
		if err := os.WriteFile(keyPath, key, 0o600); err != nil {
			t.Fatal(err)
		}
		second := openBox(t, o).Statements()
		if len(first) != 1 || len(second) != 1 || first[0] != second[0] {
			t.Fatalf("%+v then %+v", first, second)
		}
		gone(t, keyPath)
	})
	t.Run("the statements file cannot be read", func(t *testing.T) {
		dir := t.TempDir()
		o := boxOptions(dir, newKey(t))
		certPath, keyPath := SelfSignedPaths(dir)
		oldPair(t, certPath, keyPath)
		if err := os.Mkdir(HandoverPath(dir), 0o700); err != nil {
			t.Fatal(err)
		}
		if _, err := OpenBox(o); err == nil || !strings.Contains(err.Error(), "key stays") {
			t.Fatalf("open: %v", err)
		}
		if _, err := os.Stat(keyPath); err != nil {
			t.Fatalf("the key was deleted: %v", err)
		}
	})
}

// A statements file that does not parse stops no start: it is moved
// aside, and signed anew where the old key is still there.
func TestHandOverDamaged(t *testing.T) {
	for name, withKey := range map[string]bool{"with the old key": true, "without": false} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			o := boxOptions(dir, newKey(t))
			log, logged := testkit.LogWatch(nil)
			o.Log = log
			certPath, keyPath := SelfSignedPaths(dir)
			old := oldPair(t, certPath, keyPath)
			if !withKey {
				if err := os.Remove(keyPath); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.WriteFile(HandoverPath(dir), []byte("{"), 0o600); err != nil {
				t.Fatal(err)
			}
			got := openBox(t, o).Statements()
			if withKey {
				if len(got) != 1 {
					t.Fatalf("statements %+v", got)
				}
				holds(t, got[0], old, spkiOf(t, o))
				gone(t, keyPath)
			} else if len(got) != 0 {
				t.Fatalf("statements %+v", got)
			}
			if b, err := os.ReadFile(HandoverPath(dir) + ".damaged"); err != nil || string(b) != "{" {
				t.Errorf("the damaged file: %q %v", b, err)
			}
			if logged.Count(0, testkit.Contains("moved aside")) != 1 {
				t.Error("not logged")
			}
		})
	}
}

// Every copy of the old key goes with it, a restore's and a temporary one
// among them, also where the key itself is gone already.
func TestHandOverRemovesCopies(t *testing.T) {
	for name, withKey := range map[string]bool{"with the key": true, "the key gone": false} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			o := boxOptions(dir, newKey(t))
			certPath, keyPath := SelfSignedPaths(dir)
			oldPair(t, certPath, keyPath)
			key, err := os.ReadFile(keyPath)
			if err != nil {
				t.Fatal(err)
			}
			copies := []string{keyPath + ".before-restore", keyPath + ".before-restore.2026-12-14", keyPath + ".before-restore.2026-12-14.2",
				keyPath + ".tmp", filepath.Join(filepath.Dir(keyPath), ".self-signed.key.restore-before-123")}
			for _, p := range copies {
				if err := os.WriteFile(p, key, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if !withKey {
				if err := os.Remove(keyPath); err != nil {
					t.Fatal(err)
				}
			}
			openBox(t, o)
			for _, p := range append(copies, keyPath) {
				gone(t, p)
			}
			if _, err := os.Stat(certPath); err != nil {
				t.Errorf("the old certificate: %v", err)
			}
		})
	}
}

// The removal of a key leaves its directory closed, whether it found one
// to delete or none, as at every start: Windows does not remove a
// directory that is open.
func TestRemoveKeyClosesTheDirectory(t *testing.T) {
	t.Parallel()
	if _, err := os.Stat("/proc/self/fd"); err != nil {
		t.Skip("no /proc/self/fd")
	}
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	key := filepath.Join(dir, "self-signed.key")
	for _, there := range []bool{false, true} {
		if there {
			if err := os.WriteFile(key, nil, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		if err := removeKey(key); err != nil {
			t.Fatal(err)
		}
		fds, err := os.ReadDir("/proc/self/fd")
		if err != nil {
			t.Fatal(err)
		}
		for _, fd := range fds {
			if at, err := os.Readlink(filepath.Join("/proc/self/fd", fd.Name())); err == nil && at == dir {
				t.Errorf("a key there %v: %s is left open", there, dir)
			}
		}
	}
}

// What a backup's statements file gives a box: the statements of its
// node that hold, none of another's and none that was changed.
func TestStatementsOfNode(t *testing.T) {
	signed := func(node string) Statement {
		dir := t.TempDir()
		o := boxOptions(dir, newKey(t))
		o.NodeID = node
		certPath, keyPath := SelfSignedPaths(dir)
		oldPair(t, certPath, keyPath)
		got := openBox(t, o).Statements()
		if len(got) != 1 {
			t.Fatalf("statements %+v", got)
		}
		return got[0]
	}
	mine, second, other := signed(testNode), signed(testNode), signed("another")
	changed := func(f func(s *Statement)) Statement {
		s := mine
		f(&s)
		return s
	}
	line := func(n int, v string) func(s *Statement) {
		return func(s *Statement) {
			lines := strings.Split(s.Text, "\n")
			lines[n] = v
			s.Text = strings.Join(lines, "\n")
		}
	}
	bad := []Statement{
		other,
		{Text: "junk\n" + testNode},
		changed(func(s *Statement) { s.Signature = "c2ln" }),
		changed(func(s *Statement) { s.Signature = second.Signature }),
		changed(func(s *Statement) { s.Certificate = "" }),
		changed(func(s *Statement) { s.Certificate = second.Certificate }),
		changed(func(s *Statement) { s.Text += "\nmore" }),
		changed(line(1, "ca")),
		changed(line(3, "SHA256:00")),
		changed(line(4, "Y2E=")),
	}
	b, err := marshalStatements(append(slices.Clone(bad), mine, second))
	if err != nil {
		t.Fatal(err)
	}
	got, ok := StatementsOfNode(b, testNode)
	if !ok {
		t.Fatal("none taken")
	}
	list, err := parseStatements(got)
	if err != nil || !slices.Equal(list, []Statement{mine, second}) {
		t.Fatalf("%+v %v", list, err)
	}
	onlyBad, err := marshalStatements(bad)
	if err != nil {
		t.Fatal(err)
	}
	for name, in := range map[string]struct {
		b    []byte
		node string
	}{"none that holds": {onlyBad, testNode}, "another node": {b, "third"}, "no node": {b, ""}, "no file": {[]byte("{"), testNode}} {
		if got, ok := StatementsOfNode(in.b, in.node); ok {
			t.Errorf("%s: statements taken: %s", name, got)
		}
	}
}

// A rollback to the build before the CA: it finds its certificate without
// the key and makes a new pair, which the next start with the CA signs a
// statement for too.
func TestHandOverAfterRollback(t *testing.T) {
	dir := t.TempDir()
	o := boxOptions(dir, newKey(t))
	certPath, keyPath := SelfSignedPaths(dir)
	first := oldPair(t, certPath, keyPath)
	openBox(t, o)

	// The build before, as it opens its self-signed pair.
	log, logged := testkit.LogWatch(nil)
	before, err := OpenSelfSigned(dir, []string{"sample-box.local", "localhost"}, log, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	if logged.Count(0, testkit.Msg("tls: self-signed certificate made")) != 1 || before.Status().Fingerprint == Fingerprint(first.Raw) {
		t.Fatalf("the build before serves %s", before.Status().Fingerprint)
	}
	c, err := before.GetCertificate(nil)
	if err != nil {
		t.Fatal(err)
	}
	second, err := x509.ParseCertificate(c.Certificate[0])
	if err != nil {
		t.Fatal(err)
	}

	got := openBox(t, o).Statements()
	if len(got) != 2 {
		t.Fatalf("statements %+v", got)
	}
	holds(t, got[0], first, spkiOf(t, o))
	holds(t, got[1], second, spkiOf(t, o))
	gone(t, keyPath)
}

// A restore of an older backup puts the old box's self-signed pair where
// the box certificate is: it signs, and the CA's certificate replaces it.
func TestHandOverRestoredPair(t *testing.T) {
	dir := t.TempDir()
	o := boxOptions(dir, newKey(t))
	certPath, keyPath := BoxPaths(dir)
	old := oldPair(t, certPath, keyPath)
	b := openBox(t, o)
	got := b.Statements()
	if len(got) != 1 {
		t.Fatalf("statements %+v", got)
	}
	holds(t, got[0], old, spkiOf(t, o))
	leaf, ca := served(t, b)
	if bytes.Equal(leaf.Raw, old.Raw) || verify(leaf, ca, "sample-box.local") != nil {
		t.Error("the restored pair is still served")
	}
	// The CA's own certificate signs no statement at the next start.
	if again := openBox(t, o).Statements(); len(again) != 1 {
		t.Errorf("after a restart %+v", again)
	}
}

// What signs nothing: a server without a node, a pair that does not load
// and a key that is no ECDSA key. The pair stays.
func TestHandOverNothing(t *testing.T) {
	t.Run("no node", func(t *testing.T) {
		dir := t.TempDir()
		o := boxOptions(dir, newKey(t))
		o.NodeID = ""
		certPath, keyPath := SelfSignedPaths(dir)
		oldPair(t, certPath, keyPath)
		if got := openBox(t, o).Statements(); len(got) != 0 {
			t.Fatalf("statements %+v", got)
		}
		if _, err := os.Stat(keyPath); err != nil {
			t.Error("the key is gone")
		}
	})
	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(3), Subject: pkix.Name{CommonName: "sample-box"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour)}
	rsaDER, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &rsaKey.PublicKey, rsaKey)
	if err != nil {
		t.Fatal(err)
	}
	for name, pair := range map[string][2][]byte{
		"a pair that does not load": {[]byte("no certificate"), []byte("no key")},
		"an RSA key": {pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: rsaDER}),
			pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(rsaKey)})},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			o := boxOptions(dir, newKey(t))
			log, logged := testkit.LogWatch(nil)
			o.Log = log
			certPath, keyPath := SelfSignedPaths(dir)
			if err := os.MkdirAll(filepath.Dir(certPath), 0o700); err != nil {
				t.Fatal(err)
			}
			for i, p := range []string{certPath, keyPath} {
				if err := os.WriteFile(p, pair[i], 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if got := openBox(t, o).Statements(); len(got) != 0 {
				t.Fatalf("statements %+v", got)
			}
			if _, err := os.Stat(keyPath); err != nil {
				t.Error("the key is gone")
			}
			if logged.Count(0, testkit.Contains("no hand-over statement signed")) != 1 {
				t.Error("not logged")
			}
		})
	}
}

// The statement of a new key is signed once however often it is asked
// for, keeps the hand-over before it, takes out one the same key signed
// for a key the box did not keep, and is taken by a restore only where
// the key it carries signed it.
func TestSignNewKeyStatement(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	old, first, second := newKey(t), newKey(t), newKey(t)
	o := boxOptions(dir, old)
	certPath, keyPath := SelfSignedPaths(dir)
	oldPair(t, certPath, keyPath)
	openBox(t, o)
	spki := func(k *ecdsa.PrivateKey) []byte { return spkiOf(t, BoxOptions{Key: k}) }
	day := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	sign := func(to *ecdsa.PrivateKey, at time.Time) []Statement {
		t.Helper()
		if err := SignNewKeyStatement(dir, testNode, old, spki(to), nil, at); err != nil {
			t.Fatal(err)
		}
		list, err := Statements(dir)
		if err != nil {
			t.Fatal(err)
		}
		return list
	}
	got := sign(first, day)
	if len(got) != 2 || got[0].Certificate == "" || got[1].Certificate != "" {
		t.Fatalf("statements %+v", got)
	}
	if again := sign(first, day.AddDate(0, 0, 3)); !slices.Equal(again, got) {
		t.Errorf("signed again: %+v", again)
	}
	other := sign(second, day)
	if len(other) != 2 || other[1].Text != StatementText(StatementCA, testNode, KeyFingerprint(spki(old)), spki(second), "2026-12-16") {
		t.Fatalf("statements %+v", other)
	}
	bad := other[1]
	bad.Key = base64.StdEncoding.EncodeToString(spki(second))
	unsigned := other[1]
	unsigned.Signature = got[1].Signature
	b, err := marshalStatements([]Statement{bad, unsigned, other[1]})
	if err != nil {
		t.Fatal(err)
	}
	kept, ok := StatementsOfNode(b, testNode)
	list, err := parseStatements(kept)
	if !ok || err != nil || len(list) != 1 || list[0] != other[1] {
		t.Errorf("a restore takes %+v %v %v", list, ok, err)
	}
}
