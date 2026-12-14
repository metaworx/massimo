// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package helpers

import (
	"bufio"
	"bytes"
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

// refusedListFile is the list of the places that may still make a dead
// address from a listener closed.
const refusedListFile = "refused.txt"

// refusedWhere is what a failure points the writer to.
const refusedWhere = "docs/testing.md, \"Ports\" and \"The kit\""

// refusedLineRE is a line of refused.txt: a function (file.go:name) and
// the reason.
var refusedLineRE = regexp.MustCompile(`^(\S+\.go:\w+)\s+(\S.*)$`)

// listenerMakers are the calls that return a TCP listener or a test
// server on a port the system chose, as a test file names them. A UDP
// socket is none: a closed one answers no dial with a refusal.
var listenerMakers = map[string]bool{
	"net.Listen": true, "net.ListenTCP": true, "testkit.Listen": true,
	"httptest.NewServer": true, "httptest.NewTLSServer": true,
}

// addressReads are the selectors of a listener or a test server that read
// the address it holds: the listener's Addr, the server's URL and its
// Listener's.
var addressReads = map[string]bool{"Addr": true, "URL": true, "Listener": true}

// deadAddress is a place where a listener or a test server is opened, its
// address read, and the listener closed, the address used after: the dead
// address of a test, which another program's listener can take once the
// port is free.
type deadAddress struct {
	file string // relative to the repository, with slashes
	fn   string // the function the close stands in
	line int    // of the close
	name string // the listener's variable
}

func (d deadAddress) id() string { return d.file + ":" + d.fn }

// calledName is "pkg.Func" for a call of a function of a package, "" for
// any other expression.
func calledName(e ast.Expr) string {
	c, ok := e.(*ast.CallExpr)
	if !ok {
		return ""
	}
	s, ok := c.Fun.(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	id, ok := s.X.(*ast.Ident)
	if !ok {
		return ""
	}
	return id.Name + "." + s.Sel.Name
}

// uses calls f for each identifier within n, with the selector it is the
// receiver of ("" for none): x.Addr gives (x, "Addr"), a bare x (x, "").
func uses(n ast.Node, f func(id *ast.Ident, sel string)) {
	ast.Inspect(n, func(x ast.Node) bool {
		switch x := x.(type) {
		case *ast.SelectorExpr:
			if id, ok := x.X.(*ast.Ident); ok {
				f(id, x.Sel.Name)
			} else {
				uses(x.X, f)
			}
			return false
		case *ast.Ident:
			f(x, "")
		}
		return true
	})
}

// opens reports the variable a statement makes of a listener or a test
// server (listenerMakers), "" for any other statement.
func opens(s ast.Stmt) string {
	a, ok := s.(*ast.AssignStmt)
	if !ok || len(a.Rhs) != 1 || len(a.Lhs) == 0 || !listenerMakers[calledName(a.Rhs[0])] {
		return ""
	}
	if id, ok := a.Lhs[0].(*ast.Ident); ok && id.Name != "_" {
		return id.Name
	}
	return ""
}

// closes reports whether a statement is the call name.Close() as a
// statement of its own: a deferred close, or one in a cleanup, is no
// close of a port that the test goes on to use.
func closes(s ast.Stmt, name string) bool {
	e, ok := s.(*ast.ExprStmt)
	if !ok {
		return false
	}
	c, ok := e.X.(*ast.CallExpr)
	if !ok || len(c.Args) != 0 {
		return false
	}
	sel, ok := c.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Close" {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	return ok && id.Name == name
}

// addressCalls are the calls that turn a listener's address into another
// form, and no others: a call of any other name in a statement that reads
// the address is a use of it (a dial, a client).
var addressCalls = map[string]bool{
	"Addr": true, "String": true, "Port": true, "SplitHostPort": true, "JoinHostPort": true, "Itoa": true, "Sprintf": true,
}

// onlyAddressCalls reports whether every call within n is one of
// addressCalls.
func onlyAddressCalls(n ast.Node) bool {
	pure := true
	ast.Inspect(n, func(x ast.Node) bool {
		if c, ok := x.(*ast.CallExpr); ok {
			name := ""
			switch f := c.Fun.(type) {
			case *ast.SelectorExpr:
				name = f.Sel.Name
			case *ast.Ident:
				name = f.Name
			}
			pure = pure && addressCalls[name]
		}
		return pure
	})
	return pure
}

// deadAddressIn is the dead address a block makes of the listener its
// first statement opens, or false. Between the open and the close the
// listener is used for its address alone, read into variables that nothing
// else uses (a listener that is served, accepted from or dialled has had a
// use, and what follows is no dead address), and after the close, to the
// end of the function, the address is read again or one of those
// variables is used.
func deadAddressIn(fset *token.FileSet, stmts []ast.Stmt, fn *ast.FuncDecl) (deadAddress, bool) {
	name := opens(stmts[0])
	if name == "" {
		return deadAddress{}, false
	}
	held := map[string]bool{} // the variables the address was read into
	for _, s := range stmts[1:] {
		if closes(s, name) {
			return deadAddressAfter(fset, s, name, held, fn)
		}
		reads, other := 0, 0
		uses(s, func(id *ast.Ident, sel string) {
			switch {
			case id.Name == name && addressReads[sel]:
				reads++
			case id.Name == name, held[id.Name]:
				other++
			}
		})
		if other > 0 {
			return deadAddress{}, false // the listener or its address is used: no dead one
		}
		if reads == 0 {
			continue
		}
		// a statement that reads the address is the address's own
		// conversion into variables, or a use of it
		a, ok := s.(*ast.AssignStmt)
		if !ok || !onlyAddressCalls(a) {
			return deadAddress{}, false
		}
		for _, l := range a.Lhs {
			if id, ok := l.(*ast.Ident); ok && id.Name != "_" {
				held[id.Name] = true
			}
		}
	}
	return deadAddress{}, false
}

// deadAddressAfter says whether the function reads the address of name
// again, or uses a variable it was read into, after its close.
func deadAddressAfter(fset *token.FileSet, closeStmt ast.Stmt, name string, held map[string]bool, fn *ast.FuncDecl) (deadAddress, bool) {
	found := false
	after := closeStmt.End()
	uses(fn.Body, func(id *ast.Ident, sel string) {
		if id.Pos() <= after {
			return
		}
		if (id.Name == name && addressReads[sel]) || held[id.Name] {
			found = true
		}
	})
	if !found {
		return deadAddress{}, false
	}
	return deadAddress{fn: fn.Name.Name, line: fset.Position(closeStmt.Pos()).Line, name: name}, true
}

// deadAddressesIn are the dead addresses of a Go file's text: each block
// of a function (of a statement list of a case, too) is read for a
// listener opened and closed with its address used after.
func deadAddressesIn(file string, src []byte) ([]deadAddress, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, src, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	var out []deadAddress
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		scan := func(stmts []ast.Stmt) {
			for i := range stmts {
				if d, ok := deadAddressIn(fset, stmts[i:], fn); ok {
					d.file = file
					out = append(out, d)
				}
			}
		}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.BlockStmt:
				scan(n.List)
			case *ast.CaseClause:
				scan(n.Body)
			case *ast.CommClause:
				scan(n.Body)
			}
			return true
		})
	}
	return out, nil
}

