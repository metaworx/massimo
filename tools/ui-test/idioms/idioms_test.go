// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package idioms

import (
	"bufio"
	"bytes"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// suite is the UI suite's directory, the parent of this one.
const suite = ".."

// section is where the failures send a test's writer.
const section = "docs/ui-testing.md, section 1"

var (
	// fixedWaitRE is a fixed pause: Playwright's wait_for_timeout called.
	fixedWaitRE = regexp.MustCompile(`\.wait_for_timeout\(`)
	// plainRouteRE is a route of Playwright's own, a page's or a
	// context's; helpers.py's safe_route( and an unroute( are not.
	plainRouteRE = regexp.MustCompile(`\.route\(`)
	// axeRunRE is axe-core's Axe() made in a test file, to run it.
	axeRunRE = regexp.MustCompile(`\bAxe\(\)`)
	// toastTextRE is the rendered text of a message at the page's foot read
	// as Playwright's inner_text reads it: a selector of the column (the
	// kit's TOAST, #toasts) or of a part of a card (its title, text,
	// message, action, link, body or time) and, later in the line, an
	// inner_text call.
	toastTextRE = regexp.MustCompile(`(?:\bTOAST\b|#toasts|\.toast-(?:title|text|message|action|link|body|when))[^\n]*?\.inner_text\(`)
	// kitDefRE is a function or a class a kit file defines at its top level.
	kitDefRE = regexp.MustCompile(`^(?:async[ \t]+)?(?:def|class)[ \t]+([A-Za-z]\w*)`)
	// fixtureNameRE is a fixture decorator that gives the fixture a name of
	// its own: the tests ask for that name, not for the function's.
	fixtureNameRE = regexp.MustCompile(`^@(?:pytest\.)?fixture\(.*\bname\s*=\s*["'](\w+)["']`)
	// localDefRE is a name a test file defines, at any depth.
	localDefRE = regexp.MustCompile(`(?m)^[ \t]*(?:def|class)\s+(\w+)`)
	// stateRefRE is a field of the page's state, app.js's state, as a page
	// script names it: state.x, state.x.y, state.x[k]; whether it is
	// written is what comes before and after it (stateWrites).
	stateRefRE = regexp.MustCompile(`state\.\w+(?:\.\w+|\[[^\]\n]+\])*`)
	// assignRE is an assignment, compound or not, an increment or a
	// decrement, at the start of what follows a field: = but not == or =>.
	assignRE = regexp.MustCompile(`^(?:=(?:[^=>]|$)|\+\+|--|\*\*=|<<=|>>>=|>>=|&&=|\|\|=|\?\?=|[-+*/%&|^]=)`)
	// assignStateRE is Object.assign into the state or a field of it.
	assignStateRE = regexp.MustCompile(`\bObject\.assign\(\s*state\b`)
	// fillRE is a field typed by Playwright's fill.
	fillRE = regexp.MustCompile(`\.fill\(`)
	// syntheticChangeRE is a change event a test sends itself: Playwright's
	// dispatch_event of "change", a locator's or a page's with a selector,
	// or a page script's new Event("change").
	syntheticChangeRE = regexp.MustCompile(`dispatch_event\([^\n]*["']change["']|new Event\(\s*["']change["']`)
	// dispatchRE is Playwright's dispatch_event called, of any event.
	dispatchRE = regexp.MustCompile(`\.dispatch_event\(`)
	// commitRE is helpers.py's commit_field called.
	commitRE = regexp.MustCompile(`\bcommit_field\(`)
	// changeArgRE is the event "change" as an argument.
	changeArgRE = regexp.MustCompile(`^["']change["']$`)
	// timeoutRE is a time stated as a number, or numbers multiplied: a
	// call's timeout=, or a page's or a context's default
	// (set_default_timeout, set_default_navigation_timeout), Playwright's in
	// milliseconds; its group is the number.
	timeoutRE = regexp.MustCompile(`(?:\btimeout\s*=\s*|\bset_default(?:_navigation)?_timeout\(\s*)(` + product + `)`)
	// urlopenRE is a timeout stated as a number in urllib's urlopen, which
	// takes seconds, among its arguments, over one level of brackets and the
	// lines they take; its group is the number.
	urlopenRE = regexp.MustCompile(`\burlopen\((?:[^()]|\([^()]*\))*?\btimeout\s*=\s*(` + product + `)`)
	// deadlineRE is a wait written on the host's clock: a name set to
	// time.time() or time.monotonic() and a time more, or a while that runs
	// while less than a time has passed since.
	deadlineRE = regexp.MustCompile(`\b\w+\s*=\s*time\.(?:time|monotonic)\(\)\s*\+|\bwhile\b[^\n#]*\btime\.(?:time|monotonic)\(\)\s*-`)
	// defRE is a function's definition, with its indentation.
	defRE      = regexp.MustCompile(`^([ \t]*)(?:async[ \t]+)?def[ \t]`)
	listLineRE = regexp.MustCompile(`^(\w+\.py)\s+([0-9]+)$`)
	// testImportRE is an import from another test file, at any depth:
	// from test_x import names, the names in brackets over lines or
	// continued with a backslash; or import test_x.
	testImportRE = regexp.MustCompile(`(?m)^[ \t]*(?:from[ \t]+test_\w+[ \t]+import[ \t]*(\([^)]*\)|(?:[^\n\\]|\\\n)*)|import[ \t]+(test_\w+(?:[ \t]+as[ \t]+\w+)?))`)
	// removalRE is a user or a Cube taken off the server: the kit's
	// remove_user, or a DELETE whose path ends with the user or the Cube,
	// written in the string or added to it; a path under one (its tokens,
	// a backup) is not.
	removalRE = regexp.MustCompile(`\bremove_user\(|["']DELETE["'],\s*(?:f?["']api/v1/(?:users|cubes)/(?:\{[^{}\n]*\}|[^/"'{}\n]+)["']|` +
		`["']api/v1/(?:users|cubes)/["']\s*\+\s*(?:[\w.\[\]]|\([^()\n]*\))+)\s*[),]`)
)

// number is a number as Python writes it, and product numbers multiplied.
const (
	number  = `[0-9][0-9_]*(?:\.[0-9]*)?`
	product = number + `(?:\s*\*\s*` + number + `)*`
)

// longWait is the time in milliseconds from which a number is a wait: a
// shorter one is a window within a step.
const longWait = 1000

// mutators are the methods that change an array in place.
var mutators = map[string]bool{"push": true, "pop": true, "shift": true, "unshift": true, "splice": true, "sort": true,
	"reverse": true, "fill": true, "copyWithin": true}

// idiom is one old way of doing a thing that the guard counts per test
// file, against its list.
type idiom struct {
	what    string                     // the idiom, as a failure names it
	list    string                     // its list, in this directory
	instead string                     // what a test does instead
	find    func(text string) []string // its uses in a file's text
	named   bool                       // whether a failure names the uses found
	kit     bool                       // whether it is counted in the kit's files too, every .py of the suite
}

// literalTimeouts is find for a timeout stated as a number of longWait
// milliseconds or more (timeoutRE, urlopenRE), each as written, once.
func literalTimeouts(text string) []string {
	var out []string
	// count takes a match whose number counts unit milliseconds each.
	count := func(m []int, unit float64) {
		ms := unit
		for _, f := range strings.Split(text[m[2]:m[3]], "*") {
			n, err := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(f), "_", ""), 64)
			if err != nil {
				return
			}
			ms *= n
		}
		if ms >= longWait {
			out = append(out, strings.Join(strings.Fields(text[m[0]:m[1]]), " "))
		}
	}
	seconds := map[int]bool{} // where urlopen's numbers begin
	for _, m := range urlopenRE.FindAllStringSubmatchIndex(text, -1) {
		seconds[m[2]] = true
		count(m, 1000)
	}
	for _, m := range timeoutRE.FindAllStringSubmatchIndex(text, -1) {
		if !seconds[m[2]] {
			count(m, 1)
		}
	}
	return out
}

