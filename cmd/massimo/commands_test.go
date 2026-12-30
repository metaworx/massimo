// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"bufio"
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// oldNames are the table's older names with the command each means.
func oldNames() map[string]string {
	m := map[string]string{}
	for _, c := range commands() {
		for _, old := range c.old {
			m[old] = c.name
		}
	}
	return m
}

// Block 18 of AP ReaderDocs renames these, and 0.23 drops them (D18-C).
func TestOldNamesOfTheCubeCommands(t *testing.T) {
	t.Parallel()
	want := map[string]string{"status": "cube status", "watch": "cube watch", "backup": "cube backup",
		"restore": "cube restore", "netconfig": "cube network"}
	got := oldNames()
	if len(got) != len(want) {
		t.Errorf("old names %v, want %v", got, want)
	}
	for old, name := range want {
		if got[old] != name {
			t.Errorf("%s: %q, want %q", old, got[old], name)
		}
		c, _ := lookup(name)
		if c.removedIn != "0.23" {
			t.Errorf("%s: removed in %q, want 0.23", name, c.removedIn)
		}
	}
}

// sameRun runs a command under its old and its new name, and checks the
// one note on stderr for the old name, none for the new, and none on
// stdout; it returns the two standard outputs.
func sameRun(t *testing.T, old, name string, args ...string) (oldOut, newOut string) {
	t.Helper()
	note := oldNameNote(old, name) + "\n"
	code, oldOut, oldErr := runLeftover(t, t.TempDir(), t.TempDir(), nil, append([]string{old}, args...)...)
	if code != 0 {
		t.Fatalf("massimo %s: exit %d:\n%s", old, code, oldErr)
	}
	code, newOut, newErr := runLeftover(t, t.TempDir(), t.TempDir(), nil, append(strings.Fields(name), args...)...)
	if code != 0 {
		t.Fatalf("massimo %s: exit %d:\n%s", name, code, newErr)
	}
	if strings.Count(oldErr, "note: ") != 1 || !strings.Contains(oldErr, note) {
		t.Errorf("massimo %s: stderr\n%s\nwant once %q", old, oldErr, note)
	}
	if strings.Contains(newErr, "note: ") {
		t.Errorf("massimo %s: a note:\n%s", name, newErr)
	}
	if strings.Contains(oldOut+newOut, "note: \"massimo") {
		t.Errorf("massimo %s: a note on stdout:\n%s%s", old, oldOut, newOut)
	}
	return oldOut, newOut
}

