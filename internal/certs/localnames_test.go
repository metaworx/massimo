// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package certs

// The box's certificate beside the public one (AP ServerTrust v1.1,
// Block 5, D35-E): which answers a name, what moves between them, when
// the box's CA is made again, and the warning of a public name.

import (
	"bufio"
	"bytes"
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/pem"
	"fmt"
	"log/slog"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/crypto/acme"

	"go.metaworx.ch/massimo/internal/testkit"
)

// acmeName is a public name of the tests.
const acmeName = "massimo.example.net"

func caBytes(t *testing.T, dir string) []byte {
	t.Helper()
	b, err := os.ReadFile(CAPath(dir))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// byNameOptions are boxOptions with supplied, whose names are its own.
func byNameOptions(dir string, key *ecdsa.PrivateKey, supplied Supplied, local ...string) BoxOptions {
	o := boxOptions(dir, key, local...)
	o.Supplied = supplied
	return o
}

// answer is what b answers a hello for name with: the leaf, and whether
// it is recorded as the public one.
func answer(t *testing.T, b *ByName, name string) (*x509.Certificate, bool) {
	t.Helper()
	rec := &Record{}
	c, err := b.ConnConfig(Config(b), rec).GetCertificate(&tls.ClientHelloInfo{ServerName: name})
	if err != nil {
		t.Fatal(name, err)
	}
	leaf, err := x509.ParseCertificate(c.Certificate[0])
	if err != nil {
		t.Fatal(err)
	}
	s, ok := rec.Get()
	if !ok || s.Status.Fingerprint != Fingerprint(c.Certificate[0]) {
		t.Fatalf("%s: recorded %v %+v", name, ok, s)
	}
	return leaf, s.Public
}

// listenByName serves TLS on b as the server's port does, and says on
// each connection whether it recorded the public certificate.
func listenByName(t *testing.T, b *ByName) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	base := Config(b)
	var conns sync.WaitGroup
	conns.Add(1)
	go func() {
		defer conns.Done()
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			conns.Add(1)
			go func() {
				defer conns.Done()
				defer c.Close()
				c.SetDeadline(time.Now().Add(testkit.Scale(10 * time.Second)))
				rec := &Record{}
				tc := tls.Server(c, b.ConnConfig(base, rec))
				if tc.Handshake() != nil {
					return
				}
				s, _ := rec.Get()
				fmt.Fprintf(tc, "%v\n", s.Public)
			}()
		}
	}()
	t.Cleanup(func() {
		l.Close()
		conns.Wait()
		b.busy.Wait()
	})
	return l.Addr().String()
}

// ask is one connection for name: the leaf of its session, what the
// server recorded and whether the session was resumed.
func ask(t *testing.T, addr, name string, cache tls.ClientSessionCache) (leaf *x509.Certificate, public, resumed bool) {
	t.Helper()
	c, err := tls.DialWithDialer(&net.Dialer{Timeout: testkit.Scale(10 * time.Second)}, "tcp", addr,
		&tls.Config{ServerName: name, InsecureSkipVerify: true, ClientSessionCache: cache})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(testkit.Scale(10 * time.Second)))
	line, err := bufio.NewReader(c).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	st := c.ConnectionState()
	return st.PeerCertificates[0], line == "true\n", st.DidResume
}

// validateALPN checks, as an ACME directory does, that addr answers the
// tls-alpn-01 challenge of name.
func validateALPN(addr, name string) error {
	c, err := tls.Dial("tcp", addr, &tls.Config{ServerName: name, InsecureSkipVerify: true, NextProtos: []string{acme.ALPNProto}})
	if err != nil {
		return err
	}
	defer c.Close()
	st := c.ConnectionState()
	challenge := asn1.ObjectIdentifier{1, 3, 6, 1, 5, 5, 7, 1, 31}
	for _, e := range st.PeerCertificates[0].Extensions {
		if st.NegotiatedProtocol == acme.ALPNProto && e.Id.Equal(challenge) {
			return nil
		}
	}
	return fmt.Errorf("%s: no challenge certificate, but %v", name, st.PeerCertificates[0].DNSNames)
}

