// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package helpers

import (
	"fmt"
	"go/ast"
	"go/token"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// kitModule is the import path of the kit, whose Request fails the test.
const kitModule = "go.metaworx.ch/massimo/internal/testkit"

// importNames are the names a file gives its imports, by path: the alias of
// an import that has one, else the path's last element. A blank or a dot
// import has none.
func (tf *testFile) importNames() map[string]string {
	out := map[string]string{}
	for _, imp := range tf.f.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		name := p[strings.LastIndex(p, "/")+1:]
		if imp.Name != nil {
			name = imp.Name.Name
		}
		if name != "_" && name != "." {
			out[p] = name
		}
	}
	return out
}

// goroutinePkg is what the guard knows of one package's test files: the
// functions and the methods that send a request which fails the test, by
// name, and which parameters of which functions and methods are run on a
// goroutine of their own.
type goroutinePkg struct {
	funcs, methods map[string]bool
	runners        map[string][]int // by function or method name: the parameters' places
}

// funcScope is a function declaration as the guard reads it: its file, the
// names that are parameters or locals in it, and which of the locals are
// function literals that send a failing request.
type funcScope struct {
	tf      *testFile
	decl    *ast.FuncDecl
	imports map[string]string
	locals  map[string]bool
	lits    map[string]*ast.FuncLit
	failing map[string]bool // locals among lits
}

// newFuncScope reads the locals of a declaration, those of the literals in
// it among them.
func newFuncScope(tf *testFile, imports map[string]string, decl *ast.FuncDecl) *funcScope {
	s := &funcScope{tf: tf, decl: decl, imports: imports, locals: map[string]bool{}, lits: map[string]*ast.FuncLit{}, failing: map[string]bool{}}
	declare := func(e ast.Expr) {
		if id, ok := e.(*ast.Ident); ok {
			s.locals[id.Name] = true
		}
	}
	assign := func(lhs, rhs []ast.Expr) {
		for i, l := range lhs {
			id, ok := l.(*ast.Ident)
			if !ok || len(lhs) != len(rhs) {
				continue
			}
			if lit, ok := rhs[i].(*ast.FuncLit); ok {
				s.lits[id.Name] = lit
			}
		}
	}
	ast.Inspect(decl, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.Field:
			for _, id := range n.Names {
				s.locals[id.Name] = true
			}
		case *ast.AssignStmt:
			if n.Tok == token.DEFINE {
				for _, l := range n.Lhs {
					declare(l)
				}
			}
			assign(n.Lhs, n.Rhs)
		case *ast.ValueSpec:
			var names []ast.Expr
			for _, id := range n.Names {
				declare(id)
				names = append(names, id)
			}
			assign(names, n.Values)
		case *ast.RangeStmt:
			if n.Tok == token.DEFINE {
				declare(n.Key)
				declare(n.Value)
			}
		}
		return true
	})
	return s
}

// failingName is the name a call or a function value has where it sends a
// request that fails the test, "" where it does not: testkit.Request, a
// function of the package or a local literal by its bare name, or a method
// by the name after its receiver. A name that is a parameter or a local is
// no function of the package.
func (s *funcScope) failingName(p *goroutinePkg, fun ast.Expr) string {
	switch f := fun.(type) {
	case *ast.Ident:
		switch {
		case s.locals[f.Name]:
			if s.failing[f.Name] {
				return f.Name
			}
		case p.funcs[f.Name]:
			return f.Name
		case f.Name == "Request" && s.tf.pkg() == kitDir+" testkit":
			return "testkit.Request"
		}
	case *ast.SelectorExpr:
		if x, ok := f.X.(*ast.Ident); ok && !s.locals[x.Name] {
			for path, name := range s.imports {
				if name != x.Name {
					continue
				}
				if path == kitModule && f.Sel.Name == "Request" {
					return "testkit.Request"
				}
				return "" // a function of another package
			}
		}
		if p.methods[f.Sel.Name] {
			return f.Sel.Name
		}
	}
	return ""
}

// sends says whether a node holds a call that fails the test.
func (s *funcScope) sends(p *goroutinePkg, node ast.Node) bool {
	found := false
	ast.Inspect(node, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok && s.failingName(p, call.Fun) != "" {
			found = true
		}
		return !found
	})
	return found
}

// elsewhere are the functions a node runs on another goroutine than its
// own: what a go statement calls, the function handed to a method Go, to
// time.AfterFunc or context.AfterFunc, and one handed to a runner of the
// package. A function is a literal, a name or a method value.
func (s *funcScope) elsewhere(p *goroutinePkg, node ast.Node) []ast.Expr {
	var out []ast.Expr
	ast.Inspect(node, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.GoStmt:
			out = append(out, n.Call.Fun)
		case *ast.CallExpr:
			name := ""
			switch f := n.Fun.(type) {
			case *ast.Ident:
				if !s.locals[f.Name] {
					name = f.Name
				}
			case *ast.SelectorExpr:
				name = f.Sel.Name
				if x, ok := f.X.(*ast.Ident); ok && name == "AfterFunc" && len(n.Args) == 2 &&
					(x.Name == s.imports["time"] || x.Name == s.imports["context"]) {
					out = append(out, n.Args[1])
				}
				if name == "Go" && len(n.Args) == 1 {
					out = append(out, n.Args[0])
				}
			}
			for _, i := range p.runners[name] {
				if i < len(n.Args) {
					out = append(out, n.Args[i])
				}
			}
		}
		return true
	})
	return out
}

