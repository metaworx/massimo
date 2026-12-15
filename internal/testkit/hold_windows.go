// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

//go:build windows

package testkit

import (
	"os"
	"sync"
	"testing"

	"golang.org/x/sys/windows"
)

// HoldAsRename holds the file at path as a rename of it, or over it, does
// for its moment: open with delete access, so that os.Open, which does not
// share that, is refused with a sharing violation (Windows). The hold lasts
// until the returned function or the test's cleanup lets go.
func HoldAsRename(t testing.TB, path string) (letGo func()) {
	t.Helper()
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	h, err := windows.CreateFile(p, windows.DELETE,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatalf("hold %s: %v", path, err)
	}
	var once sync.Once
	letGo = func() { once.Do(func() { windows.CloseHandle(h) }) }
	t.Cleanup(letGo)
	if f, err := os.Open(path); err == nil {
		f.Close()
		t.Fatalf("os.Open opened the held %s: the test holds nothing", path)
	}
	return letGo
}