// A name moved from MASSIMO_LOCAL_NAMES to Let's Encrypt, whether it is
// still among the local ones or not: the box's certificate answers until
// Let's Encrypt's is there, which is ordered beside the handshakes, once;
// then that one answers, a session of the box's is not resumed into it,
// the box's certificate gives the name up and the CA certificate stays
// byte for byte. After a restart the cached certificate answers from the
// first handshake, and nothing is made again.
func TestNameMovesToACME(t *testing.T) {
	t.Parallel()
	for what, local := range map[string][]string{"still a local name": {acmeName}, "a local name no more": nil} {
		t.Run(what, func(t *testing.T) {
			t.Parallel()
			ca := newFakeCA(t)
			gate := make(chan struct{})
			release := sync.OnceFunc(func() { close(gate) })
			t.Cleanup(release) // before the directory's Close, which waits for it
			dir, key := t.TempDir(), newKey(t)

			// Before: the box's alone, for the name too.
			openBox(t, boxOptions(dir, key, acmeName))
			before := caBytes(t, dir)

			var addr string
			var src *ACME
			ca.mu.Lock()
			ca.alpn = func(name string) error {
				<-gate
				err := validateALPN(addr, name)
				if src.Covers(name) {
					return fmt.Errorf("%s: the challenge's certificate taken for the name's", name)
				}
				return err
			}
			ca.mu.Unlock()
			start := func(local ...string) (*Box, *ACME, *ByName) {
				a, err := OpenACME(dir, []string{acmeName}, "", ca.url("/directory"), slog.New(slog.DiscardHandler))
				if err != nil {
					t.Fatal(err)
				}
				box := openBox(t, byNameOptions(dir, key, a, local...))
				return box, a, NewByName(box, a)
			}

			box, a, b := start(local...)
			src = a
			addr = listenByName(t, b)
			boxLeaf, _ := served(t, box)
			if !slices.Contains(boxLeaf.DNSNames, acmeName) {
				t.Fatalf("the box's certificate: %v", boxLeaf.DNSNames)
			}
			cache := tls.NewLRUClientSessionCache(0)
			for i, wantResumed := range []bool{false, true, true} {
				leaf, public, resumed := ask(t, addr, acmeName, cache)
				if public || resumed != wantResumed || !bytes.Equal(leaf.Raw, boxLeaf.Raw) {
					t.Fatalf("connection %d before the certificate: public %v resumed %v %v", i, public, resumed, leaf.Issuer)
				}
			}

			release()
			testkit.Eventually(t, "the box's certificate without the name", func() bool {
				leaf, _ := served(t, box)
				return !slices.Contains(leaf.DNSNames, acmeName)
			})
			leaf, public, resumed := ask(t, addr, acmeName, cache)
			if !public || resumed || leaf.Issuer.CommonName != "Fake ACME CA" {
				t.Fatalf("after the certificate: public %v resumed %v %v", public, resumed, leaf.Issuer)
			}
			if _, public, resumed := ask(t, addr, acmeName, cache); !public || !resumed {
				t.Fatalf("its session: public %v resumed %v", public, resumed)
			}
			if !bytes.Equal(before, caBytes(t, dir)) {
				t.Error("the CA certificate was made again")
			}
			after, _ := served(t, box)

			box2, a2, b2 := start(local...)
			if !a2.Covers(acmeName) {
				t.Fatal("the cached certificate is not taken as loaded")
			}
			if _, public, _ := ask(t, listenByName(t, b2), acmeName, nil); !public {
				t.Error("the box's certificate at the first handshake after a restart")
			}
			again, _ := served(t, box2)
			if !bytes.Equal(again.Raw, after.Raw) || !bytes.Equal(before, caBytes(t, dir)) {
				t.Errorf("made again at the restart: %v", again.DNSNames)
			}
			if n := ca.orderCount(); n != 1 {
				t.Errorf("%d orders", n)
			}
		})
	}
}

// Under DNS-01 the same: the box's certificate answers until the order's
// is there, which the check gets. A name added to the public ones is
// ordered at the next check, though the certificate has long to run.
func TestNameMovesToDNS01(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the hook is a shell script")
	}
	t.Parallel()
	ca := newFakeCA(t)
	hookDir := t.TempDir()
	hook := filepath.Join(hookDir, "hook.sh")
	os.WriteFile(hook, []byte("#!/bin/sh\necho \"$1 $2 $3\" >> \"$(dirname \"$0\")/calls.txt\"\n"), 0o755)
	ca.records = func() map[string][]string { r, _ := hookCalls(filepath.Join(hookDir, "calls.txt")); return r }
	dir, key := t.TempDir(), newKey(t)
	openBox(t, boxOptions(dir, key, acmeName))
	before := caBytes(t, dir)

	open := func(names ...string) *DNS01 {
		d, err := OpenDNS01(dir, names, "", ca.url("/directory"), hook, slog.New(slog.DiscardHandler))
		if err != nil {
			t.Fatal(err)
		}
		d.lookupTXT = func(ctx context.Context, name string) ([]string, error) { return ca.records()[name], nil }
		d.dnsEvery = 10 * time.Millisecond
		return d
	}
	d := open(acmeName)
	box := openBox(t, byNameOptions(dir, key, d, acmeName))
	b := NewByName(box, d)
	if leaf, public := answer(t, b, acmeName); public || !slices.Contains(leaf.DNSNames, acmeName) {
		t.Fatalf("before the order: public %v %v", public, leaf.DNSNames)
	}
	d.Check(time.Now())
	b.busy.Wait()
	if leaf, public := answer(t, b, acmeName); !public || leaf.Issuer.CommonName != "Fake ACME CA" {
		t.Fatalf("after the order: public %v %v %+v", public, leaf.Issuer, d.Status())
	}
	if leaf, _ := served(t, box); slices.Contains(leaf.DNSNames, acmeName) || !bytes.Equal(before, caBytes(t, dir)) {
		t.Errorf("the box: %v, the CA the same %v", leaf.DNSNames, bytes.Equal(before, caBytes(t, dir)))
	}

	d2 := open(acmeName, "other.example.net")
	if !d2.Covers(acmeName) || d2.Covers("other.example.net") || !d2.Has("other.example.net") {
		t.Fatalf("a name added: %+v", d2.Status())
	}
	d2.Check(time.Now())
	if !d2.Covers("other.example.net") || ca.orderCount() != 2 {
		t.Errorf("not ordered: %d orders, %+v", ca.orderCount(), d2.Status())
	}
}

