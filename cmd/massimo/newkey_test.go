// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"bytes"
	"context"
	"crypto/x509"
	"errors"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/certs"
	"go.metaworx.ch/massimo/internal/env"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// massimo store new-key says what stops working and asks once: without a
// yes nothing is changed; with it the box has a new key, its CA
// certificate is the new CA's, and an audit row says what ended; -yes
// does not ask.
func TestStoreNewKey(t *testing.T) {
	testkit.Swapping(t)
	clearCubeEnv(t)
	ctx := context.Background()
	dir := t.TempDir()
	t.Setenv(env.DataVar, dir)
	st := storekit.Open(t, dir)
	if _, err := st.AddUser(ctx, store.User{Name: "olga", Role: store.RoleOwner}, "olga's secret", 0); err != nil {
		t.Fatal(err)
	}
	st.Close()
	before := keyFile(t, dir)

	newKey := func(input string, args ...string) (string, error) {
		var out bytes.Buffer
		stdin = strings.NewReader(input)
		defer func() { stdin = nil }()
		err := storeNewKey(ctx, args, &out, func() {})
		return out.String(), err
	}
	for _, no := range []string{"", "n\n", "yes please\n"} {
		out, err := newKey(no)
		if err == nil || !strings.Contains(err.Error(), "nothing is changed") {
			t.Fatalf("answered %q: %v", no, err)
		}
		if !strings.Contains(out, "every password is removed (1 users: olga)") || !strings.Contains(out, "every subscription to notifications goes (0)") {
			t.Errorf("it does not say what stops working:\n%s", out)
		}
		if keyFile(t, dir) != before {
			t.Fatalf("answered %q: the key changed", no)
		}
	}

	out, err := newKey("y\n")
	if err != nil {
		t.Fatalf("new key: %v\n%s", err, out)
	}
	after := keyFile(t, dir)
	if after == before || !strings.Contains(out, "The box has a new key.") {
		t.Fatalf("no new key:\n%s", out)
	}
	ks, err := store.DeriveKeys([]byte(after))
	if err != nil {
		t.Fatal(err)
	}
	spki, err := ks.CAPublicDER()
	if err != nil {
		t.Fatal(err)
	}
	ca, err := certs.ReadCA(dir)
	if err != nil || !bytes.Equal(ca.RawSubjectPublicKeyInfo, spki) {
		t.Fatalf("the CA certificate is not the new key's: %v", err)
	}
	certPath, keyPath := certs.BoxPaths(dir)
	pair, _, err := certs.Load("self-signed", certPath, keyPath)
	if err != nil {
		t.Fatal(err)
	}
	leaf, err := x509.ParseCertificate(pair.Certificate[0])
	if err != nil || leaf.CheckSignatureFrom(ca) != nil {
		t.Errorf("the server certificate is not the new CA's: %v", err)
	}
	ro, err := store.OpenReadOnly(dir, store.Options{})
	if err != nil {
		t.Fatal(err)
	}
	rows, err := ro.AuditList(ctx, time.Time{}, 100, "")
	ro.Close()
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, r := range rows {
		found = found || r.Action == "key.new" && strings.Contains(string(r.Detail), `"passwords_removed":1`)
	}
	if !found {
		t.Errorf("no audit row: %+v", rows)
	}

	if !strings.Contains(out, "kept beside, as "+store.IdentityKeyPath(dir)+".retired;") {
		t.Errorf("it does not name the file of the old key:\n%s", out)
	}
	second, err := newKey("", "-yes")
	if err != nil || keyFile(t, dir) == after || strings.Contains(second, "[y/N]") {
		t.Errorf("-yes: %v\n%s", err, second)
	}
	if !strings.Contains(second, "kept beside, as "+store.IdentityKeyPath(dir)+".retired-2;") {
		t.Errorf("the second run does not name its own file:\n%s", second)
	}

	// as root on another user's store it opens nothing
	if runtime.GOOS == "windows" || os.Getuid() == 0 {
		return
	}
	saved := geteuid
	geteuid = func() int { return 0 }
	t.Cleanup(func() { geteuid = saved })
	third := keyFile(t, dir)
	if out, err := newKey("y\n"); !errors.Is(err, store.ErrNewKeyUser) || keyFile(t, dir) != third || out != "" {
		t.Errorf("as root: %v\n%s", err, out)
	}
}

// keyFile are the bytes of the data directory's key file.
func keyFile(t *testing.T, dir string) string {
	t.Helper()
	st, err := store.OpenReadOnly(dir, store.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	return string(st.IdentityKeyBytes())
}
