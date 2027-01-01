// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"

	"gopkg.in/yaml.v3"

	"go.metaworx.ch/massimo/internal/cubelan"
)

// route is one registered /api route: the method, the path pattern, the
// capability it needs and its scope mode (route_modes.go).
type route struct {
	method, path, capability string
	mode                     routeMode
}

// recordedRoutes is the routes register recorded on a constructed server,
// built once per test binary: New runs routes() and nothing needs to listen
// (AP Apartments v1.5, Block 10, part 10e).
var recordedRoutes = sync.OnceValue(func() []route {
	s := New(Options{Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
	var out []route
	for _, ri := range s.routeInfos() {
		if strings.HasPrefix(ri.Path, "/api/v1/") {
			out = append(out, route{method: ri.Method, path: ri.Path, capability: ri.Capability, mode: ri.Mode})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].path != out[j].path {
			return out[i].path < out[j].path
		}
		return out[i].method < out[j].method
	})
	return out
})

// registeredRoutes is the list register recorded, a copy: every /api route
// of a server with its capability and mode, as the registrars gave them.
func registeredRoutes(t *testing.T) []route {
	t.Helper()
	out := slices.Clone(recordedRoutes())
	if len(out) == 0 {
		t.Fatal("no route recorded")
	}
	return out
}

// readOpenAPI reads docs/api-v1-openapi.yaml: its text, and the
// document it parses to.
func readOpenAPI(t *testing.T) ([]byte, map[string]any) {
	t.Helper()
	spec, err := os.ReadFile("../../docs/api-v1-openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := yaml.Unmarshal(spec, &doc); err != nil {
		t.Fatalf("docs/api-v1-openapi.yaml does not parse: %v", err)
	}
	return spec, doc
}

// TestBudgetSchemaNamesItsFields checks that the schema Budget of
// docs/api-v1-openapi.yaml names every JSON field the server sends of
// cubelan.Budget, so that the types generated from it lack none.
func TestBudgetSchemaNamesItsFields(t *testing.T) {
	t.Parallel()
	_, doc := readOpenAPI(t)
	components, _ := doc["components"].(map[string]any)
	schemas, _ := components["schemas"].(map[string]any)
	budget, _ := schemas["Budget"].(map[string]any)
	properties, _ := budget["properties"].(map[string]any)
	for _, f := range reflect.VisibleFields(reflect.TypeFor[cubelan.Budget]()) {
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if _, ok := properties[name]; !ok {
			t.Errorf("docs/api-v1-openapi.yaml: schema Budget has no property %q, the JSON name of cubelan.Budget.%s", name, f.Name)
		}
	}
}

// TestOpenAPICoversRoutes checks that every /api route registered on the
// server (the list register recorded) has its operation in
// docs/api-v1-openapi.yaml with the same capability as x-capability,
// and the other way round, so the three cannot drift apart.
func TestOpenAPICoversRoutes(t *testing.T) {
	t.Parallel()
	registered, modes := map[string]string{}, map[string]string{}
	for _, r := range registeredRoutes(t) {
		registered[r.method+" "+r.path] = r.capability
		modes[r.method+" "+r.path] = r.mode.String()
	}
	// The description parses, and every reference into components
	// resolves: a parameter pasted into the wrong place breaks both.
	spec, doc := readOpenAPI(t)
	var walk func(path string, v any)
	walk = func(path string, v any) {
		switch v := v.(type) {
		case map[string]any:
			for k, e := range v {
				if k == "$ref" {
					if ref, ok := e.(string); ok && !resolves(doc, ref) {
						t.Errorf("%s: %s does not resolve", path, ref)
					}
					continue
				}
				walk(path+"/"+k, e)
			}
		case []any:
			for i, e := range v {
				walk(path+"/"+strconv.Itoa(i), e)
			}
		}
	}
	walk("", doc)
	documented := map[string]string{}     // "METHOD /path" to x-capability
	documentedMode := map[string]string{} // to x-mode, absent where the operation is unscoped
	seen := map[string]bool{}
	path, op := "", ""
	for _, line := range strings.Split(string(spec), "\n") {
		switch {
		case strings.HasPrefix(line, "  /api/v1/") && strings.HasSuffix(line, ":"):
			path = strings.TrimSuffix(strings.TrimSpace(line), ":")
			if seen[path] {
				// YAML parsers keep only the last of duplicate keys, so
				// the methods of the first would be lost.
				t.Errorf("path %s appears twice in docs/api-v1-openapi.yaml; list all its methods under one key", path)
			}
			seen[path] = true
			op = ""
		case strings.HasPrefix(line, "  /") || strings.HasPrefix(line, "components:"):
			path, op = "", ""
		case path != "" && regexp.MustCompile(`^    (get|put|patch|post|delete):$`).MatchString(line):
			op = strings.ToUpper(strings.TrimSuffix(strings.TrimSpace(line), ":")) + " " + path
			documented[op] = ""
		case op != "" && strings.HasPrefix(line, "      x-capability: "):
			documented[op] = strings.TrimSpace(strings.TrimPrefix(line, "      x-capability: "))
		case op != "" && strings.HasPrefix(line, "      x-mode: "):
			documentedMode[op] = strings.TrimSpace(strings.TrimPrefix(line, "      x-mode: "))
		}
	}
	if len(documented) == 0 {
		t.Fatal("no documented operation found")
	}
	for r, c := range registered {
		dc, ok := documented[r]
		switch {
		case !ok:
			t.Errorf("route %s is not in docs/api-v1-openapi.yaml", r)
		case dc != c:
			t.Errorf("route %s needs %q, docs/api-v1-openapi.yaml says x-capability %q", r, c, dc)
		}
		// x-mode says the scope mode of an operation that is not unscoped; its
		// absence says unscoped (AP Apartments v1.5, Block 10, part 10e)
		wantMode := modes[r]
		if wantMode == "unscoped" {
			wantMode = ""
		}
		if documentedMode[r] != wantMode {
			t.Errorf("route %s has the mode %q, docs/api-v1-openapi.yaml says x-mode %q (absent for unscoped)", r, modes[r], documentedMode[r])
		}
	}
	for r := range documented {
		if _, ok := registered[r]; !ok {
			t.Errorf("documented operation %s has no route", r)
		}
	}
}

// Both log routes describe the same filters for the setpoint changes and a
// room.
func TestOpenAPILogFilters(t *testing.T) {
	t.Parallel()
	spec, err := os.ReadFile("../../docs/api-v1-openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Paths map[string]struct {
			Get struct {
				Parameters []struct {
					Name   string `yaml:"name"`
					Schema struct {
						Enum []string `yaml:"enum"`
					} `yaml:"schema"`
				} `yaml:"parameters"`
			} `yaml:"get"`
		} `yaml:"paths"`
	}
	if err := yaml.Unmarshal(spec, &doc); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/api/v1/cubes/{sn}/log", "/api/v1/log"} {
		have := map[string]string{}
		for _, p := range doc.Paths[path].Get.Parameters {
			have[p.Name] = strings.Join(p.Schema.Enum, " ")
		}
		if have["setpoints"] != "all no_program" {
			t.Errorf("%s: setpoints %q", path, have["setpoints"])
		}
		if _, ok := have["room"]; !ok {
			t.Errorf("%s: no room", path)
		}
	}
}

