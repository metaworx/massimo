// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package helpers

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// requestsWhere is what a failure points the writer to.
const requestsWhere = "docs/testing.md, \"Which helper do I need?\""

// handMadePrefix is how the comment above a request built by hand starts,
// before the helper it skips.
const handMadePrefix = "Built by hand, not through"

// handMadeHelperRE is the helper a comment names: a function of the kit,
// qualified (testkit.Request), or a function of the package's tests, bare
// (callWith).
var handMadeHelperRE = regexp.MustCompile(`^(testkit\.)?[A-Za-z_][A-Za-z0-9_]*$`)

// requestFuncs are the functions of package net/http that build or send a
// request in one call; the fifth form, Get on a call of Client, has no
// package name.
var requestFuncs = map[string]bool{"NewRequest": true, "NewRequestWithContext": true, "Get": true, "Post": true}

// testFile is a Go test file as parsed with its comments, and its lines.
type testFile struct {
	rel   string // relative to the repository, with slashes
	fset  *token.FileSet
	f     *ast.File
	lines []string
}

// parseTestFile parses a Go file's text with its comments, which the guard
// reads as the comment above a site.
func parseTestFile(rel string, src []byte) (*testFile, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, rel, src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	return &testFile{rel: rel, fset: fset, f: f, lines: strings.Split(string(src), "\n")}, nil
}

// pkg is the package of the file as helper.pkg says it: its directory and
// its package clause, so that an external test package (p_test) is another
// package than p.
func (tf *testFile) pkg() string { return path.Dir(tf.rel) + " " + tf.f.Name.Name }

// functions are the names of the functions of a file that a comment may name:
// those without a receiver that are no test, benchmark, fuzz target or
// example, and no init and no main, as helpersOf reads them.
func (tf *testFile) functions() []string {
	var out []string
	for _, d := range tf.f.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && !isTestName(fn.Name.Name) &&
			fn.Name.Name != "init" && fn.Name.Name != "main" {
			out = append(out, fn.Name.Name)
		}
	}
	return out
}

// httpName is the name the file gives net/http: "http", the alias of an
// import that has one, "" where the file does not import it by a name (a
// blank or a dot import).
func (tf *testFile) httpName() string {
	for _, imp := range tf.f.Imports {
		if imp.Path.Value != `"net/http"` {
			continue
		}
		switch {
		case imp.Name == nil:
			return "http"
		case imp.Name.Name == "_" || imp.Name.Name == ".":
			return ""
		}
		return imp.Name.Name
	}
	return ""
}

// requestSite is a place where a request is built by hand: the line of the
// call and which of the five forms it is.
type requestSite struct {
	line int
	form string
}

// requestForm is the form a call is, "" for a call that is none: the four
// functions of net/http under the name the file gives it, or Get on a call
// of Client. A form in a string or a comment is no call, and so no site.
func requestForm(call *ast.CallExpr, httpName string) string {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	switch x := sel.X.(type) {
	case *ast.Ident:
		if httpName != "" && x.Name == httpName && requestFuncs[sel.Sel.Name] {
			return "http." + sel.Sel.Name + "("
		}
	case *ast.CallExpr:
		if inner, ok := x.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Get" && inner.Sel.Name == "Client" && len(x.Args) == 0 {
			return "<x>.Client().Get("
		}
	}
	return ""
}

// requestSites are the sites of the file, in the order of the source.
func (tf *testFile) requestSites() []requestSite {
	name := tf.httpName()
	var out []requestSite
	ast.Inspect(tf.f, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			if form := requestForm(call, name); form != "" {
				out = append(out, requestSite{line: tf.fset.Position(call.Pos()).Line, form: form})
			}
		}
		return true
	})
	return out
}

// commentAbove is the text of the comment group that ends on the line
// directly above a site and starts a line of its own, its lines joined by a
// blank, and false where there is none: a comment two lines above, one at
// the end of the site's own line and one that trails another statement
// are none.
func (tf *testFile) commentAbove(line int) (string, bool) {
	for _, g := range tf.f.Comments {
		if tf.fset.Position(g.End()).Line != line-1 {
			continue
		}
		start := tf.fset.Position(g.Pos())
		if start.Line-1 >= len(tf.lines) || start.Column-1 > len(tf.lines[start.Line-1]) ||
			strings.TrimSpace(tf.lines[start.Line-1][:start.Column-1]) != "" {
			continue
		}
		return strings.Join(strings.Fields(g.Text()), " "), true
	}
	return "", false
}