// A name Let's Encrypt has and the box's certificate does not list is the
// public source's before it has a certificate, as without the box's.
func TestByNameNotYetLoaded(t *testing.T) {
	t.Parallel()
	a, err := OpenACME(t.TempDir(), []string{acmeName, "other.example.net"}, "", "http://127.0.0.1:1/directory", slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	box, err := NewMemory([]string{acmeName}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	b := NewByName(box, a)
	for name, public := range map[string]bool{acmeName: false, "other.example.net": true, "third.example.net": false, "192.0.2.7": false, "": false} {
		if _, got := b.pick(name); got != public {
			t.Errorf("%q: public %v", name, got)
		}
	}
}

// A file certificate's names, a wildcard's among them, are not in the
// box's certificate; it is made again where the files come to cover one
// of them or cease to, also across a restart, and the CA certificate only
// where it must sign a name it could not.
func TestBoxLeavesNamesToFiles(t *testing.T) {
	t.Parallel()
	dir, key, fdir := t.TempDir(), newKey(t), t.TempDir()
	written := time.Now().Add(-time.Hour)
	write := func(names ...string) (string, string) {
		written = written.Add(time.Minute)
		certPath, keyPath, _ := writePair(t, fdir, names, time.Now().Add(90*24*time.Hour), written)
		return certPath, keyPath
	}
	certPath, keyPath := write("*.example.com")
	log, logged := testkit.LogWatch(nil)
	start := func() (*Box, *ByName) {
		files, err := OpenFiles(certPath, keyPath, slog.New(slog.DiscardHandler))
		if err != nil {
			t.Fatal(err)
		}
		o := byNameOptions(dir, key, files, "box.example.com", "nas.lan")
		o.Log = log
		box := openBox(t, o)
		return box, NewByName(box, files)
	}
	box, b := start()
	leaf, ca := served(t, box)
	if slices.Contains(leaf.DNSNames, "box.example.com") || !slices.Contains(leaf.DNSNames, "nas.lan") || LimitOf(ca).Allows("box.example.com") {
		t.Fatalf("covered by the files: %v, CA %v", leaf.DNSNames, ca.PermittedDNSDomains)
	}
	for name, public := range map[string]bool{"box.example.com": true, "a.b.example.com": false, "example.com": false, "nas.lan": false} {
		if _, got := b.pick(name); got != public {
			t.Errorf("%q: public %v", name, got)
		}
	}
	if !slices.Contains(b.Names(), "box.example.com") {
		t.Errorf("a local name the files cover by a wildcard is none of the server's: %v", b.Names())
	}
	warning := testkit.Contains("box.example.com is a public name: get it a Let's Encrypt certificate (MASSIMO_TLS=acme, the name in MASSIMO_TLS_NAMES), then remove it from MASSIMO_LOCAL_NAMES.")
	if n := logged.Count(0, warning); n != 0 {
		t.Fatalf("warned of a name the files cover: %v", logged.Since(0, nil))
	}

	// The files cover it no more: the handshake that finds them changed
	// has the box take it.
	write("other.example.org")
	b.pick("box.example.com")
	b.busy.Wait()
	leaf2, ca2 := served(t, box)
	if !slices.Contains(leaf2.DNSNames, "box.example.com") || bytes.Equal(ca2.Raw, ca.Raw) {
		t.Fatalf("given up by the files: %v, the CA the same %v", leaf2.DNSNames, bytes.Equal(ca2.Raw, ca.Raw))
	}
	if n := logged.Count(0, warning); n != 1 {
		t.Fatalf("%d warnings: %v", n, logged.Since(0, nil))
	}
	b.Check(time.Now())
	if same, _ := served(t, box); !bytes.Equal(same.Raw, leaf2.Raw) {
		t.Error("made again with nothing changed")
	}

	// And cover it again: the server certificate alone.
	write("*.example.com")
	b.pick("box.example.com")
	b.busy.Wait()
	leaf3, ca3 := served(t, box)
	if slices.Contains(leaf3.DNSNames, "box.example.com") || !bytes.Equal(ca3.Raw, ca2.Raw) {
		t.Fatalf("taken by the files: %v, the CA the same %v", leaf3.DNSNames, bytes.Equal(ca3.Raw, ca2.Raw))
	}

	// Across a restart: the files changed while the server was down.
	write("other.example.org")
	box2, _ := start()
	leaf4, ca4 := served(t, box2)
	if !slices.Contains(leaf4.DNSNames, "box.example.com") || !bytes.Equal(ca4.Raw, ca2.Raw) {
		t.Errorf("after the restart: %v", leaf4.DNSNames)
	}
	if n := logged.Count(0, warning); n != 1 {
		t.Errorf("warned again: %d", n)
	}
}

// A name the box has of itself, as the announced one, and left to the
// files is taken back as a setting's is.
func TestBoxTakesBackItsOwnName(t *testing.T) {
	t.Parallel()
	dir, key := t.TempDir(), newKey(t)
	o := byNameOptions(dir, key, publicNamed{names: []string{"sample-box.local"}})
	leaf, _ := served(t, openBox(t, o))
	if slices.Contains(leaf.DNSNames, "sample-box.local") {
		t.Fatalf("covered: %v", leaf.DNSNames)
	}
	leaf, _ = served(t, openBox(t, boxOptions(dir, key)))
	if !slices.Contains(leaf.DNSNames, "sample-box.local") {
		t.Errorf("not taken back: %v", leaf.DNSNames)
	}
}

// -renew makes the CA certificate from the settings of now alone, with
// the same key and subject, and the server certificate where it lists
// what the new one may not sign.
func TestRenewCA(t *testing.T) {
	t.Parallel()
	dir, key := t.TempDir(), newKey(t)
	_, before := served(t, openBox(t, boxOptions(dir, key, "box.example.com", "nas.lan")))
	ca, had, err := RenewCA(boxOptions(dir, key, "nas.lan"))
	if err != nil {
		t.Fatal(err)
	}
	limit := LimitOf(ca)
	if !had || bytes.Equal(ca.Raw, before.Raw) || limit.Allows("box.example.com") || !limit.Allows("nas.lan") ||
		ca.Subject.String() != before.Subject.String() || !bytes.Equal(ca.SubjectKeyId, before.SubjectKeyId) {
		t.Fatalf("had %v, permits %v", had, ca.PermittedDNSDomains)
	}
	leaf, served2 := served(t, openBox(t, boxOptions(dir, key, "nas.lan")))
	if slices.Contains(leaf.DNSNames, "box.example.com") || !bytes.Equal(served2.Raw, ca.Raw) {
		t.Errorf("the server certificate %v", leaf.DNSNames)
	}

	// With none before there is no device to tell, and a public name is
	// warned of.
	o := boxOptions(t.TempDir(), key, "box.example.com")
	var said []string
	o.Warn = func(msg string) { said = append(said, msg) }
	if _, had, err := RenewCA(o); err != nil || had {
		t.Fatalf("the first: had %v, %v", had, err)
	}
	if len(said) != 1 || !strings.HasPrefix(said[0], "box.example.com is a public name") {
		t.Errorf("warned %q", said)
	}
	o.Key = nil
	if _, _, err := RenewCA(o); err == nil {
		t.Error("made with no key")
	}
}

// A public name is warned of once, when it first enters what the CA may
// sign, with the advice of the setting that names it; no name of the
// local scope, of a router's domain or of the public certificate is.
func TestPublicNameWarnings(t *testing.T) {
	t.Parallel()
	dir, key := t.TempDir(), newKey(t)
	local := []string{"box.example.com", "*.example.org", "nas.lan", "heating", "10.1.2.3", "fritz.box", "cube.fritz.box",
		"cube.attlocal.net", "easy.box", "cube.o2.box", "cube.kabel.box", "shop.box"}
	tlsNames := []string{"tls.example.com", "covered.example.net", "box.example.com"}
	var said []string
	options := func() BoxOptions {
		o := byNameOptions(dir, key, publicNamed{names: []string{"covered.example.net"}}, local...)
		o.TLSNames = tlsNames
		o.Names = append(o.Names, tlsNames...)
		o.Warn = func(msg string) { said = append(said, msg) }
		return o
	}
	openBox(t, options())
	of := func(n string) string {
		return n + " is a public name: get it a Let's Encrypt certificate (MASSIMO_TLS=acme, the name in MASSIMO_TLS_NAMES), then remove it from MASSIMO_LOCAL_NAMES."
	}
	want := []string{of("box.example.com"), of("*.example.org"), of("shop.box"),
		"tls.example.com is a public name: get it a Let's Encrypt certificate (MASSIMO_TLS=acme)."}
	if !slices.Equal(said, want) {
		t.Errorf("warned %q, want %q", said, want)
	}
	said = nil
	openBox(t, options())
	if len(said) != 0 {
		t.Errorf("warned again: %q", said)
	}
	// A name added later, the CA made again for it: that one alone.
	local = append(local, "new.example.com")
	openBox(t, options())
	if !slices.Equal(said, []string{of("new.example.com")}) {
		t.Errorf("a name added: %q", said)
	}
}

func TestPublicName(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]bool{
		"example.com": true, "Box.Example.COM.": true, "*.example.org": true, "a.example.co.uk": true, "x.github.io": true,
		"shop.box": true, "afritz.box": true,
		"co.uk": false, "*.co.uk": false, "github.io": false,
		"com": false, "heating": false, "nas.lan": false, "a.local": false, "a.home.arpa": false, "home.arpa": false, "a.localhost": false,
		"fritz.box": false, "a.b.fritz.box": false, "attlocal.net": false, "a.attlocal.net": false, "easy.box": false, "o2.box": false, "kabel.box": false,
		"192.0.2.7": false, "2001:db8::1": false, "": false, "no name": false,
	} {
		if got := publicName(name); got != want {
			t.Errorf("%q: %v", name, got)
		}
	}
}

// A name the settings gave the server certificate leaves it at the next
// start, the CA certificate byte for byte, and no renewal brings it back;
// while the server runs, its own settings take nothing out. A name added
// by hand stays until -names is given again, and a changed host name or
// address alone issues nothing.
func TestBoxNamesComeFromTheSettingsOfNow(t *testing.T) {
	t.Parallel()
	dir, key := t.TempDir(), newKey(t)
	log, logged := testkit.LogWatch(nil)
	with := func(local ...string) BoxOptions {
		o := boxOptions(dir, key, local...)
		o.Log = log
		return o
	}
	first, ca := served(t, openBox(t, with("heating.example.com", "nas.lan", "192.0.2.30")))
	if _, _, err := IssueBox(with("heating.example.com", "nas.lan", "192.0.2.30"), []string{"by-hand.local"}); err != nil {
		t.Fatal(err)
	}

	// The host renamed and moved: no new certificate.
	before, _ := served(t, openBox(t, with("heating.example.com", "nas.lan", "192.0.2.30")))
	o := with("heating.example.com", "nas.lan", "192.0.2.30")
	o.Hostname, o.Names = "other-box", []string{"other-box", "other-box.local", "192.168.1.99", "heating.example.com", "nas.lan", "192.0.2.30"}
	if same, _ := served(t, openBox(t, o)); !bytes.Equal(same.Raw, before.Raw) {
		t.Errorf("a changed host name and address issued %v", entries(same))
	}

	// The names taken out: issued again at the start.
	b := openBox(t, with("nas.lan"))
	leaf, ca2 := served(t, b)
	if got := entries(leaf); slices.Contains(got, "heating.example.com") || slices.Contains(got, "192.0.2.30") ||
		!slices.Contains(got, "nas.lan") || !slices.Contains(got, "by-hand.local") {
		t.Fatalf("after the start: %v (first %v)", got, entries(first))
	}
	if !bytes.Equal(ca2.Raw, ca.Raw) {
		t.Error("the CA certificate was made again")
	}
	logged.Has(t, 0, "what the certificate lists no more", testkit.Contains("the server certificate no longer lists", "heating.example.com", "192.0.2.30"))
	b.Check(leaf.NotAfter.Add(-RenewBefore / 2))
	if renewed, _ := served(t, b); bytes.Equal(renewed.Raw, leaf.Raw) || slices.Contains(renewed.DNSNames, "heating.example.com") || !slices.Contains(renewed.DNSNames, "by-hand.local") {
		t.Errorf("the renewal: %v", renewed.DNSNames)
	}

	// Given again empty, -names takes the hand's out.
	if st, _, err := IssueBox(with("nas.lan"), []string{}); err != nil || slices.Contains(st.Names, "by-hand.local") {
		t.Errorf("-names \"\": %v %v", st.Names, err)
	}

	// A command with later settings issued; the running server's renewal
	// check leaves what it wrote.
	running := openBox(t, with("nas.lan"))
	if _, _, err := IssueBox(with("nas.lan", "later.lan"), nil); err != nil {
		t.Fatal(err)
	}
	running.Check(time.Now())
	if leaf, _ := served(t, running); !slices.Contains(leaf.DNSNames, "later.lan") {
		t.Errorf("the running server took out %v", leaf.DNSNames)
	}
}

// What a running server issues has the box's addresses of then, one a
// command added among them, not only those of its start.
func TestBoxRenewalTakesTheAddressesOfThen(t *testing.T) {
	t.Parallel()
	o := boxOptions(t.TempDir(), newKey(t))
	moved := append(slices.Clone(o.Names), "192.168.1.77")
	o.Current = func() []string { return moved }
	b := openBox(t, o)
	leaf, _ := served(t, b)
	b.Check(leaf.NotAfter.Add(-RenewBefore / 2))
	if renewed, _ := served(t, b); !slices.Contains(entries(renewed), "192.168.1.77") {
		t.Errorf("the renewal: %v", entries(renewed))
	}
}

// Without a record of where the names came from, as a certificate of an
// earlier build has none, no renewal carries the certificate's names over.
func TestBoxRenewalCarriesNoNames(t *testing.T) {
	t.Parallel()
	dir, key := t.TempDir(), newKey(t)
	openBox(t, boxOptions(dir, key, "heating.example.com"))
	if err := os.Remove(filepath.Join(dir, SelfSignedDir, boxSettingsFile)); err != nil {
		t.Fatal(err)
	}
	b := openBox(t, boxOptions(dir, key))
	leaf, _ := served(t, b)
	b.Check(leaf.NotAfter.Add(-RenewBefore / 2))
	if renewed, _ := served(t, b); slices.Contains(renewed.DNSNames, "heating.example.com") {
		t.Errorf("carried into the renewal: %v", renewed.DNSNames)
	}
}

// An acme-tls/1 hello for a name the public certificate is not for is as
// any other hello; and the failures of names ACME is not for share one
// entry, however many are asked.
func TestChallengeForItsOwnNamesAlone(t *testing.T) {
	t.Parallel()
	log, logged := testkit.LogWatch(nil)
	a, err := OpenACME(t.TempDir(), []string{acmeName}, "", "http://127.0.0.1:1/directory", log)
	if err != nil {
		t.Fatal(err)
	}
	box, err := NewMemory([]string{"box.lan"}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	b := NewByName(box, a)
	for _, name := range []string{"x1.example.invalid", "x2.example.invalid", ""} {
		c, err := b.ConnConfig(Config(b), &Record{}).GetCertificate(&tls.ClientHelloInfo{ServerName: name, SupportedProtos: []string{acme.ALPNProto}})
		if err != nil || c != box.cert {
			t.Errorf("%q: %v, the box's %v", name, err, c == box.cert)
		}
	}
	if n := logged.Count(0, testkit.Msg("tls: no certificate from the ACME directory")); n != 0 {
		t.Errorf("%d failures logged for names asked of no one", n)
	}
	// Asked of the source itself, as many names as case can spell.
	for _, name := range []string{"a.example.invalid", "b.example.invalid", "c.example.invalid"} {
		a.GetCertificate(&tls.ClientHelloInfo{ServerName: name})
	}
	for _, name := range []string{acmeName, strings.ToUpper(acmeName), "Massimo.example.net"} {
		a.logError(name, os.ErrNotExist)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.errAt) != 2 {
		t.Errorf("%d entries: %v", len(a.errAt), a.errAt)
	}
}

// cacheACME writes what autocert keeps of a name under dir, for a key of
// its own.
func cacheACME(t *testing.T, dir, file string, key crypto.Signer, notAfter time.Time) {
	t.Helper()
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(time.Now().UnixNano()), Subject: pkix.Name{CommonName: acmeName}, DNSNames: []string{acmeName},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: notAfter, KeyUsage: x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, key.Public(), key)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	path, _ := ACMEPaths(dir, "")
	if err := os.MkdirAll(path, 0o700); err != nil {
		t.Fatal(err)
	}
	b := append(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER}), pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})...)
	if err := os.WriteFile(filepath.Join(path, file), b, 0o600); err != nil {
		t.Fatal(err)
	}
}