// queryKeys reads the query keys that the function name of the file
// reads from its request's URL.Query(): by Get, by Has and by an index,
// each a string literal. Any other use of the query fails the test, so
// that a function that reads keys for this one cannot hide them.
func queryKeys(t *testing.T, file, name string) map[string]bool {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var fn *ast.FuncDecl
	for _, d := range f.Decls {
		if d, ok := d.(*ast.FuncDecl); ok && d.Recv == nil && d.Name.Name == name {
			fn = d
		}
	}
	if fn == nil {
		t.Fatalf("%s has no function %s", file, name)
	}
	// isQuery says whether an expression is <x>.URL.Query().
	isQuery := func(e ast.Expr) bool {
		call, ok := e.(*ast.CallExpr)
		if !ok {
			return false
		}
		query, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || query.Sel.Name != "Query" {
			return false
		}
		url, ok := query.X.(*ast.SelectorExpr)
		return ok && url.Sel.Name == "URL"
	}
	query, read := "", map[ast.Node]bool{} // the query's variable, and the uses that are read
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if a, ok := n.(*ast.AssignStmt); ok && len(a.Lhs) == 1 && len(a.Rhs) == 1 && isQuery(a.Rhs[0]) {
			if id, ok := a.Lhs[0].(*ast.Ident); ok && query == "" {
				query, read[a.Lhs[0]], read[a.Rhs[0]] = id.Name, true, true
			}
		}
		return true
	})
	keys := map[string]bool{}
	isRead := func(e ast.Expr) bool {
		if id, ok := e.(*ast.Ident); ok && query != "" && id.Name == query {
			return true
		}
		return isQuery(e)
	}
	key := func(of, k ast.Expr) {
		if lit, ok := k.(*ast.BasicLit); ok && lit.Kind == token.STRING {
			if s, err := strconv.Unquote(lit.Value); err == nil {
				keys[s], read[of] = true, true
			}
		}
	}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CallExpr:
			if sel, ok := n.Fun.(*ast.SelectorExpr); ok && (sel.Sel.Name == "Get" || sel.Sel.Name == "Has") && len(n.Args) == 1 && isRead(sel.X) {
				key(sel.X, n.Args[0])
			}
		case *ast.IndexExpr:
			if isRead(n.X) {
				key(n.X, n.Index)
			}
		}
		return true
	})
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if e, ok := n.(ast.Expr); ok && isRead(e) && !read[e] {
			t.Errorf("%s: %s uses the query other than by Get, Has or an index with a literal key, so its keys cannot be read here",
				fset.Position(e.Pos()), name)
		}
		return true
	})
	if len(keys) == 0 {
		t.Fatalf("%s: %s reads no query key: the reading is broken", file, name)
	}
	return keys
}