// funcParams are the places of the parameters of a declaration, by name.
func funcParams(decl *ast.FuncDecl) map[string]int {
	out := map[string]int{}
	i := 0
	for _, f := range decl.Type.Params.List {
		for _, id := range f.Names {
			out[id.Name] = i
			i++
		}
		if len(f.Names) == 0 {
			i++
		}
	}
	return out
}

// goroutinePackage reads the declarations of one package's test files until
// no further function, method, local or runner is found.
func goroutinePackage(scopes []*funcScope) *goroutinePkg {
	p := &goroutinePkg{funcs: map[string]bool{}, methods: map[string]bool{}, runners: map[string][]int{}}
	for changed := true; changed; {
		changed = false
		mark := func(set map[string]bool, name string) {
			if !set[name] {
				set[name], changed = true, true
			}
		}
		for _, s := range scopes {
			for name, lit := range s.lits {
				if !s.failing[name] && s.sends(p, lit.Body) {
					mark(s.failing, name)
				}
			}
			if s.decl.Body == nil {
				continue
			}
			name := s.decl.Name.Name
			if s.sends(p, s.decl.Body) {
				if s.decl.Recv == nil {
					mark(p.funcs, name)
				} else {
					mark(p.methods, name)
				}
			}
			// a parameter called where another goroutine runs
			params := funcParams(s.decl)
			for _, fun := range s.elsewhere(p, s.decl.Body) {
				ast.Inspect(fun, func(n ast.Node) bool {
					var called ast.Expr
					switch n := n.(type) {
					case *ast.CallExpr:
						called = n.Fun
					case *ast.Ident:
						if n == fun { // go send, wg.Go(send)
							called = n
						}
					}
					if id, ok := called.(*ast.Ident); ok {
						if i, ok := params[id.Name]; ok && !slices.Contains(p.runners[name], i) {
							p.runners[name], changed = append(p.runners[name], i), true
						}
					}
					return true
				})
			}
		}
	}
	return p
}

// offTestRequest is a request that would fail the test from a goroutine
// other than the test's.
type offTestRequest struct {
	file   string
	line   int
	helper string
}

// String is the failure: the place and the helper, then what to do.
func (r offTestRequest) String() string {
	return fmt.Sprintf("%s:%d: %s runs on a goroutine other than the test's, where its t.Fatalf ends that goroutine alone "+
		"and the test goes on or hangs: send with testkit.TryRequest, tryDo or tryPostBackup "+
		"and judge the error where the test waits (%s)", r.file, r.line, r.helper, requestsWhere)
}

// offTestRequests are the requests of the files that fail the test from
// another goroutine, each place once, in the order of the files.
func offTestRequests(files []*testFile) []offTestRequest {
	var all []*funcScope
	byPkg := map[string][]*funcScope{}
	for _, tf := range files {
		imports := tf.importNames()
		for _, d := range tf.f.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok {
				s := newFuncScope(tf, imports, fn)
				all = append(all, s)
				byPkg[tf.pkg()] = append(byPkg[tf.pkg()], s)
			}
		}
	}
	pkgs := map[string]*goroutinePkg{}
	for name, scopes := range byPkg {
		pkgs[name] = goroutinePackage(scopes)
	}
	var out []offTestRequest
	seen := map[offTestRequest]bool{}
	for _, s := range all {
		if s.decl.Body == nil {
			continue
		}
		p := pkgs[s.tf.pkg()]
		report := func(at ast.Node, helper string) {
			r := offTestRequest{file: s.tf.rel, line: s.tf.fset.Position(at.Pos()).Line, helper: helper}
			if helper != "" && !seen[r] {
				seen[r] = true
				out = append(out, r)
			}
		}
		for _, fun := range s.elsewhere(p, s.decl.Body) {
			lit, ok := fun.(*ast.FuncLit)
			if !ok {
				report(fun, s.failingName(p, fun))
				continue
			}
			ast.Inspect(lit.Body, func(n ast.Node) bool {
				if call, ok := n.(*ast.CallExpr); ok {
					report(call, s.failingName(p, call.Fun))
				}
				return true
			})
		}
	}
	return out
}

// TestNoFailingRequestOffTheTest keeps a request that fails the test on the
// test's own goroutine (AP TestLeftovers v1.1, Block 1): a call of
// testkit.Request, or of a function or method of the package's tests that
// reaches it, fails where a go statement, a method Go, time.AfterFunc,
// context.AfterFunc or a runner of the package's tests runs it. There is no
// list and no comment that excuses a place; package comment, what it does
// not see.
func TestNoFailingRequestOffTheTest(t *testing.T) {
	for _, r := range offTestRequests(readRequestFiles(t)) {
		t.Error(r)
	}
}