// testImports is find for the names a test file takes from another test
// file (from test_x import a, b as c; its brackets and continued lines
// too; import test_x is one): each name, as written, once per import.
func testImports(text string) []string {
	var out []string
	for _, m := range testImportRE.FindAllStringSubmatch(text, -1) {
		if m[2] != "" {
			out = append(out, m[2])
			continue
		}
		names := strings.NewReplacer("(", " ", ")", " ", "\\\n", " ").Replace(m[1])
		for _, line := range strings.Split(names, "\n") {
			line, _, _ = strings.Cut(line, "#")
			for _, n := range strings.Split(line, ",") {
				if n = strings.Join(strings.Fields(n), " "); n != "" {
					out = append(out, n)
				}
			}
		}
	}
	return out
}

// removedInFinally is find for the removals of a user or a Cube
// (removalRE) in a finally block, those handed to after_pages aside.
func removedInFinally(text string) []string {
	var out []string
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		first, ok := strings.CutPrefix(strings.TrimSpace(line), "finally:")
		if !ok {
			continue
		}
		block := []string{first}
		for _, next := range lines[i+1:] {
			t := strings.TrimSpace(next)
			if t == "" || strings.HasPrefix(t, "#") {
				continue
			}
			if indentOf(next) <= indentOf(line) {
				break
			}
			block = append(block, next)
		}
		for _, use := range removalRE.FindAllString(withoutCalls(strings.Join(block, "\n"), "after_pages"), -1) {
			out = append(out, strings.Join(strings.Fields(use), " "))
		}
	}
	return out
}

// withoutCalls is s without its calls of name, each with its brackets and
// all they hold, string literals skipped.
func withoutCalls(s, name string) string {
	for {
		i := strings.Index(s, name+"(")
		if i < 0 {
			return s
		}
		depth, k := 0, i+len(name)
		for ; k < len(s); k++ {
			switch c := s[k]; c {
			case '"', '\'':
				for k++; k < len(s) && (s[k] != c || s[k-1] == '\\'); k++ {
				}
			case '(':
				depth++
			case ')':
				depth--
			}
			if depth == 0 {
				break
			}
		}
		if k >= len(s) {
			return s[:i]
		}
		s = s[:i] + s[k+1:]
	}
}

