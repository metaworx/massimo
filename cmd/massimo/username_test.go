// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

// massimo user add and rename hold a name to the setting auth.user_names
// (AP Apartments v1.6, Block 14), the domain looked up by a fake resolver.

import (
	"context"
	"errors"
	"net"
	"strings"
	"testing"

	"go.metaworx.ch/massimo/internal/env"
	"go.metaworx.ch/massimo/internal/store"
)

// oneMailDomain is a DNS that knows the mail of mx.invalid alone.
type oneMailDomain struct{}

func (oneMailDomain) LookupMX(_ context.Context, name string) ([]*net.MX, error) {
	if name == "mx.invalid." {
		return []*net.MX{{Host: "mail.mx.invalid."}}, nil
	}
	return nil, &net.DNSError{Err: "no such host", IsNotFound: true}
}

func (oneMailDomain) LookupIPAddr(context.Context, string) ([]net.IPAddr, error) {
	return nil, &net.DNSError{Err: "no such host", IsNotFound: true}
}

func TestUserNamesOnTheCommandLine(t *testing.T) {
	clearCubeEnv(t)
	dir := t.TempDir()
	t.Setenv(env.DataVar, dir)
	was := mailResolver
	mailResolver = oneMailDomain{}
	t.Cleanup(func() { mailResolver = was })
	if _, err := runUserWith(t, "", "add", "o'brien", "-no-password"); err != nil {
		t.Fatal(err)
	}
	set := func(level string) {
		t.Helper()
		st, err := store.Open(dir, store.Options{Version: versionString()})
		if err != nil {
			t.Fatal(err)
		}
		defer st.Close()
		if err := st.SetSetting(context.Background(), store.UserNamesKey, level); err != nil {
			t.Fatal(err)
		}
	}
	set(store.UserNamesEmail)
	if _, err := runUserWith(t, "", "add", "plain", "-no-password"); !errors.Is(err, store.ErrNameNotEmail) || !strings.Contains(err.Error(), store.UserNamesKey) {
		t.Errorf("add under email: %v", err)
	}
	if _, err := runUserWith(t, "", "rename", "o'brien", "brian", "-no-password"); !errors.Is(err, store.ErrNameNotEmail) {
		t.Errorf("rename under email: %v", err)
	}
	set(store.UserNamesEmailMX)
	if _, err := runUserWith(t, "", "add", "a@other.invalid", "-no-password"); !errors.Is(err, store.ErrNameNoMail) {
		t.Errorf("add under email_mx: %v", err)
	}
	if out, err := runUserWith(t, "", "rename", "o'brien", "brian@mx.invalid", "-no-password"); err != nil {
		t.Errorf("rename to an address: %s %v", out, err)
	}
}

func TestShellName(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{"anna": "anna", "anna+flat@example.invalid": "anna+flat@example.invalid", "o'brien": `"o'brien"`} {
		if got := shellName(in); got != want {
			t.Errorf("%q: %s", in, got)
		}
	}
}
