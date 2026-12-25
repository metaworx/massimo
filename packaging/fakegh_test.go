// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package packaging

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The fake gh of the CI scripts' tests (AP CILibrary): one program reads
// the arguments and gives the answers, and a test gives only its routes.

// fakeRoutes is what a test's fake gh does, in bash.
type fakeRoutes struct {
	// each runs for every call, before its route: a log of every call is
	// written here. A route that logs only some calls does so itself.
	each string
	// paths are the arms of a case on "<method> <path>": what a path
	// answers, and what a write does. A call that no arm takes is a 404.
	paths string
	// commands are the arms of a case on the arguments of a gh command that
	// is not api, each ending in "exit 0 ;;"; any other such command is
	// refused.
	commands string
}

// fakeGHHead is the fake gh up to a test's routes: gh api with the flags it
// knows, any other refused, and the functions the routes are written with.
const fakeGHHead = `#!/usr/bin/env bash
set -euo pipefail
[ "$1" = api ] || { echo "fake gh: no command but api: $1" >&2; exit 2; }
shift
method=GET jqx=. path="" body="" paginate=false accept=""
while [ $# -gt 0 ]; do
	case "$1" in
	-X) method="$2"; shift 2 ;;
	--jq) jqx="$2"; shift 2 ;;
	--paginate) paginate=true; shift ;;
	-F) body="${2#body=@}"; shift 2 ;;
	-H) accept="$2"; shift 2 ;;
	-*) echo "fake gh: unknown flag $1" >&2; exit 2 ;;
	*) path="$1"; shift ;;
	esac
done

# logcall [<more>]: a line of $FAKE_GH/calls, "<method> <path> <more>".
logcall() { printf '%s\n' "$method $path${1:+ $1}" >>"$FAKE_GH/calls"; }

# fail <message>: the call fails, as gh api does at an HTTP error: the
# response's body on stdout, which --jq does not filter, the message on
# stderr, and exit 1.
fail() { printf '%s' '{"message":"refused","documentation_url":"https://docs.github.com/rest"}'; echo "$1" >&2; exit 1; }
not_found() { fail "gh: Not Found (HTTP 404)"; }

# answer [<file>]: the JSON of the file, or without one of stdin, through
# --jq with raw output, as gh gives it. A file that is not there is a 404.
answer() {
	[ $# -eq 0 ] || [ -e "$1" ] || not_found
	cat "$@" | jq -rc "$jqx"
}

# answer_pages <list> [<file>]: answer, with the array at <list>, a jq path,
# split into pages of the path's per_page, 30 without one and 100 at most, as
# GitHub does. Each page goes through --jq by itself, and a call without
# --paginate gets the first alone.
answer_pages() {
	local list="$1" per=30 re='[?&]per_page=([0-9]+)'
	shift
	[ $# -eq 0 ] || [ -e "$1" ] || not_found
	[[ ! $path =~ $re ]] || per="${BASH_REMATCH[1]}"
	[ "$per" -le 100 ] || per=100
	cat "$@" | jq -c --argjson per "$per" --argjson every "$paginate" "($list) as \$all
		| range(0; if \$every then [(\$all | length), 1] | max else 1 end; \$per) as \$from
		| ($list) = \$all[\$from:\$from + \$per]" | answer
}
`

// writeFakeGH writes the fake gh with the routes given as bin/gh. It reads
// $FAKE_GH, the directory of the test's answers and of the calls it logs.
func writeFakeGH(t *testing.T, bin string, routes fakeRoutes) {
	t.Helper()
	head := strings.Replace(fakeGHHead, `[ "$1" = api ] ||`, "case \"$*\" in\n"+routes.commands+"\nesac\n[ \"$1\" = api ] ||", 1)
	script := head + routes.each + "\ncase \"$method $path\" in\n" + routes.paths + "\n*) not_found ;;\nesac\n"
	if err := os.WriteFile(filepath.Join(bin, "gh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
}

// TestFakeGHPages: a list the fake pages comes in pages of the path's
// per_page, 30 without one and 100 at most, each through --jq by itself; a
// call without --paginate gets the first page alone, and a call with it gets
// every page and is logged once. A fake that served any page asked for would
// pass a script whose one large page GitHub cuts short.
func TestFakeGHPages(t *testing.T) {
	bash := scriptShell(t)
	dir := t.TempDir()
	writeFakeGH(t, dir, fakeRoutes{each: "logcall", paths: `"GET "*) answer_pages .jobs "$FAKE_GH/jobs.json" ;;`})
	var calls strings.Builder
	for _, tc := range []struct {
		items    int // the jobs the list holds, numbered from 1
		path     string
		paginate bool
		want     string
	}{
		{31, "x?per_page=20", false, "1 to 20\n"},
		{31, "x?per_page=20", true, "1 to 20\n21 to 31\n"},
		{31, "x?filter=all&per_page=31", true, "1 to 31\n"},
		{31, "x", true, "1 to 30\n31 to 31\n"},
		{101, "x?per_page=1000", false, "1 to 100\n"},
		{101, "x?per_page=1000", true, "1 to 100\n101 to 101\n"},
	} {
		numbers := make([]int, tc.items)
		for i := range numbers {
			numbers[i] = i + 1
		}
		writeJSON(t, filepath.Join(dir, "jobs.json"), map[string]any{"jobs": numbers})
		args := []string{filepath.Join(dir, "gh"), "api", tc.path, "--jq", `.jobs | "\(first) to \(last)"`}
		if tc.paginate {
			args = append(args, "--paginate")
		}
		cmd := exec.Command(bash, args...)
		cmd.Env = append(os.Environ(), "FAKE_GH="+dir)
		got, err := cmd.CombinedOutput()
		if err != nil || string(got) != tc.want {
			t.Errorf("%s, paginate %v: %q (%v), want %q", tc.path, tc.paginate, got, err, tc.want)
		}
		calls.WriteString("GET " + tc.path + "\n")
	}
	got, err := os.ReadFile(filepath.Join(dir, "calls"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != calls.String() {
		t.Errorf("calls = %q, want %q", got, calls.String())
	}
}
