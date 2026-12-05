// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"go.metaworx.ch/massimo/internal/install"
	"go.metaworx.ch/massimo/internal/server"
	"go.metaworx.ch/massimo/internal/testkit"
)

// TestServeBrewUpdateManaged: where brew services runs the server, the
// button updates through brew; where the server cannot start brew's
// helper, the manager's reason stays, a *server.BrewManagedError with why
// in brackets, a listen address the helper cannot ask /healthz at a
// *server.HealthURLError with the address, install's bad port among them
// (AP ErrorCauses, D5-A).
func TestServeBrewUpdateManaged(t *testing.T) {
	testkit.Swapping(t)
	if os.Geteuid() == 0 {
		t.Skip("brew's helper is refused to root before the listen address is read")
	}
	prefix := t.TempDir()
	exe := filepath.Join(prefix, "Cellar", "massimo-alpha", "0.16.0-alpha.2", "bin", "massimo")
	if err := os.MkdirAll(filepath.Join(prefix, "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(prefix, "bin", "brew"), nil, 0o755); err != nil {
		t.Fatal(err)
	}
	old := brewExecutable
	brewExecutable = func() (string, error) { return exe, nil }
	t.Cleanup(func() { brewExecutable = old })
	t.Setenv("MASSIMO_UPDATE_CHANNEL", "")
	const job = "homebrew.mxcl.massimo-alpha"
	m := install.Manager{Name: "brew", Command: "brew upgrade massimo-alpha"}
	managed := func(jobName, listen string) server.UpdateOptions {
		t.Helper()
		t.Setenv("XPC_SERVICE_NAME", jobName)
		upd := server.UpdateOptions{Managed: &server.ManagedError{Manager: m.Name, Command: m.Command}}
		serveBrewUpdate(quietLog(), &upd, m, listen, false)
		return upd
	}

	upd := managed(job, "127.0.0.1:0")
	var brew *server.BrewManagedError
	var health *server.HealthURLError
	want := `managed by brew: brew upgrade massimo-alpha (-listen or MASSIMO_LISTEN: the update helper cannot ask "127.0.0.1:0" for /healthz: bad port)`
	if !errors.As(upd.Managed, &brew) || brew.Command != m.Command || !errors.As(upd.Managed, &health) || health.Listen != "127.0.0.1:0" ||
		!errors.Is(upd.Managed, install.ErrBadPort) || upd.Managed.Error() != want || upd.Start != nil || upd.Request != "" {
		t.Errorf("port 0: %v (%T), start %v; want %q", upd.Managed, upd.Managed, upd.Start != nil, want)
	}

	upd = managed("", "127.0.0.1:8099")
	want = "managed by brew: brew upgrade massimo-alpha (the server is not brew services' job: brew services start massimo-alpha)"
	brew, health = nil, nil
	if !errors.As(upd.Managed, &brew) || errors.As(upd.Managed, &health) || upd.Managed.Error() != want || upd.Start != nil {
		t.Errorf("run by hand: %v (%T); want %q", upd.Managed, upd.Managed, want)
	}

	upd = managed(job, "127.0.0.1:8099")
	if upd.Managed != nil || upd.Manager != "brew" || upd.Start == nil || upd.Request == "" {
		t.Errorf("brew services: %v, manager %q, start %v", upd.Managed, upd.Manager, upd.Start != nil)
	}
}
