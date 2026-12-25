// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package certs

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/testkit"
)

// lanList is the addresses of a test's LAN, which it changes while the box
// runs.
type lanList struct {
	mu    sync.Mutex
	addrs []string
}

func (l *lanList) set(addrs ...string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.addrs = addrs
}

func (l *lanList) get() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return slices.Clone(l.addrs)
}

// watched are the options of a box on the LAN lan, whose names hold the
// LAN's addresses and whose certificate is renewed for them.
func watched(dir string, key *ecdsa.PrivateKey, lan *lanList) BoxOptions {
	o := boxOptions(dir, key)
	o.Current = func() []string { return append(boxNames(), lan.get()...) }
	o.RenewFor = lan.get
	return o
}

// isClosed reports whether c has been closed.
func isClosed(c <-chan struct{}) func() bool {
	return func() bool {
		select {
		case <-c:
			return true
		default:
			return false
		}
	}
}

// A running server whose certificate is renewed for addresses makes a new
// one for an address its LAN gets, under the same CA, and serves it from
// the next handshake; its watch ends with its context.
func TestWatchAddressesRenewsWhileRunning(t *testing.T) {
	t.Parallel()
	const moved = "192.168.9.30"
	var lan lanList
	b := openBox(t, watched(t.TempDir(), newKey(t), &lan))
	first, ca := served(t, b)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	ended := make(chan struct{})
	go func() {
		defer close(ended)
		WatchAddresses(ctx, NewByName(b, nil), time.Millisecond)
	}()

	lan.set(moved)
	testkit.Eventually(t, "the certificate for the new address", func() bool {
		leaf, _ := served(t, b)
		return slices.Contains(entries(leaf), moved)
	})
	leaf, sent := served(t, b)
	if bytes.Equal(leaf.Raw, first.Raw) || !bytes.Equal(sent.Raw, ca.Raw) {
		t.Errorf("new certificate %v, same CA %v", !bytes.Equal(leaf.Raw, first.Raw), bytes.Equal(sent.Raw, ca.Raw))
	}
	if err := verify(leaf, ca, moved); err != nil {
		t.Error(err)
	}
	cancel()
	testkit.Eventually(t, "the watch's end", isClosed(ended))
}

