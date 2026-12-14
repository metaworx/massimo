// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// site makes a tree with a page that loads two scripts and the d.ts files of
// three, and returns its root.
func site(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	write := func(name, text string) {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("ui/page.html", `<script src="ui/one.js"></script>
<script src="ui/parts.js"></script>`)
	write("ui/src/plain/one.d.ts", "declare global {\n  function shared(): void;\n  const mine: number;\n  interface Skipped { x: 1 }\n}\nexport {};\n")
	write("ui/src/plain/other.d.ts", "declare global {\n  const state: {\n    cubes: string[];\n  };\n  function shared(): void;\n  let helpOpen: Set<string>;\n  function whileBusy<T>(b: T): void;\n  type Alias = string;\n}\nexport {};\n")
	return root
}

func TestPageGlobals(t *testing.T) {
	t.Parallel()
	got, err := pageGlobals(site(t), "ui/page.html")
	if err != nil {
		t.Fatal(err)
	}
	// What the other script declares, not what the page's own scripts do
	// (shared is declared by both: the page has it), and no type.
	if want := []string{"helpOpen", "state", "whileBusy"}; !slices.Equal(got, want) {
		t.Errorf("pageGlobals = %v, want %v", got, want)
	}
}

func TestMarkersIn(t *testing.T) {
	t.Parallel()
	def := guardDefines([]string{"api", "state"})
	if def["api"] != markerPrefix+"api"+markerSuffix {
		t.Errorf("marker of api = %q", def["api"])
	}
	out := []byte("var a=" + def["state"] + ".cubes;var b=" + def["state"] + ";var c=" + def["api"] + "(1);var d=stateful;")
	if got, want := markersIn(out), []string{"api", "state"}; !slices.Equal(got, want) {
		t.Errorf("markersIn = %v, want %v", got, want)
	}
	if got := markersIn([]byte("var a=1;")); len(got) != 0 {
		t.Errorf("markersIn of a clean bundle = %v", got)
	}
}

func TestGuardRefusesAGlobal(t *testing.T) {
	t.Parallel()
	root := site(t)
	write := func(name, text string) {
		if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(name)), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	tg := target{entry: "ui/entry.ts", out: "ui/out.js", what: "test", page: "ui/page.html"}
	write("ui/entry.ts", "import { f } from \"./clean\";\nimport { g } from \"./dirty\";\n(window as any).x = [f, g];\n")
	write("ui/clean.ts", "const state = { cubes: 1 };\nexport const f = () => state.cubes; // a local state is no global\n")
	write("ui/dirty.ts", "declare const helpOpen: Set<string>;\nexport const g = () => helpOpen.size;\n")
	_, err := bundle(root, tg)
	if err == nil {
		t.Fatal("a bundle that reads helpOpen was built")
	}
	if msg := err.Error(); !strings.Contains(msg, "  helpOpen: ui/dirty.ts\n") || strings.Contains(msg, "  state:") {
		t.Errorf("error = %q, want helpOpen named and state not", msg)
	}
	write("ui/dirty.ts", "export const g = () => 1;\n")
	if _, err := bundle(root, tg); err != nil {
		t.Errorf("a clean bundle was refused: %v", err)
	}
}

func TestGuardRefusesWindowAndGlobalThis(t *testing.T) {
	t.Parallel()
	for _, use := range []string{"window.helpOpen", "globalThis.helpOpen"} {
		root := site(t)
		tg := target{entry: "ui/entry.ts", out: "ui/out.js", what: "test", page: "ui/page.html"}
		src := "(window as any).x = (" + use + " as Set<string>).size;\n"
		if err := os.WriteFile(filepath.Join(root, "ui", "entry.ts"), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := bundle(root, tg); err == nil || !strings.Contains(err.Error(), "helpOpen") {
			t.Errorf("%s: err = %v, want helpOpen refused", use, err)
		}
	}
}
