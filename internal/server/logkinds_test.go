// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"go.metaworx.ch/massimo/internal/cubelan"
)

// streamOnly are the kinds the stream sends that are no line of the log,
// so not in eventKinds: a user's notification, a toast (push_api.go), and
// resync, a resumed stream's word that it lost lines (resume.go).
var streamOnly = []string{"notification", "resync"}

// kindWriters are the directories, from this one, of the code that writes
// the log's lines: the server, the store's own jobs (its pruning), and the
// command line's (a user made, an open setup).
var kindWriters = []string{".", "../store", "../../cmd/massimo"}

// TestWrittenKindsAreListed holds eventKinds to the kinds the code
// writes, both ways: the Cube driver's (cubelan.EventKind), the LAN
// proxy's (its Event constants), and every kind the server, the store
// and the command line write as a literal, in an event or store.Event or
// as the kind argument of a helper that makes one (systemEvent,
// logSignIn). A kind missing from the list has no place in the log's kind
// choice, and the page never listens for it on the stream: battery and
// wall_reset were written for days before they were listed.
func TestWrittenKindsAreListed(t *testing.T) {
	t.Parallel()
	written := map[string]string{} // kind → where it is written first
	for k := cubelan.EventKind(0); k.String() != "unknown"; k++ {
		written[k.String()] = "cubelan.EventKind"
	}
	for _, dir := range kindWriters {
		for kind, at := range writtenKinds(t, dir) {
			if _, ok := written[kind]; !ok {
				written[kind] = at
			}
		}
	}
	for kind, at := range proxyKinds(t, "../proxy") {
		if _, ok := written[kind]; !ok {
			written[kind] = at
		}
	}
	for kind, at := range written {
		if !slices.Contains(eventKinds, kind) && !slices.Contains(streamOnly, kind) {
			t.Errorf("%s writes the kind %q, which eventKinds (log.go) does not list", at, kind)
		}
	}
	for _, kind := range eventKinds {
		if _, ok := written[kind]; !ok {
			t.Errorf("eventKinds lists %q, which nothing writes", kind)
		}
	}
	for _, kind := range streamOnly {
		if _, ok := written[kind]; !ok {
			t.Errorf("streamOnly lists %q, which nothing writes", kind)
		}
		if slices.Contains(eventKinds, kind) {
			t.Errorf("%q is in eventKinds and in streamOnly", kind)
		}
	}
}

// writtenKinds returns the kinds that the Go files of dir, its tests
// left out, write as a literal, each with the place it is first written:
// the Kind of an event or a store.Event, and the kind argument of a
// function that puts its parameter into one's Kind.
func writtenKinds(t *testing.T, dir string) map[string]string {
	t.Helper()
	fset, files := parseDir(t, dir)
	helpers := map[string]int{} // function name → the index of its kind parameter
	for _, f := range files {
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			i := 0
			for _, field := range fn.Type.Params.List {
				for _, name := range field.Names {
					if setsKindTo(f, fn.Body, name.Name) {
						helpers[fn.Name.Name] = i
					}
					i++
				}
				if len(field.Names) == 0 {
					i++
				}
			}
		}
	}
	kinds := map[string]string{}
	note := func(lit ast.Expr) {
		b, ok := lit.(*ast.BasicLit)
		if !ok || b.Kind != token.STRING {
			return
		}
		kind, err := strconv.Unquote(b.Value)
		if err != nil {
			t.Fatalf("%s: %v", fset.Position(b.Pos()), err)
		}
		if _, ok := kinds[kind]; !ok {
			pos := fset.Position(b.Pos())
			kinds[kind] = filepath.ToSlash(filepath.Join(dir, filepath.Base(pos.Filename))) + ":" + strconv.Itoa(pos.Line)
		}
	}
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.CompositeLit:
				if isEventType(f, n.Type) {
					if v := kindValue(n); v != nil {
						note(v)
					}
				}
			case *ast.CallExpr:
				var name string
				switch fun := n.Fun.(type) {
				case *ast.Ident:
					name = fun.Name
				case *ast.SelectorExpr:
					name = fun.Sel.Name
				}
				if i, ok := helpers[name]; ok && i < len(n.Args) {
					note(n.Args[i])
				}
			}
			return true
		})
	}
	return kinds
}

// proxyKinds returns the kinds of the LAN proxy's events, its constants
// named Event…, from the Go files of dir, with the place of each.
func proxyKinds(t *testing.T, dir string) map[string]string {
	t.Helper()
	fset, files := parseDir(t, dir)
	kinds := map[string]string{}
	for _, f := range files {
		for _, d := range f.Decls {
			g, ok := d.(*ast.GenDecl)
			if !ok || g.Tok != token.CONST {
				continue
			}
			for _, s := range g.Specs {
				vs := s.(*ast.ValueSpec)
				for i, name := range vs.Names {
					if !strings.HasPrefix(name.Name, "Event") || i >= len(vs.Values) {
						continue
					}
					if b, ok := vs.Values[i].(*ast.BasicLit); ok && b.Kind == token.STRING {
						kind, _ := strconv.Unquote(b.Value)
						kinds[kind] = "proxy." + name.Name + " (" + filepath.Base(fset.Position(b.Pos()).Filename) + ")"
					}
				}
			}
		}
	}
	if len(kinds) == 0 {
		t.Fatalf("%s: no Event constants", dir)
	}
	return kinds
}

// parseDir parses the Go files of dir, its tests left out.
func parseDir(t *testing.T, dir string) (*token.FileSet, []*ast.File) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	var files []*ast.File
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
	}
	if len(files) == 0 {
		t.Fatalf("%s: no Go files", dir)
	}
	return fset, files
}

// isEventType says whether a composite literal's type, in the file f, is
// a line of the log: the server's event, or the store's Event (Event
// within the store, store.Event outside it).
func isEventType(f *ast.File, typ ast.Expr) bool {
	switch typ := typ.(type) {
	case *ast.Ident:
		return typ.Name == "event" && f.Name.Name == "server" || typ.Name == "Event" && f.Name.Name == "store"
	case *ast.SelectorExpr:
		x, ok := typ.X.(*ast.Ident)
		return ok && x.Name == "store" && typ.Sel.Name == "Event"
	}
	return false
}

// kindValue returns the value given to Kind in a composite literal, nil
// where it gives none.
func kindValue(lit *ast.CompositeLit) ast.Expr {
	for _, el := range lit.Elts {
		if kv, ok := el.(*ast.KeyValueExpr); ok {
			if key, ok := kv.Key.(*ast.Ident); ok && key.Name == "Kind" {
				return kv.Value
			}
		}
	}
	return nil
}

// setsKindTo says whether body, in the file f, makes an event or a
// store.Event whose Kind is the parameter param.
func setsKindTo(f *ast.File, body *ast.BlockStmt, param string) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if lit, ok := n.(*ast.CompositeLit); ok && isEventType(f, lit.Type) {
			if id, ok := kindValue(lit).(*ast.Ident); ok && id.Name == param {
				found = true
			}
		}
		return !found
	})
	return found
}