// requestHelpers are the helpers a comment may say it skips: the exported
// functions of internal/testkit, which a comment names as testkit.Name, and
// the functions without a receiver of the test files of each package, which
// a comment of a file of that package names bare.
type requestHelpers struct {
	kit   map[string]bool            // exported functions of the kit's own files
	local map[string]map[string]bool // by package: its directory, with slashes, and its package clause
}

// newRequestHelpers is the helpers the kit's functions and the test files give.
func newRequestHelpers(kit []string, files []*testFile) requestHelpers {
	h := requestHelpers{kit: map[string]bool{}, local: map[string]map[string]bool{}}
	for _, name := range kit {
		if ast.IsExported(name) {
			h.kit[name] = true
		}
	}
	for _, tf := range files {
		pkg := tf.pkg()
		if h.local[pkg] == nil {
			h.local[pkg] = map[string]bool{}
		}
		for _, name := range tf.functions() {
			h.local[pkg][name] = true
		}
	}
	return h
}

// exists says whether the helper a comment names is one there is, for a
// file of the package pkg.
func (h requestHelpers) exists(pkg, name string) bool {
	if kit, ok := strings.CutPrefix(name, "testkit."); ok {
		return h.kit[kit]
	}
	return h.local[pkg][name]
}

// commentProblem says what is wrong with the comment above the site on the
// line, "" where it is as the guard wants it: it starts with "Built by hand,
// not through ", names a helper that exists, a colon and a reason that is
// not empty. The reason may go on over the lines of the group.
func (tf *testFile) commentProblem(line int, h requestHelpers) string {
	text, ok := tf.commentAbove(line)
	if !ok {
		return "has no comment on the line directly above it"
	}
	rest, ok := strings.CutPrefix(text, handMadePrefix)
	if !ok || (rest != "" && rest[0] != ' ' && rest[0] != ':') {
		return fmt.Sprintf("has a comment above it that does not start with %q", handMadePrefix+" ")
	}
	name, reason, ok := strings.Cut(rest, ":")
	name = strings.TrimSpace(name)
	switch {
	case !ok || !handMadeHelperRE.MatchString(name):
		return "has a comment above it that names no helper before its colon"
	case !h.exists(tf.pkg(), name):
		return fmt.Sprintf("has a comment above it that names %s, which is no function of internal/testkit"+
			" (named testkit.<Name>) nor of a test file of its package (named bare)", name)
	case strings.TrimSpace(reason) == "":
		return "has a comment above it that gives no reason after the colon"
	}
	return ""
}

// handMadeRequest is a site without the comment it needs.
type handMadeRequest struct {
	file string
	line int
	form string
	why  string // what is wrong with the comment above it
}

// String is the failure: the place, the form and what is wrong, then what to
// do, with the line to write.
func (r handMadeRequest) String() string {
	return fmt.Sprintf("%s:%d: %s is a request built by hand and %s: send it through testkit.Request "+
		"(testkit.TryRequest from a goroutine other than the test's) or a helper of the package's tests on it (%s); "+
		"a request that must stay by hand has the line // Built by hand, not through <helper>: <reason> directly above it, "+
		"<helper> being the function it skips (testkit.Request, or a function of this package's tests) "+
		"and <reason> why it is skipped",
		r.file, r.line, r.form, r.why, requestsWhere)
}

// handMadeRequests are the sites of the files that lack the comment they
// need, and how many sites there are in all. The core's own files,
// internal/testkit/request*.go, are the one exception.
func handMadeRequests(files []*testFile, h requestHelpers) (found []handMadeRequest, sites int) {
	for _, tf := range files {
		if isCoreRequestFile(tf.rel) {
			continue
		}
		for _, s := range tf.requestSites() {
			sites++
			if why := tf.commentProblem(s.line, h); why != "" {
				found = append(found, handMadeRequest{file: tf.rel, line: s.line, form: s.form, why: why})
			}
		}
	}
	return found, sites
}