// matches is find for a regular expression: each match, as matched.
func matches(re *regexp.Regexp) func(string) []string {
	return func(text string) []string { return re.FindAllString(text, -1) }
}

// localKitDefs is find for the local definitions of a name of kit:
// each name defined, as often as it is.
func localKitDefs(kit map[string]bool) func(string) []string {
	return func(text string) []string {
		var out []string
		for _, m := range localDefRE.FindAllStringSubmatch(text, -1) {
			if kit[m[1]] {
				out = append(out, m[1])
			}
		}
		return out
	}
}

// identOrDot is a byte that goes on a name or a member access before
// state: themeState.x and MassimoParts.log.state.x are not app.js's.
func identOrDot(c byte) bool {
	return c == '_' || c == '$' || c == '.' || '0' <= c && c <= '9' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z'
}

// stateWrites is find for the writes of the page's state in a page
// script: a field assigned (state.x = …, state.x.y += …, state.x[k] = …),
// incremented or decremented, deleted, changed in place by an array's
// method (state.x.push(…)), or the state or a field of it as
// Object.assign's target; each as written. A read (state.x === …) is
// none, and so is a Python dict named state (state["x"] = …).
func stateWrites(text string) []string {
	var out []string
	for _, m := range stateRefRE.FindAllStringIndex(text, -1) {
		s, e := m[0], m[1]
		if s > 0 && identOrDot(text[s-1]) {
			continue
		}
		ref := text[s:e]
		before := strings.TrimRight(text[:s], " \t")
		after := strings.TrimLeft(text[e:], " \t")
		deleted := strings.HasSuffix(before, "delete") &&
			(len(before) == len("delete") || !identOrDot(before[len(before)-len("delete")-1]))
		prefixed := strings.HasSuffix(before, "++") || strings.HasSuffix(before, "--") || deleted
		last := ref[strings.LastIndexByte(ref, '.')+1:]
		if prefixed || assignRE.MatchString(after) || mutators[last] && strings.HasPrefix(after, "(") {
			out = append(out, ref)
		}
	}
	return append(out, assignStateRE.FindAllString(text, -1)...)
}

// filledThenChanged is find for a fill followed by a synthetic change:
// a line with a .fill( that sends a synthetic change after the fill, or
// whose next line of code does (blank lines and comments skipped); or a
// fill whose locator expression gets a dispatch_event of "change" later
// in the same function, other statements between, before another fill
// or a commit_field of it (AP SteadyTests v1.6, Block 39). Each as the
// fill's line, "line n", once.
func filledThenChanged(text string) []string {
	var out []string
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		at := fillRE.FindStringIndex(line)
		if at == nil {
			continue
		}
		next := ""
		for _, l := range lines[i+1:] {
			if t := strings.TrimSpace(l); t != "" && !strings.HasPrefix(t, "#") {
				next = l
				break
			}
		}
		if syntheticChangeRE.MatchString(line[at[1]:]) || syntheticChangeRE.MatchString(next) || changedLater(lines, i, at) {
			out = append(out, fmt.Sprintf("line %d", i+1))
		}
	}
	return out
}

// changedLater reports whether the fill at at of line i is followed, in
// the function that holds it, by a dispatch_event of "change" on the
// same locator expression, before another fill or a commit_field of it.
func changedLater(lines []string, i int, at []int) bool {
	key, ok := callKey(lines[i], at, false)
	if !ok {
		return false
	}
	end := functionEnd(lines, i)
	for j := i; j < end; j++ {
		l := lines[j]
		from := 0
		if j == i {
			from = at[1] // after the fill's own call
		}
		for _, m := range dispatchRE.FindAllStringIndex(l, -1) {
			if m[0] >= from {
				if k, ok := callKey(l, m, true); ok && k == key {
					return true
				}
			}
		}
		for _, m := range fillRE.FindAllStringIndex(l, -1) {
			if m[0] >= from {
				if k, ok := callKey(l, m, false); ok && k == key {
					return false
				}
			}
		}
		for _, m := range commitRE.FindAllStringIndex(l, -1) {
			if m[0] >= from {
				if args := callArgs(l[m[1]:]); len(args) > 0 && normalized(args[0]) == key {
					return false
				}
			}
		}
	}
	return false
}

// callKey is the locator expression of the call to a method at at of
// line, .fill( or .dispatch_event(: its receiver, and where its first
// argument is a selector (page.fill("#a", v), page.dispatch_event("#a",
// "change")) the receiver and that selector. For a dispatch_event, ok is
// false unless its event is "change".
func callKey(line string, at []int, dispatch bool) (string, bool) {
	recv := receiver(line[:at[0]])
	if recv == "" {
		return "", false
	}
	args := callArgs(line[at[1]:])
	switch {
	case dispatch && len(args) >= 1 && changeArgRE.MatchString(args[0]):
		return recv, true
	case dispatch && len(args) >= 2 && changeArgRE.MatchString(args[1]):
		return recv + "(" + normalized(args[0]) + ")", true
	case dispatch:
		return "", false
	case len(args) >= 2:
		return recv + "(" + normalized(args[0]) + ")", true
	}
	return recv, true
}

