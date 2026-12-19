// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"os"
	"regexp"
	"strconv"
	"testing"
)

// appContractAt is GET /healthz's app_contract.min, and whether the field
// is there.
func appContractAt(t *testing.T, opts ...startOpt) (got int, ok bool) {
	t.Helper()
	var h struct {
		AppContract *struct {
			Min int `json:"min"`
		} `json:"app_contract"`
	}
	if code := getJSON(t, startServer(t, opts...).ts, "", "/healthz", &h); code != 200 {
		t.Fatalf("healthz: %d", code)
	}
	if h.AppContract == nil {
		return 0, false
	}
	return h.AppContract.Min, true
}

// GET /healthz names the lowest app contract version the server's page
// works with, from AppContractMin; a test server's option overrides it
// (AP AppPages v1.4, Block 22, D30-A).
func TestHealthzAppContract(t *testing.T) {
	t.Parallel()
	if min, ok := appContractAt(t); !ok || min != AppContractMin {
		t.Errorf("app_contract.min = %d (present %v), want the constant %d", min, ok, AppContractMin)
	}
	if min, _ := appContractAt(t, withOptions(Options{AppContractMin: 99})); min != 99 {
		t.Errorf("with the override: app_contract.min = %d, want 99", min)
	}
	if min, _ := appContractAt(t, withOptions(Options{AppContractMin: 0})); min != AppContractMin {
		t.Errorf("with no override: app_contract.min = %d, want %d", min, AppContractMin)
	}
}

// min is no higher than the contract version the app's bridge has, or no
// app could satisfy it; and it is at least 1 (0 says "none" to the app).
func TestAppContractMinIsWithinTheBridge(t *testing.T) {
	t.Parallel()
	js, err := os.ReadFile("../../app/android/app/src/main/res/raw/bridge.js")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`const api = \{ version: (\d+) \}`).FindSubmatch(js)
	if m == nil {
		t.Fatal("bridge.js: no `const api = { version: n }`")
	}
	version, _ := strconv.Atoi(string(m[1]))
	if AppContractMin < 1 || AppContractMin > version {
		t.Errorf("AppContractMin = %d, want 1 to %d, bridge.js's version", AppContractMin, version)
	}
}
