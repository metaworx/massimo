// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package idioms

import (
	"bufio"
	"bytes"
	"fmt"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// copiesList is the list of the copies the suite has, in this directory.
const copiesList = "copies.txt"

// where is what a failure about a copy points the writer to.
const where = "docs/testing.md, \"The authors' rule\" and \"The kit\"; " + section

// minLines is the length, in lines of code, from which a body is compared
// with another for its likeness: a shorter one shares its frame with every
// other. A body of any length that another has word for word is a copy
// all the same (remove_user, sessions_of).
const minLines = 4

// minRatio is the likeness from which two bodies are a copy.
const minRatio = 0.9

var (
	// topDefRE is the start of a function at the top level of a file.
	topDefRE = regexp.MustCompile(`^(?:async[ \t]+)?def[ \t]+(\w+)[ \t]*\(`)
	// tripleRE is a triple quote, of either kind.
	tripleRE = regexp.MustCompile(`"""|'''`)
	// copyLineRE is a line of copies.txt: two functions, each a name and
	// its file, and the reason.
	copyLineRE = regexp.MustCompile(`^(\w+)\s+(\w+\.py)\s+(\w+)\s+(\w+\.py)\s+(\S.*)$`)
)

// function is a function at the top level of a Python file, its body
// normalised: without its docstring and its comments, each line's blanks
// reduced to single spaces, blank lines gone.
type function struct {
	name, file string
	body       []string
}

// pair is two functions of two files that are alike, in the order of
// their files and names.
type pair struct {
	a, b  function
	ratio float64
}

func (p pair) key() string { return pairKey(p.a.name, p.a.file, p.b.name, p.b.file) }

// pairKey is a pair as copies.txt names it, the one that sorts first
// before the other.
func pairKey(n1, f1, n2, f2 string) string {
	if f1+" "+n1 > f2+" "+n2 {
		n1, f1, n2, f2 = n2, f2, n1, f1
	}
	return n1 + " " + f1 + " " + n2 + " " + f2
}

// stripComment is a line without its comment: what follows a # outside
// a string of the line.
func stripComment(line string) string {
	var q byte
	for i := 0; i < len(line); i++ {
		switch c := line[i]; {
		case q != 0 && c == '\\':
			i++
		case q != 0 && c == q:
			q = 0
		case q == 0 && (c == '"' || c == '\''):
			q = c
		case q == 0 && c == '#':
			return line[:i]
		}
	}
	return line
}

// inString tracks the triple-quoted strings across lines: it is whether
// a line ends inside one that began on it or before.
func inString(in bool, line string) bool {
	for range tripleRE.FindAllString(line, -1) {
		in = !in
	}
	return in
}

// functions are the functions at the top level of a Python file's text:
// a line that starts with def (or async def), to the line before the next
// line of code at the left margin, lines inside a triple-quoted string
// not counted as code. A decorator is not part of one.
func functions(file, text string) []function {
	lines := strings.Split(text, "\n")
	var out []function
	in := false // the line starts inside a triple-quoted string
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		m := topDefRE.FindStringSubmatch(line)
		if in || m == nil {
			in = inString(in, line)
			continue
		}
		// the signature: to the line that closes its brackets and ends in a colon
		depth, j := 0, i
		for ; j < len(lines); j++ {
			l := stripComment(lines[j])
			depth += strings.Count(l, "(") + strings.Count(l, "[") + strings.Count(l, "{") -
				strings.Count(l, ")") - strings.Count(l, "]") - strings.Count(l, "}")
			if depth <= 0 && strings.HasSuffix(strings.TrimSpace(l), ":") {
				break
			}
		}
		// the body: to the next code at the left margin
		var body []string
		in = false
		k := j + 1
		for ; k < len(lines); k++ {
			l := lines[k]
			if !in && strings.TrimSpace(l) != "" && indentOf(l) == 0 && !strings.HasPrefix(l, "#") {
				break
			}
			body = append(body, l)
			in = inString(in, l)
		}
		out = append(out, function{name: m[1], file: file, body: normalBody(body)})
		i, in = k-1, false
	}
	return out
}