// receiver is the expression that ends before: names, member accesses,
// calls and subscripts, string literals inside them; "" for none.
func receiver(before string) string {
	k := len(before)
	for k > 0 {
		c := before[k-1]
		switch {
		case c == ')' || c == ']':
			o := opener(before[:k])
			if o < 0 {
				return ""
			}
			k = o
		case identOrDot(c):
			k--
		default:
			return normalized(before[k:])
		}
	}
	return normalized(before[k:])
}

// opener is the index of the bracket that opens the one s ends with,
// string literals skipped; -1 where there is none.
func opener(s string) int {
	depth := 0
	for k := len(s) - 1; k >= 0; k-- {
		switch c := s[k]; c {
		case '"', '\'':
			for k--; k >= 0 && (s[k] != c || k > 0 && s[k-1] == '\\'); k-- {
			}
			if k < 0 {
				return -1
			}
		case ')', ']':
			depth++
		case '(', '[':
			depth--
			if depth == 0 {
				return k
			}
		}
	}
	return -1
}

// callArgs splits the arguments of a call whose text after its "(" is s,
// on the same line, at the commas outside brackets and string literals.
func callArgs(s string) []string {
	var out []string
	depth, start := 0, 0
	for k := 0; k < len(s); k++ {
		switch c := s[k]; c {
		case '"', '\'':
			for k++; k < len(s) && (s[k] != c || s[k-1] == '\\'); k++ {
			}
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			if depth == 0 {
				if a := strings.TrimSpace(s[start:k]); a != "" {
					out = append(out, a)
				}
				return out
			}
			depth--
		case ',':
			if depth == 0 {
				out = append(out, strings.TrimSpace(s[start:k]))
				start = k + 1
			}
		}
	}
	if a := strings.TrimSpace(s[start:]); a != "" {
		out = append(out, a)
	}
	return out
}

// normalized is an expression without its blanks and with one kind of
// quote, so that two spellings of a locator compare equal.
func normalized(s string) string {
	return strings.ReplaceAll(strings.Join(strings.Fields(s), ""), "'", `"`)
}

// functionEnd is the index of the first line after the function that
// holds line i: the next line of code indented no deeper than its def;
// the file's end for a line outside any function.
func functionEnd(lines []string, i int) int {
	indent := -1
	for j := i; j >= 0; j-- {
		if m := defRE.FindStringSubmatch(lines[j]); m != nil && (j == i || len(m[1]) < indentOf(lines[i])) {
			indent = len(m[1])
			break
		}
	}
	if indent < 0 {
		return len(lines)
	}
	for j := i + 1; j < len(lines); j++ {
		t := strings.TrimSpace(lines[j])
		if t != "" && !strings.HasPrefix(t, "#") && indentOf(lines[j]) <= indent {
			return j
		}
	}
	return len(lines)
}

// indentOf is the width of a line's leading blanks.
func indentOf(line string) int {
	return len(line) - len(strings.TrimLeft(line, " \t"))
}

// kitNames are the public names a kit file (helpers.py or conftest.py)
// defines at its top level, its functions, classes and fixtures: a def or a
// class at the left margin outside a triple-quoted string, a fixture under
// the name its decorator gives it, and neither a name with a leading
// underscore nor a pytest hook (pytest_*).
func kitNames(t *testing.T, file string) map[string]bool {
	b, err := os.ReadFile(filepath.Join(suite, file))
	if err != nil {
		t.Fatal(err)
	}
	names := namesIn(string(b))
	if len(names) == 0 {
		t.Fatalf("%s defines no name at its top level", file)
	}
	return names
}

// namesIn is kitNames of a file's text.
func namesIn(text string) map[string]bool {
	names := map[string]bool{}
	in, fixture := false, ""
	for _, line := range strings.Split(text, "\n") {
		if !in {
			if m := fixtureNameRE.FindStringSubmatch(line); m != nil {
				fixture = m[1]
			} else if m := kitDefRE.FindStringSubmatch(line); m != nil {
				name := m[1]
				if fixture != "" {
					name = fixture
				}
				fixture = ""
				if !strings.HasPrefix(name, "pytest_") {
					names[name] = true
				}
			}
		}
		in = inString(in, line)
	}
	return names
}