// An old name does what the new one does, flags included: the same
// output of the fake Cube, byte for byte with -json.
func TestOldAndNewNamesDoTheSame(t *testing.T) {
	t.Parallel()
	skipBuilt(t)

	t.Run("status", func(t *testing.T) {
		t.Parallel()
		addr := cubewatch.Address(t)
		for _, args := range [][]string{{"-addr", addr}, {"-addr", addr, "-json"}} {
			a, b := sameRun(t, "status", cmdCubeStatus, args...)
			if a != b || !strings.Contains(a, "KEQ0") {
				t.Errorf("%v: old\n%s\nnew\n%s", args, a, b)
			}
		}
	})

	t.Run("backup and restore", func(t *testing.T) {
		t.Parallel()
		addr := cubewatch.Address(t)
		dir := t.TempDir()
		files := []string{filepath.Join(dir, "old.json"), filepath.Join(dir, "new.json")}
		// Each run takes its backup at its own second.
		takenAt := regexp.MustCompile(`"taken_at": *"[^"]*"`)
		var saved []string
		for i, name := range []string{"backup", cmdCubeBackup} {
			code, _, stderr := runLeftover(t, t.TempDir(), t.TempDir(), nil,
				append(strings.Fields(name), "-addr", addr, "-out", files[i])...)
			if code != 0 || strings.Count(stderr, "note: ") != 1-i {
				t.Fatalf("massimo %s: exit %d:\n%s", name, code, stderr)
			}
			b, err := os.ReadFile(files[i])
			if err != nil {
				t.Fatal(err)
			}
			if n := len(takenAt.FindAll(b, -1)); n != 1 {
				t.Fatalf("massimo %s: %d times taken:\n%s", name, n, b)
			}
			saved = append(saved, takenAt.ReplaceAllLiteralString(string(b), `"taken_at": ""`))
		}
		if saved[0] != saved[1] {
			t.Errorf("backups differ:\n%s\n%s", saved[0], saved[1])
		}
		a, b := sameRun(t, "restore", cmdCubeRestore, "-addr", addr, "-from", files[0], "-direct", "-dry-run", "-skip", "clock")
		if a != b || a == "" {
			t.Errorf("restore: old\n%s\nnew\n%s", a, b)
		}
	})

	t.Run("network", func(t *testing.T) {
		t.Parallel()
		cube, err := fakecube.StartDiscovery("127.0.0.1:0", "KEQ0000000", 0x0a0b0c)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { cube.Close() })
		for _, args := range [][]string{{"-addr", cube.Addr()}, {"-addr", cube.Addr(), "-json"}} {
			a, b := sameRun(t, "netconfig", cmdCubeNetwork, args...)
			if a != b || !strings.Contains(a, "KEQ0000000") {
				t.Errorf("%v: old\n%s\nnew\n%s", args, a, b)
			}
		}
	})

	t.Run("watch", func(t *testing.T) {
		t.Parallel()
		addr := cubewatch.Address(t)
		var firsts []string
		for _, name := range []string{"watch", cmdCubeWatch} {
			ctx, cancel := context.WithTimeout(t.Context(), testkit.Scale(30*time.Second))
			defer cancel()
			cmd := exec.CommandContext(ctx, builtBinary(t), append([]string{"-env", os.DevNull}, append(strings.Fields(name), "-addr", addr, "-poll", "0")...)...)
			cmd.Dir = t.TempDir()
			var errOut strings.Builder
			cmd.Stderr = &errOut
			out, err := cmd.StdoutPipe()
			if err != nil {
				t.Fatal(err)
			}
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			r := bufio.NewReader(out)
			line, err := r.ReadString('\n')
			for err == nil && !strings.Contains(line, " connected: ") {
				line, err = r.ReadString('\n')
			}
			cancel()
			io.Copy(io.Discard, out)
			cmd.Wait() // ended by the cancel
			if err != nil {
				t.Fatalf("massimo %s: %v\n%s", name, err, errOut.String())
			}
			// Each line starts with its time.
			_, said, _ := strings.Cut(line, " ")
			firsts = append(firsts, said)
			if want := 1 - (len(firsts) - 1); strings.Count(errOut.String(), "note: ") != want {
				t.Errorf("massimo %s: stderr\n%s\nwant %d note(s)", name, errOut.String(), want)
			}
		}
		if firsts[0] != firsts[1] || !strings.HasPrefix(firsts[0], "connected: ") {
			t.Errorf("first lines %q", firsts)
		}
	})
}

// cube takes a known word as its subcommand and anything else as a raw
// line; a flag before the word leaves the raw form.
func TestCubeSendsRawLinesAndTakesSubcommands(t *testing.T) {
	t.Parallel()
	skipBuilt(t)
	for _, form := range [][]string{{"cube"}, {"cube", "send"}} {
		fc, addr := cubewatch.Start(t)
		lines := cubewatch.Lines(fc)
		code, stdout, stderr := runLeftover(t, t.TempDir(), t.TempDir(), nil,
			append(slices.Clone(form), "-addr", addr, "-wait", testkit.Scale(200*time.Millisecond).String(), "l:")...)
		if code != 0 || !strings.Contains(stdout, "> l:\n") || strings.Contains(stderr, "note: ") {
			t.Fatalf("%v: exit %d:\n%s%s", form, code, stdout, stderr)
		}
		lines.Has(t, 0, "the raw line", cubewatch.Type('l'))
	}
	addr := cubewatch.Address(t)
	code, stdout, _ := runLeftover(t, t.TempDir(), t.TempDir(), nil, "cube", "status", "-addr", addr)
	if code != 0 || !strings.HasPrefix(stdout, "cube KEQ") {
		t.Errorf("cube status: exit %d:\n%s", code, stdout)
	}
	// A flag before the subcommand is refused before the Cube is dialled.
	for _, args := range [][]string{
		{"cube", "-sn", "KEQ0000000", "status", "-addr", "ADDR"},
		{"cube", "-addr", "ADDR", "-quiet", "restore"},
	} {
		ln := testkit.Listen(t)
		args[slices.Index(args, "ADDR")] = ln.Addr().String()
		code, stdout, stderr := runLeftover(t, t.TempDir(), t.TempDir(), nil, args...)
		if code != 1 || stdout != "" || !strings.Contains(stderr, "error: cube: flags go after the subcommand: massimo cube ") {
			t.Errorf("%v: exit %d:\n%s%s", args, code, stdout, stderr)
		}
		nobodyDialled(t, ln)
	}
}

