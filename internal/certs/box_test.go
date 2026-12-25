// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package certs

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"log/slog"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/testkit"
)

// testNode is the node id the tests' statements name.
const testNode = "00000000-0000-7000-8000-000000000001"

func newKey(t *testing.T) *ecdsa.PrivateKey {
	t.Helper()
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

// boxNames are the names of the tests' box: all inside the local scope.
func boxNames() []string {
	return []string{"sample-box", "sample-box.local", "localhost", "127.0.0.1", "::1", "192.168.1.20", "fd00::20"}
}

func boxOptions(dir string, key *ecdsa.PrivateKey, added ...string) BoxOptions {
	return BoxOptions{
		DataDir: dir, Key: key, NodeID: testNode, Hostname: "sample-box",
		Names: append(boxNames(), added...), Local: added,
		Log: slog.New(slog.DiscardHandler),
	}
}

func openBox(t *testing.T, o BoxOptions) *Box {
	t.Helper()
	b, err := OpenBox(o)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// served is what the box sends in the handshake: its certificate and the
// CA's.
func served(t *testing.T, b *Box) (leaf, ca *x509.Certificate) {
	t.Helper()
	c, err := b.GetCertificate(nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Certificate) != 2 {
		t.Fatalf("%d certificates sent, want the server's and the CA's", len(c.Certificate))
	}
	if leaf, err = x509.ParseCertificate(c.Certificate[0]); err != nil {
		t.Fatal(err)
	}
	if ca, err = x509.ParseCertificate(c.Certificate[1]); err != nil {
		t.Fatal(err)
	}
	return leaf, ca
}

// verify checks leaf for name under ca, as a client that has ca
// installed does.
func verify(leaf, ca *x509.Certificate, name string) error {
	roots := x509.NewCertPool()
	roots.AddCert(ca)
	_, err := leaf.Verify(x509.VerifyOptions{Roots: roots, DNSName: name})
	return err
}

// entries are the names and addresses a certificate lists.
func entries(c *x509.Certificate) []string {
	out := slices.Clone(c.DNSNames)
	for _, ip := range c.IPAddresses {
		out = append(out, ip.String())
	}
	return out
}

// writtenIn reports whether c carries the limit l as write puts it: the
// same entries and the same mark, and nothing else.
func writtenIn(l NameLimit, c *x509.Certificate) bool {
	have := LimitOf(c)
	dns, ips := l.Strings()
	hdns, hips := have.Strings()
	x, hx := slices.Clone(l.Excluded), have.Excluded
	for _, s := range [][]string{dns, hdns, ips, hips, x, hx} {
		slices.Sort(s)
	}
	return closed(c) && c.PermittedDNSDomainsCritical == limitCritical && slices.Equal(dns, hdns) && slices.Equal(ips, hips) &&
		slices.Equal(x, hx) && len(c.ExcludedIPRanges) == 0
}

// onlyInside fails the test where the certificate lists anything the
// CA's name limit does not permit.
func onlyInside(t *testing.T, leaf, ca *x509.Certificate) {
	t.Helper()
	limit := LimitOf(ca)
	for _, n := range entries(leaf) {
		if !limit.Allows(n) {
			t.Errorf("the server certificate lists %s, which the CA may not sign", n)
		}
	}
	if len(leaf.EmailAddresses) != 0 || len(leaf.URIs) != 0 {
		t.Errorf("the server certificate lists addresses of another kind: %v %v", leaf.EmailAddresses, leaf.URIs)
	}
}

func TestOpenBox(t *testing.T) {
	dir := t.TempDir()
	key := newKey(t)
	b := openBox(t, boxOptions(dir, key))
	leaf, ca := served(t, b)

	if !ca.IsCA || ca.MaxPathLen != 0 || !ca.MaxPathLenZero || ca.KeyUsage != x509.KeyUsageCertSign || !ca.PermittedDNSDomainsCritical {
		t.Fatalf("CA %+v", ca)
	}
	if !key.PublicKey.Equal(ca.PublicKey) || ca.CheckSignatureFrom(ca) != nil {
		t.Fatal("the CA certificate is not of the key given")
	}
	if ca.NotAfter.Sub(ca.NotBefore) != CAValidity {
		t.Errorf("CA validity %v", ca.NotAfter.Sub(ca.NotBefore))
	}
	want := LocalLimit("sample-box", nil)
	if !writtenIn(want, ca) || ca.PermittedDNSDomains[0] != "sample-box" {
		t.Fatalf("limit %v %v", ca.PermittedDNSDomains, ca.PermittedIPRanges)
	}
	if leaf.IsCA || !slices.Equal(leaf.ExtKeyUsage, []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}) || leaf.NotAfter.Sub(leaf.NotBefore) != SelfSignedValidity {
		t.Fatalf("leaf %+v", leaf)
	}
	for _, n := range boxNames() {
		if err := verify(leaf, ca, n); err != nil {
			t.Errorf("%s: %v", n, err)
		}
	}
	onlyInside(t, leaf, ca)

	spki, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	st := b.Status()
	if st.Source != "self-signed" || st.SelfSigned || st.CAFingerprint != KeyFingerprint(spki) || st.Fingerprint != Fingerprint(leaf.Raw) {
		t.Fatalf("status %+v", st)
	}
	// A box that never had a self-signed certificate has no statement.
	if len(b.Statements()) != 0 {
		t.Errorf("statements %+v", b.Statements())
	}
	if _, err := os.Stat(HandoverPath(dir)); !os.IsNotExist(err) {
		t.Errorf("handover file: %v", err)
	}
	// The CA's key is derived and written nowhere: the one private key in
	// tls/ is the server certificate's.
	files, err := os.ReadDir(filepath.Join(dir, SelfSignedDir))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		p := filepath.Join(dir, SelfSignedDir, f.Name())
		body, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if _, keyPath := BoxPaths(dir); p != keyPath && bytes.Contains(body, []byte("PRIVATE KEY")) {
			t.Errorf("%s holds a private key", f.Name())
		}
	}
}

