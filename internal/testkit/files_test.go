// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package testkit

import (
	"os"
	"testing"
)

// The settings file holds the text, a certificate pair its two files, a
// file tree each file and directory, a failure the helper's message, and
// a decode the shape given.
func TestFileHelpers(t *testing.T) {
	t.Parallel()
	p := SettingsFile(t, "A=1\n")
	if b, err := os.ReadFile(p); err != nil || string(b) != "A=1\n" {
		t.Fatalf("settings file: %q %v", b, err)
	}
	dir := t.TempDir()
	cert, key, der := CertPair(t, dir)
	if len(der) == 0 {
		t.Fatal("no certificate")
	}
	tree := FileTree(t, dir)
	if tree[dir] != "dir" || tree[cert] == "" || tree[key] == "" || len(tree) != 3 {
		t.Fatalf("tree %v", tree)
	}
	if got := FailureOf(t, func(tb testing.TB) { tb.Fatalf("bad %d", 1) }); got != "bad 1" {
		t.Fatalf("failure %q", got)
	}
	if got := FailureOf(t, func(tb testing.TB) {}); got != "" {
		t.Fatalf("failure %q of a passing function", got)
	}
	if v := DecodeJSON[struct{ A int }](t, `{"A":2}`); v.A != 2 {
		t.Fatalf("decoded %+v", v)
	}
	if got := FailureOf(t, func(tb testing.TB) { DecodeJSON[int](tb, "x") }); got == "" {
		t.Fatal("a text that is no JSON decoded")
	}
}

func TestDecodeBase64URL(t *testing.T) {
	if got := DecodeBase64URL(t, "aGk"); string(got) != "hi" {
		t.Fatalf("got %q", got)
	}
	if got := FailureOf(t, func(tb testing.TB) { DecodeBase64URL(tb, "a*") }); got == "" {
		t.Fatal("a text that is not base64 did not fail")
	}
}