// countedBox counts the checks of the box's certificate, each of which
// takes until held is closed.
type countedBox struct {
	*Memory
	checks atomic.Int32
	held   chan struct{}
}

func (c *countedBox) Check(time.Time) {
	c.checks.Add(1)
	<-c.held
}

// The RSA certificate beside the ECDSA one is not the name's changing, and
// changes found while the box's certificate is checked are answered by one
// more check.
func TestOneCheckForTheChanges(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	cacheACME(t, dir, acmeName, newKey(t), time.Now().Add(60*24*time.Hour))
	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	cacheACME(t, dir, acmeName+"+rsa", rsaKey, time.Now().Add(60*24*time.Hour))
	a, err := OpenACME(dir, []string{acmeName}, "", "http://127.0.0.1:1/directory", slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	mem, err := NewMemory([]string{"box.lan"}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	box := &countedBox{Memory: mem, held: make(chan struct{})}
	release := sync.OnceFunc(func() { close(box.held) })
	defer release()
	b := NewByName(box, a)
	rsaHello := &tls.ClientHelloInfo{ServerName: acmeName, CipherSuites: []uint16{tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256}, SupportedVersions: []uint16{tls.VersionTLS12}}
	for range 3 {
		for _, hello := range []*tls.ClientHelloInfo{browserHello(acmeName), rsaHello} {
			c, err := b.GetCertificate(hello)
			if err != nil {
				t.Fatal(err)
			}
			if leaf := ecdsaLeaf(c); (leaf != nil) != (hello != rsaHello) {
				t.Fatal("not the certificate of the hello's kind")
			}
		}
	}
	b.busy.Wait()
	if n := box.checks.Load(); n != 0 {
		t.Fatalf("%d checks for the same certificates", n)
	}
	for range 20 {
		b.follow()
	}
	testkit.Eventually(t, "the first check", func() bool { return box.checks.Load() == 1 })
	for range 20 {
		b.follow()
	}
	release()
	b.busy.Wait()
	if n := box.checks.Load(); n != 2 {
		t.Errorf("%d checks", n)
	}
}

// countedPublic is a public certificate's source that counts its checks.
type countedPublic struct {
	Named
	checks atomic.Int32
}

func (*countedPublic) OnChange(func()) {}

func (c *countedPublic) Check(time.Time) { c.checks.Add(1) }

// Stop waits for a check of the box's certificate under way, the
// watcher's as the one after a change of the public certificate, and no
// check starts after it, the one still due included. One is due only
// behind a check after a change: beside the watcher's, a change starts its
// own at once, which may or may not be under way when Stop comes.
func TestStopEndsTheChecks(t *testing.T) {
	t.Parallel()
	for _, under := range []struct {
		what  string
		start func(*ByName)
		due   bool // a change while it runs leaves one more check due
	}{
		{"the watcher's check", func(b *ByName) { go b.Check(time.Now()) }, false},
		{"the check after a change", (*ByName).follow, true},
	} {
		t.Run(under.what, func(t *testing.T) {
			t.Parallel()
			mem, err := NewMemory([]string{"box.lan"}, time.Now())
			if err != nil {
				t.Fatal(err)
			}
			box := &countedBox{Memory: mem, held: make(chan struct{})}
			release := sync.OnceFunc(func() { close(box.held) })
			defer release()
			public := &countedPublic{}
			b := NewByName(box, public)
			under.start(b)
			testkit.Eventually(t, under.what, func() bool { return box.checks.Load() == 1 })
			if under.due {
				b.follow() // one more check is due
			}
			done := b.Stop()
			// Nothing says that it goes on to wait; what must not come is
			// its end.
			select {
			case <-done:
				t.Fatalf("stopped with %s under way", under.what)
			case <-time.After(testkit.Scale(100 * time.Millisecond)):
			}
			release()
			select {
			case <-done:
			case <-time.After(testkit.Scale(5 * time.Second)):
				t.Fatal("Stop's channel did not close")
			}
			b.follow()
			b.Check(time.Now())
			b.busy.Wait()
			if n, p := box.checks.Load(), public.checks.Load(); n != 1 || p != 0 {
				t.Errorf("after Stop: %d checks of the box's certificate, %d of the public one", n, p)
			}
		})
	}
}

// Past its end Let's Encrypt's certificate is loaded no more: the periodic
// check gives the box's certificate its name back, where the settings name
// it. An admin's file keeps its names.
func TestExpiredIsNotLoaded(t *testing.T) {
	t.Parallel()
	ends := time.Now().Add(60 * 24 * time.Hour)
	t.Run("ACME while running", func(t *testing.T) {
		t.Parallel()
		dir, key := t.TempDir(), newKey(t)
		cacheACME(t, dir, acmeName, newKey(t), ends)
		a, err := OpenACME(dir, []string{acmeName}, "", "http://127.0.0.1:1/directory", slog.New(slog.DiscardHandler))
		if err != nil {
			t.Fatal(err)
		}
		box := openBox(t, byNameOptions(dir, key, a, acmeName))
		b := NewByName(box, a)
		if leaf, _ := served(t, box); slices.Contains(leaf.DNSNames, acmeName) || !a.Covers(acmeName) {
			t.Fatalf("loaded: %v %v", a.Covers(acmeName), leaf.DNSNames)
		}
		a.now = func() time.Time { return ends.Add(time.Minute) }
		if a.Covers(acmeName) {
			t.Fatal("loaded past its end")
		}
		box.Check(time.Now())
		if leaf, _ := served(t, box); !slices.Contains(leaf.DNSNames, acmeName) {
			t.Fatalf("not given back: %v", leaf.DNSNames)
		}
		if _, public := b.pick(acmeName); public {
			t.Error("the box's certificate does not answer")
		}
	})
	t.Run("DNS-01", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("the hook is a shell script")
		}
		t.Parallel()
		hook := filepath.Join(t.TempDir(), "hook.sh")
		os.WriteFile(hook, []byte("#!/bin/sh\n"), 0o755)
		fdir := t.TempDir()
		open := func(notAfter time.Time) (*DNS01, string) {
			dir := t.TempDir()
			certPath, keyPath, _ := writePair(t, fdir, []string{acmeName}, notAfter, time.Now())
			acmeDir, _ := ACMEPaths(dir, "")
			os.MkdirAll(acmeDir, 0o700)
			for from, to := range map[string]string{certPath: acmeName + ".pem", keyPath: acmeName + ".key"} {
				b, err := os.ReadFile(from)
				if err != nil {
					t.Fatal(err)
				}
				os.WriteFile(filepath.Join(acmeDir, to), b, 0o600)
			}
			d, err := OpenDNS01(dir, []string{acmeName}, "", "http://127.0.0.1:1/directory", hook, slog.New(slog.DiscardHandler))
			if err != nil {
				t.Fatal(err)
			}
			return d, filepath.Join(acmeDir, acmeName+".pem")
		}
		if d, _ := open(time.Now().Add(-time.Minute)); d.Covers(acmeName) || d.served() == nil {
			t.Error("an expired one at a start is loaded")
		}
		d, certFile := open(ends)
		if !d.Covers(acmeName) {
			t.Fatal("not loaded")
		}
		// Covers reads no file: a handshake asks it.
		if err := os.WriteFile(certFile, []byte("changed"), 0o600); err != nil {
			t.Fatal(err)
		}
		d.served().certInfo = fileInfo{}
		if !d.Covers(acmeName) || d.served().certInfo != (fileInfo{}) {
			t.Error("Covers read the files")
		}
		d.now = func() time.Time { return ends.Add(time.Minute) }
		if d.Covers(acmeName) {
			t.Error("loaded past its end")
		}
	})
	t.Run("files", func(t *testing.T) {
		t.Parallel()
		certPath, keyPath, _ := writePair(t, t.TempDir(), []string{acmeName}, time.Now().Add(-time.Minute), time.Now())
		f, err := OpenFiles(certPath, keyPath, slog.New(slog.DiscardHandler))
		if err != nil || !f.Covers(acmeName) {
			t.Fatalf("the admin's certificate lost its names: %v", err)
		}
	})
}

