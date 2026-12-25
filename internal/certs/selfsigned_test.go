// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package certs

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/tls"
	"crypto/x509"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/testkit"
)

func TestGenerate(t *testing.T) {
	dir := t.TempDir()
	certPath, keyPath := SelfSignedPaths(dir)
	now := time.Date(2026, 11, 6, 12, 0, 0, 0, time.UTC)
	st, err := Generate(certPath, keyPath, []string{"pi", "pi.local", "localhost", "127.0.0.1", "::1", "192.0.2.10", "massimo.example.net"}, now)
	if err != nil {
		t.Fatal(err)
	}
	if st.Source != "self-signed" || !st.SelfSigned || strings.Join(st.Names, ",") != "pi,pi.local,localhost,massimo.example.net,127.0.0.1,::1,192.0.2.10" {
		t.Fatalf("status %+v", st)
	}
	if !st.NotAfter.Equal(now.Add(-time.Hour).Add(SelfSignedValidity)) || SelfSignedValidity != 825*24*time.Hour {
		t.Fatalf("validity %v", st.NotAfter)
	}
	cert, _, err := Load("self-signed", certPath, keyPath)
	if err != nil {
		t.Fatal(err)
	}
	leaf, _ := x509.ParseCertificate(cert.Certificate[0])
	// Apple's 825 days count from NotBefore, the hour back included
	if !leaf.NotBefore.Equal(now.Add(-time.Hour)) || leaf.NotAfter.Sub(leaf.NotBefore) != SelfSignedValidity {
		t.Fatalf("valid from %v to %v: %v, want %v", leaf.NotBefore, leaf.NotAfter, leaf.NotAfter.Sub(leaf.NotBefore), SelfSignedValidity)
	}
	if k, ok := leaf.PublicKey.(*ecdsa.PublicKey); !ok || k.Curve != elliptic.P256() {
		t.Fatalf("key %T", leaf.PublicKey)
	}
	if leaf.Subject.CommonName != "pi" || leaf.IsCA || !leaf.NotBefore.Before(now) {
		t.Fatalf("leaf %+v", leaf.Subject)
	}
	if runtime.GOOS != "windows" {
		for _, p := range []string{certPath, keyPath} {
			if fi, _ := os.Stat(p); fi.Mode().Perm() != 0o600 {
				t.Errorf("%s mode %v", p, fi.Mode())
			}
		}
		if fi, _ := os.Stat(filepath.Dir(certPath)); fi.Mode().Perm() != 0o700 {
			t.Errorf("dir mode %v", fi.Mode())
		}
	}
	if _, err := Generate(certPath, keyPath, nil, now); err == nil {
		t.Fatal("no names accepted")
	}
}

func TestOpenSelfSigned(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 11, 6, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	log, logged := testkit.LogWatch(nil)
	names := []string{"pi", "localhost", "127.0.0.1"}

	s, err := OpenSelfSigned(dir, names, log, clock)
	if err != nil {
		t.Fatal(err)
	}
	first := s.Status()
	if !first.SelfSigned || first.Source != "self-signed" ||
		logged.Count(0, testkit.Msg("tls: self-signed certificate made", "reason", "no certificate yet", "fingerprint", first.Fingerprint)) == 0 {
		t.Fatalf("first start: %+v %v", first, logged.Since(0, nil))
	}

	// A second start keeps the pair; a missing name is logged, not fixed.
	m := logged.Mark()
	s, err = OpenSelfSigned(dir, append(names, "192.0.2.20"), log, clock)
	if err != nil {
		t.Fatal(err)
	}
	if s.Status().Fingerprint != first.Fingerprint || logged.Count(m, testkit.Contains(RegenerateCommand, "192.0.2.20")) == 0 {
		t.Fatalf("second start: %+v %v", s.Status(), logged.Since(m, nil))
	}

	// Within 30 days of the end: made anew at the start, and by Check.
	m = logged.Mark()
	now = first.NotAfter.Add(-20 * 24 * time.Hour)
	s, err = OpenSelfSigned(dir, names, log, clock)
	if err != nil {
		t.Fatal(err)
	}
	second := s.Status()
	expires := testkit.Msg("tls: self-signed certificate made", "reason", "expires "+first.NotAfter.Format("2006-01-02"))
	if second.Fingerprint == first.Fingerprint || logged.Count(m, expires) == 0 {
		t.Fatalf("not renewed at the start for its end: %v", logged.Since(m, nil))
	}
	m = logged.Mark()
	s.Check(now)
	if s.Status().Fingerprint != second.Fingerprint || logged.Count(m, nil) != 0 {
		t.Fatalf("renewed too early: %v", logged.Since(m, nil))
	}
	s.Check(second.NotAfter.Add(-RenewBefore + time.Hour))
	third := s.Status()
	if third.Fingerprint == second.Fingerprint || logged.Count(m, testkit.Msg("tls: self-signed certificate renewed")) == 0 {
		t.Fatalf("Check did not renew: %v", logged.Since(m, nil))
	}
	if cert, _ := s.GetCertificate(nil); Fingerprint(cert.Certificate[0]) != third.Fingerprint {
		t.Fatal("the renewed pair is not served")
	}

	// A broken file is replaced.
	certPath, _ := SelfSignedPaths(dir)
	os.WriteFile(certPath, []byte("broken"), 0o600)
	s, err = OpenSelfSigned(dir, names, log, clock)
	if err != nil || s.Status().Fingerprint == third.Fingerprint || !s.Status().SelfSigned {
		t.Fatalf("broken file: %v %+v", err, s.Status())
	}

	// Built by hand, not through Scale: Watch calls Check on the ticker until
	// this context ends, a window the product waits out, and no tick is
	// asserted.
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	Watch(ctx, s, 20*time.Millisecond)
	Watch(ctx, fakeSource{}, time.Millisecond) // not a Checker: returns at once
}