// isCoreRequestFile says whether a file is one of the request helper's own,
// which build the request that every other test sends through it.
func isCoreRequestFile(rel string) bool {
	ok, _ := path.Match(kitDir+"/request*.go", rel)
	return ok
}

// readRequestFiles parses every test file the guard reads.
func readRequestFiles(t *testing.T) []*testFile {
	t.Helper()
	var out []*testFile
	eachGoFile(t, isTestFile, func(rel string, src []byte) error {
		tf, err := parseTestFile(rel, src)
		out = append(out, tf)
		return err
	})
	if len(out) == 0 {
		t.Fatal("no test file found: is the test run in tools/helpers?")
	}
	return out
}

// readKitFunctions are the functions without a receiver of the kit's own
// files, those of internal/testkit and not of its packages, tests apart:
// what testkit.<Name> in a comment names.
func readKitFunctions(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(root, kitDir))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		src, err := os.ReadFile(filepath.Join(root, kitDir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		tf, err := parseTestFile(kitDir+"/"+e.Name(), src)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, tf.functions()...)
	}
	if !slices.Contains(out, "Request") {
		t.Fatal("testkit.Request not found in internal/testkit: the request helper the guard names is gone")
	}
	return out
}

// TestNoHandMadeRequests keeps a request out of a test's own hands where a
// helper of the kit sends it (AP RequestHelpers v1.0, Block 5): a call of
// http.NewRequest, http.NewRequestWithContext, http.Get, http.Post or Get on
// a call of Client, in a test file under app, cmd, internal, packaging or tools,
// fails unless the comment directly above it says, in one line or more,
// "Built by hand, not through <helper>: <reason>", with a helper that
// exists and a reason that is not empty. The guard cannot tell whether the
// reason is true, and review reads it; it does not read httptest.NewRequest,
// which builds a request for a handler, nor Get on a client of the test's
// own. A request goes through testkit.Request, or a helper that sits on it.
//
// Two limits more. The site is the line of the call, so a call that is an
// argument on a later line takes its comment inside the outer call's
// parentheses. A local variable named like the net/http import, or any
// .Client().Get( of a type that has a Client method, is reported; neither is
// in the tree.
func TestNoHandMadeRequests(t *testing.T) {
	files := readRequestFiles(t)
	h := newRequestHelpers(readKitFunctions(t), files)
	found, sites := handMadeRequests(files, h)
	for _, r := range found {
		t.Error(r)
	}
	if sites == 0 {
		t.Error("no site found: the tree has one, the request of TestS3SignatureExamples that is only signed, so the walk or the forms are broken")
	}
	t.Logf("%d test files, %d sites, %d without their comment", len(files), sites, len(found))
}

// requestFormCalls are the five forms as a test writes them, each with the
// form the guard names it by.
var requestFormCalls = []struct{ form, call string }{
	{"http.NewRequest(", `req, _ := http.NewRequest("GET", u, nil)`},
	{"http.NewRequestWithContext(", `req, _ := http.NewRequestWithContext(ctx, "GET", u, nil)`},
	{"http.Get(", `resp, _ := http.Get(u)`},
	{"http.Post(", `resp, _ := http.Post(u, "text/plain", nil)`},
	{"<x>.Client().Get(", `resp, _ := ts.Client().Get(u)`},
}

// requestFixture is a test file's text: its head, and a test with the
// comment lines and the call.
func requestFixture(comment, call string) string {
	const head = "package p\n\nimport (\n\t\"net/http\"\n\t\"net/http/httptest\"\n\t\"testing\"\n)\n\n"
	return head + "func TestA(t *testing.T) {\n\tts := httptest.NewServer(nil)\n\tu := ts.URL\n" + comment + "\t" + call + "\n}\n"
}

// lineOfText is the line of the first place text is in src.
func lineOfText(src, text string) int {
	return strings.Count(src[:strings.Index(src, text)], "\n") + 1
}