// idioms are the old idioms, each with its list.
func idioms(t *testing.T) []idiom {
	return []idiom{
		{what: "wait_for_timeout( calls", list: "wait_for_timeout.txt",
			instead: "a fixed pause outlasts nothing on a slow runner and waits for nothing in particular: " +
				"wait for what the test checks, with wait_until, settled, Stream.wait, wait_held or answered of helpers.py",
			find: matches(fixedWaitRE)},
		{what: "plain .route( calls", list: "page_route.txt",
			instead: "a plain route handler races the page that closes with a request on its way: " +
				"route with safe_route of helpers.py, or tell the page's own reads through Reads",
			find: matches(plainRouteRE)},
		{what: "local definitions of a name helpers.py defines", list: "kit_names.txt",
			instead: "a local copy of a helper of the kit drifts from it: " +
				"import the name from helpers.py, and a helper several files need goes there under its own name",
			find: localKitDefs(kitNames(t, "helpers.py")), named: true},
		{what: "writes of the page's state", list: "state_writes.txt",
			instead: "data put into the page alone lasts until its next read or event: tell the page's reads what it shows " +
				"through Reads of helpers.py (reads.cube, reads.device, reads.room, reads.change), or the fake Cube",
			find: stateWrites, named: true},
		{what: "fills followed by a synthetic change", list: "fill_change.txt",
			instead: "a change the test sends after a fill is a second one for the same value, since the field's blur sends its own, " +
				"and the page saves or pushes twice: type and commit it with commit_field of helpers.py",
			find: filledThenChanged, named: true},
		{what: "literal timeouts of 1000 ms or more", list: "literal_timeout.txt",
			instead: "a number does not follow UI_TEST_SCALE, nor so the host's load: leave it out where the page's default, " +
				"scaled, covers it (helpers.PAGE_SECONDS), state a longer one with scaled_ms and a look's with look_ms or " +
				"open_details, wait for the page's start with wait_rooms, and send a request of the test's own with " +
				"api_call or api_open of conftest.py",
			find: literalTimeouts, named: true, kit: true},
		{what: "names imported from another test file", list: "cross_imports.txt",
			instead: "a test file is not a kit: running one imports the other test module with it, its fixtures and its module-level state. " +
				"A helper several test files need goes to helpers.py or conftest.py under a name of its own " +
				"(docs/testing.md, \"The authors' rule\" and \"The kit\")",
			find: testImports, named: true, kit: true},
		{what: "deadlines of a test's own", list: "deadline.txt",
			instead: "a wait written on the host's clock states a time no scale reaches and waits in its own way: " +
				"wait with wait_until, settled, wait_held, Stream.wait or answered of helpers.py",
			find: matches(deadlineRE), named: true},
		{what: "Axe() runs", list: "axe_run.txt",
			instead: "axe reads the colour a card has at that moment, and a card that fades in or has its buttons dimmed for a second has another, " +
				"so that its text fails the contrast: run axe with axe_results of helpers.py, which waits until the messages at the page's foot are at rest",
			find: matches(axeRunRE)},
		{what: "rendered text of a message's card", list: "toast_text.txt",
			instead: "a card that is new, or held back by the pointer on another, is hidden until it is drawn, and what is rendered of it is none, " +
				"so that inner_text reads '': take what a message says from wait_toast of helpers.py, its words by the page's text, " +
				"and wait for toasts_placed before a read of how it looks",
			find: matches(toastTextRE), named: true},
		{what: "users or Cubes removed in a finally", list: "removal_in_finally.txt",
			instead: "the page is still open there, and a read it has under way, or one that follows an answer, meets a 404 " +
				"for what is gone: hand the removal to the after_pages fixture of conftest.py, " +
				"which runs it once the test's pages are closed",
			find: removedInFinally, named: true},
	}
}

// readList reads a list: a test file and its count a line, # a comment.
func readList(t *testing.T, name string) map[string]int {
	b, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]int{}
	sc := bufio.NewScanner(bytes.NewReader(b))
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		m := listLineRE.FindStringSubmatch(line)
		if m == nil {
			t.Fatalf("%s:%d: want a test file and its count", name, n)
		}
		if _, dup := out[m[1]]; dup {
			t.Fatalf("%s:%d: %s listed twice", name, n, m[1])
		}
		c, _ := strconv.Atoi(m[2])
		out[m[1]] = c
	}
	return out
}

// suiteFiles are the suite's files that pattern names, by name, with
// their text: its test files (test_*.py), or every Python file of it, the
// kit's among them (*.py).
func suiteFiles(t *testing.T, pattern string) map[string]string {
	paths, err := filepath.Glob(filepath.Join(suite, pattern))
	if err != nil || len(paths) == 0 {
		t.Fatalf("no %s in %s: %v", pattern, suite, err)
	}
	out := map[string]string{}
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		out[filepath.Base(p)] = string(b)
	}
	return out
}

