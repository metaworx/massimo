// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package certs

import (
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"log/slog"
	"math/big"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/testkit"
)

// provenBy checks an answer as far as its certificate and signature go:
// signed by the key of the certificate it carries, which the CA of ca
// signed; it gives that certificate.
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
	sig, err := base64.StdEncoding.DecodeString(p.Signature)
	if err != nil {
		t.Fatal(err)
	}
	if err := leaf.CheckSignature(x509.ECDSAWithSHA256, []byte(p.Text), sig); err != nil {
		t.Fatalf("the signature is not the carried certificate's key's: %v", err)
	}
	return leaf
}

func TestProofText(t *testing.T) {
	t.Parallel()
	want := "massimo server proof v1\naddress\nbm9uY2U=\n" + testNode + "\ncert\nSHA256:00"
	if got := ProofText("address", "bm9uY2U=", testNode, ProofCert, "SHA256:00"); got != want {
		t.Errorf("%q, want %q", got, want)
	}
}

// The box signs with the key of the server certificate it serves at that
// moment and carries that certificate, also while a check and the command
// issue new ones beside it.
func TestBoxProveWhileReissued(t *testing.T) {
	t.Parallel()
	key, dir := newKey(t), t.TempDir()
	o := boxOptions(dir, key)
	o.Log = slog.New(slog.DiscardHandler)
	b := openBox(t, o)
	first, _ := served(t, b)
	p, err := b.Prove("a text")
	if err != nil {
		t.Fatal(err)
	}
	if got := provenBy(t, p, &key.PublicKey); !got.Equal(first) || p.Text != "a text" {
		t.Errorf("the answer is not of the certificate served")
	}

	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for range 25 {
			if _, _, err := IssueBox(o, nil); err != nil {
				t.Error(err)
				break
			}
			b.Check(time.Now())
		}
		close(stop)
	}()
	seen := map[string]bool{}
	for done := false; !done; {
		select {
		case <-stop:
			done = true
		default:
		}
		p, err := b.Prove("a text")
		if err != nil {
			t.Fatal(err)
		}
		seen[Fingerprint(provenBy(t, p, &key.PublicKey).Raw)] = true
	}
	wg.Wait()
	b.Reload()
	last, _ := served(t, b)
	if p, err = b.Prove("a text"); err != nil || !provenBy(t, p, &key.PublicKey).Equal(last) || last.Equal(first) {
		t.Errorf("after the issues the answer is not of the certificate served now: %v", err)
	}
}

// The box's key signs, never the public certificate's, and a source
// without a CA of its own signs nothing.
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
	if _, err := NewByName(memory, public).Prove("a text"); !errors.Is(err, ErrNoProofKey) {
		t.Errorf("a pair in memory: %v", err)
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