// TestHandMadeRequestsFind holds the guard to the five forms it must find
// and to the comments that make a site right: the form of the comment, a
// helper that exists and a reason, directly above. It also holds it to what
// it must leave alone and to what it cannot find.
func TestHandMadeRequestsFind(t *testing.T) {
	const ok = "\t// Built by hand, not through testkit.Request: the reason.\n"
	const none = "has no comment on the line directly above it"
	// each of the five forms, with no comment and with a correct one
	for _, f := range requestFormCalls {
		for _, c := range []struct {
			name, comment string
			want          bool
		}{
			{"no comment", "", true},
			{"a correct comment directly above", ok, false},
		} {
			t.Run(f.form+" "+c.name, func(t *testing.T) {
				src := requestFixture(c.comment, f.call)
				got := requestProblems(t, map[string]string{"p/p_test.go": src}, "p/p_test.go")
				if c.want {
					wantProblems(t, got, f.form+"@"+fmt.Sprint(lineOfText(src, f.call)), none)
				} else if len(got) != 0 {
					t.Errorf("found %v, want none", got)
				}
			})
		}
	}

	const call = `resp, _ := http.Get(u)`
	const get = "http.Get("
	for _, c := range []struct {
		name  string
		files map[string]string // by path, p/p_test.go the one read
		found string            // the form of the site that fails, "" for none
		why   string            // what is wrong with its comment
	}{
		{"a comment two lines above, with a blank line between",
			map[string]string{"p/p_test.go": requestFixture(ok+"\n", call)}, get, none},
		{"a comment two lines above, with a statement between",
			map[string]string{"p/p_test.go": requestFixture(ok+"\tt.Log(u)\n", call)}, get, none},
		{"a comment with no reason after the colon",
			map[string]string{"p/p_test.go": requestFixture("\t// Built by hand, not through testkit.Request:\n", call)}, get,
			"gives no reason after the colon"},
		{"a comment with a blank for a reason",
			map[string]string{"p/p_test.go": requestFixture("\t// Built by hand, not through testkit.Request:   \n", call)}, get,
			"gives no reason after the colon"},
		{"a comment with no colon",
			map[string]string{"p/p_test.go": requestFixture("\t// Built by hand, not through testkit.Request\n", call)}, get,
			"names no helper before its colon"},
		{"a comment that names no helper",
			map[string]string{"p/p_test.go": requestFixture("\t// Built by hand, not through: the reason.\n", call)}, get,
			"names no helper before its colon"},
		{"a comment that names something that is no identifier",
			map[string]string{"p/p_test.go": requestFixture("\t// Built by hand, not through the helper: the reason.\n", call)}, get,
			"names no helper before its colon"},
		{"a comment that names a helper of the kit that does not exist",
			map[string]string{"p/p_test.go": requestFixture("\t// Built by hand, not through testkit.NoSuchHelper: the reason.\n", call)}, get,
			"names testkit.NoSuchHelper, which is no function"},
		{"a comment that names a function of the kit that is not exported",
			map[string]string{"p/p_test.go": requestFixture("\t// Built by hand, not through testkit.send: the reason.\n", call)}, get,
			"names testkit.send, which is no function"},
		{"a comment in the old form, with no helper",
			map[string]string{"p/p_test.go": requestFixture("\t// Built by hand: the reason.\n", call)}, get,
			"does not start with"},
		{"a comment whose word after \"through\" runs on, with no space or colon",
			map[string]string{"p/p_test.go": requestFixture("\t// Built by hand, not throughout testkit.Request: the reason.\n", call)}, get,
			"does not start with"},
		{"a comment that is another's text",
			map[string]string{"p/p_test.go": requestFixture("\t// The request of the test.\n", call)}, get,
			"does not start with"},
		{"a comment with its text after another sentence",
			map[string]string{"p/p_test.go": requestFixture("\t// The request.\n\t// Built by hand, not through testkit.Request: the reason.\n", call)}, get,
			"does not start with"},
		{"a trailing comment on the site's own line",
			map[string]string{"p/p_test.go": requestFixture("", call+" // Built by hand, not through testkit.Request: the reason.")}, get, none},
		{"a comment that trails the statement above it",
			map[string]string{"p/p_test.go": requestFixture("\tt.Log(u) // Built by hand, not through testkit.Request: the reason.\n", call)}, get, none},
		{"a reason wrapped onto a second line, directly above",
			map[string]string{"p/p_test.go": requestFixture("\t// Built by hand, not through testkit.Request: the reason is long\n\t// and goes on here.\n", call)}, "", ""},
		{"a reason that starts on the second line",
			map[string]string{"p/p_test.go": requestFixture("\t// Built by hand, not through testkit.Request:\n\t// the reason, here.\n", call)}, "", ""},
		{"a block comment directly above",
			map[string]string{"p/p_test.go": requestFixture("\t/* Built by hand, not through testkit.Request: the reason. */\n", call)}, "", ""},
		{"testkit.TryRequest, which exists",
			map[string]string{"p/p_test.go": requestFixture("\t// Built by hand, not through testkit.TryRequest: the reason.\n", call)}, "", ""},
		{"a bare helper of a test file of the same package, beside it",
			map[string]string{"p/p_test.go": requestFixture("\t// Built by hand, not through callWith: the reason.\n", call) + "\nfunc callWith(t *testing.T) {}\n"}, "", ""},
		{"a bare helper of another test file of the same package",
			map[string]string{
				"p/p_test.go": requestFixture("\t// Built by hand, not through callWith: the reason.\n", call),
				"p/q_test.go": "package p\n\nfunc callWith() {}\n",
			}, "", ""},
		{"a bare helper that no test file of the package has",
			map[string]string{"p/p_test.go": requestFixture("\t// Built by hand, not through callWith: the reason.\n", call)}, get,
			"names callWith, which is no function"},
		{"a bare helper of a test file of another directory",
			map[string]string{
				"p/p_test.go": requestFixture("\t// Built by hand, not through callWith: the reason.\n", call),
				"q/q_test.go": "package q\n\nfunc callWith() {}\n",
			}, get, "names callWith, which is no function"},
		{"a bare helper that is a method",
			map[string]string{"p/p_test.go": requestFixture("\t// Built by hand, not through callWith: the reason.\n", call) + "\nfunc (r R) callWith() {}\n"}, get,
			"names callWith, which is no function"},
		{"a bare helper of the external test package, for a site in the package",
			map[string]string{
				"p/p_test.go": requestFixture("\t// Built by hand, not through callWith: the reason.\n", call),
				"p/q_test.go": "package p_test\n\nfunc callWith() {}\n",
			}, get, "names callWith, which is no function"},
		{"a bare helper of the package, for a site in the external test package",
			map[string]string{
				"p/p_test.go": strings.Replace(requestFixture("\t// Built by hand, not through callWith: the reason.\n", call), "package p\n", "package p_test\n", 1),
				"p/q_test.go": "package p\n\nfunc callWith() {}\n",
			}, get, "names callWith, which is no function"},
		{"a bare helper of the external test package, for a site in the same package",
			map[string]string{
				"p/p_test.go": strings.Replace(requestFixture("\t// Built by hand, not through callWith: the reason.\n", call), "package p\n", "package p_test\n", 1),
				"p/q_test.go": "package p_test\n\nfunc callWith() {}\n",
			}, "", ""},
		{"a bare name that is a test function",
			map[string]string{"p/p_test.go": requestFixture("\t// Built by hand, not through TestA: the reason.\n", call)}, get,
			"names TestA, which is no function"},
		{"a bare name that is TestMain",
			map[string]string{"p/p_test.go": requestFixture("\t// Built by hand, not through TestMain: the reason.\n", call) + "\nfunc TestMain(m *testing.M) {}\n"}, get,
			"names TestMain, which is no function"},
		{"a bare name that is a benchmark",
			map[string]string{"p/p_test.go": requestFixture("\t// Built by hand, not through BenchmarkA: the reason.\n", call) + "\nfunc BenchmarkA(b *testing.B) {}\n"}, get,
			"names BenchmarkA, which is no function"},
		{"a bare name that is init",
			map[string]string{"p/p_test.go": requestFixture("\t// Built by hand, not through init: the reason.\n", call) + "\nfunc init() {}\n"}, get,
			"names init, which is no function"},
		{"a bare name that is main",
			map[string]string{"p/p_test.go": requestFixture("\t// Built by hand, not through main: the reason.\n", call) + "\nfunc main() {}\n"}, get,
			"names main, which is no function"},
		{"a bare name that only starts like a test function",
			map[string]string{"p/p_test.go": requestFixture("\t// Built by hand, not through Testing: the reason.\n", call) + "\nfunc Testing() {}\n"}, "", ""},
		{"a bare name of the kit's function, which must be qualified",
			map[string]string{"p/p_test.go": requestFixture("\t// Built by hand, not through Request: the reason.\n", call)}, get,
			"names Request, which is no function"},
		{"a qualified name of a function of the package's tests, which is no kit's",
			map[string]string{"p/p_test.go": requestFixture("\t// Built by hand, not through testkit.callWith: the reason.\n", call) + "\nfunc callWith() {}\n"}, get,
			"names testkit.callWith, which is no function"},
		{"a call over several lines, its comment above the first",
			map[string]string{"p/p_test.go": requestFixture(ok, "resp, _ := http.Get(\n\t\tu)")}, "", ""},
		{"a form in a string",
			map[string]string{"p/p_test.go": requestFixture("", `s := "http.Get(u) and ts.Client().Get(u)"; _ = s`)}, "", ""},
		{"a form in a raw string",
			map[string]string{"p/p_test.go": requestFixture("", "s := `http.NewRequest(\"GET\", u, nil)`; _ = s")}, "", ""},
		{"a form in a comment",
			map[string]string{"p/p_test.go": requestFixture("\t// http.Get(u) is what the helper does.\n", "t.Log(u)")}, "", ""},
		{"httptest.NewRequest, which builds a request for a handler and is no form (the limit)",
			map[string]string{"p/p_test.go": requestFixture("", `req := httptest.NewRequest("GET", u, nil); _ = req`)}, "", ""},
		{"a request built another way: a url.URL and a Do (the limit)",
			map[string]string{"p/p_test.go": requestFixture("", `resp, _ := http.DefaultClient.Do(&http.Request{Method: "GET"})`)}, "", ""},
		{"Get on a client of the test's own, which the guard cannot find (the limit)",
			map[string]string{"p/p_test.go": requestFixture("", `client := &http.Client{}; resp, _ := client.Get(u)`)}, "", ""},
		{"Get on the test server's client kept in a variable (the limit)",
			map[string]string{"p/p_test.go": requestFixture("", `c := ts.Client(); resp, _ := c.Get(u)`)}, "", ""},
		{"Get on a call of Client that takes an argument, which is no Client of a test server",
			map[string]string{"p/p_test.go": requestFixture("", `resp, _ := x.Client(u).Get(u)`)}, "", ""},
		{"Client called bare, with no receiver",
			map[string]string{"p/p_test.go": requestFixture("", `resp, _ := Client().Get(u)`)}, "", ""},
		{"an alias of net/http, with a form",
			map[string]string{"p/p_test.go": strings.Replace(requestFixture("", `resp, _ := h.Get(u)`), "\t\"net/http\"\n", "\th \"net/http\"\n", 1)}, get, none},
		{"an alias of net/http, with the form under the name http, which is not the package",
			map[string]string{"p/p_test.go": strings.Replace(requestFixture("", call), "\t\"net/http\"\n", "\th \"net/http\"\n", 1)}, "", ""},
		{"a file that does not import net/http, with http.Get",
			map[string]string{"p/p_test.go": strings.Replace(requestFixture("", call), "\t\"net/http\"\n", "", 1)}, "", ""},
		{"a file that does not import net/http, with Get on a call of Client",
			map[string]string{"p/p_test.go": strings.Replace(requestFixture("", `resp, _ := ts.Client().Get(u)`), "\t\"net/http\"\n", "", 1)}, "<x>.Client().Get(", none},
		{"a file that blank-imports net/http",
			map[string]string{"p/p_test.go": strings.Replace(requestFixture("", call), "\t\"net/http\"\n", "\t_ \"net/http\"\n", 1)}, "", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := requestProblems(t, c.files, "p/p_test.go")
			if c.found == "" {
				if len(got) != 0 {
					t.Errorf("found %v, want none", got)
				}
				return
			}
			wantProblems(t, got, c.found+"@"+fmt.Sprint(lineOfText(c.files["p/p_test.go"], "resp, _ :=")), c.why)
		})
	}
}

