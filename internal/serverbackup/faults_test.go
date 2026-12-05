// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package serverbackup

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.metaworx.ch/massimo/internal/cause"
	"go.metaworx.ch/massimo/internal/store"
)

// A backup's and a copy's error keep a code and params beside their text
// (AP ErrorCauses, D3-A): without Failure those of the error's cause, as
// of a file that is gone, else Failure's, which meets the catalogue's
// own errors, a Fault with its values; a copy that checks again keeps
// neither, and the rows read back as they were kept.
func TestCatalogueKeepsErrorCodes(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	c, _ := catalogue(t)
	local := addLocal(t, c, "local", "local", TakesEvery, Policy{})
	b, _, err := c.Make(ctx, MakeRequest{Trigger: TriggerManual})
	if err != nil || b.ErrorCode != "" || b.ErrorParams != nil {
		t.Fatalf("made %+v %v", b, err)
	}
	cp, _ := b.Copy(local.UUID)
	file := filepath.Join(c.Store.Dir(), "local", cp.Path)
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}

	// A push from a copy whose file is gone: the cause, with its path.
	second := addLocal(t, c, "second", "second", TakesEvery, Policy{})
	got, o, err := c.Push(ctx, b.UUID, "second")
	if err == nil || o.Err == nil {
		t.Fatalf("a push of a file gone: %+v %v", o, err)
	}
	failed, _ := got.Copy(second.UUID)
	if failed.State != store.CopyFailed || failed.ErrorCode != cause.FileMissing || failed.ErrorParams["detail"] != failed.Error {
		t.Fatalf("the failed copy %+v", failed)
	}
	if p, _ := failed.ErrorParams["path"].(string); !strings.HasSuffix(p, cp.Path) {
		t.Fatalf("the failed copy's path %q", p)
	}

	// The caller's codes, for the catalogue's own errors.
	c.Failure = func(err error) (string, map[string]any) {
		var f *Fault
		switch {
		case errors.Is(err, ErrMissingAtCheck):
			return "at_check", nil
		case errors.Is(err, ErrMissingAtScan):
			return "at_scan", nil
		case errors.Is(err, ErrCopySize) && errors.As(err, &f):
			return "size", f.Values
		}
		return "", nil
	}
	there := func() store.ServerBackupCopy {
		t.Helper()
		got, ok, err := c.Store.ServerBackup(ctx, b.UUID)
		if err != nil || !ok {
			t.Fatalf("the backup: %v %v", ok, err)
		}
		cp, _ := got.Copy(local.UUID)
		return cp
	}
	check := func() {
		t.Helper()
		if _, _, err := c.Check(ctx, b.UUID, "local"); err != nil {
			t.Fatal(err)
		}
	}
	check()
	if cp := there(); cp.State != store.CopyMissing || cp.Error != "not on the target at its check" || cp.ErrorCode != "at_check" || cp.ErrorParams != nil {
		t.Fatalf("missing at its check: %+v", cp)
	}
	if err := os.WriteFile(file, data[:len(data)-1], 0o600); err != nil {
		t.Fatal(err)
	}
	check()
	if cp := there(); cp.State != store.CopyFailed || cp.ErrorCode != "size" || cp.ErrorParams["size"] != float64(len(data)-1) ||
		cp.ErrorParams["want"] != float64(len(data)) || cp.ErrorParams["target"] != "local" || cp.ErrorParams["path"] != cp.Path {
		t.Fatalf("of another size: %+v", cp)
	}
	if err := os.WriteFile(file, data, 0o600); err != nil {
		t.Fatal(err)
	}
	check()
	if cp := there(); cp.State != store.CopyThere || cp.Error != "" || cp.ErrorCode != "" || cp.ErrorParams != nil {
		t.Fatalf("there again: %+v", cp)
	}
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	if _, _, err := c.ScanTarget(ctx, local); err != nil {
		t.Fatal(err)
	}
	if cp := there(); cp.State != store.CopyMissing || cp.Error != "not on the target at its scan" || cp.ErrorCode != "at_scan" {
		t.Fatalf("missing at its scan: %+v", cp)
	}
}

// A target that does not open is a Fault of why, with its values; a time
// run out, such as a transfer's stall, is the cause timed_out.
func TestOpenFaults(t *testing.T) {
	t.Parallel()
	c := &Catalogue{}
	for _, tc := range []struct {
		target store.ServerBackupTarget
		kind   error
		values map[string]any
	}{
		{store.ServerBackupTarget{Name: "tape", Kind: "tape"}, ErrKindUnknown, map[string]any{"target": "tape", "kind": "tape"}},
		{store.ServerBackupTarget{Name: "nas", Kind: KindWebDAV, SecretLost: true}, ErrSecretLost, map[string]any{"target": "nas"}},
		{store.ServerBackupTarget{Name: "x", Kind: KindWebDAV}, ErrTargetSettings, nil},
	} {
		_, err := c.Open(tc.target)
		var f *Fault
		if !errors.Is(err, tc.kind) || !errors.As(err, &f) || f.Kind != tc.kind {
			t.Errorf("%s: %v", tc.target.Name, err)
			continue
		}
		for k, v := range tc.values {
			if f.Values[k] != v {
				t.Errorf("%s: %s %v, want %v", tc.target.Name, k, f.Values[k], v)
			}
		}
	}
	stalled := timeoutError{errors.New("no byte moved")}
	if k, ok := cause.Of(stalled); !ok || k.Code != cause.TimedOut {
		t.Errorf("a stall: %+v %v", k, ok)
	}
}
