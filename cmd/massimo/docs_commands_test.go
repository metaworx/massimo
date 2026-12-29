// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

// The command lines of the other documents against the program
// (AP ReaderDocs, Block 15): a massimo command in a shell's fenced block
// of a tracked document, in the forms docs/testing.md lists, names a
// command, a subcommand and flags the program has, read as the command
// line's page is (reference_test.go, which holds docs/admin/cli.md
// itself).

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// minDocumentCommands is what the reader parsed as massimo's commands when
// the check was written, rounded far down: fewer means it no longer reads
// them.
const minDocumentCommands = 60

// shellBlocks are the info strings of the fenced blocks that are read: a
// shell's, and none. Every other block is data (text, json, yaml, mermaid,
// a program's source), where a line that starts with massimo is no command.
var shellBlocks = []string{"", "bash", "sh", "shell", "zsh", "console", "powershell", "pwsh", "ps1", "bat", "cmd"}

// shellPrompt starts a command's line in a console block; its other lines
// are what the command printed.
var shellPrompt = regexp.MustCompile(`^(\$|>|%|PS [^>]*>|[A-Za-z]:\\[^>]*>|[A-Za-z0-9_.-]+@[A-Za-z0-9_.-]+:)`)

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

// documentFault is a command line of a document that names what the
// program does not have.
type documentFault struct {
	path string
	line int
	text string
}

// String is the fault as the test reports it: the file, the line and what
// to do.
func (f documentFault) String() string {
	return fmt.Sprintf("%s:%d: %s", f.path, f.line, f.text)
}

// annotation is the fault as GitHub's workflow command, which marks the
// document's line in a run; a value's %, CR and LF are escaped.
func (f documentFault) annotation() string {
	esc := strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A")
	return fmt.Sprintf("::error file=%s,line=%d::%s", f.path, f.line, esc.Replace(f.text))
}

// documentFaults are the command lines of a document's shell blocks that
// name what the program does not have; commands is the number of commands
// of massimo's the reader parsed.
func documentFaults(r reference, path, text string) (faults []documentFault, commands int) {
	r.programOnly, r.parsed = true, &commands
	for _, c := range codeLines(strings.ReplaceAll(text, "\r\n", "\n")) {
		// A code span is prose, which may name what is to come, and an
		// indented block here holds data too (the signed statements of
		// docs/api-v1.md).
		if !c.fenced || !slices.Contains(shellBlocks, c.info) || c.info == "console" && !shellPrompt.MatchString(c.text) {
			continue
		}
		if err := r.commandLine(c.text); err != nil {
			faults = append(faults, documentFault{path, c.line, fmt.Sprintf("%q: %v; correct the line to what `massimo help` and the command's -h list (docs/admin/cli.md has both)",
				c.text, err)})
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

// The massimo commands of the documents' shell blocks parse against the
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
			// The workflow's step annotates the command line's page
			// whatever failed; this marks the document.
			if os.Getenv("GITHUB_ACTIONS") == "true" {
				fmt.Println(f.annotation())
			}
		}
	}
	t.Logf("%d massimo commands parsed", total)
	if total < minDocumentCommands {
		t.Errorf("%d massimo commands parsed in the documents, fewer than %d: the check no longer reads them", total, minDocumentCommands)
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
			if len(faults) != 1 || !strings.HasPrefix(faults[0].String(), "docs/x.md:6: ") || !strings.Contains(faults[0].String(), want) {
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
		"```text\nmassimo v0.20.0 (go1.26)\nmassimo amd64 0.20\nmassimo  (binary)\n```",
		"```mermaid\nflowchart LR\n  massimo --> cube\n```",
		"```json\nmassimo frobnicate\n```",
		"```yaml\nmassimo frobnicate\n```",
		"```console\n$ massimo version\nmassimo v0.20.0 (go1.26)\n```",
	} {
		if faults, _ := documentFaults(r, "docs/x.md", block+"\n"); len(faults) != 0 {
			t.Errorf("%q: %q", block, faults)
		}
	}
	// A shell's block, whatever its shell, and its prompts and keywords.
	for _, block := range []string{
		"```sh\nmassimo frobnicate\n```",
		"```powershell\nmassimo frobnicate\n```",
		"```console\n$ massimo frobnicate\n```",
		"```\npi@pi:~ $ massimo frobnicate\n```",
		"```\npi@pi:~$ massimo frobnicate\n```",
		"```sh\nif ! massimo frobnicate; then echo; fi\n```",
		"```sh\nfor x in a; do massimo frobnicate; done\n```",
	} {
		if faults, n := documentFaults(r, "docs/x.md", block+"\n"); len(faults) != 1 || n != 1 {
			t.Errorf("%q: %d commands, %v", block, n, faults)
		}
	}
	got := documentFault{"docs/x.md", 6, "100% wrong\nhere"}.annotation()
	if want := "::error file=docs/x.md,line=6::100%25 wrong%0Ahere"; got != want {
		t.Errorf("annotation %q, want %q", got, want)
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