// requestProblems are the sites of one file of the fixtures that lack their
// comment, the kit having Request and TryRequest, as "form@line: why".
func requestProblems(t *testing.T, files map[string]string, read string) []string {
	t.Helper()
	var parsed []*testFile
	var target *testFile
	for rel, src := range files {
		tf, err := parseTestFile(rel, []byte(src))
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		parsed = append(parsed, tf)
		if rel == read {
			target = tf
		}
	}
	found, _ := handMadeRequests([]*testFile{target}, newRequestHelpers([]string{"Request", "TryRequest", "send"}, parsed))
	var out []string
	for _, r := range found {
		out = append(out, fmt.Sprintf("%s@%d: %s", r.form, r.line, r.why))
	}
	return out
}

// wantProblems checks that the problems are one, at the place named as
// "form@line", and that it says why.
func wantProblems(t *testing.T, got []string, at, why string) {
	t.Helper()
	if len(got) != 1 || !strings.HasPrefix(got[0], at+": ") || !strings.Contains(got[0], why) {
		t.Errorf("found %q, want one at %s with %q", got, at, why)
	}
}

// TestHandMadeRequestsTwo holds the guard to each site by itself: of two
// sites, the one without its comment is found, and the other is not.
func TestHandMadeRequestsTwo(t *testing.T) {
	src := "package p\n\nimport \"net/http\"\n\nfunc a() {\n" +
		"\t// Built by hand, not through testkit.Request: the reason.\n\thttp.Get(\"u\")\n" +
		"\thttp.Post(\"u\", \"\", nil)\n" +
		"\t// Built by hand, not through testkit.TryRequest: the reason.\n\thttp.Get(\"u\")\n}\n"
	got := requestProblems(t, map[string]string{"p/p_test.go": src}, "p/p_test.go")
	if len(got) != 1 || !strings.HasPrefix(got[0], "http.Post(@8: ") {
		t.Errorf("found %q, want the one http.Post( at line 8", got)
	}
}

