// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package testkit

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// FailureOf runs f with a test that records its failure instead of
// failing, in a goroutine of its own, and returns the failure, "" for
// none: for a test of what a helper's failure says.
func FailureOf(t testing.TB, f func(tb testing.TB)) string {
	t.Helper()
	r := &failRecorder{TB: t}
	done := make(chan struct{})
	go func() {
		defer close(done)
		f(r)
	}()
	<-done
	return r.failed
}

// failRecorder is a test that records its failure instead of failing:
// its Fatalf ends the goroutine it runs in, as the real one does.
type failRecorder struct {
	testing.TB
	failed string
}

func (r *failRecorder) Helper() {}

func (r *failRecorder) Fatalf(format string, args ...any) {
	r.failed = fmt.Sprintf(format, args...)
	runtime.Goexit()
}

func (r *failRecorder) Fatal(args ...any) {
	r.failed = fmt.Sprint(args...)
	runtime.Goexit()
}

// FileTree returns what is under root: each file's content and each
// directory, "dir", by its path.
func FileTree(t testing.TB, root string) map[string]string {
	t.Helper()
	m := map[string]string{}
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			t.Fatal(err)
		case d.IsDir():
			m[p] = "dir"
		default:
			b, _ := os.ReadFile(p)
			m[p] = string(b)
		}
		return nil
	})
	return m
}

// DecodeJSON decodes text into a T, failing the test with the text where
// it is not JSON of that shape.
func DecodeJSON[T any](t testing.TB, text string) T {
	t.Helper()
	var v T
	DecodeInto(t, text, &v)
	return v
}

// DecodeInto decodes text into v, failing the test with the text where it
// is not JSON of that shape.
func DecodeInto(t testing.TB, text string, v any) {
	t.Helper()
	if err := json.Unmarshal([]byte(text), v); err != nil {
		t.Fatalf("%v: %s", err, text)
	}
}

// DecodeBase64URL decodes text, base64 in the URL alphabet without padding,
// failing the test where it is not.
func DecodeBase64URL(t testing.TB, text string) []byte {
	t.Helper()
	b, err := base64.RawURLEncoding.DecodeString(text)
	if err != nil {
		t.Fatalf("%v: %s", err, text)
	}
	return b
}