// The CA certificate is written once; a certificate issued after a
// restart verifies under the CA written before it, and a browser that
// installed that CA takes it.
func TestBoxRestartKeepsCA(t *testing.T) {
	dir := t.TempDir()
	key := newKey(t)
	first, ca := served(t, openBox(t, boxOptions(dir, key)))
	before, err := os.ReadFile(CAPath(dir))
	if err != nil {
		t.Fatal(err)
	}

	same, _ := served(t, openBox(t, boxOptions(dir, key)))
	if !bytes.Equal(same.Raw, first.Raw) {
		t.Error("a restart made a new server certificate")
	}

	certPath, keyPath := BoxPaths(dir)
	for _, p := range []string{certPath, keyPath} {
		if err := os.Remove(p); err != nil {
			t.Fatal(err)
		}
	}
	second, sent := served(t, openBox(t, boxOptions(dir, key)))
	if bytes.Equal(second.Raw, first.Raw) || second.PublicKey.(*ecdsa.PublicKey).Equal(first.PublicKey) {
		t.Fatal("no new certificate with a new key")
	}
	after, err := os.ReadFile(CAPath(dir))
	if err != nil || !bytes.Equal(before, after) || !bytes.Equal(sent.Raw, ca.Raw) {
		t.Fatalf("the CA certificate was written again: %v", err)
	}
	if err := verify(second, ca, "sample-box.local"); err != nil {
		t.Fatalf("under the CA of before: %v", err)
	}
}