// A certificate renewed for no address has no watch: that of serve on a
// box, and one that is not the box CA's.
func TestWatchAddressesReturnsWhereNothingRenews(t *testing.T) {
	t.Parallel()
	memory, err := NewMemory([]string{"localhost"}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	for what, src := range map[string]*ByName{
		"a box without RenewFor":  NewByName(openBox(t, boxOptions(t.TempDir(), newKey(t))), nil),
		"a certificate in memory": NewByName(memory, nil),
	} {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		ended := make(chan struct{})
		go func() {
			defer close(ended)
			WatchAddresses(ctx, src, time.Millisecond)
		}()
		testkit.Eventually(t, "no watch for "+what, isClosed(ended))
	}
}

// A look that finds no address lacking reads no file and takes no lock of
// the files: neither where none is new, nor for one that renews nothing, an
// IPv6 one, one the CA may not sign or one that is none of the box's names.
func TestCheckAddressesLeavesTheFilesAlone(t *testing.T) {
	t.Parallel()
	for what, c := range map[string]struct{ names, renewFor []string }{
		"nothing new":            {renewFor: []string{"192.168.1.20"}},
		"a new IPv6 address":     {names: []string{"fd00::30"}, renewFor: []string{"fd00::30"}},
		"outside the CA's limit": {names: []string{"203.0.113.5"}, renewFor: []string{"203.0.113.5"}},
		"not among the names":    {renewFor: []string{"192.168.9.99"}},
		"no network":             {},
	} {
		t.Run(what, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			var lan, more lanList
			o := watched(dir, newKey(t), &lan)
			o.Current = func() []string { return append(boxNames(), more.get()...) }
			log, logged := testkit.LogWatch(nil)
			o.Log = log
			b := openBox(t, o)
			more.set(c.names...)
			lan.set(c.renewFor...)

			// A look that went to the files would wait for the lock held
			// here, or say that they are gone.
			unlock, err := lockBox(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer unlock()
			certPath, keyPath := BoxPaths(dir)
			for _, p := range []string{certPath, keyPath} {
				if err := os.Remove(p); err != nil {
					t.Fatal(err)
				}
			}
			mark := logged.Mark()
			looked := make(chan struct{})
			go func() {
				defer close(looked)
				for range 3 {
					b.CheckAddresses(time.Now())
				}
			}()
			testkit.Eventually(t, "the looks, which wait for no lock", isClosed(looked))
			if said := logged.Since(mark, func(testkit.Record) bool { return true }); len(said) != 0 {
				t.Errorf("the looks logged %v", said)
			}
		})
	}
}

// A renewal that keeps failing is logged once, not at every look, and
// nothing else beside it: again where the addresses lacking change, and
// where it fails anew after it has succeeded. So is a failure that keeps the
// files from being checked.
func TestCheckAddressesLogsAPersistingFailureOnce(t *testing.T) {
	t.Parallel()
	const one, two, three = "192.168.9.30", "192.168.9.31", "192.168.9.32"
	dir := t.TempDir()
	certPath, _ := BoxPaths(dir)
	var lan lanList
	var full atomic.Bool
	o := watched(dir, newKey(t), &lan)
	o.write = func(p string, b []byte) error {
		if full.Load() && p == certPath {
			return errors.New("no space left on device")
		}
		return writeAtomic(p, b)
	}
	log, logged := testkit.LogWatch(nil)
	o.Log = log
	b := openBox(t, o)
	look := func(times int) {
		for range times {
			b.CheckAddresses(time.Now())
		}
	}
	// said counts the lines of every level since mark.
	mark := logged.Mark()
	said := func(what string, want int) {
		t.Helper()
		lines := logged.Since(mark, func(testkit.Record) bool { return true })
		if len(lines) != want {
			t.Errorf("%s: %d lines, want %d: %v", what, len(lines), want, lines)
		}
	}

	full.Store(true)
	lan.set(one)
	look(3)
	b.Check(time.Now()) // the hourly check
	said("an address lacking", 1)
	lan.set(one, two)
	look(3)
	said("other addresses", 2)
	lan.set()
	look(1)
	lan.set(one, two)
	look(3)
	said("the addresses gone and back", 3)

	full.Store(false)
	mark = logged.Mark()
	look(1)
	if leaf, _ := served(t, b); !slices.Contains(entries(leaf), two) {
		t.Fatalf("with room again: %v", entries(leaf))
	}
	logged.Has(t, mark, "the new certificate", testkit.Msg("tls: certificate reloaded"))
	lan.set(three) // a certificate without the two before
	look(1)
	full.Store(true)
	lan.set(one, two)
	mark = logged.Mark()
	look(3)
	said("failing anew after it succeeded", 1)

	// A start that failed so is not said again by the looks after it. Its
	// names hold the address the LAN has by then.
	lan.set(one)
	log, logged = testkit.LogWatch(nil)
	o.Log, o.Names = log, append(boxNames(), one)
	b = openBox(t, o)
	if errs := logged.Since(0, func(r testkit.Record) bool { return r.Level == slog.LevelError }); len(errs) != 1 {
		t.Errorf("at the start: %v", errs)
	}
	mark = logged.Mark()
	look(3)
	said("after a start that failed", 0)

	// The files cannot even be locked.
	tls := filepath.Join(dir, SelfSignedDir)
	if err := os.RemoveAll(tls); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(tls, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	lan.set(two)
	mark = logged.Mark()
	look(3)
	said("no lock of the files", 1)
}

// A handshake that comes while the box writes its pair reads no file, so
// that it meets no new key beside the old certificate and says nothing.
func TestBoxServesNoHalfWrittenPair(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	certPath, _ := BoxPaths(dir)
	var lan lanList
	var full atomic.Bool
	var b *Box
	o := watched(dir, newKey(t), &lan)
	o.write = func(p string, data []byte) error {
		if full.Load() && p == certPath {
			// The key is written by now and the certificate is not.
			if _, err := b.GetCertificate(nil); err != nil {
				t.Error(err)
			}
			return errors.New("no space left on device")
		}
		return writeAtomic(p, data)
	}
	log, logged := testkit.LogWatch(nil)
	o.Log = log
	b = openBox(t, o)
	mark := logged.Mark()
	full.Store(true)
	lan.set("192.168.9.30")
	b.CheckAddresses(time.Now())
	if lines := logged.Since(mark, func(testkit.Record) bool { return true }); len(lines) != 1 || lines[0].Level != slog.LevelError {
		t.Errorf("lines of a renewal that fails under a handshake: %v", lines)
	}
}

// The server's stop waits for a look that makes a certificate, which writes
// into the data directory, and no look after it makes one.
func TestStopWaitsForACheckOfTheAddresses(t *testing.T) {
	t.Parallel()
	var lan lanList
	var gate testkit.Gate
	o := watched(t.TempDir(), newKey(t), &lan)
	o.write = func(p string, b []byte) error {
		gate.Pass()
		return writeAtomic(p, b)
	}
	b := openBox(t, o)
	src := NewByName(b, nil)
	release := gate.Hold()
	t.Cleanup(release)
	lan.set("192.168.9.30")
	looked := make(chan struct{})
	go func() {
		defer close(looked)
		src.CheckAddresses(time.Now())
	}()
	gate.Held(t, "the write of the new certificate")

	stopped := src.Stop()
	if testkit.Within(100*time.Millisecond, isClosed(stopped)) {
		t.Error("the stop did not wait for the look under way")
	}
	release()
	testkit.Eventually(t, "the stop", isClosed(stopped))
	testkit.Eventually(t, "the look", isClosed(looked))

	leaf, _ := served(t, b)
	lan.set("192.168.9.31")
	src.CheckAddresses(time.Now())
	if after, _ := served(t, b); !bytes.Equal(after.Raw, leaf.Raw) {
		t.Error("a look after the stop made a certificate")
	}
}
