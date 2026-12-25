// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package helpers

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// unscaledWhere is what a failure points the writer to.
const unscaledWhere = "docs/testing.md, \"Which helper do I need?\" and \"Still written by hand\""

// unscaledHint is what a failing site is told: the kit's waits by what
// each waits for, and the comment where the wait stays.
const unscaledHint = "waits by a literal, unscaled; a wait for something that must come is testkit.Eventually or testkit.Within, " +
	"a window for something that must not come with an end is testkit.Never (or Watch.Never), " +
	"a deadline of the test's own is testkit.Scale; " +
	"where the wait stays, say why: // Built by hand, not through <helper>: <reason> (" + unscaledWhere + ")"

// builtByHandPrefix starts the comment of a site that is built by hand
// instead of through a helper of the kit or of a test's own.
const builtByHandPrefix = "Built by hand"

// builtByHandRE is the form of the comment, after its slashes and blanks:
// "Built by hand, not through <helper>: <reason>". The helper is one name:
// X (a function or a method), pkg.X or Type.X, or pkg.Type.X for a method of
// a package's type. The reason may go on in the comment lines below.
var builtByHandRE = regexp.MustCompile(`^Built by hand, not through ([A-Za-z_]\w*(?:\.[A-Za-z_]\w*){0,2}):(?:\s+(.*))?$`)

// minReasonWords is the least number of words a reason has: a reason is a
// sentence, "because" is none. Whether it is true is the review's.
const minReasonWords = 3

// builtByHand is a comment of the form, read.
type builtByHand struct {
	helper string // as written, "" where the comment is not of the form
	reason string // the words after the colon and those of the lines below
	bad    string // what is wrong with a comment that starts as the form but is none
}

// parseBuiltByHand reads the comment group g for its "Built by hand" line:
// ok is false where g has none. The reason is that line's text after the
// colon, and the lines of the group after it. The helper's existence is not
// checked here: the module's declarations are (module.helperDeclared).
func parseBuiltByHand(g *ast.CommentGroup) (b builtByHand, ok bool) {
	for i, c := range g.List {
		text, isLine := strings.CutPrefix(c.Text, "//")
		if !isLine {
			continue
		}
		text = strings.TrimSpace(text)
		if !strings.HasPrefix(text, builtByHandPrefix) {
			continue
		}
		m := builtByHandRE.FindStringSubmatch(text)
		if m == nil {
			return builtByHand{bad: fmt.Sprintf("%q is not of the form // Built by hand, not through <helper>: <reason>", text)}, true
		}
		reason := m[2]
		for _, next := range g.List[i+1:] {
			if rest, ok := strings.CutPrefix(next.Text, "//"); ok {
				reason += " " + strings.TrimSpace(rest)
			}
		}
		return builtByHand{helper: m[1], reason: strings.TrimSpace(reason)}, true
	}
	return builtByHand{}, false
}

// modulePath is the module's path: an import under it is a package of the
// module, found by its directory.
const modulePath = "go.metaworx.ch/massimo"

// kitScale is the kit's scale as a function is keyed: the package's directory
// and the name.
const kitScale = "internal/testkit.Scale"

// goFile is a Go file of the module, parsed with its comments.
type goFile struct {
	rel     string // relative to the repository, with slashes
	dir     string
	pkg     string // the package clause, without an external test's _test
	pkgDir  string // dir, with _test after it for an external test package: what a package's names are keyed by
	test    bool   // a _test.go file: its sites are read
	fset    *token.FileSet
	ast     *ast.File
	src     []byte
	lines   []string
	canon   map[string]string // an import's local name, where it has one of its own, to the package's name
	imports map[string]string // an import's local name to the directory, for a package of the module
}

// pkgName is the name of the package a qualifier stands for in this file:
// an import under an alias (tm "time") is read as the package it is.
func (f *goFile) pkgName(id string) string {
	if c, ok := f.canon[id]; ok {
		return c
	}
	return id
}

// funcKey is the key a called function is known by: the directory of its
// package and its name, "" where the call is a method's or a value's.
func (f *goFile) funcKey(c *ast.CallExpr) string {
	switch fun := c.Fun.(type) {
	case *ast.SelectorExpr:
		if x, ok := fun.X.(*ast.Ident); ok {
			if dir, ok := f.imports[x.Name]; ok {
				return dir + "." + fun.Sel.Name
			}
		}
	case *ast.Ident:
		return f.pkgDir + "." + fun.Name
	}
	return ""
}

// memoKey is a name looked up: in a function, and in the package its file
// belongs to, which holds it where the function does not bind it.
type memoKey struct {
	fn   *ast.FuncDecl
	dir  string
	name string
}

// module is every Go file the guard knows: the sites of its test files, and
// the declarations of all of them, which the comments' helpers and the
// scaled durations are looked up in.
type module struct {
	files     []*goFile
	declared  map[string]bool                  // F, pkg.F, T.M, pkg.T.M: the names a comment may give, every function and method
	scaled    map[string]bool                  // dir.F: a function that returns a scaled duration
	durTypes  map[string]bool                  // dir.T: a type of the module that is time.Duration
	pkgVars   map[string]map[string][]ast.Expr // by package (its directory): the initialisers of a package variable or constant
	pkgConsts map[string]map[string]ast.Expr   // by package (its directory): the value of a package constant
	memo      map[memoKey]bool                 // the verdicts of scaledIdent
}

func newModule() *module {
	return &module{
		declared:  map[string]bool{},
		scaled:    map[string]bool{},
		durTypes:  map[string]bool{},
		pkgVars:   map[string]map[string][]ast.Expr{},
		pkgConsts: map[string]map[string]ast.Expr{},
		memo:      map[memoKey]bool{},
	}
}

// isTimeDuration reports whether a type expression is time.Duration.
func (f *goFile) isTimeDuration(e ast.Expr) bool {
	sel, ok := e.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Duration" {
		return false
	}
	x, ok := sel.X.(*ast.Ident)
	return ok && f.pkgName(x.Name) == "time"
}

// conversions are the predeclared types a duration is converted to and from.
var conversions = map[string]bool{"int": true, "int32": true, "int64": true, "uint": true, "uint32": true, "uint64": true, "float32": true, "float64": true}

// isConversion reports whether the function of a call is a conversion to a
// number or to time.Duration.
func (f *goFile) isConversion(e ast.Expr) bool {
	if id, ok := e.(*ast.Ident); ok {
		return conversions[id.Name]
	}
	return f.isTimeDuration(e)
}

// add parses a Go file's text and records its declarations.
func (m *module) add(rel string, src []byte) error {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, rel, src, parser.SkipObjectResolution|parser.ParseComments)
	if err != nil {
		return err
	}
	gf := &goFile{
		rel: rel, dir: path.Dir(rel), pkg: strings.TrimSuffix(f.Name.Name, "_test"), test: strings.HasSuffix(rel, "_test.go"),
		fset: fset, ast: f, src: src, lines: strings.Split(string(src), "\n"), canon: map[string]string{}, imports: map[string]string{},
	}
	gf.pkgDir = gf.dir
	if gf.pkg != f.Name.Name && gf.pkg != "" {
		gf.pkgDir += "_test"
	}
	for _, imp := range f.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		local := path.Base(p)
		if imp.Name != nil {
			if imp.Name.Name == "_" || imp.Name.Name == "." {
				continue
			}
			local = imp.Name.Name
			gf.canon[local] = path.Base(p)
		}
		if dir, ok := strings.CutPrefix(p, modulePath+"/"); ok {
			gf.imports[local] = dir
		}
	}
	m.files = append(m.files, gf)
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			name := d.Name.Name
			m.declared[name] = true
			if d.Recv == nil {
				m.declared[gf.pkg+"."+name] = true
			} else if recv := receiverName(d.Recv.List[0].Type); recv != "" {
				m.declared[recv+"."+name] = true
				m.declared[gf.pkg+"."+recv+"."+name] = true
			}
		case *ast.GenDecl:
			if d.Tok == token.TYPE {
				for _, spec := range d.Specs {
					if ts := spec.(*ast.TypeSpec); gf.isTimeDuration(ts.Type) {
						m.durTypes[gf.pkgDir+"."+ts.Name.Name] = true
					}
				}
				continue
			}
			if d.Tok != token.VAR && d.Tok != token.CONST {
				continue
			}
			if m.pkgVars[gf.pkgDir] == nil {
				m.pkgVars[gf.pkgDir] = map[string][]ast.Expr{}
				m.pkgConsts[gf.pkgDir] = map[string]ast.Expr{}
			}
			for _, spec := range d.Specs {
				vs := spec.(*ast.ValueSpec)
				if len(vs.Values) != len(vs.Names) {
					continue
				}
				for i, n := range vs.Names {
					m.pkgVars[gf.pkgDir][n.Name] = append(m.pkgVars[gf.pkgDir][n.Name], vs.Values[i])
					if d.Tok == token.CONST {
						m.pkgConsts[gf.pkgDir][n.Name] = vs.Values[i]
					}
				}
			}
		}
	}
	return nil
}