// check compares one idiom's counts with its list: a count above its
// listed one (none listed is 0) is a new use, a count below it a fall the
// list has not taken.
func check(files map[string]string, id idiom, listed map[string]int) []string {
	var out []string
	where := "tools/ui-test/idioms/" + id.list
	for _, f := range slices.Sorted(maps.Keys(files)) {
		uses := id.find(files[f])
		got, want := len(uses), listed[f]
		switch {
		case got > want:
			named := ""
			if id.named {
				named = " (" + strings.Join(uses, ", ") + ")"
			}
			out = append(out, fmt.Sprintf("tools/ui-test/%s: %s: %d%s, %d listed in %s: %s (%s)",
				f, id.what, got, named, want, where, id.instead, section))
		case got < want:
			lower := fmt.Sprintf("lower its line to %d", got)
			if got == 0 {
				lower = "take its line out"
			}
			out = append(out, fmt.Sprintf("tools/ui-test/%s: %s: %d, %d listed in %s: %s in this commit, "+
				"so that the count does not rise again (%s)", f, id.what, got, want, where, lower, section))
		}
	}
	for f, want := range listed {
		if _, ok := files[f]; !ok {
			out = append(out, fmt.Sprintf("%s: %s is listed with %d, but there is no such test file: take its line out", where, f, want))
		}
	}
	slices.Sort(out)
	return out
}

// No test file of the UI suite, nor for an idiom of the kit's files any
// Python file of it, holds more of an old idiom than its list says, and
// none holds fewer: a list falls with the commit that lowered the count,
// and never rises.
func TestOldIdioms(t *testing.T) {
	tests, all := suiteFiles(t, "test_*.py"), suiteFiles(t, "*.py")
	for _, id := range idioms(t) {
		files := tests
		if id.kit {
			files = all
		}
		listed := readList(t, id.list)
		for _, problem := range check(files, id, listed) {
			t.Error(problem)
		}
		total, in := 0, 0
		for _, n := range listed {
			total += n
			in++
		}
		t.Logf("%s: %d listed in %d of %d files", id.what, total, in, len(files))
	}
}

