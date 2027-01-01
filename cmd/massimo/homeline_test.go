// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"os"
	"strings"
	"testing"
)

// The line the web UI builds for a Cube outside the box's networks is the
// table's cube network.
func TestWebUINetworkLineUsesTheTablesName(t *testing.T) {
	t.Parallel()
	home, err := os.ReadFile("../../internal/server/ui/home.js")
	if err != nil {
		t.Fatal(err)
	}
	if want := `"massimo ` + cmdCubeNetwork + ` -sn "`; !strings.Contains(string(home), want) {
		t.Errorf("internal/server/ui/home.js builds no %s line", want)
	}
}