// returnsDuration reports whether a function gives a duration: one of its
// results is time.Duration, or a type of the module that is.
func (m *module) returnsDuration(f *goFile, fn *ast.FuncDecl) bool {
	if fn.Type.Results == nil {
		return false
	}
	for _, r := range fn.Type.Results.List {
		if f.isTimeDuration(r.Type) {
			return true
		}
		if id, ok := r.Type.(*ast.Ident); ok && m.durTypes[f.pkgDir+"."+id.Name] {
			return true
		}
	}
	return false
}

// settle finds the functions that return a scaled duration, once every file
// is added: a function that gives a duration, and of which every return gives
// an expression with a call of Scale (testkit.LiveReplyTimeout is
// Scale(time.Second)), a variable the function assigns from one, or a call of
// such a function. One return that gives anything else, or a function that
// returns nothing, is no such function.
func (m *module) settle() {
	defer func() { m.memo = map[memoKey]bool{} }()
	for range 10 {
		// a verdict kept while fewer functions were known to be scaled may be stale
		m.memo = map[memoKey]bool{}
		changed := false
		for _, f := range m.files {
			for _, d := range f.ast.Decls {
				fn, ok := d.(*ast.FuncDecl)
				if !ok || fn.Recv != nil || fn.Body == nil || !m.returnsDuration(f, fn) {
					continue
				}
				key := f.pkgDir + "." + fn.Name.Name
				if m.scaled[key] {
					continue
				}
				returns, all := 0, true
				ast.Inspect(fn.Body, func(n ast.Node) bool {
					switch n := n.(type) {
					case *ast.FuncLit:
						return false
					case *ast.ReturnStmt:
						returns++
						scaled := false
						for _, r := range n.Results {
							scaled = scaled || m.scaledExpr(f, fn, r, newTrace())
						}
						all = all && scaled
					}
					return true
				})
				if returns > 0 && all {
					m.scaled[key] = true
					changed = true
				}
			}
		}
		if !changed {
			break
		}
	}
}

// scaleCall reports whether a call is the kit's scale, testkit.Scale (Scale
// inside package testkit), or a call of a function that returns one.
func (m *module) scaleCall(f *goFile, c *ast.CallExpr) bool {
	key := f.funcKey(c)
	return key == kitScale || m.scaled[key]
}

// trace follows one question about a name: the names it is resolving, which
// a name that gives itself again is cut at, and the names it was cut at.
type trace struct {
	on   map[string]bool
	cuts []string
}

func newTrace() *trace { return &trace{on: map[string]bool{}} }

// scaledExpr reports whether an expression has a scaled duration within:
// a call of the kit's scale, or a variable the function (fn) or the package
// assigns from such an expression.
func (m *module) scaledExpr(f *goFile, fn *ast.FuncDecl, e ast.Expr, tr *trace) bool {
	found := false
	ast.Inspect(e, func(n ast.Node) bool {
		if found {
			return false
		}
		switch n := n.(type) {
		case *ast.CallExpr:
			if m.scaleCall(f, n) {
				found = true
				return false
			}
		case *ast.SelectorExpr: // pkg.Name or x.Field: only x is a variable of ours
			found = m.scaledExpr(f, fn, n.X, tr)
			return false
		case *ast.Ident:
			found = m.scaledIdent(f, fn, n.Name, tr)
		}
		return !found
	})
	return found
}

// mentions reports whether an expression has the name in it.
func mentions(e ast.Expr, name string) bool {
	found := false
	ast.Inspect(e, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && id.Name == name {
			found = true
		}
		return !found
	})
	return found
}

// scaledAssigned reports whether the right side that gives the i-th of n
// names is scaled. A right side that has the name itself in it, as in
// w = w + d, counts as scaled only where everything it adds to the name is.
func (m *module) scaledAssigned(f *goFile, fn *ast.FuncDecl, rhs []ast.Expr, i, n int, name string, tr *trace) bool {
	if len(rhs) == n && mentions(rhs[i], name) {
		return m.scaledSelf(f, fn, rhs[i], name, tr)
	}
	return m.scaledFrom(f, fn, rhs, i, n, tr)
}

// scaledSelf reads an expression that has the name in it: the name adds
// nothing of its own, each other operand of a sum or a difference must be
// scaled, and a factor (w * 2, w / 2) is a number, not a duration.
func (m *module) scaledSelf(f *goFile, fn *ast.FuncDecl, e ast.Expr, name string, tr *trace) bool {
	operand := func(x ast.Expr) bool {
		if mentions(x, name) {
			return m.scaledSelf(f, fn, x, name, tr)
		}
		return m.scaledExpr(f, fn, x, tr)
	}
	switch e := e.(type) {
	case *ast.Ident:
		if e.Name == name {
			return true
		}
	case *ast.ParenExpr:
		return m.scaledSelf(f, fn, e.X, name, tr)
	case *ast.CallExpr: // a conversion: time.Duration(w), float64(w)
		if len(e.Args) == 1 && f.isConversion(e.Fun) {
			return m.scaledSelf(f, fn, e.Args[0], name, tr)
		}
	case *ast.BinaryExpr:
		switch e.Op {
		case token.ADD, token.SUB:
			return operand(e.X) && operand(e.Y)
		case token.MUL, token.QUO, token.REM:
			ok := true
			for _, x := range []ast.Expr{e.X, e.Y} {
				if mentions(x, name) {
					ok = ok && m.scaledSelf(f, fn, x, name, tr)
				}
			}
			return ok
		}
	}
	return m.scaledExpr(f, fn, e, tr)
}

// scaledIdent reports whether every value a name takes is scaled: each
// assignment to it in the function (= and :=, += and -=, a var with a value,
// in a nested closure too) is a scaled expression, and it is no parameter,
// no range variable of the function or a closure in it. A name the function
// does not bind is the package's, whose every declaration must be scaled. A
// name that gives itself again (d = d * 2, d *= 2) adds no value of its own.
// A verdict is kept per function and name (a false always; a true unless it
// rests on a cut at another name, still being answered).
func (m *module) scaledIdent(f *goFile, fn *ast.FuncDecl, name string, tr *trace) bool {
	if tr.on[name] {
		tr.cuts = append(tr.cuts, name)
		return true
	}
	key := memoKey{fn, f.pkgDir, name}
	if v, ok := m.memo[key]; ok {
		return v
	}
	tr.on[name] = true
	defer delete(tr.on, name)
	mark := len(tr.cuts)
	bound, all := false, true
	note := func(scaled bool) {
		bound = true
		all = all && scaled
	}
	if fn != nil && fn.Body != nil {
		params := func(ft *ast.FuncType) {
			if ft.Params == nil {
				return
			}
			for _, p := range ft.Params.List {
				for _, id := range p.Names {
					if id.Name == name {
						note(false)
					}
				}
			}
		}
		params(fn.Type)
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncLit:
				params(n.Type)
			case *ast.AssignStmt:
				for i, l := range n.Lhs {
					id, ok := l.(*ast.Ident)
					if !ok || id.Name != name {
						continue
					}
					switch n.Tok {
					case token.ASSIGN, token.DEFINE:
						note(m.scaledAssigned(f, fn, n.Rhs, i, len(n.Lhs), name, tr))
					case token.ADD_ASSIGN, token.SUB_ASSIGN:
						note(len(n.Rhs) == 1 && m.scaledExpr(f, fn, n.Rhs[0], tr))
					}
				}
			case *ast.ValueSpec:
				for i, id := range n.Names {
					if id.Name == name && len(n.Values) > 0 {
						note(m.scaledAssigned(f, fn, n.Values, i, len(n.Names), name, tr))
					}
				}
			case *ast.RangeStmt:
				for _, e := range []ast.Expr{n.Key, n.Value} {
					if id, ok := e.(*ast.Ident); ok && id.Name == name {
						note(false)
					}
				}
			}
			return true
		})
	}
	if !bound {
		for _, e := range m.pkgVars[f.pkgDir][name] {
			note(m.scaledExpr(f, nil, e, tr))
		}
	}
	scaled := bound && all
	// the cuts at this name end here: it is answered now. A true that rests on
	// a cut at another name, still being answered, is not kept.
	rest := tr.cuts[:mark]
	for _, c := range tr.cuts[mark:] {
		if c != name {
			rest = append(rest, c)
		}
	}
	tr.cuts = rest
	if !scaled || len(rest) == mark {
		m.memo[key] = scaled
	}
	return scaled
}