// Each idiom is found where it is used, and only there.
func TestFind(t *testing.T) {
	kit := map[string]bool{"wait_until": true, "mark": true, "Reads": true}
	for _, c := range []struct {
		find func(string) []string
		text string
		want int
	}{
		{matches(fixedWaitRE), `page.wait_for_timeout(200)`, 1},
		{matches(fixedWaitRE), `other.wait_for_timeout(5); tile.page.wait_for_timeout(1)`, 2},
		{matches(fixedWaitRE), `"""in place of a fixed wait_for_timeout"""`, 0},
		{matches(axeRunRE), `results = Axe().run(page)`, 1},
		{matches(axeRunRE), `Axe().run(page, context="#a"); x = Axe().run(p)`, 2},
		{matches(axeRunRE), `from axe_playwright_python.sync_playwright import Axe; results = axe_results(page); # Axe is run by the kit`, 0},
		// the rendered text of a message's card
		{matches(toastTextRE), `assert page.locator(TOAST + " .toast-text").inner_text() == plain`, 1},
		{matches(toastTextRE), `assert toast.locator(".toast-title").inner_text() == words[level], f"{kind}"`, 1},
		{matches(toastTextRE), `assert (toast.locator(".toast-title").inner_text(), toast.locator(".toast-text").inner_text()) == want`, 2},
		{matches(toastTextRE), `assert other not in page.locator("#toasts").inner_text(), "not the other error"`, 1},
		{matches(toastTextRE), `body = page.locator(TOAST + " .toast-body").inner_text(); page.locator(TOAST).first.inner_text()`, 2},
		{matches(toastTextRE), `said = wait_toast(page, "x"); said.text == y; page.locator(TOAST + " .toast-text").text_content()`, 0},
		{matches(toastTextRE), `page.locator(TOAST).count() == 1; page.locator("#toasts .toast-bar").is_visible(); card(page, t).bounding_box()`, 0},
		{matches(toastTextRE), `select.locator("option").inner_text() == page_text(page, "settings.toastShownPct"); line.locator(".result-text").inner_text()`, 0},
		{matches(toastTextRE), "page.locator(TOAST)\n    .inner_text()", 0},
		{matches(plainRouteRE), `page.route("**/api/v1/me", handle)`, 1},
		{matches(plainRouteRE), `context.route(p, h); ctx.route(p, h)`, 2},
		{matches(plainRouteRE), `safe_route(page, p, h); page.unroute(p); route.fulfill(status=200); route_matches(p, u)`, 0},
		{localKitDefs(kit), "def wait_until(page, expr):\n    def mark(page, s):\nclass Reads:\n", 3},
		{localKitDefs(kit), "def wait_until_shown(page):\ndef _mark(page):\nfrom helpers import mark, wait_until\n", 0},
		{stateWrites, `() => { state.settings.expert = true; applySettings(); }`, 1},
		{stateWrites, `state.updateAt = 0; state.n += 1; state.n++; --state.m; state.ui[rid].timer = null`, 5},
		{stateWrites, `state.cubes = state.cubes.map((c) => c); state.a = state.b = 1`, 3},
		{stateWrites, `delete state.details[rf]; state.rooms.push(r); state.found.splice(0, 1)`, 3},
		{stateWrites, `Object.assign(state, { cubes: [] }); Object.assign(state.settings, { poll: 5 })`, 2},
		{stateWrites, `state.x === 1 && state.y == 2 && state.z !== 3 && state.w >= 4 && state.v <= 5`, 0},
		{stateWrites, `state.events.dispatchEvent(ev); clearInterval(state.pollTimer); f(state.rooms.find((r) => r.id))`, 0},
		{stateWrites, `themeState.scheme = "x"; MassimoParts.log.state.lines = []; undelete state.x`, 0},
		{stateWrites, "state = {\"helper\": \"up-to-date\"}\nstate[\"helper\"] = \"installing\"", 0},
		{filledThenChanged, "box.fill(\"30\")\nbox.dispatch_event(\"change\")\n", 1},
		{filledThenChanged, "box.fill(v); box.dispatch_event('change')\npage.fill(\"#a\", v)\n\n    # left\npage.dispatch_event(\"#a\", \"change\")\n", 2},
		{filledThenChanged, "f.fill(v)\npage.evaluate(\"() => f.dispatchEvent(new Event('change', {bubbles: true}))\")\n", 1},
		{filledThenChanged, "commit_field(box, \"30\")\nbox.fill(\"1\")\nbox.press(\"Tab\")\nbox.fill(\"2\")\nbox.blur()\n", 0},
		{filledThenChanged, "page.evaluate(\"() => { f.value = 'bert'; f.dispatchEvent(new Event('change', {bubbles: true})); }\")\n", 0},
		{filledThenChanged, "box.fill(\"1\")\nbox.dispatch_event(\"input\")\nsend(\"change\", {})\n", 0},
		// the same locator filled and changed with other statements between (Block 39)
		{filledThenChanged, "def t(page):\n    box.fill(\"30\")\n    frames(page)\n    box.dispatch_event(\"change\")\n", 1},
		{filledThenChanged, "def t(page):\n    page.locator(\"#a b\").fill(v)\n    other.click()\n\n    # left\n    x = 1\n" +
			"    page.locator('#a  b').dispatch_event('change')\n", 1},
		{filledThenChanged, "def t(page):\n    page.fill(\"#a\", v)\n    frames(page)\n    page.dispatch_event(\"#a\", \"change\")\n", 1},
		{filledThenChanged, "def t(page):\n    box.fill(\"30\")\n    if ok:\n        box.dispatch_event(\"change\", {\"bubbles\": True})\n", 1},
		{filledThenChanged, "def t(page):\n    rows[0].locator(\"input\").fill(\"1\")\n    frames(page)\n    rows[0].locator(\"input\").dispatch_event(\"change\")\n", 1},
		// another locator, another event, another function, or a fill or commit of it between
		{filledThenChanged, "def t(page):\n    box.fill(\"30\")\n    frames(page)\n    other.dispatch_event(\"change\")\n", 0},
		{filledThenChanged, "def t(page):\n    page.fill(\"#a\", v)\n    frames(page)\n    page.dispatch_event(\"#b\", \"change\")\n", 0},
		{filledThenChanged, "def t(page):\n    box.fill(\"30\")\n    frames(page)\n    box.dispatch_event(\"input\")\n", 0},
		{filledThenChanged, "def t(page):\n    box.fill(\"30\")\n    frames(page)\n\n\ndef u(page):\n    frames(page)\n    box.dispatch_event(\"change\")\n", 0},
		{filledThenChanged, "def t(page):\n    box.fill(\"1\")\n    frames(page)\n    commit_field(box, \"2\")\n    frames(page)\n    box.dispatch_event(\"change\")\n", 0},
		{filledThenChanged, "def t(page):\n    box.fill(\"1\")\n    frames(page)\n    box.fill(\"2\")\n    frames(page)\n    box.dispatch_event(\"change\")\n", 1},
		{filledThenChanged, "def t(page):\n    box.dispatch_event(\"change\")\n    frames(page)\n    box.fill(\"2\")\n    frames(page)\n", 0},
		{filledThenChanged, "def t(page):\n    x = page.locator(\"a(b)\").fill(\")\")\n    frames(page)\n    page.locator(\"a(b)\").dispatch_event(\"change\")\n", 1},
		// a time stated as a number, of 1000 ms or more
		{literalTimeouts, `page.wait_for_selector(".room", timeout=10000); row.wait_for(timeout = 5_000)`, 2},
		{literalTimeouts, `x.wait_for(timeout=1000); y.wait_for(timeout=5 * 1000); z.click(timeout=1500.5)`, 3},
		{literalTimeouts, `page.set_default_timeout(5000); ctx.set_default_navigation_timeout(30000)`, 2},
		{literalTimeouts, `urllib.request.urlopen(req, timeout=5, context=tls); urlopen(Request(u), timeout=1)`, 2},
		{literalTimeouts, "with urllib.request.urlopen(req,\n        context=tls,\n        timeout=60) as resp:\n", 1},
		{literalTimeouts, `urllib.request.urlopen(req, timeout=5000)`, 1},
		{literalTimeouts, `urlopen(req, timeout=scaled(10)); x.wait_for(timeout=999); urlopen(req, timeout=0.5)`, 0},
		{literalTimeouts, `x.wait_for(timeout=scaled_ms(10)); y.click(timeout=look_ms()); z.wait_for(timeout=limit)`, 0},
		{literalTimeouts, `page.set_default_timeout(scaled_ms(5)); launch_timeout=5000; if timeout == 5000:`, 0},
		// a name taken from another test file
		{testImports, "from test_login import sign_in\n", 1},
		{testImports, "def t():\n    from test_users import remove_user, keys_only_page  # two\n    import test_x as x\n", 3},
		{testImports, "from test_a import (\n    one,\n    two as b,  # why\n    three,\n)\nfrom test_b import c, \\\n    d\n", 5},
		{testImports, "from helpers import sign_in, wait_until\nfrom conftest import api_call\nimport helpers\nx = 'from test_a import b'\n", 0},
		// a wait written on the host's clock
		{matches(deadlineRE), "end = time.time() + 5\nwhile time.time() < end:\n    pass\n", 1},
		{matches(deadlineRE), `deadline = time.monotonic() + scaled(5); end=time.time()+seconds`, 2},
		{matches(deadlineRE), "while time.monotonic() - began < 5:\n", 1},
		{matches(deadlineRE), `began = time.monotonic(); took = time.monotonic() - began`, 0},
		{matches(deadlineRE), `{"exp": int(time.time()) + 300}; at = time.strftime(F, time.gmtime(time.time() + 180))`, 0},
		// a user or a Cube removed in a finally, the page still open
		{removedInFinally, "def t(page):\n    try:\n        go()\n    finally:\n        remove_user(name)\n", 1},
		{removedInFinally, "    finally:\n        stop()\n\n# left\n        for n in names:\n            remove_user(n)\n", 1},
		{removedInFinally, "    finally:\n        api_call(\"DELETE\", \"api/v1/users/\" + name)\n        api_call(\"DELETE\", f\"api/v1/users/{name}\")\n" +
			"        api_call(\"DELETE\", \"api/v1/cubes/\" + SECOND)\n        api_call('DELETE', 'api/v1/cubes/KEQ0000999', token=t)\n", 4},
		{removedInFinally, "    finally:\n        cleanup(stub.off, lambda: undo(\"the user\", lambda: api_call(\"DELETE\", \"api/v1/users/\" + theirs[2])))\n", 1},
		{removedInFinally, "    finally: remove_user(quoted(name))\n", 1},
		// handed to after_pages, over lines too
		{removedInFinally, "    finally:\n        after_pages(lambda: remove_user(a), lambda: api_call(\"DELETE\", f\"api/v1/cubes/{s}\"))\n" +
			"        after_pages(*[lambda n=n: remove_user(n) for n in names])\n        after_pages(lambda: remove_user(\")\"),\n" +
			"                    lambda: remove_user(b))\n", 0},
		// what lies under a user or a Cube, and what the page reads as a list
		{removedInFinally, "    finally:\n        api_call(\"DELETE\", f\"api/v1/users/{name}/tokens/{t}\")\n" +
			"        api_call(\"DELETE\", \"api/v1/users/\" + name + \"/identities/\" + i)\n        api_call(\"DELETE\", f\"api/v1/providers/{key}\")\n" +
			"        remove_role(key)\n", 0},
		// outside a finally
		{removedInFinally, "def t(page):\n    remove_user(name)\n    try:\n        remove_user(name)\n    finally:\n        stop()\n    remove_user(name)\n", 0},
	} {
		if got := len(c.find(c.text)); got != c.want {
			t.Errorf("%q: found %d, want %d", c.text, got, c.want)
		}
	}
}

