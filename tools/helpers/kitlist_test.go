// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package helpers

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// kitDoc is the page whose "The kit" section lists the Go tests' kit.
const kitDoc = "docs/testing.md"

// kitHeading is the heading of the list: the tables under it, down to the
// next heading of its level, are the list.
const kitHeading = "## The kit"

// listedNameRE is a code span of a cell.
var listedNameRE = regexp.MustCompile("`([^`]*)`")

// kitNames are the exported names of the packages under internal/testkit,
// by package: pkg.Name for a function without a receiver, a type, a
// constant or a variable, and pkg.Type.Method for the exported method of
// an exported type. A String method is left out: a type that prints
// itself is no name to look up.
func kitNames(t *testing.T) map[string]bool {
	t.Helper()
	names := map[string]bool{}
	fset := token.NewFileSet()
	err := filepath.WalkDir(filepath.Join(root, kitDir), func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		pkg := f.Name.Name
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if !d.Name.IsExported() {
					continue
				}
				if d.Recv == nil {
					names[pkg+"."+d.Name.Name] = true
					continue
				}
				if recv := receiverName(d.Recv.List[0].Type); recv != "" && ast.IsExported(recv) && d.Name.Name != "String" {
					names[pkg+"."+recv+"."+d.Name.Name] = true
				}
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						if s.Name.IsExported() {
							names[pkg+"."+s.Name.Name] = true
						}
					case *ast.ValueSpec:
						for _, n := range s.Names {
							if n.IsExported() {
								names[pkg+"."+n.Name] = true
							}
						}
					}
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(names) == 0 {
		t.Fatalf("%s holds no exported name", kitDir)
	}
	return names
}

// receiverName is the type name of a method's receiver, whatever its
// pointer and its type parameters.
func receiverName(e ast.Expr) string {
	switch x := e.(type) {
	case *ast.StarExpr:
		return receiverName(x.X)
	case *ast.IndexExpr:
		return receiverName(x.X)
	case *ast.IndexListExpr:
		return receiverName(x.X)
	case *ast.Ident:
		return x.Name
	}
	return ""
}

// listedPartRE is one name inside a code span of the first column: pkg.Name
// for a function, a type, a constant or a variable, and pkg.Type.Method for
// a method, the type's type parameter dropped (testkit.Watch[T].Await is
// testkit.Watch.Await), the packages being those the kit has.
func listedPartRE(kit map[string]bool) *regexp.Regexp {
	pkgs := map[string]bool{}
	for name := range kit {
		pkgs[name[:strings.Index(name, ".")]] = true
	}
	return regexp.MustCompile(`\b(` + strings.Join(slices.Sorted(maps.Keys(pkgs)), "|") + `)\.([A-Z]\w*)(?:\[[^\]]*\])?(?:\.([A-Z]\w*))?`)
}

// listedNames are the names the kit's list gives in the first column of
// its table rows, from heading to the next heading of its level, with the
// line each stands on.
func listedNames(text string, kit map[string]bool) map[string]int {
	names := map[string]int{}
	part := listedPartRE(kit)
	in := false
	for i, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "## ") {
			in = line == kitHeading
			continue
		}
		if !in || !strings.HasPrefix(line, "|") {
			continue
		}
		cells := strings.Split(line, "|")
		if len(cells) < 3 {
			continue
		}
		for _, span := range listedNameRE.FindAllStringSubmatch(cells[1], -1) {
			for _, m := range part.FindAllStringSubmatch(span[1], -1) {
				name := m[1] + "." + m[2]
				if m[3] != "" {
					name += "." + m[3]
				}
				if _, ok := names[name]; !ok {
					names[name] = i + 1
				}
			}
		}
	}
	return names
}

// kitListFailures compares the kit's names with the list's: a row to add
// for each name the list lacks, a row to remove for each it has and the kit
// has not.
func kitListFailures(kit map[string]bool, listed map[string]int) []string {
	var out []string
	for _, name := range slices.Sorted(maps.Keys(kit)) {
		if _, ok := listed[name]; !ok {
			out = append(out, fmt.Sprintf("%s: add a row for `%s` to the table under %q in %s", kitDir, name, kitHeading, kitDoc))
		}
	}
	for _, name := range slices.Sorted(maps.Keys(listed)) {
		if !kit[name] {
			out = append(out, fmt.Sprintf("%s:%d: take `%s` out of the row at line %d, which names it: %s no longer has it", kitDoc, listed[name], name, listed[name], kitDir))
		}
	}
	return out
}

// TestKitListed holds the list of the Go tests' kit, docs/testing.md, "The
// kit", to the exported names of internal/testkit and its packages (AP
// TestHelpers v1.1, Block 2): a name the list lacks, or one it has that the
// kit has not, fails, and the failure says which row to add or remove.
func TestKitListed(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(root, kitDoc))
	if err != nil {
		t.Fatal(err)
	}
	kit := kitNames(t)
	listed := listedNames(string(b), kit)
	if len(listed) == 0 {
		t.Fatalf("%s lists no kit name under %q", kitDoc, kitHeading)
	}
	for _, f := range kitListFailures(kit, listed) {
		t.Error(f)
	}
}

// TestKitListFailures holds the comparison to a name lacking and a name gone.
func TestKitListFailures(t *testing.T) {
	text := "## Other\n\n| `testkit.Old` | x |\n\n## The kit\n\n| Call | What |\n|--|--|\n" +
		"| `testkit.Watch[T].Await(t)`, `testkit.Eventually(t)` | x |\n| `storekit.Gone` | x |\n\n## After\n\n| `testkit.Late` | x |\n"
	listed := listedNames(text, map[string]bool{"testkit.Never": true, "storekit.Gone": true})
	want := map[string]int{"testkit.Watch.Await": 9, "testkit.Eventually": 9, "storekit.Gone": 10}
	if fmt.Sprint(listed) != fmt.Sprint(want) {
		t.Fatalf("listed %v, want %v", listed, want)
	}
	got := kitListFailures(map[string]bool{"testkit.Watch.Await": true, "testkit.Eventually": true, "testkit.Never": true}, listed)
	if len(got) != 2 || !strings.Contains(got[0], "add a row for `testkit.Never`") || !strings.Contains(got[1], "take `storekit.Gone` out of the row at line 10") {
		t.Fatalf("failures %q", got)
	}
}