// -renew keeps the short name the CA certificate has, whatever the host is
// called now.
func TestRenewCAKeepsTheShortName(t *testing.T) {
	t.Parallel()
	dir, key := t.TempDir(), newKey(t)
	log, logged := testkit.LogWatch(nil)
	openBox(t, boxOptions(dir, key))
	o := boxOptions(dir, key)
	o.Hostname, o.Log = "wpad", log
	ca, _, err := RenewCA(o)
	if err != nil {
		t.Fatal(err)
	}
	if limit := LimitOf(ca); limit.Allows("wpad") || !limit.Allows("sample-box") {
		t.Errorf("permits %v", ca.PermittedDNSDomains)
	}
	openBox(t, o)
	if n := logged.Count(0, testkit.Contains("what no setting names")); n != 0 {
		t.Errorf("the short name said to be no setting's: %v", logged.Since(0, nil))
	}
}

// With certificate files the warning of a public local name advises those
// too, since Let's Encrypt would take their place.
func TestPublicNameWarningWithFiles(t *testing.T) {
	t.Parallel()
	o := boxOptions(t.TempDir(), newKey(t), "box.example.com")
	var said []string
	o.Files, o.Warn = true, func(msg string) { said = append(said, msg) }
	openBox(t, o)
	want := "box.example.com is a public name: get it a certificate of a public CA, in your certificate files or with MASSIMO_TLS=acme, then remove it from MASSIMO_LOCAL_NAMES."
	if !slices.Equal(said, []string{want}) {
		t.Errorf("warned %q", said)
	}
}