// help takes a command's name alone: a word after it is refused and
// nothing is parsed as a flag, so that nothing is run, written, sent or
// started.
func TestHelpRunsNothing(t *testing.T) {
	t.Parallel()
	skipBuilt(t)
	cases := [][]string{
		{"help", "store", "keygen", "-kind", "pq", "-out"},
		{"help", "cube", "-addr", "ADDR", "-wait", "200ms", "l:", "--"},
		{"help", "status", "-addr", "ADDR", "-sn"},
		{"help", "serve", "-listen"},
		{"help", "update", "-version"},
		{"help", "cube", "nosuch"},
		{"help", "cube", "status", "x"},
		{"help", "store", "info", "x"},
		{"help", "store", "-x"},
		{"-h", "version", "-x"},
	}
	for _, c := range commands() {
		cases = append(cases, append(append([]string{"help"}, strings.Fields(c.name)...), "--"))
	}
	for _, c := range cases {
		t.Run(strings.Join(c, " "), func(t *testing.T) {
			t.Parallel()
			dir, data := t.TempDir(), t.TempDir()
			ln := testkit.Listen(t)
			args := slices.Clone(c)
			if i := slices.Index(args, "ADDR"); i >= 0 {
				args[i] = ln.Addr().String()
			}
			code, stdout, stderr := runLeftover(t, dir, data, nil, args...)
			if code != 1 || stdout != "" || !strings.Contains(stderr, "error: ") {
				t.Errorf("%v: exit %d:\n%s%s", c, code, stdout, stderr)
			}
			for _, d := range []string{dir, data} {
				if left, err := os.ReadDir(d); err != nil || len(left) != 0 {
					t.Errorf("written: %v %v", left, err)
				}
			}
			nobodyDialled(t, ln)
		})
	}
}

// A subcommand's usage opens with what may follow its name, and those
// that go through a running serve say how.
func TestSubcommandUsage(t *testing.T) {
	t.Parallel()
	for name, first := range map[string]string{
		"store push":      "usage: massimo [-data <dir>] store push <id> <target>\n\n",
		"store backup":    "usage: massimo [-data <dir>] store backup <file>\n       massimo [-data <dir>] store backup [-target <name>] [-label <text>]\n\n",
		"tls self-signed": "usage: massimo [-data <dir>] tls self-signed [-names <name,...>]\n\n",
		"store info":      "usage: massimo [-data <dir>] store info\n\n",
	} {
		var b strings.Builder
		subUsage(&b, name)
		if !strings.HasPrefix(b.String(), first) {
			t.Errorf("%s:\n%s", name, b.String())
		}
	}
	for _, name := range []string{"store backup", "store backups", "store push", "store pull", "store restore"} {
		var b strings.Builder
		subUsage(&b, name)
		if strings.Count(b.String(), storeThroughServe) != 1 {
			t.Errorf("%s: not how it goes through serve:\n%s", name, b.String())
		}
	}
}

