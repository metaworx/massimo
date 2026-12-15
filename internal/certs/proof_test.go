// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package certs

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"io/fs"
	"log/slog"
	"math/big"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/testkit"
)

// provenBy checks an answer as far as its certificate and signature go:
// signed by the key of the certificate it carries, which is a signing
// certificate the CA of ca signed; it gives that certificate.
func provenBy(t *testing.T, p Proof, ca *ecdsa.PublicKey) *x509.Certificate {
	t.Helper()
	der, err := base64.StdEncoding.DecodeString(p.Certificate)
	if err != nil {
		t.Fatal(err)
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	of := sha256.Sum256(leaf.RawTBSCertificate)
	if !ecdsa.VerifyASN1(ca, of[:], leaf.Signature) {
		t.Fatal("the certificate of the answer is not the CA's")
	}
	if leaf.Subject.CommonName != "massimo server proof" {
		t.Fatalf("the certificate of the answer is %q's, not the signing one", leaf.Subject.CommonName)
	}
	sig, err := base64.StdEncoding.DecodeString(p.Signature)
	if err != nil {
		t.Fatal(err)
	}
	if err := leaf.CheckSignature(x509.ECDSAWithSHA256, []byte(p.Text), sig); err != nil {
		t.Fatalf("the signature is not the carried certificate's key's: %v", err)
	}
	return leaf
}

// proved is the certificate of an answer the box gives now (provenBy).
func proved(t *testing.T, b *Box) *x509.Certificate {
	t.Helper()
	p, err := b.Prove("a text")
	if err != nil {
		t.Fatal(err)
	}
	return provenBy(t, p, &b.o.Key.PublicKey)
}

func TestProofText(t *testing.T) {
	t.Parallel()
	want := "massimo server proof v1\naddress\nbm9uY2U=\n" + testNode + "\ncert\nSHA256:00"
	if got := ProofText("address", "bm9uY2U=", testNode, ProofCert, "SHA256:00"); got != want {
		t.Errorf("%q, want %q", got, want)
	}
}

// The answer's certificate names nothing of the box, is good for signing
// data alone and never a server's, and its key is neither the server
// certificate's nor the CA's (D36-B).
func TestBoxSigningCertificate(t *testing.T) {
	t.Parallel()
	now := time.Now()
	o := boxOptions(t.TempDir(), newKey(t))
	o.Now = func() time.Time { return now }
	b := openBox(t, o)
	leaf, ca := served(t, b)
	p, err := b.Prove("a text")
	if err != nil {
		t.Fatal(err)
	}
	c := provenBy(t, p, &o.Key.PublicKey)
	if p.Text != "a text" {
		t.Errorf("the text %q", p.Text)
	}
	// The CA's public key goes with it (D37-A), never the CA certificate,
	// whose name limit names the box's hosts.
	spki, err := base64.StdEncoding.DecodeString(p.CAKey)
	if err != nil {
		t.Fatal(err)
	}
	if pub, err := x509.ParsePKIXPublicKey(spki); err != nil || !o.Key.PublicKey.Equal(pub) {
		t.Errorf("the key of the answer is not the CA's: %v", err)
	}
	if _, err := x509.ParseCertificate(spki); err == nil {
		t.Error("the answer carries a certificate where it is to carry a key")
	}
	if len(c.Subject.Names) != 1 || c.Subject.CommonName != ProofCommonName {
		t.Errorf("the subject %q", c.Subject)
	}
	if len(c.DNSNames)+len(c.IPAddresses)+len(c.EmailAddresses)+len(c.URIs) != 0 ||
		slices.ContainsFunc(c.Extensions, func(e pkix.Extension) bool { return e.Id.Equal(asn1.ObjectIdentifier{2, 5, 29, 17}) }) {
		t.Errorf("subject alternative names: %v %v %v %v", c.DNSNames, c.IPAddresses, c.EmailAddresses, c.URIs)
	}
	if c.KeyUsage != x509.KeyUsageDigitalSignature || c.IsCA || len(c.ExtKeyUsage) != 0 ||
		len(c.UnknownExtKeyUsage) != 1 || !c.UnknownExtKeyUsage[0].Equal(oidDocumentSigning) {
		t.Errorf("usage %v, authority %v, extended %v %v", c.KeyUsage, c.IsCA, c.ExtKeyUsage, c.UnknownExtKeyUsage)
	}
	// A verifier takes the served certificate for a server's, not this one.
	roots := x509.NewCertPool()
	roots.AddCert(ca)
	server := x509.VerifyOptions{Roots: roots, CurrentTime: now, KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	if _, err := leaf.Verify(server); err != nil {
		t.Fatalf("the server certificate: %v", err)
	}
	if _, err := c.Verify(server); err == nil {
		t.Error("the signing certificate is good for a server")
	}
	key, ok := c.PublicKey.(*ecdsa.PublicKey)
	if !ok || key.Curve != elliptic.P256() || key.Equal(leaf.PublicKey) || key.Equal(&o.Key.PublicKey) {
		t.Errorf("the key %T, the server certificate's or the CA's", c.PublicKey)
	}
	if !c.NotAfter.Equal(c.NotBefore.Add(SelfSignedValidity)) {
		t.Errorf("valid %s to %s", c.NotBefore, c.NotAfter)
	}
}

// The signing certificate starts at a midnight UTC one to two days before
// it is made, whatever the time of day, so that its start does not tell
// when the box started.
func TestProofSignerStartsOnAWholeDay(t *testing.T) {
	t.Parallel()
	key := newKey(t)
	midnight := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	der, err := makeCA(key, LocalLimit("sample-box", nil), midnight.Add(-30*24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	ca, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	for _, since := range []time.Duration{0, time.Second, 13*time.Hour + 37*time.Minute + 5*time.Second, 24*time.Hour - time.Second} {
		now := midnight.Add(since).In(time.FixedZone("east", 5*60*60))
		c, err := newProofSigner(ca, key, now)
		if err != nil {
			t.Fatal(err)
		}
		if from := midnight.Add(-24 * time.Hour); !c.Leaf.NotBefore.Equal(from) || !c.Leaf.NotAfter.Equal(from.Add(SelfSignedValidity)) {
			t.Errorf("made at %s: valid %s to %s, want from %s", now, c.Leaf.NotBefore, c.Leaf.NotAfter, from)
		}
	}
}

// The signing certificate never outlasts the CA certificate.
func TestProofSignerEndsWithTheCA(t *testing.T) {
	t.Parallel()
	key, now := newKey(t), time.Now()
	der, err := makeCA(key, LocalLimit("sample-box", nil), now.Add(10*24*time.Hour-CAValidity))
	if err != nil {
		t.Fatal(err)
	}
	ca, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	c, err := newProofSigner(ca, key, now)
	if err != nil {
		t.Fatal(err)
	}
	if !c.Leaf.NotAfter.Equal(ca.NotAfter) {
		t.Errorf("ends %s, the CA certificate %s", c.Leaf.NotAfter, ca.NotAfter)
	}
}

// Each start makes a signing key of its own, and no file of the data
// directory holds it or its certificate.
func TestBoxSigningKeyInMemory(t *testing.T) {
	t.Parallel()
	o := boxOptions(t.TempDir(), newKey(t))
	one, two := openBox(t, o), openBox(t, o)
	first, second := proved(t, one), proved(t, two)
	if first.Equal(second) || first.PublicKey.(*ecdsa.PublicKey).Equal(second.PublicKey) {
		t.Error("two starts with one signing key")
	}
	// scalar is a private key's secret number, which every form of the
	// key holds.
	scalar := func(key any) []byte {
		t.Helper()
		b, err := key.(*ecdsa.PrivateKey).Bytes()
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	served, err := one.GetCertificate(nil)
	if err != nil {
		t.Fatal(err)
	}
	control := scalar(served.PrivateKey)
	var secrets [][]byte
	for _, b := range []*Box{one, two} {
		c := b.signer.Load()
		secrets = append(secrets, scalar(c.PrivateKey), c.Certificate[0])
	}
	found := false
	err = filepath.WalkDir(o.DataDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		held := [][]byte{content}
		for block, rest := pem.Decode(content); block != nil; block, rest = pem.Decode(rest) {
			held = append(held, block.Bytes)
		}
		for _, h := range held {
			found = found || bytes.Contains(h, control)
			for _, s := range secrets {
				if bytes.Contains(h, s) {
					t.Errorf("%s holds the signing key or its certificate", path)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if !found {
		t.Error("the search finds no key, not even the server certificate's")
	}
}

// The watcher makes the signing certificate again where fewer than 30
// days remain of it, and where the clock was set back to before its
// start; else it stays.
func TestBoxSigningCertificateRemade(t *testing.T) {
	t.Parallel()
	start := time.Now()
	clock := start
	o := boxOptions(t.TempDir(), newKey(t))
	o.Now = func() time.Time { return clock }
	log, logged := testkit.LogWatch(nil)
	o.Log = log
	b := openBox(t, o)
	cur := proved(t, b)
	for _, c := range []struct {
		what   string
		at     func() time.Time
		remade bool
	}{
		{"an hour later", func() time.Time { return start.Add(time.Hour) }, false},
		{"30 days left", func() time.Time { return cur.NotAfter.Add(-RenewBefore) }, false},
		{"fewer than 30 days left", func() time.Time { return cur.NotAfter.Add(time.Second - RenewBefore) }, true},
		{"at its start", func() time.Time { return cur.NotBefore }, false},
		{"the clock set back", func() time.Time { return cur.NotBefore.Add(-time.Second) }, true},
	} {
		at, before := c.at(), logged.Count(0, testkit.Contains("signing certificate of the signed answer made"))
		clock = at
		b.Check(at)
		got := proved(t, b)
		said := logged.Count(0, testkit.Contains("signing certificate of the signed answer made")) - before
		if remade := !got.Equal(cur); remade != c.remade || said > 0 != c.remade {
			t.Errorf("%s: made again %v, said %d times", c.what, remade, said)
		}
		if c.remade && (got.PublicKey.(*ecdsa.PublicKey).Equal(cur.PublicKey) || at.Before(got.NotBefore) || at.After(got.NotAfter)) {
			t.Errorf("%s: at %s the new one is valid %s to %s", c.what, at, got.NotBefore, got.NotAfter)
		}
		cur = got
	}
}

// A question renews a signing certificate that is outside its dates, with
// no check and no file: a box without a clock of its own starts in 1970
// and is asked once it has the time.
func TestBoxProveRenewsOutsideDates(t *testing.T) {
	t.Parallel()
	real := time.Now()
	for what, started := range map[string]time.Time{
		"started in 1970":     time.Unix(3600, 0),
		"started years ahead": real.Add(2 * SelfSignedValidity),
	} {
		var clock atomic.Pointer[time.Time]
		o := boxOptions(t.TempDir(), newKey(t))
		openBox(t, o) // the CA certificate, made with the time right
		clock.Store(&started)
		o.Now = func() time.Time { return *clock.Load() }
		b := openBox(t, o)
		early := proved(t, b)
		if started.Before(early.NotBefore) || started.After(early.NotAfter) {
			t.Fatalf("%s: valid %s to %s at its start", what, early.NotBefore, early.NotAfter)
		}
		if err := os.RemoveAll(filepath.Join(o.DataDir, SelfSignedDir)); err != nil {
			t.Fatal(err)
		}
		clock.Store(&real)
		// Several at once: one certificate is made for all of them.
		answers := make([]Proof, 8)
		var wg sync.WaitGroup
		for i := range answers {
			wg.Go(func() {
				p, err := b.Prove("a text")
				if err != nil {
					t.Error(err)
				}
				answers[i] = p
			})
		}
		wg.Wait()
		for _, p := range answers {
			c := provenBy(t, p, &o.Key.PublicKey)
			if real.Before(c.NotBefore) || real.After(c.NotAfter) || p.Certificate != answers[0].Certificate {
				t.Errorf("%s: valid %s to %s now, the same for all %v", what, c.NotBefore, c.NotAfter, p.Certificate == answers[0].Certificate)
			}
		}
		if _, err := os.Stat(filepath.Join(o.DataDir, SelfSignedDir)); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s: the files were written: %v", what, err)
		}
	}
}

// A first start with the clock in 1970 makes a CA certificate that is over
// by now; the check makes it again, and the next question signs under the
// new one.
func TestBoxProveAfterACAOfAWrongClock(t *testing.T) {
	t.Parallel()
	clock := time.Unix(3600, 0)
	o := boxOptions(t.TempDir(), newKey(t))
	o.Now = func() time.Time { return clock }
	b := openBox(t, o)
	clock = time.Now()
	b.Check(clock)
	if c := proved(t, b); clock.Before(c.NotBefore) || clock.After(c.NotAfter) {
		t.Errorf("valid %s to %s", c.NotBefore, c.NotAfter)
	}
}

// The check renews the signing certificate also where the lock of the
// files is another's, and where the CA certificate cannot be read or made.
func TestBoxCheckRenewsSignerFirst(t *testing.T) {
	t.Parallel()
	for what, block := range map[string]func(t *testing.T, o BoxOptions) (release func()){
		"the lock held": func(t *testing.T, o BoxOptions) func() {
			unlock, err := lockBox(o.DataDir)
			if err != nil {
				t.Fatal(err)
			}
			return unlock
		},
		"the CA certificate neither read nor made": func(t *testing.T, o BoxOptions) func() {
			if err := os.Remove(CAPath(o.DataDir)); err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(filepath.Join(CAPath(o.DataDir), "in the way"), 0o700); err != nil {
				t.Fatal(err)
			}
			return func() {}
		},
	} {
		t.Run(what, func(t *testing.T) {
			t.Parallel()
			o := boxOptions(t.TempDir(), newKey(t))
			log, logged := testkit.LogWatch(nil)
			o.Log = log
			b := openBox(t, o)
			before := b.signer.Load()
			release := block(t, o)
			done := make(chan struct{})
			go func() {
				defer close(done)
				b.Check(before.Leaf.NotAfter)
			}()
			// Before the lock's wait of boxLockWait is over.
			renewed := testkit.Within(boxLockWait/3, func() bool { return b.signer.Load() != before })
			release()
			<-done
			if !renewed {
				t.Error("the signing certificate waited for the files")
			}
			if what != "the lock held" && logged.Count(0, testkit.Contains("CA certificate not renewed")) == 0 {
				t.Error("the CA step did not fail")
			}
		})
	}
}

// No server certificate has the signing certificate's common name,
// whatever names it is made for: the box CA's takes its first DNS name,
// which holds no space, else "massimo", and the self-signed pair, whose
// names are not checked, takes "massimo" in its place.
func TestProofCommonNameNoServer(t *testing.T) {
	t.Parallel()
	for _, n := range []string{ProofCommonName, "Massimo Server Proof", " massimo server proof. "} {
		if got, ok := dnsName(n); ok {
			t.Errorf("%q is a DNS name: %q", n, got)
		}
	}
	// As the host name, a listed name and one of the settings.
	o := boxOptions(t.TempDir(), newKey(t), ProofCommonName)
	o.Hostname = ProofCommonName
	o.Names = append([]string{ProofCommonName}, o.Names...)
	leaf, ca := served(t, openBox(t, o))
	if leaf.Subject.CommonName == ProofCommonName || ca.Subject.CommonName == ProofCommonName || slices.Contains(leaf.DNSNames, ProofCommonName) {
		t.Errorf("the server certificate %q %q, the CA %q", leaf.Subject.CommonName, leaf.DNSNames, ca.Subject.CommonName)
	}
	if _, _, err := IssueBox(o, []string{ProofCommonName}); err == nil {
		t.Error("the command took the name")
	}
	// The pair of a box without a key file, in a file and in memory.
	certPEM, _, err := generatePair([]string{ProofCommonName, "localhost"}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	block, _ := pem.Decode(certPEM)
	own, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	if own.Subject.CommonName != "massimo" {
		t.Errorf("the self-signed pair: %q", own.Subject.CommonName)
	}
}

// The box signs with its signing key, never with the key of the server
// certificate it serves, and each answer carries that key's certificate,
// also while a check makes another one and the command issues server
// certificates beside it.
func TestBoxProveWhileRemade(t *testing.T) {
	t.Parallel()
	key, dir := newKey(t), t.TempDir()
	o := boxOptions(dir, key)
	o.Log = slog.New(slog.DiscardHandler)
	// The box's clock, which the questions read: far off now and then, so
	// that they renew too.
	var off atomic.Int64
	o.Now = func() time.Time { return time.Now().Add(time.Duration(off.Load())) }
	b := openBox(t, o)
	first := proved(t, b)

	stop, began := make(chan struct{}), time.Now()
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer close(stop)
		for i := range 25 {
			if _, _, err := IssueBox(o, nil); err != nil {
				t.Error(err)
				break
			}
			// Each time before the start of the one made the time before.
			b.Check(began.Add(-time.Duration(i+1) * 72 * time.Hour))
			off.Store(int64(i%2) * int64(2*SelfSignedValidity))
		}
	}()
	for done := false; !done; {
		select {
		case <-stop:
			done = true
		default:
		}
		proved(t, b)
	}
	wg.Wait()
	off.Store(0)
	b.Reload()
	leaf, _ := served(t, b)
	if last := proved(t, b); last.Equal(first) || last.PublicKey.(*ecdsa.PublicKey).Equal(leaf.PublicKey) {
		t.Error("the signing certificate stayed, or is of the server certificate's key")
	}
}

// The box's signing key signs, also beside a public certificate, and a
// source without a CA of its own signs nothing.
func TestByNameProve(t *testing.T) {
	t.Parallel()
	key, dir := newKey(t), t.TempDir()
	certPath, keyPath, _ := testkit.CertPair(t, t.TempDir())
	public, err := OpenFiles(certPath, keyPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	o := boxOptions(dir, key)
	o.Supplied, o.Log = public, slog.New(slog.DiscardHandler)
	b := NewByName(openBox(t, o), public)
	p, err := b.Prove("a text")
	if err != nil {
		t.Fatal(err)
	}
	provenBy(t, p, &key.PublicKey)

	memory, err := NewMemory([]string{"localhost"}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	pair, err := OpenSelfSigned(t.TempDir(), []string{"localhost"}, slog.New(slog.DiscardHandler), nil)
	if err != nil {
		t.Fatal(err)
	}
	for what, box := range map[string]Source{"a pair in memory": memory, "a self-signed pair": pair} {
		if _, err := NewByName(box, public).Prove("a text"); !errors.Is(err, ErrNoProofKey) {
			t.Errorf("%s: %v", what, err)
		}
	}
}

// The host names of the public certificate; no address by number and no
// wildcard.
func TestByNamePublicHosts(t *testing.T) {
	t.Parallel()
	certPath, keyPath := filepath.Join(t.TempDir(), "c.pem"), filepath.Join(t.TempDir(), "k.pem")
	if _, err := Generate(certPath, keyPath, []string{"Heating.Example.invalid", "*.wild.example.invalid", "192.0.2.7", "2001:db8::7"}, time.Now()); err != nil {
		t.Fatal(err)
	}
	public, err := OpenFiles(certPath, keyPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	memory, err := NewMemory([]string{"localhost"}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	got := NewByName(memory, public).PublicHosts()
	slices.Sort(got)
	if want := []string{"heating.example.invalid"}; !slices.Equal(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
	if got := NewByName(memory, nil).PublicHosts(); len(got) != 0 {
		t.Errorf("no public certificate: %q", got)
	}
}

func TestParseProxyCerts(t *testing.T) {
	t.Parallel()
	for v, want := range map[string][]string{
		"": nil, "off": nil, " OFF , ": nil,
		"/a/one.pem": {"/a/one.pem"}, " /a b/one.pem ,, /two.pem": {"/a b/one.pem", "/two.pem"},
	} {
		if got := ParseProxyCerts(v); !slices.Equal(got, want) {
			t.Errorf("%q: %q, want %q", v, got, want)
		}
	}
}

// Each file's certificate and the one before its last change, the leaf of
// a chain and never a key; what does not read leaves what is kept.
func TestProxyCerts(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	// pair is a certificate and its key, as PEM, and its fingerprint.
	pair := func() (cert, key []byte, print string) {
		certPath, keyPath, der := testkit.CertPair(t, t.TempDir())
		cert, err := os.ReadFile(certPath)
		if err != nil {
			t.Fatal(err)
		}
		if key, err = os.ReadFile(keyPath); err != nil {
			t.Fatal(err)
		}
		return cert, key, Fingerprint(der)
	}
	one, oneKey, onePrint := pair()
	two, _, twoPrint := pair()
	three, _, threePrint := pair()
	a, b := filepath.Join(dir, "a.pem"), filepath.Join(dir, "b.pem")
	clock := time.Now().Add(-time.Hour)
	// write gives the file a time of its own, which a coarse clock of the
	// file system would not.
	write := func(path string, content ...[]byte) {
		t.Helper()
		if err := os.WriteFile(path, slices.Concat(content...), 0o600); err != nil {
			t.Fatal(err)
		}
		clock = clock.Add(time.Minute)
		if err := os.Chtimes(path, clock, clock); err != nil {
			t.Fatal(err)
		}
	}
	logger, logs := testkit.FailureLog(t, slog.LevelWarn)
	if NewProxyCerts(nil, logger) != nil {
		t.Error("no path is no source")
	}
	// The key before the certificate, and a chain after the leaf.
	write(a, oneKey, one, two)
	p := NewProxyCerts([]string{a, b}, logger)
	is := func(what string, want ...string) {
		t.Helper()
		if got := p.Fingerprints(); !slices.Equal(got, want) {
			t.Errorf("%s: %q, want %q", what, got, want)
		}
	}
	is("one file, the other missing", onePrint)
	write(b, two)
	is("both", onePrint, twoPrint)
	write(a, two)
	is("a renewal keeps the one before, each once", twoPrint, onePrint)
	write(a, three)
	is("the second renewal forgets the first", threePrint, twoPrint)
	write(a, three[:len(three)/2])
	is("half a file", threePrint, twoPrint)
	write(a, oneKey)
	is("a key alone", threePrint, twoPrint)
	if err := os.Remove(a); err != nil {
		t.Fatal(err)
	}
	is("a file gone", threePrint, twoPrint)
	write(a, one)
	is("back", onePrint, threePrint, twoPrint)
	logs.Has(t, 0, "the missing file", func(r testkit.Record) bool {
		return strings.Contains(r.Line, "does not read") && strings.Contains(r.Line, "b.pem")
	})

	write(a, []byte("no PEM at all"))
	if got := NewProxyCerts([]string{a, dir}, slog.New(slog.DiscardHandler)).Fingerprints(); len(got) != 0 {
		t.Errorf("no certificate and a directory: %q", got)
	}
	big := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: make([]byte, maxProxyCertFile)})
	write(a, big)
	if got := NewProxyCerts([]string{a}, slog.New(slog.DiscardHandler)).Fingerprints(); len(got) != 0 {
		t.Errorf("a file beyond the bound: %q", got)
	}
}

// proxyCertsOf is a source of the files of paths whose clock the test
// moves, and what it expects of it.
func proxyCertsOf(t *testing.T, log *slog.Logger, paths ...string) (is func(what string, want ...string), wait func(time.Duration)) {
	t.Helper()
	now := time.Now()
	p := NewProxyCerts(paths, log)
	p.now = func() time.Time { return now }
	is = func(what string, want ...string) {
		t.Helper()
		if got := p.Fingerprints(); !slices.Equal(got, want) {
			t.Errorf("%s: %q, want %q", what, got, want)
		}
	}
	return is, func(d time.Duration) { now = now.Add(d) }
}

// The certificate before a change is named for seven days, and a file
// that is gone or gives no certificate is such a change.
func TestProxyCertsForget(t *testing.T) {
	t.Parallel()
	pair := func() (cert []byte, print string) {
		certPath, _, der := testkit.CertPair(t, t.TempDir())
		cert, err := os.ReadFile(certPath)
		if err != nil {
			t.Fatal(err)
		}
		return cert, Fingerprint(der)
	}
	one, onePrint := pair()
	two, twoPrint := pair()
	a := filepath.Join(t.TempDir(), "a.pem")
	clock := time.Now().Add(-time.Hour)
	write := func(content []byte) {
		t.Helper()
		if err := os.WriteFile(a, content, 0o600); err != nil {
			t.Fatal(err)
		}
		clock = clock.Add(time.Minute)
		if err := os.Chtimes(a, clock, clock); err != nil {
			t.Fatal(err)
		}
	}
	remove := func() {
		t.Helper()
		if err := os.Remove(a); err != nil {
			t.Fatal(err)
		}
	}
	write(one)
	is, wait := proxyCertsOf(t, slog.New(slog.DiscardHandler), a)
	const week = 7 * 24 * time.Hour

	write(two)
	is("renewed", twoPrint, onePrint)
	wait(week - time.Second)
	is("within the week", twoPrint, onePrint)
	wait(time.Second)
	is("a week later", twoPrint)

	remove()
	is("gone", twoPrint)
	wait(week - time.Second)
	is("gone within the week", twoPrint)
	wait(time.Second)
	is("gone a week")

	write(one)
	is("back", onePrint)
	write([]byte("no certificate"))
	is("unreadable", onePrint)
	wait(week)
	is("unreadable a week")

	write(one)
	write(two)
	is("two again", twoPrint)
	remove()
	is("gone, and one before it forgotten", twoPrint)
	write(two)
	is("the same back", twoPrint)
	wait(week)
	is("which stays", twoPrint)
}

// A file written in place may be read between its truncation and its
// writing: the certificate that then reads is logged as a change, naming
// the one before and what is left of its week; the same one back is not.
func TestProxyCertsChangeAfterUnread(t *testing.T) {
	t.Parallel()
	pair := func() (cert []byte, print string) {
		certPath, _, der := testkit.CertPair(t, t.TempDir())
		cert, err := os.ReadFile(certPath)
		if err != nil {
			t.Fatal(err)
		}
		return cert, Fingerprint(der)
	}
	one, onePrint := pair()
	two, twoPrint := pair()
	a := filepath.Join(t.TempDir(), "a.pem")
	clock := time.Now().Add(-time.Hour)
	write := func(content []byte) {
		t.Helper()
		if err := os.WriteFile(a, content, 0o600); err != nil {
			t.Fatal(err)
		}
		clock = clock.Add(time.Minute)
		if err := os.Chtimes(a, clock, clock); err != nil {
			t.Fatal(err)
		}
	}
	write(one)
	logger, logs := testkit.FailureLog(t, slog.LevelInfo)
	is, wait := proxyCertsOf(t, logger, a)
	const message = "tls: the proxy's certificate changed; the one before stays vouched for"
	changed := testkit.Msg(message)

	write(nil)
	is("truncated", onePrint)
	write(one)
	is("the same back", onePrint)
	logs.HasNot(t, 0, "a change of the same certificate", changed)

	write(two[:len(two)/2])
	is("half written", onePrint)
	wait(24 * time.Hour)
	write(two)
	is("written", twoPrint, onePrint)
	logs.Has(t, 0, "the change", testkit.Msg(message, "fingerprint", twoPrint, "before", onePrint, "for", "144h0m0s"))

	// What is kept no longer is not named.
	from := logs.Mark()
	write(nil)
	is("truncated again", twoPrint)
	wait(proxyCertKept)
	write(one)
	is("another after a week", onePrint)
	logs.HasNot(t, from, "a change from a certificate forgotten", changed)
}

// A chain's file, which begins with an authority's certificate, is
// refused and said; a proxy's self-signed certificate is taken, also
// where it says it is an authority's.
func TestProxyCertsAuthority(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	root, under := newKey(t), newKey(t)
	// certOf is a certificate of key under the parent, nil for itself.
	certOf := func(cn string, key, signer *ecdsa.PrivateKey, parent *x509.Certificate, ca bool) *x509.Certificate {
		t.Helper()
		tmpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: cn}, NotBefore: time.Now().Add(-time.Hour),
			NotAfter: time.Now().Add(time.Hour), IsCA: ca, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageDigitalSignature}
		if ca {
			tmpl.KeyUsage |= x509.KeyUsageCertSign
		}
		if parent == nil {
			parent, signer = tmpl, key
		}
		der, err := x509.CreateCertificate(rand.Reader, tmpl, parent, &key.PublicKey, signer)
		if err != nil {
			t.Fatal(err)
		}
		c, err := x509.ParseCertificate(der)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	file := func(name string, chain ...*x509.Certificate) string {
		var b []byte
		for _, c := range chain {
			b = append(b, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: c.Raw})...)
		}
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, b, 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	top := certOf("a root", root, nil, nil, true)
	middle := certOf("an intermediate", under, root, top, true)
	leaf := certOf("a leaf", under, under, middle, false)
	own := certOf("a proxy's own", under, nil, nil, true)

	logger, logs := testkit.FailureLog(t, slog.LevelWarn)
	chain := NewProxyCerts([]string{file("chain.pem", middle, top)}, logger)
	if got := chain.Fingerprints(); len(got) != 0 {
		t.Errorf("a chain's file: %q", got)
	}
	logs.Has(t, 0, "the refusal", func(r testkit.Record) bool {
		return strings.Contains(r.Line, "chain.pem") && strings.Contains(r.Line, "certificate authority")
	})
	got := NewProxyCerts([]string{file("fullchain.pem", leaf, middle), file("own.pem", own)}, logger).Fingerprints()
	if want := []string{Fingerprint(leaf.Raw), Fingerprint(own.Raw)}; !slices.Equal(got, want) {
		t.Errorf("a full chain and a self-signed one: %q, want %q", got, want)
	}
}

// A session is resumed only while the certificate it was made with is the
// one a full handshake would show: what a resumed connection records is
// never a certificate that was replaced.
func TestResumedSessionAfterReplacement(t *testing.T) {
	t.Parallel()
	const public, local = "public.example.invalid", "box.example.invalid"
	key, dir := newKey(t), t.TempDir()
	certPath, keyPath := filepath.Join(t.TempDir(), "c.pem"), filepath.Join(t.TempDir(), "k.pem")
	clock := time.Now().Add(-time.Hour)
	renew := func() {
		t.Helper()
		if _, err := Generate(certPath, keyPath, []string{public}, time.Now()); err != nil {
			t.Fatal(err)
		}
		clock = clock.Add(time.Minute)
		for _, p := range []string{certPath, keyPath} {
			if err := os.Chtimes(p, clock, clock); err != nil {
				t.Fatal(err)
			}
		}
	}
	renew()
	files, err := OpenFiles(certPath, keyPath, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	o := boxOptions(dir, key, local)
	o.Supplied, o.Log = files, slog.New(slog.DiscardHandler)
	box := openBox(t, o)
	addr := listenByName(t, NewByName(box, files))

	for _, c := range []struct {
		name, host string
		replace    func()
	}{
		{"the public certificate", public, renew},
		{"the box's certificate", local, func() {
			if _, _, err := IssueBox(o, nil); err != nil {
				t.Fatal(err)
			}
			box.Reload()
		}},
	} {
		cache := tls.NewLRUClientSessionCache(0)
		first, _, _ := ask(t, addr, c.host, cache)
		if _, _, resumed := ask(t, addr, c.host, cache); !resumed {
			t.Errorf("%s: not resumed while it stays", c.name)
		}
		c.replace()
		leaf, _, resumed := ask(t, addr, c.host, cache)
		if resumed || leaf.Equal(first) {
			t.Errorf("%s replaced: resumed %v, the old certificate %v", c.name, resumed, leaf.Equal(first))
		}
		if again, _, resumed := ask(t, addr, c.host, cache); !resumed || !again.Equal(leaf) {
			t.Errorf("%s: the new one's session: resumed %v", c.name, resumed)
		}
	}
}

// SignProof takes an ECDSA key alone.
func TestSignProofNeedsECDSA(t *testing.T) {
	t.Parallel()
	for _, c := range []*tls.Certificate{nil, {}, {Certificate: [][]byte{{1}}}, {Certificate: [][]byte{{1}}, PrivateKey: rand.Reader}} {
		if _, err := SignProof(c, "a text"); err == nil {
			t.Errorf("%+v signed", c)
		}
	}
}
