// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

// The command lines of the other documents against the program
// (AP ReaderDocs, Block 15): every massimo command in a fenced block of a
// tracked document names a command, a subcommand and flags the program
// has, read as the command line's page is (reference_test.go, which holds
// docs/admin/cli.md itself).

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// minDocumentCommands is what the documents held when the check was
// written, rounded far down: fewer means the reader no longer reads them.
const minDocumentCommands = 60

// notCommandDocuments are the documents the check leaves out, with why:
// a path, or with a final slash all below it.
var notCommandDocuments = []string{
	"docs/admin/cli.md",          // TestCommandReference holds it
	"CHANGELOG.md",               // released sections never change
	"CHANGELOG.d/",               // the same text before its release
	"docs/reports/",              // dated records of what was run
	"GUIDELINES/wip/",            // plans, which name what is to come
	"third_party/",               // other people's
	"internal/server/ui/vendor/", // other people's
}

func isCommandDocument(path string) bool {
	return strings.HasSuffix(path, ".md") && !slices.ContainsFunc(notCommandDocuments, func(skip string) bool {
		return path == skip || strings.HasSuffix(skip, "/") && strings.HasPrefix(path, skip)
	})
}

// documentFaults are the command lines of a document's fenced blocks that
// name what the program does not have, each with its file, its line and
// what to do; commands is the number of code lines that run massimo.
func documentFaults(r reference, path, text string) (faults []string, commands int) {
	r.programOnly = true
	for _, c := range codeLines(strings.ReplaceAll(text, "\r\n", "\n")) {
		if !c.fenced {
			// A code span is prose, which may name what is to come, and
			// an indented block here holds data too (the signed
			// statements of docs/api-v1.md).
			continue
		}
		if slices.ContainsFunc(strings.Fields(c.text), func(w string) bool { return isProgram(strings.Trim(w, "\"'`")) }) {
			commands++
		}
		if err := r.commandLine(c.text); err != nil {
			faults = append(faults, fmt.Sprintf("%s:%d: %q: %v; correct the line to what `massimo help` and the command's -h list (docs/admin/cli.md has both)",
				path, c.line, c.text, err))
		}
	}
	return faults, commands
}

// trackedDocuments are the repository's documents the check reads.
func trackedDocuments(t *testing.T, root string) []string {
	t.Helper()
	out, err := exec.Command("git", "-C", root, "ls-files", "-z").Output()
	if err != nil {
		t.Fatalf("git ls-files: %v", err)
	}
	var docs []string
	for _, p := range strings.Split(string(out), "\x00") {
		if isCommandDocument(p) {
			docs = append(docs, p)
		}
	}
	return docs
}

// Every massimo command in a fenced block of a document parses against the
// program's commands and flags.
func TestCommandReferenceDocuments(t *testing.T) {
	clearSettings(t)
	r, _ := programReference(t)
	root := filepath.Join("..", "..")
	total := 0
	for _, path := range trackedDocuments(t, root) {
		b, err := os.ReadFile(filepath.Join(root, path))
		if errors.Is(err, os.ErrNotExist) {
			continue // removed, not yet staged
		}
		if err != nil {
			t.Fatal(err)
		}
		faults, n := documentFaults(r, path, string(b))
		total += n
		for _, f := range faults {
			t.Error(f)
		}
	}
	t.Logf("%d massimo command lines read", total)
	if total < minDocumentCommands {
		t.Errorf("the documents hold %d massimo command lines, fewer than %d: the check no longer reads them", total, minDocumentCommands)
	}
}

// The check of the documents reports each fault planted, with its file and
// line, and takes what is no fault.
func TestCommandReferenceDocumentsFaults(t *testing.T) {
	clearSettings(t)
	r, _ := programReference(t)
	for line, want := range map[string]string{
		"massimo frobnicate":                                 "no command frobnicate",
		"sudo massimo cube status -nosuch":                   "massimo cube status has no flag -nosuch",
		"sudo ./massimo-linux-arm64 install -nosuch":         "massimo install has no flag -nosuch",
		`.\massimo-windows-amd64.exe serve -nosuch`:          "massimo serve has no flag -nosuch",
		"ExecStart=/usr/bin/massimo serve -nosuch":           "massimo serve has no flag -nosuch",
		"sudo -u _massimo /usr/bin/massimo user add x -nope": "has no flag -nope",
		"massimo -nosuch cube status":                        "no option -nosuch",
		"massimo cube status \\\n  -nosuch":                  "has no flag -nosuch",
		"make build && massimo store info -nosuch":           "has no flag -nosuch",
		`go run ./cmd/massimo cube backup -nosuch`:           "massimo cube backup has no flag -nosuch",
		"sudo /usr/local/bin/massimo.failed store info -x":   "massimo store info has no flag -x",
	} {
		for _, block := range []string{"```bash\n" + line + "\n```", "~~~\n" + line + "\n~~~", "> ```\n> " + strings.ReplaceAll(line, "\n", "\n> ") + "\n> ```"} {
			faults, _ := documentFaults(r, "docs/x.md", "# X\n\nText.\n\n"+block+"\n")
			if len(faults) != 1 || !strings.HasPrefix(faults[0], "docs/x.md:6: ") || !strings.Contains(faults[0], want) {
				t.Errorf("%q: want one fault at docs/x.md:6 with %q, got %q", block, want, faults)
			}
		}
	}
	// No fault: an older name the table lists, another program's line, a
	// line that only looks like a command, and a code span.
	for _, block := range []string{
		"```\nmassimo status -json\n```",
		"```\ninstall -d -m 0750 /etc/x\nstore shred\n-nosuch\njournalctl -u massimo -f\nbrew services start massimo-alpha\n```",
		"`massimo frobnicate` is proposed.",
		"Text:\n\n    massimo key statement v1",
	} {
		if faults, _ := documentFaults(r, "docs/x.md", block+"\n"); len(faults) != 0 {
			t.Errorf("%q: %q", block, faults)
		}
	}
	for path, want := range map[string]bool{
		"README.md": true, "docs/install/linux.md": true, "packaging/README.md": true,
		"docs/admin/cli.md": false, "CHANGELOG.md": false, "docs/reports/x.md": false, "docs/x.html": false,
	} {
		if isCommandDocument(path) != want {
			t.Errorf("isCommandDocument(%q) is not %v", path, want)
		}
	}
}