// queryParameters are the names of the in: query parameters that the
// description gives the GET of path, its own and the path's, a $ref into
// components followed.
func queryParameters(t *testing.T, doc map[string]any, path string) map[string]bool {
	t.Helper()
	paths, _ := doc["paths"].(map[string]any)
	item, _ := paths[path].(map[string]any)
	get, ok := item["get"].(map[string]any)
	if !ok {
		t.Fatalf("docs/api-v1-openapi.yaml has no GET %s", path)
	}
	components, _ := doc["components"].(map[string]any)
	named, _ := components["parameters"].(map[string]any)
	ofPath, _ := item["parameters"].([]any)
	ofGet, _ := get["parameters"].([]any)
	out := map[string]bool{}
	for _, p := range slices.Concat(ofPath, ofGet) {
		param, _ := p.(map[string]any)
		if ref, ok := param["$ref"].(string); ok {
			key, ok := strings.CutPrefix(ref, "#/components/parameters/")
			if param, _ = named[key].(map[string]any); !ok || param == nil {
				t.Fatalf("docs/api-v1-openapi.yaml: GET %s: %s is no parameter of components", path, ref)
			}
		}
		if name, _ := param["name"].(string); param["in"] == "query" {
			out[name] = true
		}
	}
	return out
}

// TestLogQueryParametersDocumented checks that the query keys
// parseLogQuery reads are the query parameters that
// docs/api-v1-openapi.yaml gives both routes of the log, each way.
func TestLogQueryParametersDocumented(t *testing.T) {
	t.Parallel()
	keys := queryKeys(t, "log.go", "parseLogQuery")
	_, doc := readOpenAPI(t)
	for _, route := range []string{"/api/v1/cubes/{sn}/log", "/api/v1/log"} {
		documented := queryParameters(t, doc, route)
		for _, k := range slices.Sorted(maps.Keys(keys)) {
			if !documented[k] {
				t.Errorf("parseLogQuery reads %q, which docs/api-v1-openapi.yaml does not give GET %s", k, route)
			}
		}
		for _, k := range slices.Sorted(maps.Keys(documented)) {
			if !keys[k] {
				t.Errorf("docs/api-v1-openapi.yaml gives GET %s the query parameter %q, which parseLogQuery does not read", route, k)
			}
		}
	}
}