// normalBody is a function's body lines without the docstring and the
// comments, blanks reduced, empty lines out.
func normalBody(body []string) []string {
	var out []string
	in, first := false, true // inside a triple-quoted string; no statement yet
	doc := false             // that string is the docstring
	for _, l := range body {
		t := strings.TrimSpace(l)
		if !in {
			if t == "" || strings.HasPrefix(t, "#") {
				continue
			}
			if first {
				first = false
				u := strings.TrimLeft(t, "rRbBuU")
				doc = strings.HasPrefix(u, `"""`) || strings.HasPrefix(u, `'''`)
			}
		}
		wasIn := in
		in = inString(in, l)
		if doc {
			if !in {
				doc = false
			}
			continue
		}
		if !wasIn && !in {
			l = stripComment(l)
		}
		if f := strings.Join(strings.Fields(l), " "); f != "" {
			out = append(out, f)
		}
	}
	return out
}

// lcs is the length of the longest common subsequence of two lists, of
// lines or of characters.
func lcs[T comparable](a, b []T) int {
	prev, cur := make([]int, len(b)+1), make([]int, len(b)+1)
	for i := range a {
		for j := range b {
			switch {
			case a[i] == b[j]:
				cur[j+1] = prev[j] + 1
			case prev[j+1] >= cur[j]:
				cur[j+1] = prev[j+1]
			default:
				cur[j+1] = cur[j]
			}
		}
		prev, cur = cur, prev
	}
	return prev[len(b)]
}

// common is the number of lines two bodies share, each line counted as
// often as both have it: the likeness's upper bound, cheap.
func common(a, b []string) int {
	have := map[string]int{}
	for _, l := range a {
		have[l]++
	}
	n := 0
	for _, l := range b {
		if have[l] > 0 {
			have[l]--
			n++
		}
	}
	return n
}

// minChars is the length, in characters, from which two bodies are
// compared by their characters when their lines are not alike: a
// short helper changes a name or a status and keeps its shape.
const minChars = 60

// alike is the likeness of two bodies and whether it is a copy: they are
// equal; or they have minLines lines or more each and 2·LCS/(a+b) over
// their lines is at least minRatio; or they have minChars characters or
// more each, their lines joined, and 2·LCS/(a+b) over their characters is
// at least minRatio. The ratio is that of the rule that held.
func alike(a, b []string) (float64, bool) {
	if slices.Equal(a, b) {
		return 1, true
	}
	if len(a) >= minLines && len(b) >= minLines {
		total := float64(len(a) + len(b))
		if 2*float64(min(len(a), len(b)))/total >= minRatio && 2*float64(common(a, b))/total >= minRatio {
			if r := 2 * float64(lcs(a, b)) / total; r >= minRatio {
				return r, true
			}
		}
	}
	x, y := []rune(strings.Join(a, "\n")), []rune(strings.Join(b, "\n"))
	if len(x) < minChars || len(y) < minChars || 2*float64(min(len(x), len(y)))/float64(len(x)+len(y)) < minRatio {
		return 0, false
	}
	// the characters they share, each as often as both have it, bound the
	// subsequence from above: most pairs are ruled out without a table
	have := map[rune]int{}
	for _, c := range x {
		have[c]++
	}
	shared := 0
	for _, c := range y {
		if have[c] > 0 {
			have[c]--
			shared++
		}
	}
	if 2*float64(shared)/float64(len(x)+len(y)) < minRatio {
		return 0, false
	}
	r := 2 * float64(lcs(x, y)) / float64(len(x)+len(y))
	return r, r >= minRatio
}

