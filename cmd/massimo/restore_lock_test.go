// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"context"
	"net"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/backup"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/proxy"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// A settings run's lock on a proxy ends a restore through it: the restore
// does not wait the lock out and then write its older plan over the run.
// The lock is over after three seconds, within which a restore that sent
// the step again would still be there.
func TestRestoreThroughAProxyEndsAtASettingsLock(t *testing.T) {
	t.Parallel()
	fc, addr := cubewatch.Start(t)
	var writes atomic.Int32
	fc.DiscardIf = func(m cube.Message) bool {
		if m.Type == 's' {
			writes.Add(1)
		}
		return false
	}
	c, err := connectCube(t.Context(), addr)
	if err != nil {
		t.Fatal(err)
	}
	f, err := backup.Take(c.Snapshot(), nil, "test", time.Now(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for i := range f.Devices {
		if th := f.Devices[i].Thermostat; th != nil {
			th.EcoTemp++
			break
		}
	}
	file := filepath.Join(t.TempDir(), "backup.json")
	if err := f.Save(file); err != nil {
		t.Fatal(err)
	}
	q := engine.NewQueue(c, engine.Options{Gap: time.Millisecond})
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go q.Run(ctx)
	start := time.Now()
	// Built by hand, not through Scale: how long the lock lasts, not a wait
	// of the test's own.
	p := proxy.New(proxy.Options{Client: c, Queue: q, Locked: func() bool { return time.Since(start) < 3*time.Second }})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go p.ServeTCP(ctx, ln)
	err = runRestore([]string{"-addr", ln.Addr().String(), "-from", file, "-yes", "-direct", "-skip", "clock,names,programs", "-gap", "1ms"})
	if err == nil || writes.Load() != 0 {
		t.Fatalf("restore: %v; %d settings reached the Cube", err, writes.Load())
	}
}
