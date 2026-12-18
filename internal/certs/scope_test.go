// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package certs

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/safefile"
	"go.metaworx.ch/massimo/internal/testkit"
)

// misuse is a certificate the CA's key signs under the CA certificate
// ca, as a thief of the key would.
func misuse(t *testing.T, o BoxOptions, ca *x509.Certificate, tmpl x509.Certificate) *x509.Certificate {
	t.Helper()
	key := newKey(t)
	tmpl.SerialNumber = big.NewInt(9)
	tmpl.NotBefore, tmpl.NotAfter = time.Now().Add(-time.Hour), time.Now().Add(time.Hour)
	tmpl.KeyUsage = x509.KeyUsageDigitalSignature
	der, err := x509.CreateCertificate(rand.Reader, &tmpl, ca, &key.PublicKey, o.Key)
	if err != nil {
		t.Fatal(err)
	}
	c, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// The CA signs server certificates alone: no certificate of another
// purpose or kind of name verifies under it.
func TestCAScope(t *testing.T) {
	o := boxOptions(t.TempDir(), newKey(t))
	_, ca := served(t, openBox(t, o))
	roots := x509.NewCertPool()
	roots.AddCert(ca)
	uri, err := url.Parse("https://www.example.com/")
	if err != nil {
		t.Fatal(err)
	}
	local := []string{"sample-box.local"}
	verifyFor := func(c *x509.Certificate, usage x509.ExtKeyUsage) error {
		_, err := c.Verify(x509.VerifyOptions{Roots: roots, KeyUsages: []x509.ExtKeyUsage{usage}})
		return err
	}
	control := misuse(t, o, ca, x509.Certificate{DNSNames: local, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}})
	if err := verifyFor(control, x509.ExtKeyUsageServerAuth); err != nil {
		t.Fatalf("a server certificate: %v", err)
	}
	for name, c := range map[string]struct {
		usage x509.ExtKeyUsage
		tmpl  x509.Certificate
	}{
		"code signing": {x509.ExtKeyUsageCodeSigning, x509.Certificate{Subject: pkix.Name{CommonName: "A Company"},
			ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageCodeSigning}}},
		"code signing without a usage": {x509.ExtKeyUsageCodeSigning, x509.Certificate{Subject: pkix.Name{CommonName: "A Company"}}},
		"mail": {x509.ExtKeyUsageEmailProtection, x509.Certificate{EmailAddresses: []string{"ceo@example.invalid"},
			ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageEmailProtection}}},
		"a client": {x509.ExtKeyUsageClientAuth, x509.Certificate{Subject: pkix.Name{CommonName: "x"},
			ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}}},
		// The other kinds of names fail even as a server's.
		"a server with a mail address": {x509.ExtKeyUsageServerAuth, x509.Certificate{DNSNames: local, EmailAddresses: []string{"ceo@example.com"},
			ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}},
		"a server with a URI": {x509.ExtKeyUsageServerAuth, x509.Certificate{DNSNames: local, URIs: []*url.URL{uri},
			ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}},
		"a public address": {x509.ExtKeyUsageServerAuth, x509.Certificate{IPAddresses: []net.IP{net.ParseIP("203.0.113.5")},
			ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}},
	} {
		if verifyFor(misuse(t, o, ca, c.tmpl), c.usage) == nil {
			t.Errorf("%s verifies under the box's CA", name)
		}
	}
}

// A CA certificate without the closed purpose, as an earlier build made
// it, is made again, at a start and at the command, with its short name.
func TestCAOfAnEarlierForm(t *testing.T) {
	for name, open := range map[string]func(t *testing.T, o BoxOptions){
		"at a start": func(t *testing.T, o BoxOptions) { openBox(t, o) },
		"at the command": func(t *testing.T, o BoxOptions) {
			if _, _, err := IssueBox(o, nil); err != nil {
				t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			o := boxOptions(dir, newKey(t))
			_, ca := served(t, openBox(t, o))
			earlier := *ca
			earlier.ExtKeyUsage, earlier.PermittedEmailAddresses, earlier.PermittedURIDomains, earlier.SubjectKeyId = nil, nil, nil, nil
			der, err := x509.CreateCertificate(rand.Reader, &earlier, &earlier, &o.Key.PublicKey, o.Key)
			if err != nil {
				t.Fatal(err)
			}
			if err := writeAtomic(CAPath(dir), chainPEM(der)); err != nil {
				t.Fatal(err)
			}
			o.Hostname = "renamed"
			open(t, o)
			made, err := ReadCA(dir)
			if err != nil {
				t.Fatal(err)
			}
			if !closed(made) || made.PermittedDNSDomains[0] != "sample-box" || !bytes.Equal(made.SubjectKeyId, ca.SubjectKeyId) {
				t.Fatalf("CA %v %v %x", made.ExtKeyUsage, made.PermittedDNSDomains, made.SubjectKeyId)
			}
		})
	}
}