// Every command and subcommand of the table answers -h, --help and help
// <command> alike: its usage on standard output, 0, nothing run, nothing
// written; an unknown flag ends with a status other than 0 and writes
// nothing on standard output.
func TestEveryCommandAnswersHelp(t *testing.T) {
	t.Parallel()
	skipBuilt(t)
	var names []string
	for _, c := range commands() {
		names = append(names, c.name)
	}
	for old := range oldNames() {
		names = append(names, old)
	}
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir, data := t.TempDir(), t.TempDir()
			words := strings.Fields(name)
			var first string
			for _, args := range [][]string{
				append(slices.Clone(words), "-h"),
				append(slices.Clone(words), "--help"),
				append([]string{"help"}, words...),
			} {
				code, stdout, stderr := runLeftover(t, dir, data, nil, args...)
				if code != 0 || !strings.HasPrefix(stdout, "usage: massimo ") || strings.Contains(stderr, "error:") || strings.Contains(stderr, "usage:") {
					t.Fatalf("%v: exit %d:\n%s%s", args, code, stdout, stderr)
				}
				if first == "" {
					first = stdout
				}
				if stdout != first {
					t.Errorf("%v: another usage:\n%s\nthan\n%s", args, stdout, first)
				}
			}
			// The usage is the command's own.
			want := name
			if renamed, ok := oldNames()[name]; ok {
				want = renamed
			}
			if head, _, _ := strings.Cut(first, "\n\n"); name != "help" && !strings.Contains(head, want) {
				t.Errorf("massimo %s -h:\n%s", name, first)
			}
			if name != "help" {
				code, stdout, stderr := runLeftover(t, dir, data, nil, append(slices.Clone(words), "-no-such-flag")...)
				if code == 0 || stdout != "" || !strings.Contains(stderr, "no-such-flag") {
					t.Errorf("massimo %s -no-such-flag: exit %d:\n%s%s", name, code, stdout, stderr)
				}
			}
			for _, d := range []string{dir, data} {
				if left, err := os.ReadDir(d); err != nil || len(left) != 0 {
					t.Errorf("written: %v %v", left, err)
				}
			}
		})
	}
}

// massimo help and a group with no subcommand: the one on standard
// output with 0, the other on standard error.
func TestHelpAndUnknownCommands(t *testing.T) {
	t.Parallel()
	skipBuilt(t)
	run := func(args ...string) (int, string, string) {
		return runLeftover(t, t.TempDir(), t.TempDir(), nil, args...)
	}
	code, stdout, _ := run("help")
	for _, c := range commands() {
		if c.summary != "" && !strings.Contains(stdout, "\n  "+c.name+" ") {
			t.Errorf("massimo help does not list %s", c.name)
		}
	}
	if code != 0 || strings.Contains(stdout, "netconfig") {
		t.Errorf("massimo help: exit %d:\n%s", code, stdout)
	}
	for _, c := range []struct {
		args []string
		code int
	}{
		{nil, 2}, {[]string{"nosuch"}, 2}, {[]string{"help", "nosuch"}, 2}, {[]string{"nosuch", "-h"}, 2},
		{[]string{"cube status"}, 2},
		{[]string{"store"}, 1}, {[]string{"user"}, 1}, {[]string{"tls"}, 1}, {[]string{"maintenance"}, 1},
		{[]string{"store", "nosuch"}, 1}, {[]string{"user", "nosuch"}, 1}, {[]string{"tls", "nosuch"}, 1}, {[]string{"maintenance", "nosuch"}, 1},
	} {
		code, stdout, stderr := run(c.args...)
		if code != c.code || stdout != "" || !strings.Contains(stderr, "usage: massimo ") {
			t.Errorf("massimo %v: exit %d, want %d:\n%s%s", c.args, code, c.code, stdout, stderr)
		}
	}
}

// The program's texts name no command by an older name.
func TestHintsUseTheNewNames(t *testing.T) {
	t.Parallel()
	var old []string
	for name := range oldNames() {
		old = append(old, name)
	}
	// Global options, with or without a value, may stand between.
	stale := regexp.MustCompile(`massimo( -[a-z][a-z-]*( [^ -][^ ]*)?)* (` + strings.Join(old, "|") + `)\b([^-]|$)`)
	for s, want := range map[string]bool{"massimo -show-hidden restore": true, "massimo -sn %s status": true,
		"run massimo watch.": true, "massimo cube restore": false, "massimo-backup-x": false, "massimo -data d store backup": false} {
		if stale.MatchString(s) != want {
			t.Errorf("%q: matched %v, want %v", s, !want, want)
		}
	}
	for _, root := range []string{"../../cmd", "../../internal"} {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			f, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
			if err != nil {
				return err
			}
			ast.Inspect(f, func(n ast.Node) bool {
				lit, ok := n.(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					return true
				}
				s, err := strconv.Unquote(lit.Value)
				if err == nil && stale.MatchString(s) {
					t.Errorf("%s: %q", path, s)
				}
				return true
			})
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