type fakeSource struct{}

func (fakeSource) GetCertificate(*tls.ClientHelloInfo) (*tls.Certificate, error) { return nil, nil }
func (fakeSource) Status() Status                                                { return Status{} }

func TestNames(t *testing.T) {
	addrs := []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("192.0.2.10"), net.ParseIP("fe80::1"), net.ParseIP("2001:db8::10"), net.ParseIP("::1")}
	got := namesWith("Pi.lan", addrs, "", []string{"Massimo.example.net", "192.0.2.10"})
	if strings.Join(got, ",") != "pi.lan,pi.local,localhost,127.0.0.1,::1,192.0.2.10,2001:db8::10,massimo.example.net" {
		t.Fatalf("%v", got)
	}
	got = namesWith("pi", nil, "192.0.2.5", nil)
	if strings.Join(got, ",") != "192.0.2.5,pi,pi.local,localhost,127.0.0.1,::1" {
		t.Fatalf("%v", got)
	}
	got = namesWith("localhost", nil, "0.0.0.0", nil)
	if strings.Join(got, ",") != "localhost,127.0.0.1,::1" {
		t.Fatalf("%v", got)
	}
	if n := ParseNames(" a.example.net, b.example.net 192.0.2.1;c"); strings.Join(n, "|") != "a.example.net|b.example.net|192.0.2.1|c" {
		t.Fatalf("%q", n)
	}
	if m := Missing([]string{"pi", "localhost"}, []string{"PI", "192.0.2.10", "localhost"}); strings.Join(m, ",") != "192.0.2.10" {
		t.Fatalf("%v", m)
	}
	if len(Names("", nil)) < 3 {
		t.Fatal("the box's own names")
	}
}

// The LAN's addresses are those of the interfaces that are up and take
// broadcasts, without loopback and link-local ones: not those of a mobile
// network or a VPN, which are new at each connection.
func TestLANAddresses(t *testing.T) {
	t.Parallel()
	const lan = net.FlagUp | net.FlagBroadcast
	ifaces := []net.Interface{
		{Index: 1, Name: "lo", Flags: net.FlagUp | net.FlagLoopback},
		{Index: 2, Name: "wlan0", Flags: lan | net.FlagMulticast | net.FlagRunning},
		{Index: 3, Name: "rmnet0", Flags: net.FlagUp | net.FlagRunning},
		{Index: 4, Name: "tun0", Flags: net.FlagUp | net.FlagPointToPoint},
		{Index: 5, Name: "eth0", Flags: net.FlagBroadcast},
		{Index: 6, Name: "ap0", Flags: lan},
	}
	of := map[int][]string{
		1: {"127.0.0.1", "::1"},
		2: {"192.168.7.5", "fe80::1", "169.254.3.4", "fd00::5"},
		3: {"10.1.2.3"},
		4: {"10.8.0.2"},
		5: {"192.168.8.1"},
		6: {"192.168.49.1"},
	}
	got := lanAddressesOf(ifaces, func(ifc net.Interface) ([]net.Addr, error) {
		var out []net.Addr
		for _, a := range of[ifc.Index] {
			out = append(out, &net.IPNet{IP: net.ParseIP(a)})
		}
		return out, nil
	})
	if want := []string{"192.168.7.5", "fd00::5", "192.168.49.1"}; !slices.Equal(got, want) {
		t.Errorf("LAN addresses %v, want %v", got, want)
	}
}

// The renewal keeps the names of the certificate it renews: a name added
// by hand (massimo tls self-signed -names) that the running server took
// up stays in the next certificate.
func TestSelfSignedRenewalKeepsNames(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 11, 6, 12, 0, 0, 0, time.UTC)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	s, err := OpenSelfSigned(dir, []string{"pi", "localhost"}, log, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	certPath, keyPath := SelfSignedPaths(dir)
	if _, err := Generate(certPath, keyPath, []string{"pi", "localhost", "nas.lan", "192.0.2.20"}, now); err != nil {
		t.Fatal(err)
	}
	s.Reload()
	if !slices.Contains(s.Status().Names, "nas.lan") {
		t.Fatalf("the pair made by hand is not served: %v", s.Status().Names)
	}
	s.Check(s.Status().NotAfter.Add(-RenewBefore + time.Hour))
	if got := s.Status().Names; Missing(got, []string{"pi", "localhost", "nas.lan", "192.0.2.20"}) != nil {
		t.Fatalf("renewed for %v, names lost", got)
	}
}
