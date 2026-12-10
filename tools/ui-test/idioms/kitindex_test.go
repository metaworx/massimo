// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package idioms

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// indexDoc is the page whose section 1 indexes the kit's names.
const indexDoc = "../../../docs/ui-testing.md"

// indexStart and indexEnd are the headings that bound the index.
const (
	indexStart = "### The kit's names"
	indexEnd   = "### The entries"
)

var (
	// classRE is the start of a class at the top level of a file.
	classRE = regexp.MustCompile(`^class[ \t]+([A-Za-z]\w*)`)
	// methodRE is a method of a class: a def one level in.
	methodRE = regexp.MustCompile(`^    (?:async[ \t]+)?def[ \t]+([A-Za-z]\w*)`)
	// constRE is an assignment at the top level to a name in capitals, or to
	// several, as LOG_ALERT_A, LOG_ALERT_B = 1, 2 does.
	constRE = regexp.MustCompile(`^([A-Z][A-Z0-9_]*(?:[ \t]*,[ \t]*[A-Z][A-Z0-9_]*)*)[ \t]*(?::[^=]+)?=[^=]`)
	// indexFileRE is the bold line that starts a file's group in the index.
	indexFileRE = regexp.MustCompile(`^\*\*(helpers\.py|conftest\.py)\b`)
	// indexSpanRE is a code span.
	indexSpanRE = regexp.MustCompile("`([A-Za-z][\\w.]*)`")
)

// kitMembers are the public constants and the public methods a kit file
// defines, besides what kitNames gives: a name in capitals assigned at the
// top level, and Class.method for a method of a class at the top level,
// neither with a leading underscore, outside triple-quoted strings.
func kitMembers(t *testing.T, file string) map[string]bool {
	b, err := os.ReadFile(filepath.Join(suite, file))
	if err != nil {
		t.Fatal(err)
	}
	return membersIn(string(b))
}

// membersIn is kitMembers of a file's text.
func membersIn(text string) map[string]bool {
	names := map[string]bool{}
	in, class := false, ""
	for _, line := range strings.Split(text, "\n") {
		if !in {
			if m := classRE.FindStringSubmatch(line); m != nil {
				class = m[1]
			} else if line != "" && indentOf(line) == 0 && !strings.HasPrefix(line, "#") {
				class = ""
				if m := constRE.FindStringSubmatch(line); m != nil {
					for _, n := range strings.Split(m[1], ",") {
						names[strings.TrimSpace(n)] = true
					}
				}
			} else if m := methodRE.FindStringSubmatch(line); m != nil && class != "" {
				names[class+"."+m[1]] = true
			}
		}
		in = inString(in, line)
	}
	return names
}

// indexedNames are the names the index lists, per kit file, with the line
// of each. A name stands in the head of a bullet, the code spans up to the
// first one followed by a colon, which may run over several lines.
func indexedNames(text string) map[string]map[string]int {
	out := map[string]map[string]int{"helpers.py": {}, "conftest.py": {}}
	file, in := "", false
	lines := strings.Split(text, "\n")
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		switch {
		case line == indexStart:
			in = true
		case line == indexEnd:
			in = false
		case !in:
		case indexFileRE.MatchString(line):
			file = indexFileRE.FindStringSubmatch(line)[1]
		case strings.HasPrefix(line, "- `") && file != "":
			head, at := line, i+1
			for !strings.Contains(head, "`:") && i+1 < len(lines) && strings.HasPrefix(lines[i+1], "  ") {
				i++
				head += " " + strings.TrimSpace(lines[i])
			}
			if end := strings.Index(head, "`:"); end >= 0 {
				head = head[:end+1]
			}
			for _, m := range indexSpanRE.FindAllStringSubmatch(head, -1) {
				if _, ok := out[file][m[1]]; !ok {
					out[file][m[1]] = at
				}
			}
		}
	}
	return out
}

// indexFailures compares a kit file's names with its index: a line to add
// for each name the index lacks, a name to take out of its line for each it
// has and the file has not.
func indexFailures(file string, kit map[string]bool, listed map[string]int) []string {
	var out []string
	for _, name := range slices.Sorted(maps.Keys(kit)) {
		if _, ok := listed[name]; !ok {
			out = append(out, fmt.Sprintf("%s: add `%s` to the index in docs/ui-testing.md, section 1, in the group of its banner, as a line \"- `%s`: what it is for\"", file, name, name))
		}
	}
	for _, name := range slices.Sorted(maps.Keys(listed)) {
		if !kit[name] {
			out = append(out, fmt.Sprintf("docs/ui-testing.md:%d: take `%s` out of the line at %d, which names it; %s no longer defines it", listed[name], name, listed[name], file))
		}
	}
	return out
}

// TestKitIndex holds the index at the head of docs/ui-testing.md, section
// 1, to the public names of helpers.py and conftest.py (AP TestHelpers
// v1.1, Block 2): their functions, classes and fixtures, their constants,
// and the methods of their classes.
func TestKitIndex(t *testing.T) {
	doc, err := os.ReadFile(indexDoc)
	if err != nil {
		t.Fatal(err)
	}
	listed := indexedNames(string(doc))
	for _, file := range []string{"helpers.py", "conftest.py"} {
		kit := kitNames(t, file)
		maps.Copy(kit, kitMembers(t, file))
		if len(listed[file]) == 0 {
			t.Fatalf("%s: %d names defined, none indexed", file, len(kit))
		}
		for _, f := range indexFailures(file, kit, listed[file]) {
			t.Error(f)
		}
	}
}

// TestKitIndexFailures holds the comparison to a name lacking and a name gone.
func TestKitIndexFailures(t *testing.T) {
	doc := "x\n### The kit's names\n\n**helpers.py, a group**\n\n- `one`, `two`:\n  a\n- `gone`: b\n\n**conftest.py, g**\n\n- `Thing.go`: c\n### The entries\n- `late`: d\n"
	listed := indexedNames(doc)
	if len(listed["helpers.py"]) != 3 || len(listed["conftest.py"]) != 1 || listed["helpers.py"]["gone"] != 8 {
		t.Fatalf("indexed %v", listed)
	}
	got := indexFailures("helpers.py", map[string]bool{"one": true, "two": true, "New": true}, listed["helpers.py"])
	if len(got) != 2 || !strings.Contains(got[0], "add `New`") || !strings.Contains(got[1], "take `gone` out of the line at 8") {
		t.Fatalf("failures %q", got)
	}
}

// TestKitMembers holds the reading of a kit file to a constant, a method,
// a fixture's own name and a def inside a string.
func TestKitMembers(t *testing.T) {
	src := "A, B = 1, 2\n_C = 3\nD: int = 4\nJS = \"\"\"\ndef inside():\n\"\"\"\n\nclass K:\n    def m(self):\n        pass\n    def _p(self):\n        pass\n\n@pytest.fixture(name=\"asked\")\ndef made():\n    pass\n\ndef pytest_hook():\n    pass\n\nasync def later():\n    pass\n"
	got := slices.Sorted(maps.Keys(namesIn(src)))
	if !slices.Equal(got, []string{"K", "asked", "later"}) {
		t.Fatalf("names %q", got)
	}
	got = slices.Sorted(maps.Keys(membersIn(src)))
	if !slices.Equal(got, []string{"A", "B", "D", "JS", "K.m"}) {
		t.Fatalf("members %q", got)
	}
}
