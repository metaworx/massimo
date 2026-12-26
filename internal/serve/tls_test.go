// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package serve

import (
	"bytes"
	"crypto/tls"
	"errors"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/certs"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

func TestTLSSource(t *testing.T) {
	t.Parallel()
	certPath, keyPath, _ := testkit.CertPair(t, t.TempDir())
	// Without a public certificate the port presents the box's own alone,
	// held in memory where there is no key file and self-signed is not
	// asked for: nothing is written.
	for _, o := range []TLS{{}, {Mode: "off", Cert: certPath, Key: keyPath}} {
		data := t.TempDir()
		src, err := sourceFor(o, "192.0.2.10:8443", data, boxIdentity{})
		if err != nil || src.Public() != nil || src.Status().Source != "self-signed" || !slices.Contains(src.Status().Names, "192.0.2.10") {
			t.Fatalf("%+v: %v", o, err)
		}
		if left, _ := os.ReadDir(data); len(left) != 0 {
			t.Fatalf("%+v wrote %v", o, left)
		}
	}
	if src, err := sourceFor(TLS{Cert: certPath, Key: keyPath}, "", t.TempDir(), boxIdentity{}); err != nil || src.Public() == nil || src.Status().Source != "files" {
		t.Fatalf("files implied: %v", err)
	}
	data := t.TempDir()
	src, err := sourceFor(TLS{Mode: "self-signed", Names: "massimo.example.net"}, "192.0.2.10:8443", data, boxIdentity{})
	if err != nil || src.Public() != nil {
		t.Fatalf("self-signed: %v", err)
	}
	if st := src.Status(); st.Source != "self-signed" || !st.SelfSigned || !slices.Contains(st.Names, "192.0.2.10") || !slices.Contains(st.Names, "massimo.example.net") || !slices.Contains(st.Names, "localhost") {
		t.Fatalf("self-signed status %+v", st)
	}
	if _, err := os.Stat(filepath.Join(data, "tls", "self-signed.key")); err != nil {
		t.Fatal("no pair in the data directory")
	}
	acme, err := sourceFor(TLS{Mode: "acme", Names: "massimo.example.net", ACMEDirectory: "http://127.0.0.1:1/directory", ACMEEmail: "owner@example.net"}, "", t.TempDir(), boxIdentity{})
	if err != nil || acme.Status().Source != "acme" || !strings.Contains(acme.Status().Warning, "no certificate yet") {
		t.Fatalf("acme: %v %+v", err, acme)
	}
	// The public certificate's names are Let's Encrypt's to certify, none
	// of the box's own certificate's.
	if names := acme.Box().Status().Names; slices.Contains(names, "massimo.example.net") {
		t.Errorf("the box's certificate takes the public name: %v", names)
	}
	hook := filepath.Join(t.TempDir(), "hook.sh")
	os.WriteFile(hook, []byte("#!/bin/sh\n"), 0o755)
	dns, err := sourceFor(TLS{Mode: "acme", Names: "*.example.net,example.net", ACMEDirectory: "http://127.0.0.1:1/directory", DNSHook: hook}, "", t.TempDir(), boxIdentity{})
	if err != nil || dns.Status().Source != "acme" || !strings.Contains(dns.Status().Warning, "DNS-01") {
		t.Fatalf("acme by DNS-01: %v %+v", err, dns)
	}
	for _, c := range []struct {
		o       TLS
		dataDir string
	}{{o: TLS{Mode: "files"}}, {o: TLS{Mode: "files", Cert: certPath}}, {o: TLS{Cert: certPath}}, {o: TLS{Mode: "acme"}}, {o: TLS{Mode: "acme", Names: "192.0.2.10"}}, {o: TLS{Mode: "yes"}}, {o: TLS{Mode: "files", Cert: certPath, Key: filepath.Join(t.TempDir(), "none.pem")}}, {o: TLS{Mode: "files", Cert: certPath, Key: keyPath, HTTP: ":0"}},
		{o: TLS{Mode: "files", Cert: certPath, Key: keyPath, DNSHook: hook}}, {o: TLS{Mode: "acme", Names: "a.example.net", DNSHook: hook, HTTP: ":80"}}, {o: TLS{Mode: "acme", Names: "*.example.net"}, dataDir: t.TempDir()}} {
		if _, err := publicSource(c.o, c.dataDir, quietLog()); err == nil {
			t.Errorf("%+v accepted", c)
		}
	}
	if ListenHost(":8099") != "" || ListenHost("192.0.2.1:80") != "192.0.2.1" || ListenHost("[::1]:80") != "::1" {
		t.Fatal("ListenHost")
	}
}

// sourceFor is the source of the server's port for o, as Open makes it.
func sourceFor(o TLS, listen, dataDir string, box boxIdentity) (*certs.ByName, error) {
	public, err := publicSource(o, dataDir, quietLog())
	if err != nil {
		return nil, err
	}
	return tlsSource(public, o, listen, dataDir, box, quietLog())
}

// CheckTLS refuses what publicSource refuses before it makes a source, in
// the words publicSource gives after "serve: ", and passes the rest. It
// takes no data directory, and writes nothing beside the hook it reads.
func TestCheckTLS(t *testing.T) {
	t.Parallel()
	certPath, keyPath, _ := testkit.CertPair(t, t.TempDir())
	dir := t.TempDir()
	hook := filepath.Join(dir, "hook.sh")
	os.WriteFile(hook, []byte("#!/bin/sh\n"), 0o755)
	missingKey := filepath.Join(dir, "none.pem")
	_, keyErr := os.Stat(missingKey)
	_, pairErr := tls.LoadX509KeyPair(keyPath, keyPath) // the key where the certificate goes
	for _, c := range []struct {
		o    TLS
		want string
	}{
		{TLS{Mode: "files", Cert: certPath, Key: keyPath, HTTP: ":80"}, "-tls-http goes with -tls acme"},
		{TLS{HTTP: ":80"}, "-tls-http goes with -tls acme"},
		{TLS{Mode: "self-signed", DNSHook: hook}, "-acme-dns-hook goes with -tls acme"},
		{TLS{Mode: "acme", Names: "a.example.net", DNSHook: hook, HTTP: ":80"}, "-tls-http is for the HTTP-01 challenge; with -acme-dns-hook the DNS-01 challenge needs no port"},
		{TLS{Mode: "files", Cert: certPath}, "-tls files needs -tls-cert and -tls-key (MASSIMO_TLS_CERT and MASSIMO_TLS_KEY)"},
		{TLS{Cert: certPath, Key: missingKey}, "tls: " + keyErr.Error()},
		{TLS{Mode: "files", Cert: keyPath, Key: keyPath}, pairErr.Error()}, // crypto/tls says "tls: " itself
		{TLS{Mode: "acme"}, "tls: -tls acme needs the names of -tls-names"},
		{TLS{Mode: "acme", Names: "*.example.net"}, "tls: a wildcard (*.example.net) needs the DNS-01 challenge (-acme-dns-hook)"},
		{TLS{Mode: "acme", Names: "192.0.2.10", DNSHook: hook}, "tls: no certificate for an address (192.0.2.10); use a DNS name"},
		{TLS{Mode: "yes"}, `-tls or MASSIMO_TLS "yes": want off, files, self-signed or acme`},
	} {
		if err := CheckTLS(c.o); err == nil || err.Error() != c.want {
			t.Errorf("%+v: %v, want %s", c.o, err, c.want)
		}
		if _, err := publicSource(c.o, t.TempDir(), quietLog()); err == nil || err.Error() != "serve: "+c.want {
			t.Errorf("publicSource %+v: %v, want serve: %s", c.o, err, c.want)
		}
	}
	for _, o := range []TLS{{}, {Mode: "off", Cert: certPath}, {Cert: certPath, Key: keyPath}, {Mode: "self-signed", Names: "massimo.example.net"},
		{Mode: "acme", Names: "massimo.example.net", HTTP: ":80"}, {Mode: "acme", Names: "*.example.net,example.net", DNSHook: hook}} {
		if err := CheckTLS(o); err != nil {
			t.Errorf("%+v: %v", o, err)
		}
	}
	if left, _ := os.ReadDir(dir); len(left) != 1 {
		t.Fatalf("the check wrote: %v", left)
	}
}

// CheckTLS's error of files that do not load is a certs.PairError, and
// certs.ErrKeyMismatch for a key that is not the certificate's, by which
// a reload says each by a code (cmd/massimo).
func TestCheckTLSPair(t *testing.T) {
	t.Parallel()
	certPath, keyPath, _ := testkit.CertPair(t, t.TempDir())
	_, otherKey, _ := testkit.CertPair(t, t.TempDir())
	bad := filepath.Join(t.TempDir(), "bad.pem")
	if err := os.WriteFile(bad, []byte("no PEM\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		what, cert, key string
		mismatch        bool
	}{
		{"a key that is not the certificate's", certPath, otherKey, true},
		{"a bad PEM as the certificate", bad, keyPath, false},
		{"a bad PEM as the key", certPath, bad, false},
	} {
		err := CheckTLS(TLS{Mode: "files", Cert: c.cert, Key: c.key})
		var pair *certs.PairError
		if !errors.As(err, &pair) || errors.Is(err, certs.ErrKeyMismatch) != c.mismatch {
			t.Errorf("%s: %v; want a certs.PairError, a mismatch %v", c.what, err, c.mismatch)
		}
	}
}

// With the box's key the self-signed source is the box's CA's
// certificate, and the pair of the build before signs a statement.
func TestTLSSourceBox(t *testing.T) {
	t.Parallel()
	data := t.TempDir()
	oldCert, oldKey := certs.SelfSignedPaths(data)
	if _, err := certs.Generate(oldCert, oldKey, []string{"localhost"}, time.Now()); err != nil {
		t.Fatal(err)
	}
	keys, err := store.DeriveKeys(store.NewIdentityKey())
	if err != nil {
		t.Fatal(err)
	}
	const node = "01900000-0000-7000-8000-00000000abcd"
	src, err := sourceFor(TLS{Mode: "self-signed"}, "192.168.1.10:8443", data, boxIdentity{key: keys.CA, node: node})
	if err != nil {
		t.Fatal(err)
	}
	der, err := keys.CAPublicDER()
	if err != nil {
		t.Fatal(err)
	}
	if st := src.Status(); st.Source != "self-signed" || st.SelfSigned || st.CAFingerprint != store.Fingerprint(der) || !slices.Contains(st.Names, "192.168.1.10") {
		t.Fatalf("status %+v", st)
	}
	// The announced url= names the box by this, without a public URL.
	if names := src.Status().Names; !slices.Contains(names, "massimo-0000abcd.local") {
		t.Errorf("the announced name is not in the certificate: %v", names)
	}
	box, ok := src.Box().(*certs.Box)
	if !ok || len(box.Statements()) != 1 || len(src.Statements()) != 1 {
		t.Fatalf("source %T", src.Box())
	}
	if _, err := os.Stat(oldKey); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the old key: %v", err)
	}
}

// RenewForAddress, which app/core sets, reaches the box's certificate: a
// start makes it anew for an address of the LAN that it lacks, under the
// same CA. Without it, as serve on a box runs, and where the server listens
// on a loopback address alone, the certificate stays.
func TestTLSSourceRenewsForANewAddress(t *testing.T) {
	testkit.Swapping(t)
	on := TLS{RenewForAddress: true}
	// Unswapped, the addresses are the LAN's of this machine.
	if got, want := on.renewFor(":8443"), certs.LANAddresses(); got == nil || !slices.Equal(got(), want) {
		t.Errorf("renews for none or not for the LAN's addresses %v", want)
	}
	old := lanAddresses
	lanAddresses = func() []string { return []string{"192.168.77.2", "192.168.77.3"} }
	t.Cleanup(func() { lanAddresses = old })
	data := t.TempDir()
	keys, err := store.DeriveKeys(store.NewIdentityKey())
	if err != nil {
		t.Fatal(err)
	}
	// The listen host is one of the box's names, so it stands for the
	// address the box has at a start.
	// watches says whether the certificate of the start before is renewed
	// while the server runs too.
	var watches bool
	start := func(o TLS, listen string) (names []string, leaf, ca string) {
		t.Helper()
		src, err := sourceFor(o, listen, data, boxIdentity{key: keys.CA})
		if err != nil {
			t.Fatal(err)
		}
		box, ok := src.Box().(*certs.Box)
		if !ok {
			t.Fatalf("source %T", src.Box())
		}
		watches = box.RenewsForAddresses()
		return box.Status().Names, box.Status().Fingerprint, certs.Fingerprint(box.CACertificate().Raw)
	}
	_, first, ca := start(TLS{}, "192.168.77.1:8443")
	if _, leaf, _ := start(TLS{}, "192.168.77.2:8443"); leaf != first || watches {
		t.Errorf("serve on a box: a new certificate %v for a new address, watched %v", leaf != first, watches)
	}
	names, second, ca2 := start(on, "192.168.77.2:8443")
	if second == first || ca2 != ca || !slices.Contains(names, "192.168.77.2") || !watches {
		t.Errorf("a new address: new certificate %v, same CA %v, names %v, watched %v", second != first, ca2 == ca, names, watches)
	}
	// A second address, among the names by a setting: the server on
	// loopback alone keeps the certificate, one the LAN reaches does not.
	more := TLS{RenewForAddress: true, LocalNames: "192.168.77.3"}
	for _, listen := range []string{"127.0.0.1:8443", "localhost:8443", "[::1]:8443"} {
		if _, leaf, _ := start(more, listen); leaf != second || watches {
			t.Errorf("listening on %s: a new certificate %v, watched %v", listen, leaf != second, watches)
		}
	}
	if names, leaf, _ := start(more, ":8443"); leaf == second || !slices.Contains(names, "192.168.77.3") {
		t.Errorf("listening on every address: new certificate %v, names %v", leaf != second, names)
	}
}

// Run watches the addresses where the box's certificate is renewed for
// them: one that the LAN gets while the server runs is in the certificate of
// the next handshake, under the same CA.
func TestRunRenewsTheCertificateForANewAddress(t *testing.T) {
	testkit.Swapping(t)
	var mu sync.Mutex
	var lan []string
	var looks atomic.Int32
	onLAN := func() []string {
		mu.Lock()
		defer mu.Unlock()
		return slices.Clone(lan)
	}
	oldAddresses, oldNames := lanAddresses, hostNames
	lanAddresses = func() []string {
		looks.Add(1)
		return onLAN()
	}
	hostNames = func(listenHost string, extra []string) []string {
		return append(oldNames(listenHost, extra), onLAN()...)
	}
	t.Cleanup(func() { lanAddresses, hostNames = oldAddresses, oldNames })
	// A server on loopback renews nothing, and a test listens nowhere
	// else: this is Open with the certificate of a server on every
	// address.
	const moved = "192.168.77.5"
	cfg := Config{Listen: "127.0.0.1:0", DataDir: t.TempDir(), Version: "massimo test", Proxies: []string{"off"},
		TLS:             TLS{RenewForAddress: true},
		RefreshInterval: &never, DiscoverInterval: &never, Logger: quietLog(), addressWatch: 5 * time.Millisecond}
	st, err := openStore(cfg, quietLog())
	if err != nil {
		t.Fatal(err)
	}
	box, err := identityOf(st, cfg.DataDir, quietLog())
	if err != nil {
		t.Fatal(err)
	}
	src, err := tlsSource(nil, cfg.TLS, ":8443", cfg.DataDir, box, quietLog())
	if err != nil {
		t.Fatal(err)
	}
	inst, err := open(t.Context(), cfg, quietLog(), src, st)
	if err != nil {
		t.Fatal(err)
	}
	looks.Store(0)
	stop := runInstance(t, inst)
	shown := func() (listed bool, ca []byte) {
		t.Helper()
		resp := getChecked(t, inst, "")
		leaf := resp.TLS.PeerCertificates[0]
		return slices.ContainsFunc(leaf.IPAddresses, func(ip net.IP) bool { return ip.String() == moved }), resp.TLS.PeerCertificates[1].Raw
	}
	listed, ca := shown()
	if listed {
		t.Fatal("the address is listed before the LAN has it")
	}
	// More looks than the check at Run's start takes.
	testkit.Eventually(t, "the watch of the addresses", func() bool { return looks.Load() > 10 })
	mu.Lock()
	lan = []string{moved}
	mu.Unlock()
	testkit.Eventually(t, "the new address in the certificate shown", func() bool {
		listed, _ := shown()
		return listed
	})
	if _, now := shown(); !bytes.Equal(now, ca) {
		t.Error("another CA")
	}
	if err := stop(); err != nil {
		t.Fatal(err)
	}
}

// MASSIMO_LOCAL_NAMES names the box's certificate in every mode, "off"
// naming nobody; MASSIMO_TLS_NAMES does with off and self-signed alone,
// as a box of 0.18 has it, is the public certificate's with acme and
// ignored with files.
func TestBoxSettings(t *testing.T) {
	t.Parallel()
	for what, c := range map[string]struct {
		o            TLS
		local, names []string
	}{
		"off":            {o: TLS{Mode: "off", Names: "nas.lan", LocalNames: "box.example.com"}, local: []string{"box.example.com"}, names: []string{"nas.lan"}},
		"self-signed":    {o: TLS{Mode: "self-signed", Names: "nas.lan"}, names: []string{"nas.lan"}},
		"unset":          {o: TLS{Names: "nas.lan"}, names: []string{"nas.lan"}},
		"acme":           {o: TLS{Mode: "acme", Names: "massimo.example.net", LocalNames: "nas.lan"}, local: []string{"nas.lan"}},
		"files":          {o: TLS{Mode: "files", Cert: "c", Key: "k", Names: "nas.lan", LocalNames: "box.lan, 192.0.2.7"}, local: []string{"box.lan", "192.0.2.7"}},
		"files implied":  {o: TLS{Cert: "c", Key: "k", Names: "nas.lan"}},
		"taken out, off": {o: TLS{Mode: "acme", LocalNames: "Off"}},
	} {
		local, names := BoxSettings(c.o)
		if !slices.Equal(local, c.local) || !slices.Equal(names, c.names) {
			t.Errorf("%s: local %v names %v", what, local, names)
		}
	}
}

// The box's certificate has the local names beside the files' certificate
// and none that the files cover, with or without a key file; a
// MASSIMO_TLS_NAMES beside them is logged as ignored.
func TestTLSSourceLocalNames(t *testing.T) {
	t.Parallel()
	certPath, keyPath, _ := testkit.CertPair(t, t.TempDir())
	o := TLS{Cert: certPath, Key: keyPath, Names: "ignored.lan", LocalNames: "nas.lan,box.example.com"}
	keys, err := store.DeriveKeys(store.NewIdentityKey())
	if err != nil {
		t.Fatal(err)
	}
	for what, box := range map[string]boxIdentity{"without a key file": {}, "with one": {key: keys.CA}} {
		data := t.TempDir()
		log, logged := testkit.LogWatch(nil)
		public, err := publicSource(o, data, log)
		if err != nil {
			t.Fatal(what, err)
		}
		src, err := tlsSource(public, o, "192.0.2.10:8443", data, box, log)
		if err != nil {
			t.Fatal(what, err)
		}
		names := src.Box().Status().Names
		if !slices.Contains(names, "nas.lan") || slices.Contains(names, "localhost") || slices.Contains(names, "ignored.lan") {
			t.Errorf("%s: the box's certificate %v", what, names)
		}
		logged.Has(t, 0, what, testkit.Contains("MASSIMO_TLS_NAMES is ignored with files", "ignored.lan"))
		if box.key != nil {
			logged.Has(t, 0, what+": the warning with files", testkit.Contains("in your certificate files or with MASSIMO_TLS=acme"))
		}
	}
}