// capabilityTableHeader is the header of the table of capabilities and
// the routes each guards, which docs/api-v1.md ("Authentication") keeps.
const capabilityTableHeader = "| Capability | Allows | Routes |"

// The table's cells: a row's key, a route mention of its Routes cell
// (methods before it, each a code span joined by "/", share its path),
// a method's code span, and any code span.
var (
	capabilityKey = regexp.MustCompile("^`([a-z.]+)`$")
	routeMention  = regexp.MustCompile("((?:`(?:GET|PUT|PATCH|POST|DELETE)`/)*)`(GET|PUT|PATCH|POST|DELETE) ([^`]*)`")
	routeMethod   = regexp.MustCompile("`(GET|PUT|PATCH|POST|DELETE)`")
	codeSpan      = regexp.MustCompile("`([^`]*)`")
)

// headerLine says whether a line is the capability table's header.
func headerLine(l string) bool {
	return strings.TrimSpace(l) == capabilityTableHeader
}

// mention is one route a row of the capability table names: the text
// it was read from, its methods, and its path, … standing for any
// characters.
type mention struct {
	text    string
	methods []string
	path    *regexp.Regexp
}

// names says whether the mention names route r.
func (m mention) names(r route) bool {
	return slices.Contains(m.methods, r.method) && m.path.MatchString(r.path)
}

// capabilityTable reads the table of docs/api-v1.md: the rows' keys in
// their order, and each row's route mentions.
func capabilityTable(t *testing.T, doc string) ([]string, map[string][]mention) {
	t.Helper()
	lines := strings.Split(doc, "\n")
	start := slices.IndexFunc(lines, headerLine)
	if start < 0 {
		t.Fatalf("docs/api-v1.md has no table %q", capabilityTableHeader)
	}
	var keys []string
	rows := map[string][]mention{}
	for _, l := range lines[min(start+2, len(lines)):] {
		l = strings.TrimSpace(l)
		if !strings.HasPrefix(l, "|") {
			break
		}
		cells := strings.Split(strings.TrimSuffix(strings.TrimPrefix(l, "|"), "|"), "|")
		if len(cells) != 3 {
			t.Errorf("docs/api-v1.md: a row of the capability table has %d cells, not 3: %s", len(cells), l)
			continue
		}
		m := capabilityKey.FindStringSubmatch(strings.TrimSpace(cells[0]))
		if m == nil {
			t.Errorf("docs/api-v1.md: row %s: the first cell is no capability's key in a code span", strings.TrimSpace(cells[0]))
			continue
		}
		if _, twice := rows[m[1]]; twice {
			t.Errorf("docs/api-v1.md: row %s appears twice", m[1])
			continue
		}
		keys = append(keys, m[1])
		rows[m[1]] = mentions(t, m[1], cells[2])
	}
	return keys, rows
}