// scaledFrom reports whether the right side that gives the i-th of n names
// is scaled: the one at i where each name has its own, else any (a call that
// gives several).
func (m *module) scaledFrom(f *goFile, fn *ast.FuncDecl, rhs []ast.Expr, i, n int, tr *trace) bool {
	if len(rhs) == n {
		return m.scaledExpr(f, fn, rhs[i], tr)
	}
	for _, r := range rhs {
		if m.scaledExpr(f, fn, r, tr) {
			return true
		}
	}
	return false
}

// durationUnits are the names of package time that make a duration.
var durationUnits = map[string]bool{"Nanosecond": true, "Microsecond": true, "Millisecond": true, "Second": true, "Minute": true, "Hour": true}

// literalDuration reports whether an expression is a duration written out:
// numbers and the units of package time, joined by arithmetic, a conversion
// to time.Duration, or a package constant that is one. A variable, a field,
// a parameter and a call are not: the guard does not follow them.
func (m *module) literalDuration(f *goFile, e ast.Expr) bool {
	unit := false
	var lit func(e ast.Expr, depth int) bool
	lit = func(e ast.Expr, depth int) bool {
		switch e := e.(type) {
		case *ast.BasicLit:
			return e.Kind == token.INT || e.Kind == token.FLOAT
		case *ast.ParenExpr:
			return lit(e.X, depth)
		case *ast.SelectorExpr:
			if x, ok := e.X.(*ast.Ident); ok && f.pkgName(x.Name) == "time" && durationUnits[e.Sel.Name] {
				unit = true
				return true
			}
		case *ast.BinaryExpr:
			switch e.Op {
			case token.ADD, token.SUB, token.MUL, token.QUO:
				return lit(e.X, depth) && lit(e.Y, depth)
			}
		case *ast.CallExpr:
			if sel, ok := e.Fun.(*ast.SelectorExpr); ok && len(e.Args) == 1 {
				if x, ok := sel.X.(*ast.Ident); ok && f.pkgName(x.Name) == "time" && sel.Sel.Name == "Duration" {
					return lit(e.Args[0], depth)
				}
			}
		case *ast.Ident:
			if c, ok := m.pkgConsts[f.pkgDir][e.Name]; ok && depth < 4 {
				return lit(c, depth+1)
			}
		}
		return false
	}
	return lit(e, 0) && unit
}

// callee is "pkg.Func" for a call of a function of a package (the package
// by its own name, whatever alias the file gives it), and the name of the
// method for a call of x.Method(…) of any x, "" for any other call.
func (f *goFile) callee(c *ast.CallExpr) (qualified, method string) {
	s, ok := c.Fun.(*ast.SelectorExpr)
	if !ok {
		return "", ""
	}
	if id, ok := s.X.(*ast.Ident); ok {
		return f.pkgName(id.Name) + "." + s.Sel.Name, s.Sel.Name
	}
	return "", s.Sel.Name
}

// timeWaits are the calls of package time that wait or start a timer, which a
// test gives a duration as its first argument.
var timeWaits = map[string]bool{
	"time.Sleep": true, "time.After": true, "time.AfterFunc": true,
	"time.NewTimer": true, "time.NewTicker": true, "time.Tick": true,
}

// deadlineMethods are the calls of a connection that set a deadline, which
// a test gives as time.Now().Add(d).
var deadlineMethods = map[string]bool{"SetReadDeadline": true, "SetWriteDeadline": true, "SetDeadline": true}

// unscaled is a place the guard fails: a wait by a literal, with no scale
// and no comment, or a comment that is not of the form.
type unscaled struct {
	file string
	line int
	call string // the call as written, shortened
	why  string // the comment's fault, "" where there is no comment
}

// message is the failure for one place.
func (u unscaled) message() string {
	if u.why != "" {
		return fmt.Sprintf("%s:%d: %s: the comment on it is wrong: %s (%s)", u.file, u.line, u.call, u.why, unscaledWhere)
	}
	return fmt.Sprintf("%s:%d: %s %s", u.file, u.line, u.call, unscaledHint)
}

// shorten is a call's source on one line, at most 72 characters.
func shorten(src []byte) string {
	s := strings.Join(strings.Fields(string(src)), " ")
	if r := []rune(s); len(r) > 72 {
		return string(r[:69]) + "..."
	}
	return s
}

// unscaledIn reads the sites of a test file: a wait by a literal whose
// duration is not scaled, and no comment above or beside it saying why it
// stays, or a comment of the form that names no helper there is or gives no
// reason. Benchmark functions are left out: a benchmark waits for nothing.
func (m *module) unscaledIn(f *goFile) []unscaled {
	var out []unscaled
	var stack []ast.Node
	groups := f.ast.Comments
	// fn is the function declaration the node being read stands in, nil at
	// the package level
	fn := func() *ast.FuncDecl {
		for _, n := range stack {
			if d, ok := n.(*ast.FuncDecl); ok {
				return d
			}
		}
		return nil
	}

	report := func(n ast.Node, call string) {
		stmt := n
		for i := len(stack) - 1; i >= 0; i-- {
			if s, ok := stack[i].(ast.Stmt); ok {
				if _, block := s.(*ast.BlockStmt); !block {
					stmt = s
					break
				}
			}
		}
		line := f.fset.Position(n.Pos()).Line
		start := f.fset.Position(stmt.Pos()).Line
		why := ""
		if p := m.commentFor(f, groups, line, start); p != nil {
			if p.bad == "" {
				return
			}
			why = p.bad
		}
		out = append(out, unscaled{file: f.rel, line: line, call: call, why: why})
	}
	text := func(n ast.Node) string {
		return shorten(f.src[f.fset.Position(n.Pos()).Offset:f.fset.Position(n.End()).Offset])
	}

	ast.Inspect(f.ast, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if d, ok := n.(*ast.FuncDecl); ok && strings.HasPrefix(d.Name.Name, "Benchmark") && isTestName(d.Name.Name) {
			return false
		}
		stack = append(stack, n)
		switch n := n.(type) {
		case *ast.CallExpr:
			q, method := f.callee(n)
			switch {
			case timeWaits[q] && len(n.Args) > 0:
				if !m.scaledExpr(f, fn(), n.Args[0], newTrace()) {
					report(n, text(n))
				}
			case (q == "context.WithTimeout" || q == "context.WithTimeoutCause") && len(n.Args) >= 2:
				if m.literalDuration(f, n.Args[1]) {
					report(n, text(n))
				}
			case (q == "context.WithDeadline" || q == "context.WithDeadlineCause") && len(n.Args) >= 2:
				if m.literalDeadline(f, n.Args[1]) {
					report(n, text(n))
				}
			case deadlineMethods[method] && len(n.Args) == 1:
				if m.literalDeadline(f, n.Args[0]) {
					report(n, text(n))
				}
			}
		case *ast.BinaryExpr:
			switch n.Op {
			case token.LSS, token.GTR, token.LEQ, token.GEQ:
				if (m.literalDuration(f, n.Y) && f.elapsed(fn(), n.X)) || (m.literalDuration(f, n.X) && f.elapsed(fn(), n.Y)) {
					report(n, text(n))
				}
			}
		}
		return true
	})
	return out
}

// isSince reports whether a call is time.Since of a plain variable, the
// moment a test took before it waited: time.Since of a field or a call (the
// age of a time the product set) is no wait.
func (f *goFile) isSince(c *ast.CallExpr) bool {
	if q, _ := f.callee(c); q != "time.Since" || len(c.Args) != 1 {
		return false
	}
	_, ok := c.Args[0].(*ast.Ident)
	return ok
}