// copiesOf are the pairs of functions of two different files, of
// minLines lines or more each, or equal, that are alike, in files' names order.
func copiesOf(files map[string]string) []pair {
	var all []function
	for _, f := range slices.Sorted(maps.Keys(files)) {
		for _, fn := range functions(f, files[f]) {
			if !strings.HasPrefix(fn.name, "test_") && len(fn.body) > 0 {
				all = append(all, fn)
			}
		}
	}
	var out []pair
	for i, a := range all {
		for _, b := range all[i+1:] {
			if a.file == b.file {
				continue
			}
			if r, ok := alike(a.body, b.body); ok {
				out = append(out, pair{a: a, b: b, ratio: r})
			}
		}
	}
	return out
}

// readCopies reads copies.txt: a pair a line, as copyLineRE has it, a
// pair named in either order, # a comment; the pair's key and its reason.
func readCopies(t *testing.T, name string) map[string]string {
	b, err := os.ReadFile(name)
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
		m := copyLineRE.FindStringSubmatch(line)
		if m == nil {
			t.Fatalf("%s:%d: want a function and its file, another and its file, and the reason", name, n)
		}
		k := pairKey(m[1], m[2], m[3], m[4])
		if _, dup := out[k]; dup {
			t.Fatalf("%s:%d: %s listed twice", name, n, k)
		}
		out[k] = m[5]
	}
	return out
}

// kitOf is the name of the kit's function in a copy (helpers.py,
// conftest.py), "" for a copy between two test files.
func kitOf(p pair) string {
	switch {
	case p.a.file == "helpers.py" || p.a.file == "conftest.py":
		return p.a.name
	case p.b.file == "helpers.py" || p.b.file == "conftest.py":
		return p.b.name
	}
	return ""
}

// checkCopies compares the pairs found with the list: a pair the list
// lacks is a new copy; a listed pair that is none any longer is a line
// to take out.
func checkCopies(found []pair, listed map[string]string) []string {
	var out []string
	need := map[string]bool{}
	for _, p := range found {
		need[p.key()] = true
		if _, ok := listed[p.key()]; !ok {
			advice := "extend the helper that exists, or move it to helpers.py or conftest.py under a name of its own, rather than copy it"
			if k := kitOf(p); k != "" {
				advice = "use the kit's " + k
			}
			out = append(out, fmt.Sprintf("tools/ui-test/%s: %s() is a copy of %s() of tools/ui-test/%s: %.0f %% alike over %d and %d lines, "+
				"and the pair is not in tools/ui-test/idioms/%s: %s; a pair that only looks alike takes a line with its reason (%s)",
				p.b.file, p.b.name, p.a.name, p.a.file, p.ratio*100, len(p.b.body), len(p.a.body), copiesList, advice, where))
		}
	}
	for _, k := range slices.Sorted(maps.Keys(listed)) {
		if !need[k] {
			out = append(out, fmt.Sprintf("tools/ui-test/idioms/%s: %q is no copy any longer, or no longer there: take its line out in this commit, "+
				"so that the list does not hold what is gone (%s)", copiesList, k, section))
		}
	}
	slices.Sort(out)
	return out
}

// No two functions of two files of the UI suite, test files and kit
// alike, are copies of each other, but those the list holds with a
// reason; a line falls with the commit that removes its copy.
func TestCopies(t *testing.T) {
	files := suiteFiles(t, "*.py")
	found := copiesOf(files)
	listed := readCopies(t, copiesList)
	for _, problem := range checkCopies(found, listed) {
		t.Error(problem)
	}
	t.Logf("%d pairs of functions at %.0f %% or more, %d listed", len(found), minRatio*100, len(listed))
}