// The CA's key identifier is of its public key alone, the same however
// often it is made, and the server certificate names it.
func TestCASubjectKeyID(t *testing.T) {
	o := boxOptions(t.TempDir(), newKey(t))
	leaf, ca := served(t, openBox(t, o))
	point, err := o.Key.PublicKey.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(point)
	if !bytes.Equal(ca.SubjectKeyId, sum[:20]) || !bytes.Equal(leaf.AuthorityKeyId, sum[:20]) {
		t.Fatalf("subject key id %x, authority %x, want %x", ca.SubjectKeyId, leaf.AuthorityKeyId, sum[:20])
	}
}

// A public suffix as short name or added name is permitted itself and
// nothing below it; a wildcard of one is refused.
func TestPublicSuffix(t *testing.T) {
	for name, want := range map[string]bool{
		"box": true, "casa": true, "dev": true, "com": true, "co.uk": true, "arpa": true, "duckdns.org": true,
		// Public by a wildcard rule of the list alone.
		"ck": true, "np": true, "kawasaki.jp": true, "compute.amazonaws.com": true, "foo.ck": true, "foo.kawasaki.jp": true,
		// An exception to such a rule is a domain like another.
		"city.kawasaki.jp": false, "www.ck": false,
		"sample-box": false, "lan": false, "internal": false, "massimo": false, "fritz.box": false, "home.arpa": false, "local": false,
		"localhost": false, "myhome.duckdns.org": false, "example.invalid": false, "heating.example.com": false,
	} {
		if got := publicSuffix(name); got != want {
			t.Errorf("publicSuffix(%q) = %v, want %v", name, got, want)
		}
	}
	for _, c := range []struct {
		short       string
		added       []string
		yes, no     []string
		left, refus []string
	}{
		{short: "box", yes: []string{"box", "sample.local"}, no: []string{"x.box", "*.box", "fritz.box"}},
		{short: "casa", added: []string{"duckdns.org"}, yes: []string{"casa", "duckdns.org"}, no: []string{"bank.casa", "x.duckdns.org"}},
		{added: []string{"com", "co.uk"}, yes: []string{"com", "co.uk"}, no: []string{"paypal.com", "x.co.uk"}},
		{added: []string{"*.com", "*.co.uk", "*.box"}, no: []string{"com", "paypal.com", "co.uk", "x.box"}, refus: []string{"*.com", "*.co.uk", "*.box"}},
		// The admin's own name below the short name's suffix wins.
		{short: "box", added: []string{"heating.fritz.box"}, yes: []string{"heating.fritz.box", "x.heating.fritz.box"}, no: []string{"box", "other.fritz.box"}, left: []string{"box"}},
		{short: "box", added: []string{"*.fritz.box"}, yes: []string{"heating.fritz.box"}, no: []string{"box"}, left: []string{"box"}},
		{short: "arpa", yes: []string{"home.arpa", "x.home.arpa"}, no: []string{"arpa"}, left: []string{"arpa"}},
		{added: []string{"uk", "co.uk"}, yes: []string{"co.uk"}, no: []string{"uk", "x.co.uk", "x.uk"}, left: []string{"uk"}},
		{short: "ck", yes: []string{"ck"}, no: []string{"bank.ck", "x.bank.ck"}},
		{short: "np", added: []string{"kawasaki.jp"}, yes: []string{"np", "kawasaki.jp"}, no: []string{"shop.np", "shop.kawasaki.jp", "x.shop.kawasaki.jp"}},
		{added: []string{"*.ck", "*.kawasaki.jp"}, no: []string{"ck", "bank.ck", "shop.kawasaki.jp"}, refus: []string{"*.ck", "*.kawasaki.jp"}},
		{short: "ck", added: []string{"www.ck"}, yes: []string{"www.ck", "x.www.ck"}, no: []string{"ck", "bank.ck"}, left: []string{"ck"}},
		{short: "lan", added: []string{"internal"}, yes: []string{"x.lan", "x.internal"}},
		{short: "massimo", yes: []string{"massimo", "x.massimo"}},
		{short: "sample-box", added: []string{"myhome.duckdns.org"}, yes: []string{"x.sample-box", "x.myhome.duckdns.org"}, no: []string{"duckdns.org"}},
	} {
		l := LocalLimit(c.short, c.added)
		if !slices.Equal(l.Left, c.left) || !slices.Equal(l.Refused, c.refus) {
			t.Errorf("%q %q: left %q refused %q, want %q %q", c.short, c.added, l.Left, l.Refused, c.left, c.refus)
		}
		// What Allows says is what the verifier says of a certificate
		// under the CA made with the limit.
		key := newKey(t)
		der, err := makeCA(key, l, time.Now())
		if err != nil {
			t.Fatalf("%q %q: %v", c.short, c.added, err)
		}
		ca, err := x509.ParseCertificate(der)
		if err != nil {
			t.Fatal(err)
		}
		o := BoxOptions{Key: key}
		for names, want := range map[*[]string]bool{&c.yes: true, &c.no: false} {
			for _, n := range *names {
				leaf := misuse(t, o, ca, x509.Certificate{DNSNames: []string{n}, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}})
				roots := x509.NewCertPool()
				roots.AddCert(ca)
				_, err := leaf.Verify(x509.VerifyOptions{Roots: roots})
				if l.Allows(n) != want || LimitOf(ca).Allows(n) != want || (err == nil) != want {
					t.Errorf("%q %q: %s: Allows %v, of the certificate %v, verifies %v (%v); want %v",
						c.short, c.added, n, l.Allows(n), LimitOf(ca).Allows(n), err == nil, err, want)
				}
			}
		}
	}
}

