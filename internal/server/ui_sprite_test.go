// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"io/fs"
	"maps"
	"os"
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

// notSymbols are the quoted names icon-… and mark-… of the server's page
// that name no symbol, each with what it names instead.
var notSymbols = map[string]string{
	"icon-defs":           "the class of the <svg> that holds the sprite",
	"icon-factor-preview": "the id of the factor icons' preview (prefs/Appearance)",
	"icon-factor-select":  "the id of the factor icons' select (prefs/Appearance)",
	"icon-preview":        "the class of a choice's preview (prefs/Appearance)",
	"icon-radio-preview":  "the id of the radio icons' preview (prefs/Appearance)",
	"icon-radio-select":   "the id of the radio icons' select (prefs/Appearance)",
	"icon-window-preview": "the id of the window icons' preview (prefs/Appearance)",
	"icon-window-select":  "the id of the window icons' select (prefs/Appearance)",
}

// TestPageNamesOnlyItsSymbols holds that each icon or mark the server's
// page names by a quoted name, in its skeleton, its partials, its bundle
// and its plain scripts, is a symbol of ui/index.html, so that no <use>
// draws an empty box. A name built at run time is not read.
func TestPageNamesOnlyItsSymbols(t *testing.T) {
	t.Parallel()
	symbols := symbolsOf(t, "ui/index.html")
	files := []string{"ui/index.html"}
	for _, pattern := range []string{"ui/partials/*.html", "ui/*.js"} {
		found, err := fs.Glob(uiFiles, pattern)
		if err != nil || len(found) == 0 {
			t.Fatalf("%s: %d files, %v", pattern, len(found), err)
		}
		for _, f := range found {
			if f != "ui/connect-parts.js" && f != "ui/sw.js" { // the connect page's bundle, and the worker, which draws nothing
				files = append(files, f)
			}
		}
	}
	if !slices.Contains(files, "ui/parts.js") {
		t.Fatalf("ui/parts.js is not among the files read: %v", files)
	}
	quoted := regexp.MustCompile("[\"'`]#?((?:icon|mark)-[a-z0-9]+(?:-[a-z0-9]+)*)[\"'`]")
	names := map[string]string{} // the name, and the first file that has it
	for _, f := range files {
		b, err := uiFiles.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range quoted.FindAllSubmatch(b, -1) {
			if n := string(m[1]); names[n] == "" {
				names[n] = f
			}
		}
	}
	if len(names) == 0 {
		t.Fatal("no icon or mark is named: the pattern found none")
	}
	for _, n := range slices.Sorted(maps.Keys(names)) {
		_, symbol := symbols[n]
		if _, listed := notSymbols[n]; !symbol && !listed {
			t.Errorf("%s names %s, which is no symbol of ui/index.html", names[n], n)
		}
	}
	for _, n := range slices.Sorted(maps.Keys(notSymbols)) {
		if _, ok := symbols[n]; ok || names[n] == "" {
			t.Errorf("notSymbols lists %s, which is a symbol of ui/index.html or which no file names", n)
		}
	}
}

// TestMenuPagesMatchTheApp holds the pages of the server's ☰ that the apps'
// connect page's ⋯ opens a server at (AP AppPages v1.4, Block 20, F7) equal
// to the fragments the Android adapter's `open` takes (ServerStore.PAGES),
// as TestConnectSpriteMatchesIndex does for the sprite: a page added to one
// list and not the other would be offered and refused, or opened and never
// offered.
func TestMenuPagesMatchTheApp(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile("ui/src/shared/menupages.ts")
	if err != nil {
		t.Fatal(err)
	}
	var page []string
	for _, m := range regexp.MustCompile(`hash: "#([a-z]+)"`).FindAllSubmatch(b, -1) {
		page = append(page, string(m[1]))
	}
	if len(page) != 8 {
		t.Fatalf("ui/src/shared/menupages.ts has %d addresses, want the eight of ☰: %q", len(page), page)
	}
	kt, err := os.ReadFile("../../app/android/app/src/main/kotlin/ch/metaworx/massimo/ServerStore.kt")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`val PAGES = listOf\(([^)]*)\)`).FindSubmatch(kt)
	if m == nil {
		t.Fatal("ServerStore.kt has no `val PAGES = listOf(...)`")
	}
	var app []string
	for _, w := range regexp.MustCompile(`"([a-z]+)"`).FindAllSubmatch(m[1], -1) {
		app = append(app, string(w[1]))
	}
	if !slices.Equal(page, app) {
		t.Errorf("the pages of ☰ %q are not the adapter's ServerStore.PAGES %q", page, app)
	}
	// the UI tests' fake bridge opens the same pages (tools/ui-test/fake_bridge.js, `opens`)
	fb, err := os.ReadFile("../../tools/ui-test/fake_bridge.js")
	if err != nil {
		t.Fatal(err)
	}
	fm := regexp.MustCompile(`profile\\\?key=\[1-9\]\[0-9\]\{0,14\}\|([a-z|]+)\)\$`).FindSubmatch(fb)
	if fm == nil {
		t.Fatal("fake_bridge.js has no list of ☰'s pages in `opens`")
	}
	if fake := strings.Split(string(fm[1]), "|"); !slices.Equal(page, fake) {
		t.Errorf("the pages of ☰ %q are not the fake bridge's %q", page, fake)
	}
	// the server's own pages (chrome/pages.ts) read the same list, none of their own
	p, err := os.ReadFile("ui/src/chrome/pages.ts")
	if err != nil {
		t.Fatal(err)
	}
	if own := regexp.MustCompile(`hash: "#(` + strings.Join(page, "|") + `)"`).Find(p); own != nil {
		t.Errorf("ui/src/chrome/pages.ts names an address of ☰ of its own (%s): it reads shared/menupages.ts", own)
	}
}