// readDeadAddresses reads every test file under cmd, internal, packaging
// and tools (every build tag; a directory of another module or of no
// code of the project's own is skipped, as readHelpers skips it) for the
// dead addresses it makes.
func readDeadAddresses(t *testing.T) []deadAddress {
	t.Helper()
	var out []deadAddress
	for _, dir := range sourceDirs {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if skippedDir(d.Name()) {
					return filepath.SkipDir
				}
				if _, err := os.Stat(filepath.Join(path, "go.mod")); err == nil {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(path, "_test.go") {
				return nil
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			src, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			ds, err := deadAddressesIn(filepath.ToSlash(rel), src)
			out = append(out, ds...)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return out
}

// readRefusedList reads refused.txt: a function (file.go:name) and the
// reason a line, # a comment.
func readRefusedList(t *testing.T) map[string]string {
	t.Helper()
	b, err := os.ReadFile(refusedListFile)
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
		m := refusedLineRE.FindStringSubmatch(line)
		if m == nil {
			t.Fatalf("%s:%d: want a function (file.go:name) and the reason", refusedListFile, n)
		}
		if _, dup := out[m[1]]; dup {
			t.Fatalf("%s:%d: %s listed twice", refusedListFile, n, m[1])
		}
		out[m[1]] = m[2]
	}
	return out
}

// refusedProblems compares the dead addresses found with the list: a
// place the list lacks is an address to take from testkit.RefusedAddr, an
// entry no place needs is one to take out.
func refusedProblems(found []deadAddress, allowed map[string]string) []string {
	var out []string
	needed := map[string]bool{}
	for _, d := range found {
		if _, ok := allowed[d.id()]; ok {
			needed[d.id()] = true
			continue
		}
		out = append(out, fmt.Sprintf("%s:%d: %s is closed in %s and its address used after it: a dead address another program's listener can take once the port is free; take it from testkit.RefusedAddr(t) (%s)", d.file, d.line, d.name, d.fn, refusedWhere))
	}
	for _, id := range slices.Sorted(maps.Keys(allowed)) {
		if !needed[id] {
			out = append(out, fmt.Sprintf("%s: %s lists %s, which no place needs: take the line out", refusedListFile, refusedListFile, id))
		}
	}
	return out
}

// TestNoHandMadeRefusedAddr keeps a test's dead address out of a listener
// closed (AP SteadyTests, the sweep of TestOutageTooLong's refused
// address): a test file that opens a listener or a test server for its
// address alone, closes it and uses the address after fails, unless
// refused.txt names the function with its reason. A dead address comes
// from testkit.RefusedAddr, which holds the port until the test ends; the
// freed port of a closed listener is taken by another package's test,
// running beside this one, and answers where the test expects a refusal.
func TestNoHandMadeRefusedAddr(t *testing.T) {
	found := readDeadAddresses(t)
	allowed := readRefusedList(t)
	for _, p := range refusedProblems(found, allowed) {
		t.Error(p)
	}
}

// TestHandMadeRefusedFinds holds the detector to the shapes of the
// pattern it must find and to those it must leave alone: a listener or a
// server used for more than its address, a deferred close, a UDP socket,
// an address read before the close in a use of its own.
func TestHandMadeRefusedFinds(t *testing.T) {
	const head = "package p\n\nimport (\n\t\"net\"\n\t\"net/http\"\n\t\"net/http/httptest\"\n\t\"testing\"\n)\n\n"
	for _, c := range []struct {
		name string
		body string
		want bool
	}{
		{"a helper that returns the address of a closed listener", `func dead(t *testing.T) string {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	a := ln.Addr().String()
	ln.Close()
	return a
}`, true},
		{"the kit's listener closed, its address dialled", `func TestA(t *testing.T) {
	ln := testkit.Listen(t)
	addr := ln.Addr().String()
	ln.Close()
	net.Dial("tcp", addr)
}`, true},
		{"a test server closed, its URL used after", `func TestB(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close()
	http.Get(url)
}`, true},
		{"a test server closed, the URL read after", `func TestC(t *testing.T) {
	srv := httptest.NewTLSServer(http.NotFoundHandler())
	srv.Close()
	http.Get(srv.URL)
}`, true},
		{"the address read after the listener closed", `func TestD(t *testing.T) {
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	ln.Close()
	net.Dial("tcp", ln.Addr().String())
}`, true},
		{"in a block of a loop, and of a case", `func TestE(t *testing.T) {
	for range 2 {
		ln, _ := net.Listen("tcp", "127.0.0.1:0")
		host, port, _ := net.SplitHostPort(ln.Addr().String())
		ln.Close()
		net.Dial("tcp", host+":"+port)
	}
	switch {
	case true:
		ln, _ := net.Listen("tcp", "127.0.0.1:0")
		a := ln.Addr()
		ln.Close()
		net.Dial("tcp", a.String())
	}
}`, true},
		{"a free port helper: the listener closed by a defer", `func free(t *testing.T) string {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	return ln.Addr().String()
}`, false},
		{"a test server that served, its URL in the message after", `func TestF(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	c := srv.Client()
	c.Get(srv.URL)
	srv.Close()
	t.Log(srv.URL)
}`, false},
		{"a listener that is served, closed, its address in a message", `func TestG(t *testing.T) {
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	go serve(ln)
	ln.Close()
	t.Log(ln.Addr())
}`, false},
		{"an address dialled before the close", `func TestH(t *testing.T) {
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	addr := ln.Addr().String()
	net.Dial("tcp", addr)
	ln.Close()
	t.Log(addr)
}`, false},
		{"a UDP socket", `func TestI(t *testing.T) {
	pc, _ := net.ListenPacket("udp4", "127.0.0.1:0")
	addr := pc.LocalAddr().String()
	pc.Close()
	net.Dial("udp4", addr)
}`, false},
		{"a listener closed whose address is never used", `func TestJ(t *testing.T) {
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	ln.Close()
}`, false},
		{"a listener made by a call of its own", `func TestK(t *testing.T) {
	ln, _ := makeListener()
	addr := ln.Addr().String()
	ln.Close()
	net.Dial("tcp", addr)
}`, false},
	} {
		got, err := deadAddressesIn("p/p_test.go", []byte(head+c.body))
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if (len(got) > 0) != c.want {
			t.Errorf("%s: found %v, want %v", c.name, got, c.want)
		}
	}
}

// TestRefusedProblems holds the comparison to a place the list lacks and
// an entry no place needs.
func TestRefusedProblems(t *testing.T) {
	found := []deadAddress{
		{file: "a/a_test.go", fn: "dead", line: 12, name: "ln"},
		{file: "b/b_test.go", fn: "gone", line: 30, name: "srv"},
	}
	got := refusedProblems(found, map[string]string{"b/b_test.go:gone": "why", "c/c_test.go:old": "why"})
	if len(got) != 2 || !strings.HasPrefix(got[0], "a/a_test.go:12: ln is closed in dead") || !strings.Contains(got[0], "testkit.RefusedAddr(t)") ||
		!strings.Contains(got[1], "lists c/c_test.go:old, which no place needs") {
		t.Fatalf("problems %q", got)
	}
}
