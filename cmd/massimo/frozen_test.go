// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
	"go.metaworx.ch/massimo/internal/update"
)

// frozenFlags are the names a program calls (AP ReaderDocs, D19-A), each
// with the flags its callers pass; docs/releasing.md lists them. -env
// and -data before the command are frozen too.
var frozenFlags = map[string][]string{
	"serve":           {"listen", "log", "log-process-format", "proxy", "update-request", "update-status"},
	"update":          {"request", "status", "restart", "health"},
	"restart":         {"service"},
	"version":         nil,
	"install":         nil,
	"store info":      nil,
	"store downgrade": {"to"},
}

// updateLines are the command lines internal/update runs another
// release's binary with, read from its source: a value stands for itself.
func updateLines(t *testing.T) map[string][]string {
	t.Helper()
	files, err := filepath.Glob("../../internal/update/*.go")
	if err != nil {
		t.Fatal(err)
	}
	lines := map[string][]string{}
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			var args []ast.Expr
			switch fun := call.Fun.(type) {
			case *ast.Ident:
				if fun.Name == "runBinary" {
					args = call.Args[3:]
				}
			case *ast.SelectorExpr:
				// exec.CommandContext(ctx, path, "version"); a call
				// that hands a list on has no words of its own.
				if fun.Sel.Name == "CommandContext" && call.Ellipsis == token.NoPos {
					args = call.Args[2:]
				}
			}
			if args == nil {
				return true
			}
			var line []string
			for _, a := range args {
				word := "value"
				if lit, ok := a.(*ast.BasicLit); ok {
					if word, err = strconv.Unquote(lit.Value); err != nil {
						t.Fatal(err)
					}
				}
				line = append(line, word)
			}
			lines[filepath.Base(file)+" "+strings.Join(line, " ")] = line
			return true
		})
	}
	if len(lines) != 3 {
		t.Fatalf("internal/update runs %d command lines, want 3: %v", len(lines), lines)
	}
	return lines
}

// frozenCommand is the command a frozen name means: its own name where it
// is frozen, or an older name kept for good.
func frozenCommand(name string) (command, bool) {
	for _, c := range commands() {
		if c.frozen && c.name == name || slices.Contains(c.kept, name) {
			return c, true
		}
	}
	return command{}, false
}

// The table's frozen names are those of the list, and no frozen name has
// an older name, so that none ever says a note.
func TestFrozenNamesOfTheTable(t *testing.T) {
	t.Parallel()
	var frozen []string
	for _, c := range commands() {
		frozen = append(frozen, c.kept...)
		if !c.frozen {
			continue
		}
		frozen = append(frozen, c.name)
		if len(c.old) != 0 {
			t.Errorf("%s: frozen, and renamed from %v", c.name, c.old)
		}
	}
	slices.Sort(frozen)
	if want := slices.Sorted(maps.Keys(frozenFlags)); !slices.Equal(frozen, want) {
		t.Errorf("frozen in the table %q, in the list %q", frozen, want)
	}
}

// Every command line of the units, plists, formula, Windows service,
// helpers and internal/update uses frozen words alone.
func TestProgramsCallFrozenNamesAlone(t *testing.T) {
	t.Parallel()
	lines := packagedLines(t)
	maps.Copy(lines, updateLines(t))
	for name, line := range lines {
		for len(line) > 1 && (line[0] == "-env" || line[0] == "-data") {
			line = line[2:]
		}
		words := line
		if len(words) > 1 && words[0] == "store" {
			words = append([]string{words[0] + " " + words[1]}, words[2:]...)
		}
		if _, ok := frozenCommand(words[0]); !ok {
			t.Errorf("%s: %q calls no frozen name", name, line)
			continue
		}
		for _, w := range words[1:] {
			if flag, is := strings.CutPrefix(w, "-"); is && !slices.Contains(frozenFlags[words[0]], flag) {
				t.Errorf("%s: %q passes -%s, which is not listed for %s", name, line, flag, words[0])
			}
		}
	}
}

// The frozen names and their flags are taken, and docs/releasing.md
// lists them.
func TestFrozenNamesAreTakenAndListed(t *testing.T) {
	t.Parallel()
	skipBuilt(t)
	doc, err := os.ReadFile("../../docs/releasing.md")
	if err != nil {
		t.Fatal(err)
	}
	// A checkout with core.autocrlf, as on Windows, ends the lines CRLF.
	text := strings.ReplaceAll(string(doc), "\r\n", "\n")
	_, section, ok := strings.Cut(text, "\n## Command names a program calls\n")
	if !ok {
		t.Fatal("docs/releasing.md: no section on the command names a program calls")
	}
	section, _, _ = strings.Cut(section, "\n## ")
	for _, flag := range []string{"`-env`", "`-data`"} {
		if !strings.Contains(section, flag) {
			t.Errorf("docs/releasing.md does not list %s", flag)
		}
	}
	for _, text := range []string{"`this binary: N)`", "`this one is for version N`"} {
		if !strings.Contains(section, text) {
			t.Errorf("docs/releasing.md does not list %s of store info", text)
		}
	}
	for name, flags := range frozenFlags {
		if !strings.Contains(section, "| `"+name+"` |") {
			t.Errorf("docs/releasing.md does not list %s", name)
		}
		args := strings.Fields(name)
		for _, f := range flags {
			if !strings.Contains(section, "`-"+f+"`") {
				t.Errorf("docs/releasing.md does not list %s's -%s", name, f)
			}
			// Every listed flag takes a value.
			args = append(args, "-"+f, "1")
		}
		code, stdout, stderr := runLeftover(t, t.TempDir(), t.TempDir(), nil, append(args, "-h")...)
		if code != 0 || !strings.HasPrefix(stdout, "usage: massimo ") || strings.Contains(stderr, "note: ") {
			t.Errorf("%q: exit %d:\n%s%s", args, code, stdout, stderr)
		}
	}
}

// What another release's binary reads of this one (internal/update), a
// contract between releases: the version line's second word, and store
// info's schema version, from "this binary: N)" or, of a store too new
// for it, which a rollback meets, "this one is for version N"
// (internal/store/migrate.go).
func TestFrozenOutputs(t *testing.T) {
	t.Parallel()
	skipBuilt(t)
	code, stdout, _ := runLeftover(t, t.TempDir(), t.TempDir(), nil, "version")
	if f := strings.Fields(stdout); code != 0 || len(f) < 2 || f[0] != "massimo" || !strings.HasPrefix(f[1], "v") {
		t.Errorf("version: exit %d: %q", code, stdout)
	}
	dir := t.TempDir()
	st := storekit.Open(t, dir)
	read := func(wantReads bool) {
		t.Helper()
		schema, reads, err := update.StoreSchema(t.Context(), builtBinary(t), dir, store.Path(dir))
		if err != nil || reads != wantReads || schema != store.SchemaVersion() {
			t.Errorf("store info: schema %d, reads %v, %v; want %d, %v", schema, reads, err, store.SchemaVersion(), wantReads)
		}
	}
	read(true)
	// The store as a later release leaves it, which this one refuses.
	next := store.SchemaVersion() + 1
	if _, err := storekit.Raw(t, st).Exec(`INSERT INTO schema_version (version, min_reader, applied_at, applied_by, down_sql) VALUES (?, ?, '2026-11-16T00:00:00.000Z', 'later', '')`, next, next); err != nil {
		t.Fatal(err)
	}
	read(false)
}