// The failures say what to do: a new use names the list, what to use
// instead and the section; a fall asks for the list to be lowered; a
// file gone asks for its line to go.
func TestCheck(t *testing.T) {
	id := idiom{what: "wait_for_timeout( calls", list: "wait_for_timeout.txt", instead: "wait for what the test checks", find: matches(fixedWaitRE)}
	files := map[string]string{
		"test_a.py": "page.wait_for_timeout(1)\npage.wait_for_timeout(2)\n",
		"test_b.py": "page.wait_for_timeout(1)\n",
		"test_c.py": "",
	}
	got := check(files, id, map[string]int{"test_a.py": 1, "test_b.py": 2, "test_c.py": 1, "test_gone.py": 3})
	want := []string{
		"tools/ui-test/idioms/wait_for_timeout.txt: test_gone.py is listed with 3, but there is no such test file: take its line out",
		"tools/ui-test/test_a.py: wait_for_timeout( calls: 2, 1 listed in tools/ui-test/idioms/wait_for_timeout.txt: " +
			"wait for what the test checks (docs/ui-testing.md, section 1)",
		"tools/ui-test/test_b.py: wait_for_timeout( calls: 1, 2 listed in tools/ui-test/idioms/wait_for_timeout.txt: " +
			"lower its line to 1 in this commit, so that the count does not rise again (docs/ui-testing.md, section 1)",
		"tools/ui-test/test_c.py: wait_for_timeout( calls: 0, 1 listed in tools/ui-test/idioms/wait_for_timeout.txt: " +
			"take its line out in this commit, so that the count does not rise again (docs/ui-testing.md, section 1)",
	}
	if !slices.Equal(got, want) {
		t.Errorf("check:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