// isStopwatch reports whether a call starts a stopwatch: time.Since(x) or
// time.Now().Sub(x) of a plain variable x.
func (f *goFile) isStopwatch(c *ast.CallExpr) bool {
	if f.isSince(c) {
		return true
	}
	sel, ok := c.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Sub" || len(c.Args) != 1 {
		return false
	}
	now, ok := sel.X.(*ast.CallExpr)
	if !ok {
		return false
	}
	if q, _ := f.callee(now); q != "time.Now" {
		return false
	}
	_, ok = c.Args[0].(*ast.Ident)
	return ok
}

// elapsed reports whether an expression is the time a stopwatch shows:
// time.Since(x) or time.Now().Sub(x) of a plain variable, or a variable the
// function (fn) assigns from one of them, as in took := time.Since(start).
func (f *goFile) elapsed(fn *ast.FuncDecl, e ast.Expr) bool {
	switch e := e.(type) {
	case *ast.CallExpr:
		return f.isStopwatch(e)
	case *ast.Ident:
		if fn == nil || fn.Body == nil {
			return false
		}
		found := false
		from := func(rhs []ast.Expr, i, n int) {
			if len(rhs) != n {
				return
			}
			if c, ok := rhs[i].(*ast.CallExpr); ok && f.isStopwatch(c) {
				found = true
			}
		}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.AssignStmt:
				for i, l := range n.Lhs {
					if id, ok := l.(*ast.Ident); ok && id.Name == e.Name {
						from(n.Rhs, i, len(n.Lhs))
					}
				}
			case *ast.ValueSpec:
				for i, id := range n.Names {
					if id.Name == e.Name {
						from(n.Values, i, len(n.Names))
					}
				}
			}
			return !found
		})
		return found
	}
	return false
}

// literalDeadline reports whether an expression is time.Now().Add(d) of a
// duration written out.
func (m *module) literalDeadline(f *goFile, e ast.Expr) bool {
	c, ok := e.(*ast.CallExpr)
	if !ok || len(c.Args) != 1 {
		return false
	}
	sel, ok := c.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Add" {
		return false
	}
	now, ok := sel.X.(*ast.CallExpr)
	if !ok {
		return false
	}
	if q, _ := f.callee(now); q != "time.Now" {
		return false
	}
	return m.literalDuration(f, c.Args[0])
}

// commentFor reads the comment of a site: a group that starts on the line
// of the call or of its statement (a comment after the code), or ends on the
// line directly above either (a comment on lines of its own). It returns nil
// where there is none, the comment read where there is one; a comment of the
// form with a helper that is no function of the module, a comment of
// another form, or one with a reason of fewer than three words has its fault
// in bad.
func (m *module) commentFor(f *goFile, groups []*ast.CommentGroup, line, start int) *builtByHand {
	var first *builtByHand
	for _, g := range groups {
		gs, ge := f.fset.Position(g.Pos()), f.fset.Position(g.End())
		after := gs.Line == line || gs.Line == start
		above := (ge.Line == line-1 || ge.Line == start-1) && strings.TrimSpace(f.lines[gs.Line-1][:gs.Column-1]) == ""
		if !after && !above {
			continue
		}
		b, ok := parseBuiltByHand(g)
		if !ok {
			continue
		}
		switch {
		case b.bad != "":
		case !m.helperDeclared(b.helper):
			b.bad = fmt.Sprintf("it names %q, which no function or method of the module declares: name the closest helper the site skips, as testkit.Eventually, testkit.Never, testkit.Scale or a test's own", b.helper)
		case len(strings.Fields(b.reason)) < minReasonWords:
			b.bad = fmt.Sprintf("it gives no reason (%q): at least %d words after the colon say why the wait stays", b.reason, minReasonWords)
		}
		if b.bad == "" {
			return &b
		}
		if first == nil {
			first = &b
		}
	}
	return first
}

// helperDeclared reports whether a comment's helper is a function or a
// method the module declares: X for either, pkg.X for a function of a
// package, Type.X for a method, pkg.Type.X for a method of a package's type.
func (m *module) helperDeclared(h string) bool { return m.declared[h] }

// unscaledProblems are the places of every test file the module holds.
func (m *module) unscaledProblems() []unscaled {
	var out []unscaled
	for _, f := range m.files {
		if f.test {
			out = append(out, m.unscaledIn(f)...)
		}
	}
	slices.SortStableFunc(out, func(a, b unscaled) int {
		if c := strings.Compare(a.file, b.file); c != 0 {
			return c
		}
		return a.line - b.line
	})
	return out
}

