// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	goruntime "runtime"
	"strings"
	"testing"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// page.cubes_loaded's auto (AP HomePage, D18-C): one Cube at a time on an
// ARM machine with one processor core alone.
func TestAutoCubesLoaded(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		arch  string
		cores int
		want  string
	}{
		{"arm", 1, store.CubesLoadedOne},
		{"arm64", 1, store.CubesLoadedOne},
		{"arm", 4, store.CubesLoadedAll},
		{"arm64", 4, store.CubesLoadedAll},
		{"arm64", 2, store.CubesLoadedAll},
		{"amd64", 1, store.CubesLoadedAll},
		{"386", 1, store.CubesLoadedAll},
		{"riscv64", 1, store.CubesLoadedAll},
		{"amd64", 8, store.CubesLoadedAll},
	} {
		if got := autoCubesLoaded(c.arch, c.cores); got != c.want {
			t.Errorf("auto on %s with %d cores: %q, want %q", c.arch, c.cores, got, c.want)
		}
	}
}

// The setting page.cubes_loaded: auto by default, its value in effect in
// GET /api/v1/settings and GET /healthz, a choice of three, written by a
// holder of settings alone; a server without a store says what auto is.
func TestCubesLoadedSetting(t *testing.T) {
	t.Parallel()
	auto := autoCubesLoaded(goruntime.GOARCH, goruntime.NumCPU())
	healthz := func(r *rig) any {
		t.Helper()
		var h map[string]any
		if code := getJSON(t, r.ts, "", "/healthz", &h); code != http.StatusOK {
			t.Fatalf("healthz: %d", code)
		}
		return h["cubes_loaded"]
	}
	if v := healthz(startServer(t, withOptions(Options{Token: "secret"}))); v != auto {
		t.Errorf("without a store, healthz says %v", v)
	}
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	ts := r.ts
	setting := func() settingView {
		t.Helper()
		_, body := callAPI(t, ts, "GET", "/api/v1/settings", "secret", "")
		var all map[string]settingView
		if err := json.Unmarshal([]byte(body), &all); err != nil {
			t.Fatalf("settings: %v %s", err, body)
		}
		return all[store.CubesLoadedKey]
	}
	if v := setting(); v.Value != "auto" || v.Default != "auto" || v.Set || v.InEffect != auto || v.Auto != auto || v.Applies != "now" {
		t.Fatalf("the default: %+v", v)
	}
	if v := healthz(r); v != auto {
		t.Errorf("by default, healthz says %v", v)
	}
	put := func(token, value string) (int, string) {
		t.Helper()
		return callAPI(t, ts, "PUT", "/api/v1/settings", token, `{"`+store.CubesLoadedKey+`":`+value+`}`)
	}
	if code, _ := put(userToken(t, r.s.opts.Store, "vera", store.RoleViewer), `"one"`); code != http.StatusForbidden {
		t.Errorf("a viewer writes it: %d", code)
	}
	for _, bad := range []string{`"two"`, `"One"`, `1`, `true`, `""`} {
		code, body := put("secret", bad)
		var e struct {
			Code string `json:"code"`
		}
		if err := json.Unmarshal([]byte(body), &e); err != nil || code != http.StatusBadRequest || e.Code != codeSettingChoiceBad.name {
			t.Errorf("%s: %d %s", bad, code, body)
		}
	}
	if setting().Set {
		t.Error("a refused value was written")
	}
	for _, value := range []string{"one", "all"} {
		if code, body := put("secret", `"`+value+`"`); code != http.StatusOK {
			t.Fatalf("%s: %d %s", value, code, body)
		}
		if v := setting(); v.Value != value || !v.Set || v.InEffect != value {
			t.Errorf("set to %s: %+v", value, v)
		}
		if v := healthz(r); v != value {
			t.Errorf("set to %s, healthz says %v", value, v)
		}
	}
	if code, body := put("secret", "null"); code != http.StatusOK || setting().Set || healthz(r) != auto {
		t.Errorf("back to the default: %d %s", code, body)
	}
}

// TestCubesLoadedUnreadSaidOnce: a setting that cannot be read is asked at
// every look of every page, and the log says it once, and once that it is
// read again.
func TestCubesLoadedUnreadSaidOnce(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	good, bad := storekit.Open(t, ""), storekit.Open(t, "")
	s := New(Options{Store: good, Logger: slog.New(slog.NewTextHandler(&buf, nil))})
	if err := bad.Close(); err != nil {
		t.Fatal(err)
	}
	auto := autoCubesLoaded(goruntime.GOARCH, goruntime.NumCPU())
	ask := func(st *store.Store) {
		t.Helper()
		s.opts.Store = st
		for range 3 {
			if v := s.cubesLoaded(t.Context()); v != auto {
				t.Fatalf("cubes loaded: %q", v)
			}
		}
	}
	for _, c := range []struct {
		st            *store.Store
		warns, agains int
	}{{good, 0, 0}, {bad, 1, 0}, {good, 1, 1}, {bad, 2, 1}} {
		ask(c.st)
		out := buf.String()
		if w, a := strings.Count(out, "not read; it stays automatic"), strings.Count(out, "read again"); w != c.warns || a != c.agains {
			t.Fatalf("warned %d times, read again %d times, want %d and %d:\n%s", w, a, c.warns, c.agains, out)
		}
	}
}