// TestHandMadeRequestsSkipsTheCore holds the exception to the core's own
// files, internal/testkit/request*.go, and to no other file.
func TestHandMadeRequestsSkipsTheCore(t *testing.T) {
	src := "package testkit\n\nimport \"net/http\"\n\nfunc a() { http.Get(\"u\") }\n"
	for rel, want := range map[string]int{
		"internal/testkit/request_test.go":     0,
		"internal/testkit/request_extra.go":    0,
		"internal/testkit/other_test.go":       1,
		"internal/testkit/sub/request_test.go": 1,
		"internal/server/request_test.go":      1,
	} {
		tf, err := parseTestFile(rel, []byte(src))
		if err != nil {
			t.Fatal(err)
		}
		found, _ := handMadeRequests([]*testFile{tf}, newRequestHelpers(nil, nil))
		if len(found) != want {
			t.Errorf("%s: found %d, want %d", rel, len(found), want)
		}
	}
}

// TestHandMadeRequestString holds a failure to what a writer needs: the file
// and the line, the form, what is wrong, the core by its name, the page that
// helps and the line to write.
func TestHandMadeRequestString(t *testing.T) {
	got := handMadeRequest{file: "internal/x/x_test.go", line: 12, form: "http.Get(", why: "has no comment on the line directly above it"}.String()
	for _, want := range []string{
		"internal/x/x_test.go:12: http.Get( is a request built by hand and has no comment on the line directly above it",
		"testkit.Request", "testkit.TryRequest", "docs/testing.md, \"Which helper do I need?\"",
		"// Built by hand, not through <helper>: <reason>",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("failure lacks %q: %s", want, got)
		}
	}
}