// readModule reads every Go file under app, cmd, internal, packaging and tools
// (every build tag; a directory of another module is skipped, as
// readHelpers skips it), the files of the project's own.
func readModule(t *testing.T) *module {
	t.Helper()
	m := newModule()
	for _, dir := range sourceDirs {
		err := filepath.WalkDir(filepath.Join(root, dir), func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if skippedDir(d.Name()) {
					return filepath.SkipDir
				}
				if _, err := os.Stat(filepath.Join(p, "go.mod")); err == nil {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(p, ".go") {
				return nil
			}
			rel, err := filepath.Rel(root, p)
			if err != nil {
				return err
			}
			src, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			return m.add(filepath.ToSlash(rel), src)
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if len(m.files) == 0 {
		t.Fatal("no Go file found: is the test run in tools/helpers?")
	}
	m.settle()
	return m
}

// TestUnscaledWaits keeps a test's wait by a literal out of the tests
// (AP UnscaledWaits v1.0, Block 4). It reads:
//
//   - every call of time.Sleep, time.After, time.AfterFunc, time.NewTimer,
//     time.NewTicker or time.Tick whose duration is not the scale's;
//   - a context.WithTimeout, WithDeadline, WithTimeoutCause or
//     WithDeadlineCause, and a connection's SetReadDeadline, SetWriteDeadline
//     or SetDeadline of time.Now().Add(d), where d is written out;
//   - time.Since(x) or time.Now().Sub(x), x a plain variable, compared with
//     <, >, <= or >= to a duration written out, directly or through a
//     variable assigned from either (time.Since(start).Seconds() > 5 is not
//     read).
//
// Such a site fails unless the duration is the scale's, or says why it stays
// in a comment on its line or the line above it, of the form
//
//	// Built by hand, not through <helper>: <reason>
//
// where <helper> is the function or the method the site skips, the closest
// one, and is declared in the module (a typo or a helper renamed fails at
// once; any function of the module, a bare String too, does), and the reason
// has at least three words. The reason's truth, and whether the helper is the
// closest, is the review's: the guard does not read them.
//
// A duration is the scale's if it comes from testkit.Scale, or from a name, a
// function or a package value of the module, all of whose values do: every
// assignment to a name (also += and -=, and a right side that adds to the
// name itself, as in w = w + d), every return of a function that gives a
// duration, every initialiser of a package value. A name is looked up in the
// function, without scope, and a function by its package's directory.
// testkit.For gives an option, not a duration.
//
// What it cannot see stays the review's too: an option field (ReplyTimeout:,
// Timeout:), a dial's timeout, a duration through a function's parameter, a
// field of a struct with one scaled field, min or max of a scale and a
// literal, a sum of a scale and a literal in one argument (testkit.Scale(d)
// + 5*time.Second passes), a name assigned in another way (through a
// pointer, from a package variable assigned elsewhere), a named result given
// by a bare return, an elapsed time a function returns, a method value
// (sleep := time.Sleep), a sleep inside a script a test writes, a wait on the
// wrong moment where nothing sleeps, and a testkit.Within whose answer is
// dropped, where the lines after it check what it waited for. A closure's
// parameter of the name of a scaled variable makes the name unscaled in the
// whole function, which fails the guard falsely: the names differ then. A
// benchmark is not read.
func TestUnscaledWaits(t *testing.T) {
	m := readModule(t)
	for _, u := range m.unscaledProblems() {
		t.Error(u.message())
	}
}

// problemsOf reads Go sources by their paths, as the guard reads the module,
// and returns the failures' messages.
func problemsOf(t *testing.T, srcs map[string]string) []string {
	t.Helper()
	m := newModule()
	for rel, src := range srcs {
		if err := m.add(rel, []byte(src)); err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
	}
	m.settle()
	var out []string
	for _, u := range m.unscaledProblems() {
		out = append(out, u.message())
	}
	return out
}

// unscaledHead is the head of the self-tests' source.
const unscaledHead = "package p\n\nimport (\n\t\"context\"\n\t\"net\"\n\t\"testing\"\n\t\"time\"\n\n\t\"go.metaworx.ch/massimo/internal/testkit\"\n)\n\n"

// TestUnscaledWaitsFinds holds the guard to each form of a site it must
// find, and to the cases it must leave alone, on sources it parses itself.
func TestUnscaledWaitsFinds(t *testing.T) {
	for _, c := range []struct {
		name string
		body string
		want int // the places found
	}{
		{"a sleep", "func TestA(t *testing.T) {\n\ttime.Sleep(100 * time.Millisecond)\n}", 1},
		{"an after", "func TestA(t *testing.T) {\n\t<-time.After(time.Second)\n}", 1},
		{"an after in a select case", "func TestA(t *testing.T) {\n\tselect {\n\tcase <-time.After(time.Second):\n\t}\n}", 1},
		{"an afterfunc", "func TestA(t *testing.T) {\n\ttime.AfterFunc(50*time.Millisecond, func() {})\n}", 1},
		{"a sleep of a variable the test does not scale", "func TestA(t *testing.T) {\n\td := 5 * time.Second\n\ttime.Sleep(d)\n}", 1},
		{"a context timeout", "func TestA(t *testing.T) {\n\tctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)\n\tdefer cancel()\n\t_ = ctx\n}", 1},
		{"a context deadline", "func TestA(t *testing.T) {\n\tctx, cancel := context.WithDeadline(t.Context(), time.Now().Add(time.Minute))\n\tdefer cancel()\n\t_ = ctx\n}", 1},
		{"a context timeout through a constant", "const stopFor = 3 * time.Second\n\nfunc TestA(t *testing.T) {\n\tctx, cancel := context.WithTimeout(t.Context(), stopFor)\n\tdefer cancel()\n\t_ = ctx\n}", 1},
		{"a read deadline", "func TestA(t *testing.T, c net.Conn) {\n\tc.SetReadDeadline(time.Now().Add(300 * time.Millisecond))\n}", 1},
		{"a write deadline", "func TestA(t *testing.T, c net.Conn) {\n\tc.SetWriteDeadline(time.Now().Add(time.Second))\n}", 1},
		{"a deadline", "func TestA(t *testing.T, c net.Conn) {\n\tc.SetDeadline(time.Now().Add(time.Second))\n}", 1},
		{"an elapsed guard, greater", "func TestA(t *testing.T) {\n\tstart := time.Now()\n\tif time.Since(start) > 2*time.Second {\n\t\tt.Error(\"slow\")\n\t}\n}", 1},
		{"an elapsed guard, the other way", "func TestA(t *testing.T) {\n\tstart := time.Now()\n\tif 2*time.Second <= time.Since(start) {\n\t\tt.Error(\"slow\")\n\t}\n}", 1},
		{"an elapsed guard, less", "func TestA(t *testing.T) {\n\tstart := time.Now()\n\tif time.Since(start) < 300*time.Millisecond {\n\t\tt.Error(\"fast\")\n\t}\n}", 1},
		{"a context timeout of a variable: not seen", "func TestA(t *testing.T) {\n\td := 2 * time.Second\n\tctx, cancel := context.WithTimeout(t.Context(), d)\n\tdefer cancel()\n\t_ = ctx\n}", 0},
		{"an option field: not seen", "type opts struct{ ReplyTimeout time.Duration }\n\nfunc TestA(t *testing.T) {\n\t_ = opts{ReplyTimeout: 300 * time.Millisecond}\n}", 0},
		{"a dial's timeout: not seen", "func TestA(t *testing.T) {\n\tnet.DialTimeout(\"tcp\", \"127.0.0.1:1\", time.Second)\n}", 0},
		{"a benchmark", "func BenchmarkA(b *testing.B) {\n\ttime.Sleep(time.Millisecond)\n}", 0},
		{"a helper named Benchmark in a test", "func benchmarkish(t *testing.T) {\n\ttime.Sleep(time.Millisecond)\n}", 1},
		{"an elapsed guard of a time the product set: not a stopwatch", "type row struct{ At time.Time }\n\nfunc TestA(t *testing.T, r row) {\n\tif time.Since(r.At) > time.Hour {\n\t\tt.Error(\"old\")\n\t}\n}", 0},
		{"an elapsed guard of a call: not a stopwatch", "func TestA(t *testing.T) {\n\tif time.Since(time.Unix(1, 0)) > time.Minute {\n\t}\n}", 0},
		{"a Within as a statement: not read", "func TestA(t *testing.T) {\n\ttestkit.Within(time.Second, func() bool { return true })\n}", 0},
		{"a time that is no duration", "func TestA(t *testing.T) {\n\tstart := time.Now()\n\tif time.Since(start) > 0 {\n\t}\n}", 0},
		{"a timer", "func TestA(t *testing.T) {\n\ttm := time.NewTimer(time.Second)\n\t<-tm.C\n}", 1},
		{"a ticker", "func TestA(t *testing.T) {\n\ttk := time.NewTicker(10 * time.Millisecond)\n\tdefer tk.Stop()\n}", 1},
		{"a tick", "func TestA(t *testing.T) {\n\t<-time.Tick(time.Second)\n}", 1},
		{"a context timeout with a cause", "func TestA(t *testing.T) {\n\tctx, cancel := context.WithTimeoutCause(t.Context(), 2*time.Second, nil)\n\tdefer cancel()\n\t_ = ctx\n}", 1},
		{"a context deadline with a cause", "func TestA(t *testing.T) {\n\tctx, cancel := context.WithDeadlineCause(t.Context(), time.Now().Add(time.Minute), nil)\n\tdefer cancel()\n\t_ = ctx\n}", 1},
		{"an elapsed variable, greater", "func TestA(t *testing.T) {\n\tstart := time.Now()\n\ttook := time.Since(start)\n\tif took > 5*time.Second {\n\t\tt.Error(\"slow\")\n\t}\n}", 1},
		{"an elapsed variable, less, the literal first", "func TestA(t *testing.T) {\n\tstart := time.Now()\n\ttook := time.Since(start)\n\tif 90*time.Millisecond >= took {\n\t}\n}", 1},
		{"an elapsed variable declared in the if", "func TestA(t *testing.T) {\n\tstart := time.Now()\n\tif took := time.Since(start); took >= time.Second {\n\t}\n}", 1},
		{"an elapsed variable from Now().Sub", "func TestA(t *testing.T) {\n\tstart := time.Now()\n\ttook := time.Now().Sub(start)\n\tif took > time.Second {\n\t}\n}", 1},
		{"an elapsed variable from a var", "func TestA(t *testing.T) {\n\tstart := time.Now()\n\tvar took = time.Since(start)\n\tif took > time.Second {\n\t}\n}", 1},
		{"an elapsed variable, compared twice", "func TestA(t *testing.T) {\n\tstart := time.Now()\n\ttook := time.Since(start)\n\tif took < time.Second || took > 3*time.Second {\n\t}\n}", 2},
		{"an elapsed variable in a closure of the function", "func TestA(t *testing.T) {\n\tstart := time.Now()\n\ttook := time.Since(start)\n\tfunc() {\n\t\tif took > time.Second {\n\t\t}\n\t}()\n}", 1},
		{"an elapsed variable of a time the product set: not a stopwatch", "type row struct{ At time.Time }\n\nfunc TestA(t *testing.T, r row) {\n\tage := time.Since(r.At)\n\tif age > time.Hour {\n\t}\n}", 0},
		{"an elapsed variable compared with a variable: not seen", "func TestA(t *testing.T) {\n\tstart := time.Now()\n\tlimit := 2 * time.Second\n\ttook := time.Since(start)\n\tif took > limit {\n\t}\n}", 0},
		{"an elapsed variable from a function: not seen", "func elapsed() time.Duration { return 0 }\n\nfunc TestA(t *testing.T) {\n\ttook := elapsed()\n\tif took > time.Second {\n\t}\n}", 0},
		{"Now().Sub compared at once", "func TestA(t *testing.T) {\n\tstart := time.Now()\n\tif time.Now().Sub(start) > time.Second {\n\t}\n}", 1},
		{"Now().Sub of a field compared at once: not a stopwatch", "type row struct{ At time.Time }\n\nfunc TestA(t *testing.T, r row) {\n\tif time.Now().Sub(r.At) > time.Hour {\n\t}\n}", 0},
		{"a method value: not seen", "func TestA(t *testing.T) {\n\tsleep := time.Sleep\n\tsleep(time.Second)\n}", 0},
	} {
		if got := problemsOf(t, map[string]string{"p/p_test.go": unscaledHead + c.body}); len(got) != c.want {
			t.Errorf("%s: %d places, want %d: %q", c.name, len(got), c.want, got)
		}
	}
	if got := problemsOf(t, map[string]string{"p/p.go": unscaledHead + "func wait() {\n\ttime.Sleep(time.Second)\n}"}); len(got) != 0 {
		t.Errorf("a sleep in a file that is no test file: %q", got)
	}
	got := problemsOf(t, map[string]string{"p/p_test.go": unscaledHead + "func TestA(t *testing.T) {\n\ttime.Sleep(100 * time.Millisecond)\n}"})
	for _, want := range []string{"p/p_test.go:13: time.Sleep(100 * time.Millisecond) waits by a literal, unscaled", "testkit.Eventually", "testkit.Never", "testkit.Scale", "// Built by hand, not through <helper>: <reason>", "Which helper do I need?", "Still written by hand"} {
		if len(got) != 1 || !strings.Contains(got[0], want) {
			t.Errorf("the message %q lacks %q", got, want)
		}
	}
}

// TestUnscaledWaitsPasses holds the guard to the durations that are the
// kit's scale: a call of Scale, a variable assigned from one, a package
// variable, a function that returns one.
func TestUnscaledWaitsPasses(t *testing.T) {
	const kit = "package testkit\n\nimport \"time\"\n\nfunc Scale(d time.Duration) time.Duration { return d }\n\nfunc LiveReplyTimeout() time.Duration { return Scale(time.Second) }\n"
	for _, c := range []struct {
		name string
		body string
		want int
	}{
		{"a sleep of Scale", "func TestA(t *testing.T) {\n\ttime.Sleep(testkit.Scale(100 * time.Millisecond))\n}", 0},
		{"a sleep of twice a Scale", "func TestA(t *testing.T) {\n\ttime.Sleep(2 * testkit.Scale(100*time.Millisecond))\n}", 0},
		{"a variable defined from Scale", "func TestA(t *testing.T) {\n\twait := testkit.Scale(testkit.Wait)\n\tdeadline := time.After(wait)\n\t<-deadline\n}", 0},
		{"a variable assigned from Scale", "func TestA(t *testing.T) {\n\tvar boost time.Duration\n\tboost = testkit.Scale(200 * time.Millisecond)\n\ttime.Sleep(2 * boost)\n}", 0},
		{"a variable declared from a product of Scale", "func TestA(t *testing.T) {\n\tvar d = 3 * testkit.Scale(time.Second)\n\ttime.Sleep(d)\n}", 0},
		{"a variable from a variable from Scale", "func TestA(t *testing.T) {\n\ta := testkit.Scale(time.Second)\n\tb := a / 2\n\ttime.Sleep(b)\n}", 0},
		{"a variable used in a goroutine", "func TestA(t *testing.T) {\n\twait := testkit.Scale(time.Second)\n\tgo func() { time.Sleep(wait) }()\n}", 0},
		{"a package variable from Scale", "var pause = testkit.Scale(time.Second)\n\nfunc TestA(t *testing.T) {\n\ttime.Sleep(pause)\n}", 0},
		{"a function of the package that returns Scale", "func nap() time.Duration { return testkit.Scale(time.Second) }\n\nfunc TestA(t *testing.T) {\n\ttime.Sleep(nap())\n}", 0},
		{"the kit's own function that returns a Scale", "func TestA(t *testing.T) {\n\ttime.Sleep(testkit.LiveReplyTimeout())\n}", 0},
		{"a variable assigned from a call that is no scale", "func TestA(t *testing.T) {\n\td := time.Duration(len(\"ab\")) * time.Second\n\ttime.Sleep(d)\n}", 1},
		{"a variable that is a parameter", "func TestA(t *testing.T) {\n\tf := func(d time.Duration) { time.Sleep(d) }\n\tf(testkit.Scale(time.Second))\n}", 1},
		{"the elapsed guard of a Scale", "func TestA(t *testing.T) {\n\tstart := time.Now()\n\tif time.Since(start) > testkit.Scale(2*time.Second) {\n\t}\n}", 0},
		{"the connection's deadline of a Scale", "func TestA(t *testing.T, c net.Conn) {\n\tc.SetReadDeadline(time.Now().Add(testkit.Scale(5 * time.Second)))\n}", 0},
		{"a timer of Scale", "func TestA(t *testing.T) {\n\ttm := time.NewTimer(testkit.Scale(time.Second))\n\t<-tm.C\n}", 0},
		{"a ticker of a scaled variable", "func TestA(t *testing.T) {\n\td := testkit.Scale(time.Second)\n\ttk := time.NewTicker(d)\n\tdefer tk.Stop()\n}", 0},
		{"a name that is scaled in one place and a literal in another", "func TestA(t *testing.T) {\n\twait := testkit.Scale(time.Second)\n\tif t.Failed() {\n\t\twait = 5 * time.Second\n\t}\n\ttime.Sleep(wait)\n}", 1},
		{"a name scaled in the function and a literal in a sibling closure", "func TestA(t *testing.T) {\n\twait := testkit.Scale(time.Second)\n\ttime.Sleep(wait)\n\tt.Run(\"b\", func(t *testing.T) {\n\t\twait := 5 * time.Second\n\t\ttime.Sleep(wait)\n\t})\n}", 2},
		{"a name of a closure's parameter, the function's name scaled", "func TestA(t *testing.T) {\n\twait := testkit.Scale(time.Second)\n\tf := func(wait time.Duration) { time.Sleep(wait) }\n\tf(wait)\n}", 1},
		{"a name added to by a literal", "func TestA(t *testing.T) {\n\twait := testkit.Scale(time.Second)\n\twait += time.Second\n\ttime.Sleep(wait)\n}", 1},
		{"a name added to by a scale", "func TestA(t *testing.T) {\n\twait := testkit.Scale(time.Second)\n\twait += testkit.Scale(time.Second)\n\ttime.Sleep(wait)\n}", 0},
		{"a name that gives itself and a literal", "func TestA(t *testing.T) {\n\twait := testkit.Scale(time.Second)\n\twait = wait + 5*time.Second\n\ttime.Sleep(wait)\n}", 1},
		{"a name that gives itself and a literal in front", "func TestA(t *testing.T) {\n\twait := testkit.Scale(time.Second)\n\twait = 5*time.Second + wait\n\ttime.Sleep(wait)\n}", 1},
		{"a name that gives itself less a literal", "func TestA(t *testing.T) {\n\twait := testkit.Scale(time.Second)\n\twait = wait - time.Millisecond\n\ttime.Sleep(wait)\n}", 1},
		{"a name that gives itself and a literal in a sum", "func TestA(t *testing.T) {\n\twait := testkit.Scale(time.Second)\n\twait = (wait + wait/2) + 5*time.Second\n\ttime.Sleep(wait)\n}", 1},
		{"a name that gives itself and a scale", "func TestA(t *testing.T) {\n\twait := testkit.Scale(time.Second)\n\twait = wait + testkit.Scale(5*time.Second)\n\ttime.Sleep(wait)\n}", 0},
		{"a name that gives itself, doubled and halved", "func TestA(t *testing.T) {\n\twait := testkit.Scale(time.Second)\n\twait = wait*2 + wait/4\n\twait = time.Duration(float64(wait) * 1.5)\n\ttime.Sleep(wait)\n}", 0},
		{"a name that gives itself again", "func TestA(t *testing.T) {\n\twait := testkit.Scale(time.Second)\n\twait *= 2\n\twait = wait + wait/2\n\ttime.Sleep(wait)\n}", 0},
		{"a name of a literal that gives itself again", "func TestA(t *testing.T) {\n\twait := time.Second\n\twait = wait + wait\n\ttime.Sleep(wait)\n}", 1},
		{"a name used twice, one of them a literal's", "func TestA(t *testing.T) {\n\ta := time.Second\n\ttime.Sleep(a + a)\n}", 1},
		{"a range variable", "func TestA(t *testing.T) {\n\tfor _, d := range []time.Duration{time.Second} {\n\t\ttime.Sleep(d)\n\t}\n}", 1},
		{"a function with a return that is no scale", "func nap(long bool) time.Duration {\n\tif long {\n\t\treturn testkit.Scale(time.Second)\n\t}\n\treturn time.Second\n}\n\nfunc TestA(t *testing.T) {\n\ttime.Sleep(nap(true))\n}", 1},
		{"a function of which every return is scaled", "func nap(long bool) time.Duration {\n\tif long {\n\t\treturn testkit.Scale(time.Minute)\n\t}\n\treturn testkit.Scale(time.Second)\n}\n\nfunc TestA(t *testing.T) {\n\ttime.Sleep(nap(true))\n}", 0},
		{"a function that returns a scaled local variable", "func nap() time.Duration {\n\tw := testkit.Scale(time.Second)\n\treturn w\n}\n\nfunc TestA(t *testing.T) {\n\ttime.Sleep(nap())\n}", 0},
		{"a function that returns a local variable with a literal in it", "func nap() time.Duration {\n\tw := testkit.Scale(time.Second)\n\tw = time.Second\n\treturn w\n}\n\nfunc TestA(t *testing.T) {\n\ttime.Sleep(nap())\n}", 1},
		{"a function that returns a scale of a scale", "func nap() time.Duration { return mid() }\n\nfunc mid() time.Duration { return testkit.Scale(time.Second) }\n\nfunc TestA(t *testing.T) {\n\ttime.Sleep(nap())\n}", 0},
		{"min of a scale and a literal: not read", "func TestA(t *testing.T) {\n\ttime.Sleep(min(testkit.Scale(time.Second), 10*time.Millisecond))\n}", 0},
		{"a field of a struct with one scaled field: not read", "type w struct{ long, short time.Duration }\n\nfunc TestA(t *testing.T) {\n\tp := w{long: testkit.Scale(time.Second), short: time.Millisecond}\n\ttime.Sleep(p.short)\n}", 0},
		{"a variable that is the child's input: not scaled in the function", "func TestA(t *testing.T) {\n\tms := 5\n\t<-time.After(time.Duration(ms) * time.Millisecond)\n}", 1},
	} {
		got := problemsOf(t, map[string]string{"p/p_test.go": unscaledHead + c.body, "internal/testkit/testkit.go": kit})
		if len(got) != c.want {
			t.Errorf("%s: %d places, want %d: %q", c.name, len(got), c.want, got)
		}
	}
	// inside the kit's own package: Scale without a qualifier
	got := problemsOf(t, map[string]string{"internal/testkit/x_test.go": "package testkit\n\nimport (\n\t\"testing\"\n\t\"time\"\n)\n\nfunc TestA(t *testing.T) {\n\ttime.Sleep(Scale(time.Second))\n}\n", "internal/testkit/testkit.go": kit})
	if len(got) != 0 {
		t.Errorf("a Scale inside the kit's package: %q", got)
	}
}

// TestUnscaledWaitsImports holds the guard to the packages by their own
// names: an import under an alias is read as the package it is.
func TestUnscaledWaitsImports(t *testing.T) {
	const head = "package p\n\nimport (\n\tcx \"context\"\n\ttm \"time\"\n\n\ttk \"go.metaworx.ch/massimo/internal/testkit\"\n)\n\n"
	for _, c := range []struct {
		name string
		body string
		want int
	}{
		{"a sleep", "func TestA() {\n\ttm.Sleep(tm.Second)\n}", 1},
		{"a sleep of a scale", "func TestA() {\n\ttm.Sleep(tk.Scale(tm.Second))\n}", 0},
		{"a context timeout", "func TestA() {\n\tcx.WithTimeout(nil, 2*tm.Second)\n}", 1},
		{"a deadline", "func TestA() {\n\tcx.WithDeadline(nil, tm.Now().Add(tm.Minute))\n}", 1},
		{"an elapsed guard", "func TestA() {\n\tstart := tm.Now()\n\tif tm.Since(start) > tm.Second {\n\t}\n}", 1},
		{"an elapsed variable from Now().Sub", "func TestA() {\n\tstart := tm.Now()\n\ttook := tm.Now().Sub(start)\n\tif took > tm.Second {\n\t}\n}", 1},
		{"a duration of a conversion", "func TestA() {\n\ttm.Sleep(tm.Duration(3) * tm.Second)\n}", 1},
	} {
		if got := problemsOf(t, map[string]string{"p/p_test.go": head + c.body, "internal/testkit/testkit.go": "package testkit\n\nimport \"time\"\n\nfunc Scale(d time.Duration) time.Duration { return d }\n"}); len(got) != c.want {
			t.Errorf("%s: %d places, want %d: %q", c.name, len(got), c.want, got)
		}
	}
}

// TestUnscaledWaitsPackages holds the guard to a function by the directory of
// its package: two packages of one name, as every main is, do not read each
// other's functions.
func TestUnscaledWaitsPackages(t *testing.T) {
	const kit = "package testkit\n\nimport \"time\"\n\nfunc Scale(d time.Duration) time.Duration { return d }\n"
	const head = "package main\n\nimport (\n\t\"testing\"\n\t\"time\"\n\n\t\"go.metaworx.ch/massimo/internal/testkit\"\n)\n\n"
	const scaled = "func nap() time.Duration { return testkit.Scale(time.Second) }\n\n"
	const literal = "func nap() time.Duration { return time.Second }\n\n"
	const use = "func TestA(t *testing.T) {\n\ttime.Sleep(nap())\n}\n"
	for _, c := range []struct {
		name string
		srcs map[string]string
		want int
	}{
		{"two mains, the same name, one scaled", map[string]string{"cmd/a/a_test.go": head + scaled + use, "cmd/b/b_test.go": head + literal + use}, 1},
		{"two mains, the same name, both scaled", map[string]string{"cmd/a/a_test.go": head + scaled + use, "cmd/b/b_test.go": head + scaled + use}, 0},
		{"the function in a file of the package that is no test", map[string]string{"cmd/a/a.go": head[:strings.Index(head, "import")] + "import \"time\"\n\nimport \"go.metaworx.ch/massimo/internal/testkit\"\n\n" + scaled, "cmd/a/a_test.go": head + use, "cmd/b/b_test.go": head + literal + use}, 1},
		{"an external test package of the same directory", map[string]string{"cmd/a/a.go": "package a\n\nimport (\n\t\"time\"\n\n\t\"go.metaworx.ch/massimo/internal/testkit\"\n)\n\nfunc Nap() time.Duration { return testkit.Scale(time.Second) }\n",
			"cmd/a/x_test.go": "package a_test\n\nimport (\n\t\"testing\"\n\t\"time\"\n\n\t\"go.metaworx.ch/massimo/cmd/a\"\n)\n\nfunc TestA(t *testing.T) {\n\ttime.Sleep(a.Nap())\n}\n"}, 0},
		{"a function of an imported package, its name that of another", map[string]string{
			"x/util/util.go": "package util\n\nimport \"time\"\n\nfunc Nap() time.Duration { return time.Second }\n",
			"y/util/util.go": "package util\n\nimport (\n\t\"time\"\n\n\t\"go.metaworx.ch/massimo/internal/testkit\"\n)\n\nfunc Nap() time.Duration { return testkit.Scale(time.Second) }\n",
			"a/a_test.go":    "package a\n\nimport (\n\t\"testing\"\n\t\"time\"\n\n\t\"go.metaworx.ch/massimo/x/util\"\n)\n\nfunc TestA(t *testing.T) {\n\ttime.Sleep(util.Nap())\n}\n",
			"b/b_test.go":    "package b\n\nimport (\n\t\"testing\"\n\t\"time\"\n\n\t\"go.metaworx.ch/massimo/y/util\"\n)\n\nfunc TestB(t *testing.T) {\n\ttime.Sleep(util.Nap())\n}\n"}, 1},
		{"a function that returns a struct with a scaled field: not a scale", map[string]string{"cmd/a/a_test.go": head + "type opts struct{ d time.Duration }\n\nfunc cfg() opts { return opts{d: testkit.Scale(time.Second)} }\n\nfunc TestA(t *testing.T) {\n\ttime.Sleep(cfg().d)\n}\n"}, 1},
	} {
		c.srcs["internal/testkit/testkit.go"] = kit
		if got := problemsOf(t, c.srcs); len(got) != c.want {
			t.Errorf("%s: %d places, want %d: %q", c.name, len(got), c.want, got)
		}
	}
}

// TestUnscaledWaitsComment holds the guard to the comment: where it counts,
// where it does not, and what it must name.
func TestUnscaledWaitsComment(t *testing.T) {
	const helper = "func callWith() {}\n\ntype Watch struct{}\n\nfunc (Watch) Never() {}\n\n"
	for _, c := range []struct {
		name string
		body string
		want string // "" for a pass, else a part of the message
	}{
		{"a comment on the line above", "func TestA(t *testing.T) {\n\t// Built by hand, not through callWith: the request sets the Host.\n\ttime.Sleep(time.Second)\n}", ""},
		{"a comment after the call", "func TestA(t *testing.T) {\n\ttime.Sleep(time.Second) // Built by hand, not through callWith: the request sets the Host.\n}", ""},
		{"a comment in a group above", "func TestA(t *testing.T) {\n\t// The first line of the group.\n\t// Built by hand, not through callWith: the request sets\n\t// the Host, which the map cannot.\n\ttime.Sleep(time.Second)\n}", ""},
		{"a reason that goes on in the lines below", "func TestA(t *testing.T) {\n\t// Built by hand, not through callWith:\n\t// the request sets the Host.\n\ttime.Sleep(time.Second)\n}", ""},
		{"a comment above the statement's first line", "func TestA(t *testing.T) {\n\t// Built by hand, not through callWith: the request sets the Host.\n\tif time.Since(time.Now()) > 2*time.Second {\n\t}\n}", ""},
		{"a comment above the case", "func TestA(t *testing.T) {\n\tselect {\n\t// Built by hand, not through callWith: the request sets the Host.\n\tcase <-time.After(time.Second):\n\t}\n}", ""},
		{"a comment above a go statement", "func TestA(t *testing.T) {\n\t// Built by hand, not through callWith: the request sets the Host.\n\tgo func() { time.Sleep(time.Second) }()\n}", ""},
		{"the helper of a type: Type.X", "func TestA(t *testing.T) {\n\t// Built by hand, not through Watch.Never: the window has no end.\n\ttime.Sleep(time.Second)\n}", ""},
		{"the helper of a package: pkg.X", "func TestA(t *testing.T) {\n\t// Built by hand, not through p.callWith: the request sets the Host.\n\ttime.Sleep(time.Second)\n}", ""},
		{"the helper of a package's type: pkg.Type.X", "func TestA(t *testing.T) {\n\t// Built by hand, not through p.Watch.Never: the window has no end.\n\ttime.Sleep(time.Second)\n}", ""},
		{"a method named alone", "func TestA(t *testing.T) {\n\t// Built by hand, not through Never: the window has no end.\n\ttime.Sleep(time.Second)\n}", ""},
		{"a helper that is not declared", "func TestA(t *testing.T) {\n\t// Built by hand, not through callWth: the request sets the Host.\n\ttime.Sleep(time.Second)\n}", `names "callWth", which no function or method of the module declares`},
		{"a helper of a type that has no such method", "func TestA(t *testing.T) {\n\t// Built by hand, not through Watch.Await: the window has no end.\n\ttime.Sleep(time.Second)\n}", `names "Watch.Await"`},
		{"a helper of another package", "func TestA(t *testing.T) {\n\t// Built by hand, not through q.callWith: the request sets the Host.\n\ttime.Sleep(time.Second)\n}", `names "q.callWith"`},
		{"no reason", "func TestA(t *testing.T) {\n\t// Built by hand, not through callWith:\n\ttime.Sleep(time.Second)\n}", "gives no reason"},
		{"a reason of two words", "func TestA(t *testing.T) {\n\t// Built by hand, not through callWith: no end.\n\ttime.Sleep(time.Second)\n}", "gives no reason"},
		{"the old form with no helper", "func TestA(t *testing.T) {\n\t// Built by hand: the request sets the Host.\n\ttime.Sleep(time.Second)\n}", "is not of the form"},
		{"a helper with no colon", "func TestA(t *testing.T) {\n\t// Built by hand, not through callWith the request sets the Host.\n\ttime.Sleep(time.Second)\n}", "is not of the form"},
		{"a comment two lines above, a blank line between", "func TestA(t *testing.T) {\n\t// Built by hand, not through callWith: the request sets the Host.\n\n\ttime.Sleep(time.Second)\n}", "waits by a literal, unscaled"},
		{"a comment of another kind above", "func TestA(t *testing.T) {\n\t// A pace, not a wait.\n\ttime.Sleep(time.Second)\n}", "waits by a literal, unscaled"},
		{"a comment after the line before: not this site's", "func TestA(t *testing.T) {\n\tx := 1 // Built by hand, not through callWith: the request sets the Host.\n\ttime.Sleep(time.Second)\n\t_ = x\n}", "waits by a literal, unscaled"},
		{"a comment below the call", "func TestA(t *testing.T) {\n\ttime.Sleep(time.Second)\n\t// Built by hand, not through callWith: the request sets the Host.\n}", "waits by a literal, unscaled"},
		{"a comment on the site above only: the second site has none", "func TestA(t *testing.T) {\n\t// Built by hand, not through callWith: the request sets the Host.\n\ttime.Sleep(time.Second)\n\ttime.Sleep(time.Second)\n}", ":21: "},
	} {
		got := problemsOf(t, map[string]string{"p/p_test.go": unscaledHead + helper + c.body})
		switch {
		case c.want == "" && len(got) != 0:
			t.Errorf("%s: failed: %q", c.name, got)
		case c.want != "" && (len(got) != 1 || !strings.Contains(got[0], c.want)):
			t.Errorf("%s: %q, want one place with %q", c.name, got, c.want)
		}
	}
	// the helper's declaration may stand in another file, a test file or not
	got := problemsOf(t, map[string]string{
		"p/p_test.go": unscaledHead + "func TestA(t *testing.T) {\n\t// Built by hand, not through callWith: the request sets the Host.\n\ttime.Sleep(time.Second)\n}",
		"p/help.go":   "package p\n\nfunc callWith() {}\n",
	})
	if len(got) != 0 {
		t.Errorf("a helper declared in another file: %q", got)
	}
}

// TestBuiltByHandParse holds the comment's reader to its form.
func TestBuiltByHandParse(t *testing.T) {
	group := func(lines ...string) *ast.CommentGroup {
		g := &ast.CommentGroup{}
		for _, l := range lines {
			g.List = append(g.List, &ast.Comment{Text: l})
		}
		return g
	}
	for _, c := range []struct {
		name  string
		lines []string
		ok    bool
		want  builtByHand
	}{
		{"the form", []string{"// Built by hand, not through callWith: it sets the Host."}, true, builtByHand{helper: "callWith", reason: "it sets the Host."}},
		{"a kit function", []string{"// Built by hand, not through testkit.Never: nothing ends it."}, true, builtByHand{helper: "testkit.Never", reason: "nothing ends it."}},
		{"a method", []string{"//Built by hand, not through Watch.Never:  no end   exists."}, true, builtByHand{helper: "Watch.Never", reason: "no end   exists."}},
		{"a reason on, in the lines below", []string{"// Why: x.", "// Built by hand, not through send: a stream's", "// first byte."}, true, builtByHand{helper: "send", reason: "a stream's first byte."}},
		{"none", []string{"// A pace, not a wait."}, false, builtByHand{}},
		{"a block comment is none", []string{"/* Built by hand, not through x: some reason. */"}, false, builtByHand{}},
	} {
		got, ok := parseBuiltByHand(group(c.lines...))
		if ok != c.ok || got != c.want {
			t.Errorf("%s: %+v %v, want %+v %v", c.name, got, ok, c.want, c.ok)
		}
	}
	got, ok := parseBuiltByHand(group("// Built by hand: it sets the Host."))
	if !ok || got.helper != "" || !strings.Contains(got.bad, "is not of the form") {
		t.Errorf("the old form: %+v %v", got, ok)
	}
	if got, _ := parseBuiltByHand(group("// Built by hand, not through callWith")); got.bad == "" {
		t.Errorf("no colon: %+v", got)
	}
}
