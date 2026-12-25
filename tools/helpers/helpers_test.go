// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package helpers

import (
	"bufio"
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

// root is the repository's top directory, relative to this package.
const root = "../.."

// where is what a failure points the writer to.
const where = "docs/testing.md, \"The authors' rule\" and \"The kit\""

// minStatements is the number of statements, nested ones too, from which
// a body is a copy: a body of one is a return or a call that every package
// writes.
const minStatements = 2

// kitDir is the directory of the Go tests' kit.
const kitDir = "internal/testkit"

// allowedLineRE is a line of allowed.txt: two functions, each a file and a
// name (file.go:name), and the reason.
var allowedLineRE = regexp.MustCompile(`^(\S+\.go:\w+)\s+(\S+\.go:\w+)\s+(\S.*)$`)

// helper is a function without a receiver that is no test, a benchmark, a
// fuzz target or an example, as written in a test file or the kit.
type helper struct {
	name string
	file string // relative to the repository, with slashes
	pkg  string // its directory and its package clause
	body string // normalised: no comments, printed, blanks collapsed
	sig  string // its parameter and result types, qualifiers dropped, *testing.T as testing.TB
	size int    // statements, those within others too
	kit  bool   // a non-test file of internal/testkit
}

func (h helper) id() string { return h.file + ":" + h.name }

// pair is two helpers that are a copy, or a test helper and the kit's
// function of its name, in the order of their ids.
type pair struct {
	a, b helper
	why  string // "copy" or "kit name"
}

func (p pair) key() string { return pairKey(p.a.id(), p.b.id()) }

// pairKey is a pair as allowed.txt names it, the one that sorts first
// before the other.
func pairKey(a, b string) string {
	if a > b {
		a, b = b, a
	}
	return a + " " + b
}

// isTestName is whether a function is a test, a benchmark, a fuzz target
// or an example, as `go test` runs it.
func isTestName(name string) bool {
	for _, p := range []string{"Test", "Benchmark", "Fuzz", "Example"} {
		if rest, ok := strings.CutPrefix(name, p); ok {
			r, _ := utf8.DecodeRuneInString(rest)
			if rest == "" || !unicode.IsLower(r) {
				return true
			}
		}
	}
	return false
}

// folded is a name with its first letter in lower case, so that a test
// helper and a kit's function of one name compare equal.
func folded(name string) string {
	r, n := utf8.DecodeRuneInString(name)
	return string(unicode.ToLower(r)) + name[n:]
}

// statements counts the statements of a body, those within others too.
func statements(body *ast.BlockStmt) int {
	n := 0
	ast.Inspect(body, func(x ast.Node) bool {
		if _, ok := x.(ast.Stmt); ok {
			if _, block := x.(*ast.BlockStmt); !block {
				n++
			}
		}
		return true
	})
	return n
}

var (
	testingTRE  = regexp.MustCompile(`\*testing\.T\b`)
	qualifierRE = regexp.MustCompile(`\b[a-z]\w*\.`)
)

// signature is a function's parameter and result types, each as often as
// it is named, without the names, the package qualifiers dropped and
// *testing.T read as testing.TB: two functions of one signature can serve
// one another's callers.
func signature(fset *token.FileSet, ft *ast.FuncType) (string, error) {
	var parts []string
	for _, list := range []*ast.FieldList{ft.Params, ft.Results} {
		var ts []string
		if list != nil {
			for _, f := range list.List {
				var buf bytes.Buffer
				if err := printer.Fprint(&buf, fset, f.Type); err != nil {
					return "", err
				}
				typ := qualifierRE.ReplaceAllString(testingTRE.ReplaceAllString(buf.String(), "testing.TB"), "")
				for range max(1, len(f.Names)) {
					ts = append(ts, typ)
				}
			}
		}
		parts = append(parts, strings.Join(ts, ","))
	}
	return strings.Join(parts, ")("), nil
}

// helpersOf are the helpers of a Go file's text: its functions without a
// receiver, without a body's comments (the file is parsed without them),
// with the body printed and its blanks collapsed.
func helpersOf(file string, src []byte, kit bool) ([]helper, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, src, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	var out []helper
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || fn.Body == nil || isTestName(fn.Name.Name) || fn.Name.Name == "init" || fn.Name.Name == "main" {
			continue
		}
		var buf bytes.Buffer
		if err := printer.Fprint(&buf, fset, fn.Body); err != nil {
			return nil, err
		}
		sig, err := signature(fset, fn.Type)
		if err != nil {
			return nil, err
		}
		out = append(out, helper{
			sig: sig, name: fn.Name.Name, file: file, pkg: filepath.ToSlash(filepath.Dir(file)) + " " + f.Name.Name,
			body: strings.Join(strings.Fields(buf.String()), " "), size: statements(fn.Body), kit: kit,
		})
	}
	return out, nil
}