// A name outside the limit stays out of the certificate; added to the
// admin's names it is permitted: the CA certificate is made again with
// the same key and subject.
func TestBoxNameLimit(t *testing.T) {
	dir := t.TempDir()
	key := newKey(t)
	o := boxOptions(dir, key)
	outsiders := []string{"box.example.invalid", "203.0.113.5"}
	o.Names = append(o.Names, outsiders...)
	log, logged := testkit.LogWatch(nil)
	o.Log = log
	leaf, narrow := served(t, openBox(t, o))
	onlyInside(t, leaf, narrow)
	for _, n := range outsiders {
		if slices.Contains(entries(leaf), n) || verify(leaf, narrow, n) == nil {
			t.Errorf("%s is in the certificate", n)
		}
	}
	if logged.Count(0, testkit.Contains("left out of the certificate", "box.example.invalid")) == 0 {
		t.Error("what stays out is not logged")
	}

	// The CA certificate is made again; the server certificate is renewed
	// as before, so the start keeps it and says what it lacks.
	wide := boxOptions(dir, key, outsiders...)
	log, logged = testkit.LogWatch(nil)
	wide.Log = log
	kept, ca2 := served(t, openBox(t, wide))
	if bytes.Equal(ca2.Raw, narrow.Raw) || ca2.Subject.String() != narrow.Subject.String() || !key.PublicKey.Equal(ca2.PublicKey) {
		t.Fatal("the CA certificate was not made again with the same key and subject")
	}
	if !bytes.Equal(kept.Raw, leaf.Raw) || logged.Count(0, testkit.Contains(RegenerateCommand, "box.example.invalid")) == 0 {
		t.Errorf("the start: certificate kept %v", bytes.Equal(kept.Raw, leaf.Raw))
	}
	if _, left, err := IssueBox(wide, outsiders); err != nil || len(left) != 0 {
		t.Fatalf("the command after the limit grew: %v %v", left, err)
	}
	leaf2, ca2 := served(t, openBox(t, wide))
	for _, n := range append(boxNames(), outsiders...) {
		if err := verify(leaf2, ca2, n); err != nil {
			t.Errorf("%s: %v", n, err)
		}
	}
	onlyInside(t, leaf2, ca2)
	// What was signed under the CA before stays valid under it now, and
	// what needs the new limit is not valid under the old one.
	if err := verify(leaf, ca2, "sample-box.local"); err != nil {
		t.Errorf("the certificate of before under the new CA certificate: %v", err)
	}
	if verify(leaf2, narrow, "sample-box.local") == nil {
		t.Error("a certificate that lists an entry outside the limit verified for a name inside it")
	}

	// The names taken away again: a start keeps what the CA permits and
	// logs what no setting names.
	o = boxOptions(dir, key)
	log, logged = testkit.LogWatch(nil)
	o.Log = log
	leaf3, ca3 := served(t, openBox(t, o))
	if !bytes.Equal(ca3.Raw, ca2.Raw) {
		t.Errorf("the CA certificate was made again: %v", ca3.PermittedDNSDomains)
	}
	logged.Has(t, 0, "what no setting names", testkit.Contains("may still sign what no setting names", "box.example.invalid", "203.0.113.5/32"))
	onlyInside(t, leaf3, ca3)
}

// A name the box's CA may not sign goes into MASSIMO_LOCAL_NAMES, as the
// start and the command say, in every mode.
func TestBoxNoticesLocalNames(t *testing.T) {
	t.Parallel()
	o := boxOptions(t.TempDir(), newKey(t))
	o.Names = append(o.Names, "box.example.invalid")
	log, logged := testkit.LogWatch(nil)
	o.Log = log
	openBox(t, o)
	logged.Has(t, 0, "the start's notice", testkit.Contains("left out of the certificate", "add them to MASSIMO_LOCAL_NAMES"))
	_, _, err := IssueBox(o, []string{"box.example.invalid"})
	if err == nil || !strings.Contains(err.Error(), "add what it is to sign to MASSIMO_LOCAL_NAMES") {
		t.Errorf("the command: %v", err)
	}
}