// mentions reads the route mentions of row key's Routes cell; a code
// span left over that is a method or a path is an error.
func mentions(t *testing.T, key, cell string) []mention {
	t.Helper()
	out := []mention{}
	for _, m := range routeMention.FindAllStringSubmatch(cell, -1) {
		if !strings.HasPrefix(m[3], "/api/v1/") && !strings.HasPrefix(m[3], "…") {
			t.Errorf("docs/api-v1.md: row %s: %s: a path starts with /api/v1/ or …", key, m[0])
			continue
		}
		var methods []string
		for _, mm := range routeMethod.FindAllStringSubmatch(m[1], -1) {
			methods = append(methods, mm[1])
		}
		parts := strings.Split(m[3], "…")
		for i, p := range parts {
			parts[i] = regexp.QuoteMeta(p)
		}
		out = append(out, mention{
			text:    m[0],
			methods: append(methods, m[2]),
			path:    regexp.MustCompile("^" + strings.Join(parts, ".*") + "$"),
		})
	}
	for _, s := range codeSpan.FindAllStringSubmatch(routeMention.ReplaceAllString(cell, ""), -1) {
		if routeMethod.MatchString(s[0]) || strings.HasPrefix(s[1], "/") || strings.HasPrefix(s[1], "…") {
			t.Errorf("docs/api-v1.md: row %s: %s is no route of the form `METHOD path`", key, s[0])
		}
	}
	return out
}

// TestCapabilityTableCoversRoutes checks the table of capabilities in
// docs/api-v1.md ("Authentication") against the package: it is the only
// such table under docs/, its rows are the capabilities of auth.go in
// their order, every route a row names is registered, and every route
// registered with a capability is named in that capability's row. A row
// may name a route registered with another capability, where a handler,
// or allowed in auth.go, checks its own as well; of such a route only
// that it exists is checked.
func TestCapabilityTableCoversRoutes(t *testing.T) {
	t.Parallel()
	const apiDoc = "../../docs/api-v1.md"
	doc, err := os.ReadFile(apiDoc)
	if err != nil {
		t.Fatal(err)
	}
	err = filepath.WalkDir("../../docs", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".md") || filepath.ToSlash(path) == apiDoc {
			return err
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if slices.ContainsFunc(strings.Split(string(b), "\n"), headerLine) {
			t.Errorf("%s has a table %q too; it is kept in docs/api-v1.md alone", strings.TrimPrefix(filepath.ToSlash(path), "../../"), capabilityTableHeader)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	keys, rows := capabilityTable(t, string(doc))
	for _, k := range keys {
		if !validCapability(k) {
			t.Errorf("docs/api-v1.md: row %s is no capability of auth.go's capabilities", k)
		}
	}
	var want []string
	for _, c := range capabilities {
		if _, ok := rows[c]; ok {
			want = append(want, c)
		} else {
			t.Errorf("docs/api-v1.md: capability %s has no row", c)
		}
	}
	got := slices.DeleteFunc(slices.Clone(keys), func(k string) bool { return !validCapability(k) })
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("docs/api-v1.md: row %d is %s, where auth.go's capabilities has %s", i+1, got[i], want[i])
			break
		}
	}

	routes := registeredRoutes(t)
	for _, k := range keys {
		for _, m := range rows[k] {
			for _, method := range m.methods {
				one := mention{text: m.text, methods: []string{method}, path: m.path}
				if !slices.ContainsFunc(routes, one.names) {
					t.Errorf("docs/api-v1.md: row %s: %s: no %s route has that path", k, m.text, method)
				}
			}
		}
	}
	for _, r := range routes {
		if r.capability == capNone || r.capability == capAny || r.capability == capOwner {
			continue
		}
		ms, ok := rows[r.capability]
		switch {
		case !ok:
			t.Errorf("route %s %s needs %s, which has no row in docs/api-v1.md", r.method, r.path, r.capability)
		case !slices.ContainsFunc(ms, func(m mention) bool { return m.names(r) }):
			t.Errorf("docs/api-v1.md: row %s names no route %s %s, registered with it", r.capability, r.method, r.path)
		}
	}
}

// resolves says whether a "#/components/..." reference names something
// in the document.
func resolves(doc map[string]any, ref string) bool {
	path, ok := strings.CutPrefix(ref, "#/")
	if !ok {
		return false
	}
	var cur any = doc
	for _, part := range strings.Split(path, "/") {
		m, ok := cur.(map[string]any)
		if !ok {
			return false
		}
		if cur, ok = m[part]; !ok {
			return false
		}
	}
	return true
}