// A box named by a public suffix serves its certificate for that name,
// and the admin's name below the suffix takes its place.
func TestBoxPublicSuffixName(t *testing.T) {
	dir := t.TempDir()
	o := boxOptions(dir, newKey(t))
	o.Hostname, o.Names = "box", []string{"box", "box.local", "localhost"}
	leaf, ca := served(t, openBox(t, o))
	if err := verify(leaf, ca, "box"); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(ca.ExcludedDNSDomains, ".box") || LimitOf(ca).Allows("x.box") {
		t.Fatalf("CA permits %v excluded %v", ca.PermittedDNSDomains, ca.ExcludedDNSDomains)
	}
	// A restart writes the same.
	if _, again := served(t, openBox(t, o)); !bytes.Equal(again.Raw, ca.Raw) {
		t.Error("the CA certificate was made again")
	}

	o.Local = []string{"heating.fritz.box"}
	o.Names = append(o.Names, "heating.fritz.box")
	log, logged := testkit.LogWatch(nil)
	o.Log = log
	if _, _, err := IssueBox(o, []string{"heating.fritz.box"}); err != nil {
		t.Fatal(err)
	}
	leaf, ca = served(t, openBox(t, o))
	if err := verify(leaf, ca, "heating.fritz.box"); err != nil {
		t.Fatal(err)
	}
	if slices.Contains(leaf.DNSNames, "box") || len(ca.ExcludedDNSDomains) != 0 || slices.Contains(ca.PermittedDNSDomains, "box") {
		t.Fatalf("box stays: %v, CA %v", leaf.DNSNames, ca.PermittedDNSDomains)
	}
	if logged.Count(0, testkit.Contains("public suffix is left out", "box")) == 0 {
		t.Error("not logged")
	}
	if _, again := served(t, openBox(t, o)); !bytes.Equal(again.Raw, ca.Raw) {
		t.Error("the CA certificate was made again at a restart")
	}
	o.Local = append(o.Local, "*.com")
	openBox(t, o)
	if logged.Count(0, testkit.Contains("wildcard of a public suffix", "*.com")) == 0 {
		t.Error("the refused wildcard is not logged")
	}
}

// A CA certificate made again keeps the short name it was made with,
// whatever the host name is by then.
func TestBoxRemadeKeepsShortName(t *testing.T) {
	dir := t.TempDir()
	key := newKey(t)
	openBox(t, boxOptions(dir, key))
	o := boxOptions(dir, key, "box.example.invalid")
	o.Hostname = "renamed"
	_, ca := served(t, openBox(t, o))
	if ca.PermittedDNSDomains[0] != "sample-box" || slices.Contains(ca.PermittedDNSDomains, "renamed") || !slices.Contains(ca.PermittedDNSDomains, "box.example.invalid") {
		t.Fatalf("CA permits %v", ca.PermittedDNSDomains)
	}
}

// The server's issues and the command's wait for each other.
func TestBoxIssuesWait(t *testing.T) {
	dir := t.TempDir()
	o := boxOptions(dir, newKey(t))
	b := openBox(t, o)
	unlock, err := safefile.Lock(context.Background(), filepath.Join(dir, SelfSignedDir, boxLockFile), 0o644)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan string, 2)
	go func() {
		if _, _, err := IssueBox(o, nil); err != nil {
			done <- err.Error()
			return
		}
		done <- "the command"
	}()
	go func() {
		b.Check(time.Now())
		done <- "the server"
	}()
	select {
	case who := <-done:
		t.Fatalf("%s did not wait for the lock", who)
	// Built by hand, not through Never: safefile.Lock polls every 100 ms with
	// no hook, so no end exists while the test holds the lock.
	case <-time.After(300 * time.Millisecond):
	}
	unlock()
	for range 2 {
		select {
		case who := <-done:
			if who != "the command" && who != "the server" {
				t.Error(who)
			}
		case <-time.After(testkit.Scale(10 * time.Second)):
			t.Fatal("still waiting")
		}
	}
	certPath, keyPath := BoxPaths(dir)
	if _, _, err := Load("self-signed", certPath, keyPath); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(filepath.Join(dir, SelfSignedDir, boxLockFile)); err != nil || fi.Size() != 0 {
		t.Errorf("lock file: %v", err)
	}
}
