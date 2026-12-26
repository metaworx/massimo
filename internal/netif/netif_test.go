// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package netif

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Nothing of the server lists the interfaces but this package: a listing by
// package net fails on Android 11 and later, silently where its error is not
// looked at. The check reads the code under cmd, internal and app (not the
// tests, which never run on a phone) and finds net's listings and every
// call of a method Addrs without arguments, (*net.Interface).Addrs among
// them. This package's own build for every system but Android is the
// check's control: it has each.
func TestListingGoesThroughNetif(t *testing.T) {
	t.Parallel()
	control := listings(t, "netif_std.go")
	for _, want := range []string{"net.Interfaces", "net.InterfaceAddrs", ".Addrs()"} {
		if !slices.ContainsFunc(control, func(f string) bool { return strings.HasSuffix(f, want) }) {
			t.Fatalf("netif_std.go lists by %s, which the check does not find: %v", want, control)
		}
	}
	read := 0
	for _, dir := range []string{"cmd", "internal", "app"} {
		err := filepath.WalkDir(filepath.Join("..", "..", dir), func(path string, d fs.DirEntry, err error) error {
			switch {
			case err != nil:
				return err
			case d.IsDir() && (d.Name() == "testdata" || d.Name() == "netif" || d.Name() == "node_modules" || d.Name() == "build"):
				return filepath.SkipDir
			case d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go"):
				return nil
			}
			read++
			for _, f := range listings(t, path) {
				t.Errorf("%s: list through internal/netif, which works on Android too", f)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if read < 100 {
		t.Fatalf("the check read %d files: it looks in the wrong place", read)
	}
}

// listings are the places of the file path where it lists the interfaces or
// their addresses by package net, each "<file>:<line>: <what>".
func listings(t *testing.T, path string) []string {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	netName := ""
	for _, imp := range f.Imports {
		if imp.Path.Value != `"net"` {
			continue
		}
		netName = "net"
		if imp.Name != nil {
			netName = imp.Name.Name
		}
	}
	var out []string
	found := func(n ast.Node, what string) {
		p := fset.Position(n.Pos())
		out = append(out, fmt.Sprintf("%s:%d: %s", filepath.ToSlash(path), p.Line, what))
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.SelectorExpr:
			if id, ok := x.X.(*ast.Ident); ok && netName != "" && id.Name == netName {
				switch x.Sel.Name {
				case "Interfaces", "InterfaceAddrs", "InterfaceByIndex", "InterfaceByName":
					found(x, "net."+x.Sel.Name)
				}
			}
		case *ast.CallExpr:
			if sel, ok := x.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Addrs" && len(x.Args) == 0 {
				found(x, ".Addrs()")
			}
		}
		return true
	})
	return out
}
