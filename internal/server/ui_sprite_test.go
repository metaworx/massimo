// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// symbolsOf are the symbols of a page's sprite by id, each as written
// (its viewBox and its shapes), from the page's own file, not the assembled
// page.
func symbolsOf(t *testing.T, name string) map[string]string {
	t.Helper()
	b, err := uiFiles.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, m := range regexp.MustCompile(`(?s)<symbol id="([^"]+)"([^>]*)>(.*?)</symbol>`).FindAllStringSubmatch(string(b), -1) {
		out[m[1]] = m[2] + ">" + m[3]
	}
	if len(out) == 0 {
		t.Fatalf("%s has no symbol", name)
	}
	if n := strings.Count(string(b), "<symbol"); n != len(out) {
		t.Fatalf("%s has %d <symbol> elements, %d read: one whose id is not its first attribute?", name, n, len(out))
	}
	return out
}

// TestConnectSpriteMatchesIndex holds the sprite that connect.html copies
// from index.html (AP AppPages D10-A): a symbol both pages have draws the
// same on both, and each icon or mark that the connect page's bundle names
// is a symbol of connect.html, so that a shared part the app takes never
// draws an empty box.
func TestConnectSpriteMatchesIndex(t *testing.T) {
	t.Parallel()
	index := symbolsOf(t, "ui/index.html")
	connect := symbolsOf(t, "ui/connect.html")
	for _, id := range slices.Sorted(maps.Keys(connect)) {
		if want, ok := index[id]; ok && connect[id] != want {
			t.Errorf("symbol %s of ui/connect.html differs from ui/index.html's:\n connect: %s\n index:   %s", id, connect[id], want)
		}
	}
	// The ones the shared parts of Blocks 5, 7, 8 and 11 draw.
	for _, id := range []string{"icon-eye", "icon-eye-off", "icon-dice", "icon-info", "icon-help", "icon-check", "icon-servers", "icon-up", "icon-basket-open", "icon-basket-pile", "icon-basket-clear"} {
		if _, ok := connect[id]; !ok {
			t.Errorf("ui/connect.html has no symbol %s", id)
		}
	}
	b, err := uiFiles.ReadFile("ui/connect-parts.js")
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, m := range regexp.MustCompile(`["']((?:icon|mark)-[a-z0-9]+(?:-[a-z0-9]+)*)["']`).FindAllSubmatch(b, -1) {
		names[string(m[1])] = true
	}
	if len(names) == 0 {
		t.Error("ui/connect-parts.js names no icon or mark: the pattern found none")
	}
	for _, n := range slices.Sorted(maps.Keys(names)) {
		if _, ok := connect[n]; !ok {
			t.Errorf("ui/connect-parts.js names %s, which is no symbol of ui/connect.html", n)
		}
	}
}