// sourceDirs are the directories whose test files are read.
var sourceDirs = []string{"app", "cmd", "internal", "packaging", "tools"}

// skippedDir is a directory that holds no code of the project's own: test
// data, vendored code and generated bundles.
func skippedDir(name string) bool {
	return name == "testdata" || name == "vendor" || name == "node_modules" || strings.HasPrefix(name, ".")
}

// isTestFile says whether a path, relative to the repository and with
// slashes, is a Go test file.
func isTestFile(rel string) bool { return strings.HasSuffix(rel, "_test.go") }

// isKitFile says whether a path is a non-test Go file of the kit.
func isKitFile(rel string) bool {
	return strings.HasPrefix(rel, kitDir+"/") && strings.HasSuffix(rel, ".go") && !isTestFile(rel)
}

// Every test file of this module lies under a directory of sourceDirs, so
// that no package's tests go unread by the checks of this package.
// GUIDELINES holds the shared rules and working notes, no code of the
// module's.
func TestSourceDirsHoldEveryTestFile(t *testing.T) {
	t.Parallel()
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if rel == "." {
				return nil
			}
			if skippedDir(d.Name()) || rel == "GUIDELINES" {
				return filepath.SkipDir
			}
			if _, err := os.Stat(filepath.Join(path, "go.mod")); err == nil {
				return filepath.SkipDir
			}
			return nil
		}
		if isTestFile(rel) && !slices.ContainsFunc(sourceDirs, func(dir string) bool { return strings.HasPrefix(rel, dir+"/") }) {
			t.Errorf("%s: no directory of sourceDirs holds it, so the checks of %s do not read it", rel, "tools/helpers")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// eachGoFile calls visit for every file under app, cmd, internal, packaging
// and tools that keep takes, every build tag: the path relative to the
// repository, with slashes, and the text; the first error visit returns
// fails the test. A directory that holds no code of the project's own
// (skippedDir) and one of another module (tools/uibundle, tools/actionlint)
// is skipped. It is the one walk of the guards of this package, which read
// the files as text and parse them as each needs.
func eachGoFile(t *testing.T, keep func(rel string) bool, visit func(rel string, src []byte) error) {
	t.Helper()
	for _, dir := range sourceDirs {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if skippedDir(d.Name()) {
					return filepath.SkipDir
				}
				// a module of its own (tools/uibundle, tools/actionlint) is not this one's
				if _, err := os.Stat(filepath.Join(path, "go.mod")); err == nil {
					return filepath.SkipDir
				}
				return nil
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			rel = filepath.ToSlash(rel)
			if !keep(rel) {
				return nil
			}
			src, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			return visit(rel, src)
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

// readHelpers reads every helper there is: the functions of every test
// file under sourceDirs, every build tag (read as text, as
// testkit.ParallelOrListed does), and of every non-test file of the kit.
func readHelpers(t *testing.T) []helper {
	t.Helper()
	var out []helper
	eachGoFile(t, func(rel string) bool { return isTestFile(rel) || isKitFile(rel) }, func(rel string, src []byte) error {
		hs, err := helpersOf(rel, src, isKitFile(rel))
		out = append(out, hs...)
		return err
	})
	if len(out) == 0 {
		t.Fatal("no helper found: is the test run in tools/helpers?")
	}
	return out
}

// findPairs are the copies, and the helpers that take a kit's name.
//
// A copy is two helpers of two different packages (a directory and a
// package clause: an external test package is another) whose bodies are
// the same, of minStatements statements or more, the kit's among them.
// A kit name is a helper of a test file whose name, first letter folded,
// is that of an exported function of the kit, in any of its packages, with
// the same parameter and result types (qualifiers dropped, *testing.T as
// testing.TB); the pair is the helper and the kit's function.
func findPairs(hs []helper) []pair {
	var out []pair
	byBody := map[string][]helper{}
	for _, h := range hs {
		if h.size >= minStatements {
			byBody[h.body] = append(byBody[h.body], h)
		}
	}
	for _, group := range byBody {
		for i, a := range group {
			for _, b := range group[i+1:] {
				if a.pkg == b.pkg {
					continue
				}
				first, second := a, b
				if first.id() > second.id() {
					first, second = second, first
				}
				out = append(out, pair{a: first, b: second, why: "copy"})
			}
		}
	}
	kitNames := map[string][]helper{}
	for _, h := range hs {
		if h.kit && ast.IsExported(h.name) {
			kitNames[folded(h.name)] = append(kitNames[folded(h.name)], h)
		}
	}
	for _, h := range hs {
		if h.kit {
			continue
		}
		for _, k := range kitNames[folded(h.name)] {
			if k.sig != h.sig {
				continue
			}
			a, b := h, k
			if a.id() > b.id() {
				a, b = b, a
			}
			out = append(out, pair{a: a, b: b, why: "kit name"})
		}
	}
	slices.SortFunc(out, func(x, y pair) int { return strings.Compare(x.why+x.key(), y.why+y.key()) })
	return slices.CompactFunc(out, func(x, y pair) bool { return x.why == y.why && x.key() == y.key() })
}

// readAllowed reads allowed.txt: a pair a line, in either order, # a
// comment; the pair's key and its reason.
func readAllowed(t *testing.T) map[string]string {
	t.Helper()
	b, err := os.ReadFile("allowed.txt")
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	sc := bufio.NewScanner(bytes.NewReader(b))
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		m := allowedLineRE.FindStringSubmatch(line)
		if m == nil {
			t.Fatalf("allowed.txt:%d: want a function (file.go:name), another and the reason", n)
		}
		k := pairKey(m[1], m[2])
		if _, dup := out[k]; dup {
			t.Fatalf("allowed.txt:%d: %s listed twice", n, k)
		}
		out[k] = m[3]
	}
	return out
}

// kitOf is the name of the kit's function in a copy, "" for a copy
// between two test files.
func kitOf(p pair) string {
	switch {
	case p.a.kit:
		return p.a.name
	case p.b.kit:
		return p.b.name
	}
	return ""
}

// problems compares the pairs found with the list: a pair the list lacks
// is a helper to be made one, and an entry no pair needs is one to be
// taken out.
func problems(found []pair, allowed map[string]string) []string {
	var out []string
	need := map[string]bool{}
	for _, p := range found {
		need[p.key()] = true
		if _, ok := allowed[p.key()]; ok {
			continue
		}
		switch p.why {
		case "copy":
			advice := "extend the helper that exists, or move it to internal/testkit under a name of its own, rather than copy it"
			if k := kitOf(p); k != "" {
				advice = "use the kit's " + k
			}
			out = append(out, fmt.Sprintf("%s: %s is a copy of %s of %s: the same body of %d statements in two packages: "+
				"%s; a pair that stays takes a line with its reason in tools/helpers/allowed.txt (%s)",
				p.b.file, p.b.name, p.a.name, p.a.file, p.a.size, advice, where))
		default:
			test, kit := p.a, p.b
			if test.kit {
				test, kit = kit, test
			}
			out = append(out, fmt.Sprintf("%s: %s takes the name of %s of %s, a function of the kit: "+
				"use the kit's, or give the helper a name of its own that says how it differs; "+
				"a pair that stays takes a line with its reason in tools/helpers/allowed.txt (%s)",
				test.file, test.name, kit.name, kit.file, where))
		}
	}
	for _, k := range slices.Sorted(maps.Keys(allowed)) {
		if !need[k] {
			out = append(out, fmt.Sprintf("tools/helpers/allowed.txt: %q is needed by no pair any longer: take its line out in this commit, "+
				"so that the list does not hold what is gone (%s)", k, where))
		}
	}
	slices.Sort(out)
	return out
}

// No test file of cmd, internal and tools copies a helper of another
// package, and none takes the name of a function of the kit, but the pairs
// allowed.txt holds with a reason; a line falls with the commit that
// removes its pair.
func TestNoCopiedHelpers(t *testing.T) {
	hs := readHelpers(t)
	found := findPairs(hs)
	allowed := readAllowed(t)
	for _, p := range problems(found, allowed) {
		t.Error(p)
	}
	t.Logf("%d helpers, %d pairs, %d allowed", len(hs), len(found), len(allowed))
}

const sample = `package x

import "testing"

// copied is the same everywhere.
func copied(t *testing.T, s string) []string {
	t.Helper()
	// comment
	var out []string
	for _, l := range strings.Split(s, "\n") {
		out = append(out, l)
	}
	return out
}

func TestSomething(t *testing.T) {}
func BenchmarkX(b *testing.B)    {}
func ExampleX()                  {}
func Testing()                   {}
func (r R) method()              {}
func short() error               { return nil }
`

// The helpers of a file are its functions without a receiver, but the
// tests, the benchmarks, the fuzz targets and the examples; a comment and
// a blank make no difference to a body.
func TestHelpersOf(t *testing.T) {
	hs, err := helpersOf("internal/x/x_test.go", []byte(sample), false)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, h := range hs {
		names = append(names, fmt.Sprintf("%s/%d", h.name, h.size))
	}
	if want := []string{"copied/5", "Testing/0", "short/1"}; !slices.Equal(names, want) {
		t.Errorf("helpers %q, want %q", names, want)
	}
	other, err := helpersOf("internal/y/y_test.go", []byte(strings.ReplaceAll(strings.ReplaceAll(sample, "// comment\n", ""), "\tvar out", "\n\n\tvar   out")), false)
	if err != nil {
		t.Fatal(err)
	}
	if other[0].body != hs[0].body {
		t.Errorf("bodies differ:\n%s\n%s", hs[0].body, other[0].body)
	}
}

// A copy is in two packages; the kit's name, in any case of its first
// letter; a short body is no copy; a pair listed is let through, and a
// line no pair needs is to go.
func TestFindPairs(t *testing.T) {
	long := "{ a := 1; b := 2; c := 3; return a + b + c }"
	hs := []helper{
		{name: "one", file: "internal/a/a_test.go", pkg: "internal/a a", body: long, size: 4},
		{name: "two", file: "internal/b/b_test.go", pkg: "internal/b b", body: long, size: 4},
		{name: "twin", file: "internal/a/c_test.go", pkg: "internal/a a", body: long, size: 4},
		{name: "ext", file: "internal/a/d_test.go", pkg: "internal/a a_test", body: long, size: 4},
		{name: "tiny", file: "internal/a/e_test.go", pkg: "internal/a a", body: "{ return nil }", size: 1},
		{name: "tiny", file: "internal/b/e_test.go", pkg: "internal/b b", body: "{ return nil }", size: 1},
		{name: "waitUntil", file: "internal/b/f_test.go", pkg: "internal/b b", body: "{ f() }", size: 1},
		{name: "WaitUntil", file: "internal/testkit/waits/w.go", pkg: "internal/testkit/waits waits", body: "{ g() }", size: 1, kit: true},
	}
	var got []string
	for _, p := range findPairs(hs) {
		got = append(got, p.why+": "+p.key())
	}
	want := []string{
		"copy: internal/a/a_test.go:one internal/a/d_test.go:ext",
		"copy: internal/a/a_test.go:one internal/b/b_test.go:two",
		"copy: internal/a/c_test.go:twin internal/a/d_test.go:ext",
		"copy: internal/a/c_test.go:twin internal/b/b_test.go:two",
		"copy: internal/a/d_test.go:ext internal/b/b_test.go:two",
		"kit name: internal/b/f_test.go:waitUntil internal/testkit/waits/w.go:WaitUntil",
	}
	if !slices.Equal(got, want) {
		t.Errorf("pairs:\n%q\nwant:\n%q", got, want)
	}
	found := findPairs(hs)
	allowed := map[string]string{found[0].key(): "why", pairKey("x.go:a", "y.go:b"): "gone"}
	pr := problems(found, allowed)
	if len(pr) != 6 || !strings.Contains(pr[0], "is a copy of") || !strings.Contains(pr[4], "takes the name of") ||
		!strings.Contains(pr[5], "is needed by no pair any longer") {
		t.Errorf("problems: %q", pr)
	}
}