// A function is found with its body as it is compared: no docstring, no
// comments, no blanks; strings at the left margin do not end it.
func TestFunctions(t *testing.T) {
	text := "import x\n\n\n@fixture\ndef a(page, *,\n      b=1):  # why\n    \"\"\"Doc\n\nmore.\"\"\"\n    # a comment\n" +
		"    x   =  1  # tail\n    y = \"#kept\"\n    page.evaluate(\"\"\"\n() => {\n}\"\"\")\n\ndef b():\n    return 2\n\nX = 1\n" +
		"async def c(p):\n    '''d'''\n    return 3\n"
	got := functions("t.py", text)
	want := []function{
		{name: "a", file: "t.py", body: []string{"x = 1", `y = "#kept"`, `page.evaluate("""`, "() => {", `}""")`}},
		{name: "b", file: "t.py", body: []string{"return 2"}},
		{name: "c", file: "t.py", body: []string{"return 3"}},
	}
	if !slices.EqualFunc(got, want, func(x, y function) bool {
		return x.name == y.name && x.file == y.file && slices.Equal(x.body, y.body)
	}) {
		t.Errorf("functions:\n%v\nwant:\n%v", got, want)
	}
}

// Two bodies are a copy at 90 % of their lines or more, of four lines or
// more each, or equal, in two files; the names do not matter, nor the docstring.
func TestCopiesOf(t *testing.T) {
	body := "    a = 1\n    b = 2\n    c = 3\n    d = 4\n    e = 5\n    f = 6\n    g = 7\n    h = 8\n    i = 9\n    j = 10\n"
	files := map[string]string{
		"test_a.py": "def one(p):\n" + body + "\n\ndef test_x(p):\n" + body,
		"test_b.py": "def two(p):\n    \"\"\"Doc.\"\"\"\n    # c\n" + strings.Replace(body, "j = 10", "j = 11", 1) + "\n\ndef three(p):\n" +
			strings.Replace(body, "    a = 1\n", "", 1) + "\n\ndef short(p):\n    a = 1\n    b = 2\n    c = 3\n",
		"test_c.py": "def other(p):\n    a = 1\n    x = 1\n    y = 1\n    z = 1\n    w = 1\n\n\ndef same(p):\n    a = 1\n    b = 2\n    c = 3\n",
	}
	var got []string
	for _, p := range copiesOf(files) {
		got = append(got, p.key())
	}
	slices.Sort(got)
	want := []string{"one test_a.py three test_b.py", "one test_a.py two test_b.py", "short test_b.py same test_c.py"}
	if !slices.Equal(got, want) {
		t.Errorf("copies: %q, want %q", got, want)
	}
}

// The failures say what to do: a new copy names the list and the rule; a
// line that is none takes itself out.
func TestCheckCopies(t *testing.T) {
	a := function{name: "x", file: "test_a.py", body: []string{"1", "2", "3", "4"}}
	b := function{name: "y", file: "test_b.py", body: []string{"1", "2", "3", "4"}}
	got := checkCopies([]pair{{a: a, b: b, ratio: 1}}, map[string]string{pairKey("p", "test_c.py", "q", "test_d.py"): "r"})
	if len(got) != 2 || !strings.Contains(got[1], "tools/ui-test/idioms/"+copiesList) || !strings.Contains(got[1], where) ||
		!strings.Contains(got[0], "take its line out") {
		t.Errorf("checkCopies: %q", got)
	}
	if got := checkCopies([]pair{{a: a, b: b, ratio: 1}}, map[string]string{pairKey("y", "test_b.py", "x", "test_a.py"): "r"}); len(got) != 0 {
		t.Errorf("a listed pair, either order: %q", got)
	}
}

// Bodies whose lines are not alike are compared by their characters, from
// minChars of them: a status or a name changed in a short helper is a copy,
// a short body with another word is not.
func TestAlikeByCharacters(t *testing.T) {
	long := []string{`return wait_until(page, "!document.getElementById('logview').classList.contains('hidden')", 10)`}
	near := []string{`return wait_until(page, "!document.getElementById('logview').classList.contains('shown')", 10)`}
	far := []string{`return wait_until(page, "document.querySelectorAll('.tile').length === 3 && ready()", 10)`}
	short := []string{"return a(1)"}
	for _, c := range []struct {
		a, b []string
		want bool
	}{{long, near, true}, {long, far, false}, {short, []string{"return a(2)"}, false}, {short, short, true}} {
		if _, got := alike(c.a, c.b); got != c.want {
			t.Errorf("alike(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}