// TestRequestsOffTheTestFind holds the guard to the places it must find and
// to those it must leave alone.
func TestRequestsOffTheTestFind(t *testing.T) {
	const head = "package p\n\nimport (\n\t\"context\"\n\t\"sync\"\n\t\"testing\"\n\t\"time\"\n\n\t\"" + kitModule + "\"\n)\n\n" +
		"func do(t *testing.T) { testkit.Request(t, \"\", \"\", \"\", \"\", \"\") }\n\n" +
		"var _ = context.Background\nvar _ sync.WaitGroup\nvar _ = time.Second\n\n"
	const atOnce = "func atOnce(n int, send func()) {\n\tgo func() { send() }()\n}\n\n"
	test := func(body string) string { return "func TestA(t *testing.T) {\n" + body + "\n}\n" }
	for _, c := range []struct {
		name string
		src  string
		want []string // the failing places, "helper: the line's text"
	}{
		{"a go literal", test("\tgo func() {\n\t\tdo(t) // a\n\t}()"), []string{"do: // a"}},
		{"a go literal that calls testkit.Request",
			test("\tgo func() {\n\t\ttestkit.Request(t, \"\", \"\", \"\", \"\", \"\") // a\n\t}()"), []string{"testkit.Request: // a"}},
		{"go helper()", test("\tgo do(t) // a"), []string{"do: // a"}},
		{"wg.Go", test("\tvar wg sync.WaitGroup\n\twg.Go(func() {\n\t\tdo(t) // a\n\t})"), []string{"do: // a"}},
		{"time.AfterFunc", test("\ttime.AfterFunc(1, func() {\n\t\tdo(t) // a\n\t})"), []string{"do: // a"}},
		{"context.AfterFunc", test("\tcontext.AfterFunc(t.Context(), func() {\n\t\tdo(t) // a\n\t})"), []string{"do: // a"}},
		{"a runner like atOnce", atOnce + test("\tatOnce(2, func() {\n\t\tdo(t) // a\n\t})"), []string{"do: // a"}},
		{"a runner handed to a runner",
			atOnce + "func twice(f func()) {\n\tatOnce(2, f)\n}\n\n" + test("\ttwice(func() {\n\t\tdo(t) // a\n\t})"), []string{"do: // a"}},
		{"a helper two calls deep",
			"func one(t *testing.T) { do(t) }\nfunc two(t *testing.T) { one(t) }\n\n" + test("\tgo two(t) // a"), []string{"two: // a"}},
		{"a method",
			"type rig struct{}\n\nfunc (rig) ask(t *testing.T) { do(t) }\n\n" + test("\tvar r rig\n\tgo func() {\n\t\tr.ask(t) // a\n\t}()"), []string{"ask: // a"}},
		{"a method of a go statement",
			"type rig struct{}\n\nfunc (rig) ask(t *testing.T) { do(t) }\n\n" + test("\tvar r rig\n\tgo r.ask(t) // a"), []string{"ask: // a"}},
		{"a local literal", test("\task := func() { do(t) }\n\tgo ask() // a"), []string{"ask: // a"}},
		{"a local literal handed to wg.Go", test("\tvar wg sync.WaitGroup\n\task := func() { do(t) }\n\twg.Go(ask) // a"), []string{"ask: // a"}},
		{"a parameter that shadows a helper",
			"func run(do func()) {\n\tgo func() { do() }()\n}\n\n" + test("\trun(func() {})"), nil},
		{"testkit.TryRequest",
			test("\tgo func() {\n\t\ttestkit.TryRequest(\"\", \"\", \"\", \"\", \"\")\n\t}()"), nil},
		{"a call on the test's own goroutine", atOnce + test("\tdo(t)\n\tatOnce(1, func() {})\n\tfunc() { do(t) }()"), nil},
		{"an argument of a go statement, evaluated on the test's goroutine",
			test("\tgo func(int) {}(func() int { do(t); return 0 }())"), nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			src := head + c.src
			tf, err := parseTestFile("p/p_test.go", []byte(src))
			if err != nil {
				t.Fatal(err)
			}
			lines := strings.Split(src, "\n")
			var got []string
			for _, r := range offTestRequests([]*testFile{tf}) {
				_, mark, _ := strings.Cut(lines[r.line-1], "//")
				got = append(got, r.helper+": //"+mark)
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("found %q, want %q", got, c.want)
			}
		})
	}
}

// TestOffTestRequestString holds a failure to what a writer needs: the file
// and the line, the helper, and what to send with instead.
func TestOffTestRequestString(t *testing.T) {
	got := offTestRequest{file: "internal/x/x_test.go", line: 12, helper: "do"}.String()
	for _, want := range []string{"internal/x/x_test.go:12: do ", "testkit.TryRequest", "tryDo", "tryPostBackup", "where the test waits"} {
		if !strings.Contains(got, want) {
			t.Errorf("failure lacks %q: %s", want, got)
		}
	}
}