// The negative control of onlyInside: one entry outside the limit makes
// the whole certificate fail, also for a name inside it.
func TestOneEntryOutsideFails(t *testing.T) {
	key := newKey(t)
	der, err := makeCA(key, LocalLimit("sample-box", nil), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	ca, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	leafOf := func(dns []string, ips []net.IP) *x509.Certificate {
		t.Helper()
		leafKey := newKey(t)
		tmpl := &x509.Certificate{SerialNumber: big.NewInt(7), Subject: pkix.Name{CommonName: "massimo"},
			NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
			ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}, DNSNames: dns, IPAddresses: ips}
		der, err := x509.CreateCertificate(rand.Reader, tmpl, ca, &leafKey.PublicKey, key)
		if err != nil {
			t.Fatal(err)
		}
		c, err := x509.ParseCertificate(der)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	if err := verify(leafOf([]string{"sample-box.local"}, nil), ca, "sample-box.local"); err != nil {
		t.Fatalf("inside: %v", err)
	}
	for name, leaf := range map[string]*x509.Certificate{
		"a DNS name": leafOf([]string{"sample-box.local", "example.invalid"}, nil),
		"an address": leafOf([]string{"sample-box.local"}, []net.IP{net.ParseIP("203.0.113.5")}),
	} {
		if verify(leaf, ca, "sample-box.local") == nil {
			t.Errorf("%s outside the limit: the certificate verified", name)
		}
	}
}

// What the limit says it allows is what Go's verifier, which agrees with
// the browsers tried, allows of a certificate under it.
func TestNameLimit(t *testing.T) {
	added := []string{"Home.Example.invalid.", "*.wild.invalid", "203.0.113.5", "2001:db8::7", "192.168.7.7",
		"a.sample-box.local", "sub.home.example.invalid", "*.local", "büro.invalid", ""}
	limit := LocalLimit("sample-box", added)
	dns, ips := limit.Strings()
	wantDNS := []string{"sample-box", ".local", "home.arpa", "localhost", "local", "wild.invalid", "home.example.invalid"}
	if !slices.Equal(dns, wantDNS) {
		t.Errorf("DNS %q, want %q", dns, wantDNS)
	}
	if got := len(ips); got != len(localRanges)+2 || !slices.Contains(ips, "203.0.113.5/32") || !slices.Contains(ips, "2001:db8::7/128") {
		t.Errorf("addresses %v", ips)
	}

	key := newKey(t)
	der, err := makeCA(key, limit, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	ca, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	o := BoxOptions{DataDir: t.TempDir(), Key: key, Log: slog.New(slog.DiscardHandler), Now: time.Now}
	for name, allowed := range map[string]bool{
		"sample-box": true, "x.sample-box": true, "sample-box.local": true, "a.b.local": true, "a_b.local": true,
		"home.arpa": true, "x.home.arpa": true, "localhost": true, "x.localhost": true,
		"wild.invalid": true, "x.wild.invalid": true, "*.wild.invalid": true, "home.example.invalid": true,
		"sample-box.lan": false, "other": false, "arpa": false, "nothome.arpa": false, "example.invalid": false,
		"xwild.invalid": false, "sample-boxes": false,
		"127.0.0.1": true, "::1": true, "10.1.2.3": true, "172.16.0.1": true, "172.31.255.254": true,
		"192.168.255.1": true, "169.254.1.1": true, "fe80::1": true, "fd12::1": true, "fc00::1": true,
		"203.0.113.5": true, "2001:db8::7": true,
		"172.32.0.1": false, "100.64.0.1": false, "203.0.113.6": false, "2001:db8::8": false, "11.0.0.1": false,
	} {
		if got := limit.Allows(name); got != allowed {
			t.Errorf("Allows(%q) = %v, want %v", name, got, allowed)
		}
		// Each name alone in a certificate: the verifier's answer.
		st, err := issueLeaf(o, ca, []string{name})
		if issued := err == nil; issued != allowed {
			t.Errorf("a certificate for %q: %+v %v, want issued %v", name, st.Names, err, allowed)
		}
	}

	for host, want := range map[string]string{
		"Sample-Box": "sample-box", "sample-box.lan": "sample-box", "localhost": "", "localhost.localdomain": "",
		"": "", "büro": "", "*": "",
	} {
		if got := ShortName(host); got != want {
			t.Errorf("ShortName(%q) = %q, want %q", host, got, want)
		}
	}
	none := LocalLimit("", nil)
	if !limit.covers(none) || none.covers(limit) || !none.union(limit).covers(limit) || none.union(limit).union(limit).DNS[0] != ".local" {
		t.Error("covers and union disagree")
	}
}

// A host name changed alone makes no new CA certificate, and the new
// short name stays out until the admin adds it.
func TestBoxHostnameChange(t *testing.T) {
	dir := t.TempDir()
	key := newKey(t)
	_, ca := served(t, openBox(t, boxOptions(dir, key)))
	o := boxOptions(dir, key)
	o.Hostname = "other-box"
	o.Names = []string{"other-box", "other-box.local", "localhost"}
	certPath, _ := BoxPaths(dir)
	if err := os.Remove(certPath); err != nil {
		t.Fatal(err)
	}
	leaf, ca2 := served(t, openBox(t, o))
	if !bytes.Equal(ca.Raw, ca2.Raw) {
		t.Fatal("the CA certificate was made again")
	}
	if !slices.Equal(entries(leaf), []string{"other-box.local", "localhost"}) {
		t.Errorf("names %v", entries(leaf))
	}
	// Named by the admin, it is permitted, and the CA made again.
	o.Local = []string{"other-box"}
	if err := os.Remove(certPath); err != nil {
		t.Fatal(err)
	}
	leaf, ca3 := served(t, openBox(t, o))
	if bytes.Equal(ca.Raw, ca3.Raw) || verify(leaf, ca3, "other-box") != nil {
		t.Error("the added short name is not permitted")
	}
}

// The server certificate is renewed before its end with the names it
// has, and the CA certificate before it could end first; while the
// server runs and at the command the limit never narrows.
func TestBoxRenewal(t *testing.T) {
	dir := t.TempDir()
	key := newKey(t)
	o := boxOptions(dir, key, "box.example.invalid")
	b := openBox(t, o)
	leaf, ca := served(t, b)

	// A name added by hand, within the limit, stays.
	if _, _, err := IssueBox(o, []string{"by-hand.local"}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := IssueBox(o, []string{"other.example.invalid"}); err == nil || !strings.Contains(err.Error(), "may not sign other.example.invalid") {
		t.Fatalf("a name outside the limit: %v", err)
	}
	if _, _, err := IssueBox(o, nil); err != nil {
		t.Fatal(err)
	}

	b.Check(leaf.NotAfter.Add(-RenewBefore / 2))
	renewed, ca2 := served(t, b)
	if bytes.Equal(renewed.Raw, leaf.Raw) || !bytes.Equal(ca2.Raw, ca.Raw) || !slices.Contains(renewed.DNSNames, "by-hand.local") {
		t.Fatalf("renewal: %v, CA changed %v", renewed.DNSNames, !bytes.Equal(ca2.Raw, ca.Raw))
	}

	late := ca.NotAfter.Add(-SelfSignedValidity / 2)
	b.Check(late)
	leaf3, ca3 := served(t, b)
	if bytes.Equal(ca3.Raw, ca.Raw) || !ca3.NotAfter.After(late.Add(SelfSignedValidity)) || !key.PublicKey.Equal(ca3.PublicKey) {
		t.Fatalf("the CA certificate near its end: %v", ca3.NotAfter)
	}
	if leaf3.NotAfter.After(ca3.NotAfter) || leaf3.CheckSignatureFrom(ca3) != nil {
		t.Error("the server certificate after the CA's renewal")
	}

	// The command without the admin's names keeps what the CA permits.
	less := boxOptions(dir, key)
	less.Now = func() time.Time { return late }
	if _, _, err := IssueBox(less, nil); err != nil {
		t.Fatal(err)
	}
	kept, err := ReadCA(dir)
	if err != nil || !bytes.Equal(kept.Raw, ca3.Raw) {
		t.Errorf("the command made the CA certificate again: %v", err)
	}
}

// The server on a phone gives the addresses of its LAN (RenewFor): a start
// makes a new server certificate under the same CA where it lacks an IPv4
// one of them. Without RenewFor, as serve on a box runs, the certificate
// stays.
func TestBoxRenewsForANewAddress(t *testing.T) {
	t.Parallel()
	const moved, addedLater, sixth = "192.168.9.30", "192.168.9.31", "fd00::30"
	dir := t.TempDir()
	key := newKey(t)
	first, ca := served(t, openBox(t, boxOptions(dir, key)))

	o := boxOptions(dir, key)
	o.Names = append(o.Names, moved)
	log, logged := testkit.LogWatch(nil)
	o.Log = log
	kept, _ := served(t, openBox(t, o))
	if !bytes.Equal(kept.Raw, first.Raw) {
		t.Error("without RenewFor a new address made a new certificate")
	}
	logged.Has(t, 0, "the box's notice", testkit.Contains(RegenerateCommand, moved))

	// A new IPv6 address is listed by the certificate made for the IPv4
	// one.
	o.Names = append(o.Names, sixth)
	o.RenewFor = fixed("192.168.1.20", sixth, moved)
	second, sent := served(t, openBox(t, o))
	if bytes.Equal(second.Raw, first.Raw) || !bytes.Equal(sent.Raw, ca.Raw) {
		t.Fatalf("a new address: new certificate %v, same CA %v", !bytes.Equal(second.Raw, first.Raw), bytes.Equal(sent.Raw, ca.Raw))
	}
	for _, n := range append(boxNames(), moved, sixth) {
		if err := verify(second, ca, n); err != nil {
			t.Errorf("%s: %v", n, err)
		}
	}

	again, _ := served(t, openBox(t, o))
	if !bytes.Equal(again.Raw, second.Raw) {
		t.Error("a start with nothing changed made a new certificate")
	}

	// The check of a running server renews for an address it gets, with
	// the names of then.
	atStart := slices.Clone(o.Names)
	o.Current = func() []string { return append(slices.Clone(atStart), addedLater) }
	o.RenewFor = fixed(moved, addedLater)
	b := openBox(t, o)
	if started, _ := served(t, b); !bytes.Equal(started.Raw, second.Raw) {
		t.Error("a start renewed for an address that is none of its names")
	}
	b.Check(time.Now())
	if checked, sent := served(t, b); !slices.Contains(entries(checked), addedLater) || !bytes.Equal(sent.Raw, ca.Raw) {
		t.Errorf("the running server's check: %v", entries(checked))
	}
}

// fixed is a list of addresses that does not change, as BoxOptions.RenewFor
// takes it.
func fixed(addrs ...string) func() []string { return func() []string { return addrs } }

// What does not renew: an address the CA may not sign or one that is none
// of the box's names, which no new certificate would list, so that it
// would be renewed at every start; a host name alone; and no network.
func TestBoxKeepsTheCertificate(t *testing.T) {
	t.Parallel()
	for what, c := range map[string]struct{ names, renewFor []string }{
		"outside the CA's limit": {names: []string{"203.0.113.5", "2001:db8::5"}, renewFor: []string{"203.0.113.5", "2001:db8::5"}},
		"not among the names":    {renewFor: []string{"192.168.9.99"}},
		"a new IPv6 address":     {names: []string{"fd00::30"}, renewFor: []string{"fd00::30"}},
		"a new host name alone":  {names: []string{"renamed-box.local"}, renewFor: []string{"192.168.1.20"}},
		"no network":             {},
	} {
		t.Run(what, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			key := newKey(t)
			first, _ := served(t, openBox(t, boxOptions(dir, key)))
			o := boxOptions(dir, key)
			o.Names = append(o.Names, c.names...)
			o.RenewFor = fixed(c.renewFor...)
			if what == "no network" {
				o.Names = []string{"sample-box", "sample-box.local", "localhost", "127.0.0.1", "::1"}
			}
			if kept, _ := served(t, openBox(t, o)); !bytes.Equal(kept.Raw, first.Raw) {
				t.Errorf("a new certificate: %v", entries(kept))
			}
		})
	}
}

// A new address is no reason to fail a start that worked before: where the
// new certificate is not written, whichever of its two files fails, the
// pair there stays and is served. An issue for another reason fails the
// start, and leaves the pair too.
func TestBoxKeepsThePairWhereARenewalIsNotWritten(t *testing.T) {
	t.Parallel()
	const moved = "192.168.9.30"
	full := errors.New("no space left on device")
	for what, fails := range map[string]int{"the key": 1, "the certificate": 0} {
		t.Run(what, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			key := newKey(t)
			first, _ := served(t, openBox(t, boxOptions(dir, key)))
			certPath, keyPath := BoxPaths(dir)
			path := []string{certPath, keyPath}[fails]
			o := boxOptions(dir, key)
			o.Names = append(o.Names, moved)
			o.RenewFor = fixed(moved)
			o.write = func(p string, b []byte) error {
				if p == path {
					return full
				}
				return writeAtomic(p, b)
			}
			log, logged := testkit.LogWatch(nil)
			o.Log = log
			if kept, _ := served(t, openBox(t, o)); !bytes.Equal(kept.Raw, first.Raw) {
				t.Error("not the certificate there is served")
			}
			logged.Has(t, 0, "the failed renewal", testkit.Contains("the old one stays", moved, full.Error()))

			// For its end, the same failure is the start's.
			late := o
			late.RenewFor = nil
			late.Now = func() time.Time { return first.NotAfter.Add(-RenewBefore / 2) }
			if _, err := OpenBox(late); !errors.Is(err, full) {
				t.Errorf("a renewal for the certificate's end: %v", err)
			}
			if _, _, err := Load("self-signed", certPath, keyPath); err != nil {
				t.Fatalf("the pair: %v", err)
			}

			o.write = nil
			if next, _ := served(t, openBox(t, o)); !slices.Contains(entries(next), moved) {
				t.Errorf("the next start, with room again: %v", entries(next))
			}
		})
	}
}

// Another key file, as after a restore: a new CA and a new certificate
// under it.
func TestBoxOtherKey(t *testing.T) {
	dir := t.TempDir()
	_, ca := served(t, openBox(t, boxOptions(dir, newKey(t))))
	key := newKey(t)
	leaf, ca2 := served(t, openBox(t, boxOptions(dir, key)))
	if bytes.Equal(ca.Raw, ca2.Raw) || !key.PublicKey.Equal(ca2.PublicKey) || ca.Subject.String() == ca2.Subject.String() {
		t.Fatal("the CA certificate of the old key stays")
	}
	if err := verify(leaf, ca2, "sample-box.local"); err != nil {
		t.Fatal(err)
	}
	// A CA certificate that does not read is made again.
	if err := os.WriteFile(CAPath(dir), pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: []byte("cut")}), 0o600); err != nil {
		t.Fatal(err)
	}
	leaf, ca3 := served(t, openBox(t, boxOptions(dir, key)))
	if err := verify(leaf, ca3, "sample-box.local"); err != nil {
		t.Fatal(err)
	}
}
