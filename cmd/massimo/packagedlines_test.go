// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"go.metaworx.ch/massimo/internal/install"
)

// packagedLines are the command lines the packages, the Windows service
// and the helpers start massimo with, after the binary, by where they
// are written.
func packagedLines(t *testing.T) map[string][]string {
	t.Helper()
	read := func(p string) string {
		b, err := os.ReadFile("../../" + p)
		if err != nil {
			t.Fatal(err)
		}
		return strings.ReplaceAll(string(b), "\r\n", "\n")
	}
	lines := map[string][]string{}
	execStart := regexp.MustCompile(`(?m)^ExecStart=\S*/massimo (.*)$`)
	for _, unit := range []string{"packaging/systemd/massimo.service", "packaging/systemd/massimo-update.service", "packaging/deb/massimo-update.service"} {
		m := execStart.FindStringSubmatch(read(unit))
		if m == nil {
			t.Fatalf("%s: no ExecStart of massimo", unit)
		}
		lines[unit] = strings.Fields(m[1])
	}
	plistArgs := regexp.MustCompile(`(?s)<key>ProgramArguments</key>\s*<array>\s*<string>/usr/local/bin/massimo</string>(.*?)</array>`)
	plistString := regexp.MustCompile(`<string>(.*?)</string>`)
	for _, plist := range []string{"packaging/launchd/ch.metaworx.massimo.plist", "packaging/launchd/ch.metaworx.massimo-update.plist"} {
		m := plistArgs.FindStringSubmatch(read(plist))
		if m == nil {
			t.Fatalf("%s: no ProgramArguments of massimo", plist)
		}
		for _, s := range plistString.FindAllStringSubmatch(m[1], -1) {
			lines[plist] = append(lines[plist], s[1])
		}
	}
	// The formula's, Ruby: each word of the array, or of the call, a
	// quoted string or an expression, which stands for itself.
	formula := read("packaging/homebrew/massimo.rb.in")
	word := regexp.MustCompile(`[\w/]*"[^"]*"|\w+`)
	for name, re := range map[string]string{"the formula's service": `(?s)run \[opt_bin/"massimo", (.*?)\]`, "the formula's test": `spawn bin/"massimo", (.*)`} {
		m := regexp.MustCompile(re).FindStringSubmatch(formula)
		if m == nil {
			t.Fatalf("%s: not found", name)
		}
		for _, w := range word.FindAllString(m[1], -1) {
			lines[name] = append(lines[name], strings.Trim(w, `"`))
		}
	}
	lines["the Windows service"] = install.ServiceArgs(install.WindowsPaths("", ""), "", false)
	// The helpers' are built by code of one system each, so they are
	// read from the source: the elements of their args, a variable
	// standing for itself.
	for file, n := range map[string]int{"update_helper_windows.go": 2, "update_helper_brew.go": 1} {
		f, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		found := 0
		ast.Inspect(f, func(node ast.Node) bool {
			kv, ok := node.(*ast.KeyValueExpr)
			if !ok {
				return true
			}
			key, ok := kv.Key.(*ast.Ident)
			list, isList := kv.Value.(*ast.CompositeLit)
			if !ok || !isList || key.Name != "args" {
				return true
			}
			found++
			name := file + " " + strconv.Itoa(found)
			for _, e := range list.Elts {
				word := "value"
				if lit, ok := e.(*ast.BasicLit); ok {
					if word, err = strconv.Unquote(lit.Value); err != nil {
						t.Fatal(err)
					}
				}
				lines[name] = append(lines[name], word)
			}
			return true
		})
		if found != n {
			t.Fatalf("%s: %d command lines, want %d", file, found, n)
		}
	}
	return lines
}

// Every command line massimo is started with parses with nothing left
// over, so that no command refuses it. -h after its last word is
// answered by the flags alone, only once every word before it was taken
// as a flag or a flag's value; nothing of the command runs.
func TestPackagedCommandLinesLeaveNothingOver(t *testing.T) {
	t.Parallel()
	skipBuilt(t)
	for name, line := range packagedLines(t) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			// The settings file and the data directory are the test's.
			var args []string
			for i := 0; i < len(line); i++ {
				if line[i] == "-env" || line[i] == "-data" {
					i++
					continue
				}
				args = append(args, line[i])
			}
			code, stdout, stderr := runLeftover(t, t.TempDir(), t.TempDir(), nil, append(args, "-h")...)
			if code != 0 || !strings.HasPrefix(stdout, "usage: massimo ") || strings.Contains(stderr, "error:") {
				t.Errorf("%q: exit %d:\n%s%s", line, code, stdout, stderr)
			}
		})
	}
}
