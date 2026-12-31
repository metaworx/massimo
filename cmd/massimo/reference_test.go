// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

// The command line's page, docs/admin/cli.md, against the program
// (AP ReaderDocs, Block 16): its generated regions are rendered from the
// table of commands, commands.go, and from each command's own flag set,
// and its hand-written text names no command, subcommand or flag the
// program does not have. make cli-docs rewrites the regions.

import (
	"errors"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"go.metaworx.ch/massimo/internal/testkit"
)

var writeCLIDocs = flag.Bool("write-cli-docs", false, "rewrite the generated regions of docs/admin/cli.md (make cli-docs)")

const (
	cliDocs       = "../../docs/admin/cli.md"
	settingsDocs  = "../../docs/admin/configuration.md"
	regionBegin   = "<!-- BEGIN GENERATED "
	regionNote    = ` - do not edit; run "make cli-docs" -->`
	regionEnd     = "<!-- END GENERATED -->"
	regionCommand = "command "
)

// flagSets are the flag sets the commands made, by the command's name.
type flagSets map[string]*flag.FlagSet

// reference is what the page is held to.
type reference struct {
	cmds    []command
	options []globalOption
	sets    flagSets
	// cases are the words of each dispatch switch, by the group's name;
	// "" for the global options'.
	cases map[string][]string
	// programOnly reads a command only where massimo is the program, as
	// in the other documents (docs_commands_test.go): there a line that
	// starts with a command's name or a flag need not be massimo's.
	programOnly bool
	// parsed, where set, counts the lines read as a command of massimo's.
	parsed *int
}

// isGroup reports whether a command of that name only passes on to its
// subcommands: it has no flags of its own. server backups has commands
// under it and lists by itself.
func isGroup(name string) bool { return subHelp(name) != "" && name != cmdServerBackups }

// onPage reports whether the page describes the command itself; the
// others have a row of the overview and a link (D22-A).
func onPage(c command) bool { return c.doc == "" }

// ordered are the table's commands of the top level, each followed by
// its subcommands, in the table's order.
func ordered(cmds []command) []command {
	var out []command
	for _, c := range cmds {
		if strings.Contains(c.name, " ") {
			continue
		}
		out = append(out, c)
		for _, s := range cmds {
			if strings.HasPrefix(s.name, c.name+" ") {
				out = append(out, s)
			}
		}
	}
	return out
}

// clearSettings unsets every setting of the environment for the test.
func clearSettings(t *testing.T) {
	t.Helper()
	var names []string
	for _, kv := range os.Environ() {
		if name, _, _ := strings.Cut(kv, "="); strings.HasPrefix(strings.ToUpper(name), "MASSIMO_") {
			names = append(names, name)
		}
	}
	unsetForTest(t, names...)
}

// recordFlags runs every command with -h, which registers its flags,
// prints its usage and runs nothing, and returns the sets made and each
// command's usage as printed.
func recordFlags(t *testing.T, cmds []command) (flagSets, map[string]string) {
	t.Helper()
	testkit.Swapping(t)
	sets, usages := flagSets{}, map[string]string{}
	flagSetMade = func(fs *flag.FlagSet) { sets[fs.Name()] = fs }
	stdoutWas, stderrWas, sn, explicit := os.Stdout, os.Stderr, selectedSN, snExplicit
	defer func() {
		flagSetMade = nil
		os.Stdout, os.Stderr, selectedSN, snExplicit = stdoutWas, stderrWas, sn, explicit
	}()
	out, err := os.Create(filepath.Join(t.TempDir(), "usage"))
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	t.Setenv("MASSIMO_DATA", t.TempDir())
	for _, c := range cmds {
		if c.name == "help" {
			continue // it takes no flag, and prints the list
		}
		run, args := c.run, []string{"-h"}
		if group, sub, ok := strings.Cut(c.name, " "); ok && run == nil {
			g, _ := lookup(group)
			run, args = g.run, []string{sub, "-h"}
		}
		if run == nil {
			continue // checkDispatch says so
		}
		if err := out.Truncate(0); err != nil {
			t.Fatal(err)
		}
		if _, err := out.Seek(0, io.SeekStart); err != nil {
			t.Fatal(err)
		}
		os.Stdout, os.Stderr = out, out
		err := run(args)
		os.Stdout, os.Stderr = stdoutWas, stderrWas
		if want := !isGroup(c.name); want && !errors.Is(err, flag.ErrHelp) || !want && err != nil {
			t.Fatalf("massimo %s -h: %v", c.name, err)
		}
		b, err := os.ReadFile(out.Name())
		if err != nil {
			t.Fatal(err)
		}
		usages[c.name] = string(b)
	}
	return sets, usages
}

// dispatchCases are the words of the dispatch switches of the groups and
// of the global options, read from the source.
func dispatchCases(t *testing.T) map[string][]string {
	t.Helper()
	cases := map[string][]string{}
	for _, d := range []struct{ group, file, function, tag string }{
		{"store", "store.go", "runStore", "args[0]"},
		{"tls", "tls.go", "tlsCommand", "args[0]"},
		{"user", "user.go", "runUser", "args[0]"},
		{"maintenance", "maintenance.go", "runMaintenance", "args[0]"},
		{"", "options.go", "globalOptions", "name"},
	} {
		f, err := parser.ParseFile(token.NewFileSet(), d.file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		var words []string
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Name.Name != d.function {
				continue
			}
			ast.Inspect(fn, func(n ast.Node) bool {
				sw, ok := n.(*ast.SwitchStmt)
				if !ok || sw.Tag == nil || exprText(sw.Tag) != d.tag {
					return true
				}
				for _, s := range sw.Body.List {
					for _, e := range s.(*ast.CaseClause).List {
						lit, ok := e.(*ast.BasicLit)
						if !ok {
							t.Fatalf("%s: %s: a case that is no string", d.file, d.function)
						}
						w, err := strconv.Unquote(lit.Value)
						if err != nil {
							t.Fatal(err)
						}
						if !slices.Contains(words, w) {
							words = append(words, w)
						}
					}
				}
				return true
			})
		}
		if len(words) == 0 {
			t.Fatalf("%s: no dispatch switch in %s", d.file, d.function)
		}
		cases[d.group] = words
	}
	return cases
}

func exprText(e ast.Expr) string {
	switch x := e.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.IndexExpr:
		return exprText(x.X) + "[" + exprText(x.Index) + "]"
	case *ast.BasicLit:
		return x.Value
	}
	return ""
}

// checkDispatch holds the table to the dispatch: every word a switch
// takes has an entry, and every entry is run.
func checkDispatch(r reference) []string {
	var faults []string
	for group, words := range r.cases {
		var have []string
		if group == "" {
			for _, o := range r.options {
				have = append(append(have, o.name), o.aliases...)
			}
		} else {
			for _, c := range r.cmds {
				if sub, ok := strings.CutPrefix(c.name, group+" "); ok && c.run == nil {
					have = append(have, sub)
				}
			}
		}
		what := strings.TrimSpace("massimo " + group)
		for _, w := range words {
			if !slices.Contains(have, w) {
				faults = append(faults, fmt.Sprintf("%s %s is dispatched and has no table entry", what, w))
			}
		}
		for _, w := range have {
			if !slices.Contains(words, w) {
				faults = append(faults, fmt.Sprintf("%s %s is in the table and has no case", what, w))
			}
		}
	}
	for _, c := range r.cmds {
		group, _, sub := strings.Cut(c.name, " ")
		if !sub && c.run == nil {
			faults = append(faults, fmt.Sprintf("massimo %s is in the table and nothing runs it", c.name))
		}
		// A subcommand the table does not run is run by its group's
		// switch.
		if sub && c.run == nil {
			if _, ok := r.cases[group]; !ok {
				faults = append(faults, fmt.Sprintf("massimo %s: no dispatch switch is read for %s", c.name, group))
			}
		}
		if !sub && !slices.ContainsFunc(sections(), func(x section) bool { return x.title == c.section }) {
			faults = append(faults, fmt.Sprintf("massimo %s: in no section of the overview", c.name))
		}
		if c.purpose == "" || c.acts == "" {
			faults = append(faults, fmt.Sprintf("massimo %s: no purpose, or not what it acts on", c.name))
		}
		for name := range c.defaultText {
			if fs := r.sets[c.name]; fs == nil || fs.Lookup(name) == nil {
				faults = append(faults, fmt.Sprintf("massimo %s: a default's text for -%s, a flag it does not have", c.name, name))
			}
		}
	}
	return faults
}

// cell is s as the text of a table's cell; a code span keeps its angle
// brackets.
func cell(s string) string {
	parts := strings.Split(strings.ReplaceAll(s, "\n", " "), "`")
	for i, p := range parts {
		if i%2 == 0 {
			p = strings.NewReplacer("<", "&lt;", ">", "&gt;", "*", `\*`).Replace(p)
		}
		parts[i] = strings.ReplaceAll(p, "|", `\|`)
	}
	return strings.Join(parts, "`")
}

// defaultNote is what a help text says of a default, which the table has a
// column for.
var defaultNote = regexp.MustCompile(` \(default:? [^()]*(\([^()]*\)[^()]*)?\)`)

// none is a cell with nothing to say: a switch's value, no default.
const none = "–"

// flagRows are the rows of a command's flag table, by the flag's name; a
// flag without a help text is hidden. The help text says neither the
// value, which has a column, nor a default the table declares, nor that
// the page describes the flag.
func flagRows(c command, fs *flag.FlagSet) []string {
	var rows []string
	if fs == nil {
		return nil
	}
	fs.VisitAll(func(f *flag.Flag) {
		if f.Usage == "" {
			return
		}
		value, help := flag.UnquoteUsage(f)
		help = strings.ReplaceAll(help, " (see docs/admin/cli.md)", "")
		def := none
		if text, ok := c.defaultText[f.Name]; ok {
			def = cell(text)
			help = defaultNote.ReplaceAllString(help, "")
		} else if !slices.Contains([]string{"", "false", "0", "0s"}, f.DefValue) {
			def = "`" + f.DefValue + "`"
		}
		if value == "" {
			value = none
		} else {
			help = strings.Replace(help, ", "+value, "", 1)
			value = "`" + strings.ReplaceAll(value, "|", `\|`) + "`"
		}
		rows = append(rows, fmt.Sprintf("| `-%s` | %s | %s | %s |", f.Name, value, def, cell(help)))
	})
	return rows
}

// slug is a heading's anchor, as GitHub and the site make it.
func slug(heading string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(heading) {
		switch {
		case r == ' ':
			b.WriteByte('-')
		case r == '-' || r == '_' || r >= 'a' && r <= 'z' || r >= '0' && r <= '9':
			b.WriteRune(r)
		}
	}
	return b.String()
}

// splitRegions returns the page's text outside its generated regions, its
// regions' contents by their ids, and the heading before each region.
func splitRegions(page string) (outside string, regions, headings map[string]string, faults []string) {
	regions, headings = map[string]string{}, map[string]string{}
	var out, body []string
	id, heading, fence := "", "", false
	for n, line := range strings.Split(page, "\n") {
		switch {
		case strings.HasPrefix(line, regionBegin):
			if id != "" {
				faults = append(faults, fmt.Sprintf("line %d: %q has no end marker", n+1, id))
				out = append(out, body...)
			}
			rest, ok := strings.CutSuffix(strings.TrimPrefix(line, regionBegin), regionNote)
			if !ok {
				faults = append(faults, fmt.Sprintf("line %d: a begin marker of another form", n+1))
			}
			if _, twice := regions[rest]; twice {
				faults = append(faults, fmt.Sprintf("line %d: %q a second time", n+1, rest))
			}
			id, body = rest, nil
		case line == regionEnd:
			if id == "" {
				faults = append(faults, fmt.Sprintf("line %d: an end marker without a begin", n+1))
				continue
			}
			regions[id], headings[id], id = strings.Join(body, "\n"), heading, ""
		case id != "":
			body = append(body, line)
		default:
			if strings.HasPrefix(line, "```") || strings.HasPrefix(line, "~~~") {
				fence = !fence
			}
			if h := strings.TrimLeft(line, "#"); !fence && h != line && strings.HasPrefix(h, " ") {
				heading = h[1:]
			}
			out = append(out, line)
		}
	}
	if id != "" {
		faults = append(faults, fmt.Sprintf("%q has no end marker", id))
		out = append(out, body...)
	}
	return strings.Join(out, "\n"), regions, headings, faults
}

// regionIDs are the regions the page must have, each once.
func regionIDs(r reference) []string {
	ids := []string{"overview", "global options", "older names"}
	for _, c := range r.cmds {
		if onPage(c) {
			ids = append(ids, regionCommand+c.name)
		}
	}
	return ids
}

// region is the content of the generated region id, headings being those
// before the page's regions.
func region(r reference, id string, headings map[string]string) string {
	anchor := func(name string) string { return "#" + slug(headings[regionCommand+name]) }
	var b strings.Builder
	switch id {
	case "overview":
		for _, sec := range sections() {
			head, rule := "| "+sec.title+" | What it does |", "|---|---|"
			if sec.acts {
				head, rule = head+" Acts on |", rule+"---|"
			}
			fmt.Fprintf(&b, "%s\n%s\n", head, rule)
			in := false
			for _, c := range ordered(r.cmds) {
				// A subcommand stands with its command; one of a
				// command described elsewhere has no row of its own.
				if !strings.Contains(c.name, " ") {
					in = c.section == sec.title
				} else if i := slices.IndexFunc(r.cmds, func(g command) bool { return strings.HasPrefix(c.name, g.name+" ") }); i >= 0 && !onPage(r.cmds[i]) {
					continue
				}
				if !in {
					continue
				}
				link := c.doc
				if onPage(c) {
					link = anchor(c.name)
				}
				fmt.Fprintf(&b, "| [`%s`](%s) | %s |", c.name, link, cell(c.purpose))
				if sec.acts {
					fmt.Fprintf(&b, " %s |", c.acts)
				}
				b.WriteString("\n")
			}
			b.WriteString("\n")
		}
	case "global options":
		b.WriteString("| Option | Value | Default | Meaning |\n|---|---|---|---|\n")
		for _, o := range r.options {
			name, value := "`-"+o.name+"`", ""
			if len(o.aliases) > 0 {
				name += " (older names `-" + strings.Join(o.aliases, "`, `-") + "`)"
			}
			if o.value != "" {
				value = "`" + o.value + "`"
			}
			def := o.def
			if def == "" {
				def = none
			}
			if value == "" {
				value = none
			}
			fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", name, value, def, cell(o.help))
		}
	case "older names":
		b.WriteString("| Older name | Name | Removed in |\n|---|---|---|\n")
		for _, c := range ordered(r.cmds) {
			for _, old := range c.old {
				fmt.Fprintf(&b, "| `massimo %s` | `massimo %s` | %s |\n", old, c.name, c.removedIn)
			}
			for _, old := range c.kept {
				fmt.Fprintf(&b, "| `massimo %s` | `massimo %s` | never |\n", old, c.name)
			}
		}
	default:
		name := strings.TrimPrefix(id, regionCommand)
		i := slices.IndexFunc(r.cmds, func(c command) bool { return c.name == name })
		if i < 0 {
			return ""
		}
		c := r.cmds[i]
		fmt.Fprintf(&b, "%s\n\n```text\n", cell(c.purpose))
		data := ""
		if group, _, _ := strings.Cut(c.name, " "); group == "store" || group == "user" || group == "maintenance" ||
			c.name == cmdServer || strings.HasPrefix(c.name, cmdServerBackup) || c.name == cmdServerRestore {
			data = "[-data <dir>] "
		}
		for _, form := range strings.Split(c.synopsis, "\n") {
			fmt.Fprintln(&b, strings.TrimRight("massimo "+data+c.name+" "+form, " "))
		}
		b.WriteString("```\n")
		rows := flagRows(c, r.sets[c.name])
		// A group whose flags are a subcommand's says so instead.
		for _, s := range r.cmds {
			if len(rows) > 0 && strings.HasPrefix(s.name, c.name+" ") && slices.Equal(rows, flagRows(s, r.sets[s.name])) {
				fmt.Fprintf(&b, "\nIts flags are those of [`massimo %s`](%s).\n", s.name, anchor(s.name))
				rows = nil
			}
		}
		if len(rows) > 0 {
			fmt.Fprintf(&b, "\n| Flag | Value | Default | Meaning |\n|---|---|---|---|\n%s\n", strings.Join(rows, "\n"))
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

// render is the page with its generated regions made anew.
func render(r reference, page string) string {
	_, _, headings, _ := splitRegions(page)
	var out []string
	inside := false
	for _, line := range strings.Split(page, "\n") {
		if rest, ok := strings.CutPrefix(line, regionBegin); ok {
			id := strings.TrimSuffix(rest, regionNote)
			out = append(out, line, region(r, id, headings))
			inside = true
			continue
		}
		if line == regionEnd {
			inside = false
		}
		if !inside {
			out = append(out, line)
		}
	}
	return strings.Join(out, "\n")
}

// generatedShape reports whether a region's text has a form the renderer
// writes: nothing, as between two markers just added, tables, or a
// command's purpose, synopsis and table. Where it has not, a marker stands
// in the wrong place, and writing would take what was written by hand.
func generatedShape(id, text string) bool {
	if strings.TrimSpace(text) == "" {
		return true
	}
	lines := strings.Split(text, "\n")
	if strings.HasPrefix(id, regionCommand) {
		if len(lines) < 3 || lines[0] == "" || strings.ContainsAny(lines[0][:1], "#|`-") || lines[1] != "" || lines[2] != "```text" {
			return false
		}
		end := slices.Index(lines[3:], "```")
		if end < 0 {
			return false
		}
		lines = lines[3+end+1:]
	}
	return !slices.ContainsFunc(lines, func(l string) bool {
		return l != "" && !strings.HasPrefix(l, "|") && !(strings.HasPrefix(id, regionCommand) && strings.HasPrefix(l, "Its flags are those of "))
	})
}

// leftovers are the starts of lines only the renderer writes: outside a
// region they are what an end marker moved up left behind.
func leftovers() []string {
	out := []string{"| `-", "| [`", "| `massimo ", "Its flags are those of ", "```text", "| Flag | Value |", "| Option | Value |", "| Older name |"}
	for _, sec := range sections() {
		out = append(out, "| "+sec.title+" | What it does |")
	}
	return out
}

// strayLines are the lines that stand where none may: a conflict's markers
// anywhere, and outside the regions what only the renderer writes.
func strayLines(page, outside string) []string {
	var faults []string
	for n, l := range strings.Split(page, "\n") {
		if l == "=======" || strings.HasPrefix(l, "<<<<<<<") || strings.HasPrefix(l, ">>>>>>>") || strings.HasPrefix(l, "|||||||") {
			faults = append(faults, fmt.Sprintf("line %d: a conflict marker", n+1))
		}
	}
	for _, l := range strings.Split(outside, "\n") {
		if slices.ContainsFunc(leftovers(), func(start string) bool { return strings.HasPrefix(l, start) }) {
			faults = append(faults, fmt.Sprintf("generated text outside a region, an end marker in the wrong place: %q", l))
		}
	}
	return faults
}

// markerFaults are what is wrong with the page's markers: a region that is
// not closed, not opened, there twice, missing, none the program gives, or
// in the wrong place; and a conflict's markers.
func markerFaults(r reference, page string) []string {
	outside, regions, _, faults := splitRegions(page)
	faults = append(faults, strayLines(page, outside)...)
	for id, text := range regions {
		if !generatedShape(id, text) {
			faults = append(faults, fmt.Sprintf("the region %q holds what the program does not write: a marker stands in the wrong place", id))
		}
	}
	ids := regionIDs(r)
	for _, id := range ids {
		if _, ok := regions[id]; !ok {
			faults = append(faults, fmt.Sprintf("the region %q is missing: write its markers", id))
		}
	}
	for id := range regions {
		if !slices.Contains(ids, id) {
			faults = append(faults, fmt.Sprintf("the region %q is none the program gives", id))
		}
	}
	return faults
}

// writePage writes the generated regions into the page at path. Where a
// marker is at fault it writes nothing: what stands between the markers is
// replaced, and a wrong marker would take hand-written text with it.
func writePage(r reference, path string) ([]string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	page := strings.ReplaceAll(string(b), "\r\n", "\n")
	if faults := markerFaults(r, page); len(faults) > 0 {
		return faults, nil
	}
	if made := render(r, page); made != page {
		return nil, os.WriteFile(path, []byte(made), 0o644)
	}
	return nil, nil
}

// readPage is the page, its lines ending with LF also on a checkout that
// ends them with CR LF.
func readPage(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(cliDocs)
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(b), "\r\n", "\n")
}

// checkPage holds the page to the program. With a marker at fault it says
// that alone, the rest following from it.
func checkPage(r reference, page string) []string {
	faults := checkDispatch(r)
	if bad := markerFaults(r, page); len(bad) > 0 {
		return append(faults, bad...)
	}
	outside, regions, headings, _ := splitRegions(page)
	for _, id := range regionIDs(r) {
		if regions[id] != region(r, id, headings) {
			faults = append(faults, fmt.Sprintf("the region %q is not what the program gives: run make cli-docs", id))
		}
	}
	for _, c := range r.cmds {
		if !onPage(c) {
			group, _, _ := strings.Cut(c.name, " ")
			if !strings.Contains(regions["overview"], "| [`"+c.name+"`](") && !strings.Contains(regions["overview"], "| [`"+group+"`](") {
				faults = append(faults, fmt.Sprintf("massimo %s has no row in the overview", c.name))
			}
		} else if !strings.Contains(headings[regionCommand+c.name], "massimo "+c.name+"`") {
			faults = append(faults, fmt.Sprintf("massimo %s has no heading that names it before its region", c.name))
		}
	}
	return append(faults, checkCommandLines(r, outside)...)
}

var codeSpan = regexp.MustCompile("`([^`]+)`")

var (
	quoteMark = regexp.MustCompile(`^ {0,3}(> ?)+`)
	listItem  = regexp.MustCompile(`^ {0,3}([-*+]|[0-9]+\.) `)
)

// codeLine is a line of code of a text: line is the number of the line it
// starts on, from 1, and 0 for a code span's; fenced says that it stands
// in a fenced block, info that block's info string, its first word.
type codeLine struct {
	text   string
	line   int
	fenced bool
	info   string
}

// commandLines are the text of each of codeLines' lines.
func commandLines(text string) []string {
	var out []string
	for _, c := range codeLines(text) {
		out = append(out, c.text)
	}
	return out
}

// codeLines are the lines of the text's fenced code blocks, of backticks
// or tildes, those in a block quote too, of its indented code blocks
// outside lists, and its code spans. Lines that a backslash joins are one,
// numbered as the first.
func codeLines(text string) []codeLine {
	var out []codeLine
	var prose []string
	fence, info, joined, from := "", "", "", 0
	quoted, list, blank, indented := false, false, true, false
	for n, line := range strings.Split(text, "\n") {
		mark := quoteMark.FindString(line)
		if fence != "" && !quoted {
			mark = ""
		}
		t := strings.TrimSpace(line[len(mark):])
		if fence == "" {
			code := t != "" && !list && (blank || indented) && (strings.HasPrefix(line, "    ") || strings.HasPrefix(line, "\t"))
			switch {
			case listItem.MatchString(line):
				list = true
			case t != "" && line[0] != ' ' && line[0] != '\t':
				list = false
			}
			blank, indented = t == "", code
			if code {
				out = append(out, codeLine{text: t, line: n + 1})
				continue
			}
		}
		switch {
		case fence == "" && (strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~")):
			fence, quoted = t[:len(t)-len(strings.TrimLeft(t, t[:1]))], mark != ""
			info = ""
			if f := strings.Fields(t[len(fence):]); len(f) > 0 {
				info = strings.ToLower(f[0])
			}
		case fence == "":
			prose = append(prose, line)
		case strings.HasPrefix(t, fence) && strings.Trim(t, fence[:1]) == "":
			fence, blank = "", false
		case strings.HasSuffix(t, "\\"):
			if joined == "" {
				from = n + 1
			}
			joined += strings.TrimSuffix(t, "\\") + " "
		default:
			if joined == "" {
				from = n + 1
			}
			out, joined = append(out, codeLine{text: joined + t, line: from, fenced: true, info: info}), ""
		}
	}
	for _, m := range codeSpan.FindAllStringSubmatch(strings.Join(prose, "\n"), -1) {
		out = append(out, codeLine{text: strings.ReplaceAll(m[1], "\n", " ")})
	}
	return out
}

// checkCommandLines refuses a command line that names what the program
// does not have.
func checkCommandLines(r reference, text string) []string {
	var faults []string
	for _, line := range commandLines(text) {
		if err := r.commandLine(line); err != nil {
			faults = append(faults, fmt.Sprintf("%q: %v", line, err))
		}
	}
	return faults
}

var (
	quoted      = regexp.MustCompile(`(^|[\s=])("[^"]*"|'[^']*')`)
	placeholder = regexp.MustCompile(`<[^<>\s][^<>]*>`)
	operators   = regexp.MustCompile(`&&|\|\||[|;&]|\$\(`)
	prompt      = regexp.MustCompile(`^(PS )?[A-Za-z]:\\[^>]*>`)
	assignment  = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*=`)
	// hostPrompt is the first word of a prompt as pi@pi:~ $ or pi@pi:~$.
	hostPrompt = regexp.MustCompile(`^[A-Za-z0-9_.-]+@[A-Za-z0-9_.-]+:[^\s$#]*[$#]?$`)
)

// binaryName is a file of the program's other than massimo itself: a
// release's binary, or a copy an update keeps.
var binaryName = regexp.MustCompile(`^massimo(-(linux|darwin|windows)-(amd64|arm64|armv6|armv7))?(\.exe)?(\.failed|\.prev)?$`)

// isProgram reports whether a word names massimo: by itself, by a path, or
// with .exe.
func isProgram(word string) bool {
	word = word[strings.LastIndexAny(word, `/\`)+1:]
	return strings.TrimSuffix(word, ".exe") == "massimo"
}

// isBinary reports whether the word a command line starts with runs
// massimo: its name, a release's binary (massimo-linux-arm64) or a copy an
// update keeps (massimo.failed). Further on in a line only its name tells
// that the line is another program's: an argument that names a binary
// does not.
func isBinary(word string) bool {
	return binaryName.MatchString(word[strings.LastIndexAny(word, `/\`)+1:])
}

// commandLine reads one code line or span, each of the commands a shell
// would run of it. A quoted text and a placeholder are a word each.
func (r reference) commandLine(line string) error {
	line = quoted.ReplaceAllStringFunc(line, func(q string) string {
		m := quoted.FindStringSubmatch(q)
		// A command substituted inside quotes is run all the same.
		if strings.Contains(m[2], "$(") {
			return q
		}
		if inner := strings.Trim(m[2], `"'`); isProgram(inner) {
			return m[1] + "massimo"
		} else if isBinary(inner) {
			return m[1] + "massimo-linux-amd64"
		}
		return m[1] + "quoted"
	})
	for _, part := range operators.Split(placeholder.ReplaceAllString(prompt.ReplaceAllString(line, ""), "<x>"), -1) {
		if err := r.oneCommand(part); err != nil {
			return err
		}
	}
	return nil
}

// words are the words of one command, without what stands before the
// program: a prompt, sudo, env, time and nohup with their options, and
// settings for the run.
func words(line string) []string {
	var out []string
	for _, w := range strings.Fields(line) {
		if strings.HasPrefix(w, "#") || w == ">" || w == ">>" {
			break
		}
		// A unit's ExecStart= names the program after the equals sign.
		if key, path, ok := strings.Cut(w, "="); ok && strings.HasPrefix(key, "Exec") {
			w = strings.TrimLeft(path, "-@+!:")
		}
		if w = strings.Trim(w, "[](),\"'"); w != "" && w != "..." && w != "…" {
			out = append(out, w)
		}
	}
	sudo, wrapped := false, false
prefix:
	for len(out) > 0 {
		switch w := out[0]; {
		case w == "sudo":
			sudo = true
		case sudo && (w == "-u" || w == "-g") && len(out) > 1:
			out = out[1:]
		case w == "env", w == "time", w == "nohup":
			wrapped = true
		case (sudo || wrapped) && strings.HasPrefix(w, "-"), w == "$", assignment.MatchString(w):
		case w == "if", w == "then", w == "do", w == "!", hostPrompt.MatchString(w):
		default:
			break prefix
		}
		out = out[1:]
	}
	// go run of the command's package is the program.
	if len(out) > 2 && out[0] == "go" && out[1] == "run" && isProgram(out[2]) {
		return out[2:]
	}
	return out
}

// oneCommand reads one command: what follows massimo, else a line that
// starts with a command's name or a flag. Where massimo is a word further
// on, it is what another program is given, and the line is not massimo's.
func (r reference) oneCommand(line string) error {
	words := words(line)
	isFlag := func(w string) bool { return len(w) > 1 && w[0] == '-' && (w[1] < '0' || w[1] > '9') && w != "--" }
	name := func(w string) string {
		n, _, _ := strings.Cut(strings.TrimLeft(w, "-"), "=")
		return n
	}
	option := func(w string) (globalOption, bool) {
		for _, o := range r.options {
			if o.name == name(w) || slices.Contains(o.aliases, name(w)) {
				return o, true
			}
		}
		return globalOption{}, false
	}
	isHelpFlag := func(w string) bool { return slices.Contains([]string{"h", "help"}, name(w)) }
	// match is the command the words start with, by its name or an older
	// one, the longest first, and the number of words of it.
	match := func(words []string) (command, int) {
		for n := min(len(words), 3); n > 0; n-- {
			if slices.ContainsFunc(words[1:n], isFlag) {
				continue
			}
			first := words[0]
			if m, ok := commandWords[first]; ok {
				first = m
			}
			name := strings.Join(append([]string{first}, words[1:n]...), " ")
			for _, c := range r.cmds {
				if c.name == name || slices.Contains(c.kept, name) || slices.Contains(c.old, name) {
					return c, n
				}
			}
		}
		return command{}, 0
	}

	switch {
	case len(words) == 0:
		return nil
	case isBinary(words[0]):
		if r.parsed != nil {
			*r.parsed++
		}
		words = words[1:]
		for len(words) > 0 && isFlag(words[0]) && commandWords[words[0]] == "" {
			o, ok := option(words[0])
			if !ok {
				return fmt.Errorf("no option %s before the command", words[0])
			}
			if words = words[1:]; o.value != "" && len(words) > 0 {
				words = words[1:]
			}
		}
		if len(words) == 0 {
			return nil
		}
	case slices.ContainsFunc(words, isProgram), r.programOnly:
		return nil
	case isFlag(words[0]):
		// A flag by itself is one of some command.
		for _, w := range words {
			if !isFlag(w) || isHelpFlag(w) {
				continue
			}
			if _, ok := option(w); ok {
				continue
			}
			known := false
			for _, fs := range r.sets {
				known = known || fs.Lookup(name(w)) != nil
			}
			if !known {
				return fmt.Errorf("no command has the flag %s", w)
			}
		}
		return nil
	default:
		if _, n := match(words); n == 0 {
			return nil
		}
	}

	if strings.HasPrefix(words[0], "<") {
		return nil // a placeholder for any command
	}
	c, n := match(words)
	if n == 0 {
		return fmt.Errorf("no command %s", words[0])
	}
	// A name kept for good is said as the line has it.
	said := c.name
	if typed := strings.Join(words[:n], " "); slices.Contains(c.kept, typed) {
		said = typed
	}
	words = words[n:]
	if len(words) > 0 && !isFlag(words[0]) && c.name != "help" {
		switch {
		case (isGroup(c.name) || c.name == cmdServerBackups) && !strings.HasPrefix(words[0], "<"):
			return fmt.Errorf("massimo %s has no subcommand %s", c.name, words[0])
		// cube takes protocol lines, which have a colon.
		case c.name == cmdCube && !strings.Contains(words[0], ":") && words[0] != "line" && !strings.HasPrefix(words[0], "<"):
			return fmt.Errorf("massimo cube has no subcommand %s", words[0])
		}
	}
	for _, w := range words {
		if !isFlag(w) || isHelpFlag(w) {
			continue
		}
		if fs := r.sets[c.name]; fs == nil || fs.Lookup(name(w)) == nil {
			return fmt.Errorf("massimo %s has no flag %s", said, w)
		}
	}
	return nil
}

// programReference reads the program with no setting in the environment.
func programReference(t *testing.T) (reference, map[string]string) {
	t.Helper()
	cmds := commands()
	sets, usages := recordFlags(t, cmds)
	return reference{cmds: cmds, options: globalOptionList(), sets: sets, cases: dispatchCases(t)}, usages
}

// probeSettings sets every setting docs/admin/configuration.md names to a
// value of its own, and returns the values.
func probeSettings(t *testing.T) []string {
	t.Helper()
	b, err := os.ReadFile(settingsDocs)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, n := range regexp.MustCompile(`MASSIMO_[A-Z0-9_]*(<SN>[A-Z0-9_]*)?`).FindAllString(string(b), -1) {
		names[strings.ReplaceAll(n, "<SN>", "KEQ0000000")] = true
	}
	if len(names) < 30 {
		t.Fatalf("%s names only %d settings", settingsDocs, len(names))
	}
	var values []string
	for _, n := range slices.Sorted(maps.Keys(names)) {
		if !strings.HasSuffix(n, "_") {
			v := "cliprobe-" + strings.ToLower(n)
			t.Setenv(n, v)
			values = append(values, v)
		}
	}
	return values
}

// checkSettings holds the page made with the settings probed to the one
// made without: a default that comes from a setting is declared in the
// table (defaultText), and never shown as its value.
func checkSettings(empty, probed reference, page string, values []string) []string {
	var faults []string
	_, _, headings, _ := splitRegions(page)
	for _, id := range regionIDs(empty) {
		a, b := region(empty, id, headings), region(probed, id, headings)
		for _, v := range values {
			if strings.Contains(a+b, v) {
				faults = append(faults, fmt.Sprintf("the region %q shows a setting's value, %s: declare the flag's defaultText", id, v))
			}
		}
		if a != b && len(faults) == 0 {
			faults = append(faults, fmt.Sprintf("the region %q changes with the settings: declare the flag's defaultText", id))
		}
	}
	return faults
}

// The command line's page is what the program gives, and names nothing
// the program does not have; with -write-cli-docs the generated regions
// are written first.
func TestCommandReference(t *testing.T) {
	clearSettings(t)
	r, usages := programReference(t)
	if *writeCLIDocs {
		faults, err := writePage(r, cliDocs)
		if err != nil {
			t.Fatal(err)
		}
		if len(faults) > 0 {
			t.Fatalf("docs/admin/cli.md is not written:\n%s", strings.Join(faults, "\n"))
		}
	}
	page := readPage(t)
	for _, f := range checkPage(r, page) {
		t.Error("docs/admin/cli.md: " + f)
	}
	// The synopsis of the table is what the command's own usage says.
	for _, c := range r.cmds {
		if !onPage(c) || c.name == "help" {
			continue
		}
		usage := strings.ReplaceAll(usages[c.name], "[-data <dir>] ", "")
		for _, form := range strings.Split(c.synopsis, "\n") {
			want := strings.TrimRight("massimo "+c.name+" "+form, " ")
			if strings.HasPrefix(form, "<command>") {
				want = "massimo " + c.name + " <command>"
			}
			if !strings.Contains(usage, want) {
				t.Errorf("massimo %s -h does not say %q of the table's synopsis:\n%s", c.name, want, usage)
			}
		}
	}
	// Every set of flags is made by newFlagSet, which the page reads.
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if n := strings.Count(string(src), "flag.NewFlagSet("); !strings.HasSuffix(f, "_test.go") && n != 0 && (f != "commands.go" || n != 1) {
			t.Errorf("%s: make a command's flags with newFlagSet", f)
		}
	}

	t.Run("settings", func(t *testing.T) {
		values := probeSettings(t)
		probed, _ := programReference(t)
		for _, f := range checkSettings(r, probed, page, values) {
			t.Error(f)
		}
	})
}

// The check reports each fault planted.
func TestCommandReferenceFaults(t *testing.T) {
	clearSettings(t)
	r, _ := programReference(t)
	page := render(r, readPage(t))
	if faults := checkPage(r, page); len(faults) != 0 {
		t.Fatalf("without a planted fault: %v", faults)
	}
	reports := func(t *testing.T, faults []string, want string) {
		t.Helper()
		if !slices.ContainsFunc(faults, func(f string) bool { return strings.Contains(f, want) }) {
			t.Errorf("not reported, want %q in %q", want, faults)
		}
	}
	replace := func(t *testing.T, old, new string) string {
		t.Helper()
		if !strings.Contains(page, old) {
			t.Fatalf("the page has no %q", old)
		}
		return strings.Replace(page, old, new, 1)
	}

	t.Run("a table changed by hand", func(t *testing.T) {
		reports(t, checkPage(r, replace(t, "| `-json` |", "| `-jsonl` |")), "is not what the program gives")
	})
	t.Run("a marker at fault", func(t *testing.T) {
		begin := func(id string) string { return regionBegin + id + regionNote }
		info := begin(regionCommand + "store info")
		// dev decode's end marker below the paragraph after it, and cube
		// status's above the last row of its table and inside its synopsis.
		at := func(id string) (int, int) {
			i := strings.Index(page, begin(regionCommand+id))
			j := i + strings.Index(page[i:], regionEnd+"\n")
			return i, j
		}
		_, j := at("dev decode")
		after := j + len(regionEnd+"\n\n")
		k := after + strings.Index(page[after:], "\n\n")
		movedDown := page[:j] + page[j+len(regionEnd+"\n"):k+1] + regionEnd + "\n" + page[k+1:]
		movedUp := func(before string) string {
			i, j := at("cube status")
			x := i + strings.Index(page[i:j], before)
			return page[:x] + regionEnd + "\n" + page[x:j] + page[j+len(regionEnd+"\n"):]
		}
		for _, c := range []struct{ name, page, want string }{
			{"a missing begin", replace(t, info+"\n", ""), "an end marker without a begin"},
			{"a missing end", replace(t, regionEnd+"\n", ""), "has no end marker"},
			{"the last end missing", page[:strings.LastIndex(page, regionEnd)] + page[strings.LastIndex(page, regionEnd)+len(regionEnd):], "has no end marker"},
			{"a region missing", replace(t, info+"\n"+region(r, regionCommand+"store info", nil)+"\n"+regionEnd+"\n", ""), `the region "command store info" is missing`},
			{"a duplicate", page + "\n" + info + "\n" + regionEnd + "\n", "a second time"},
			{"a renamed marker", replace(t, info, begin(regionCommand+"store infos")), "is none the program gives"},
			{"an end marker moved down", movedDown, "a marker stands in the wrong place"},
			{"an end marker moved up into a table", movedUp("| `-json` |"), "generated text outside a region"},
			{"an end marker moved up into a synopsis", movedUp("massimo cube status"), "a marker stands in the wrong place"},
			{"a conflict", page + "\n<<<<<<< ours\none\n=======\ntwo\n>>>>>>> theirs\n", "a conflict marker"},
			{"a marker of another form", replace(t, info, regionBegin+regionCommand+"store info -->"), "a begin marker of another form"},
		} {
			t.Run(c.name, func(t *testing.T) {
				reports(t, checkPage(r, c.page), c.want)
				for _, text := range []string{c.page, strings.ReplaceAll(c.page, "\n", "\r\n")} {
					path := filepath.Join(t.TempDir(), "cli.md")
					if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
						t.Fatal(err)
					}
					faults, err := writePage(r, path)
					if err != nil {
						t.Fatal(err)
					}
					reports(t, faults, c.want)
					if got, err := os.ReadFile(path); err != nil || string(got) != text {
						t.Errorf("the page was written: %v", err)
					}
				}
			})
		}
	})
	t.Run("lines that end with CR LF", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "cli.md")
		text := strings.ReplaceAll(page, "\n", "\r\n")
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		if faults, err := writePage(r, path); err != nil || len(faults) != 0 {
			t.Fatal(faults, err)
		}
		if got, err := os.ReadFile(path); err != nil || string(got) != text {
			t.Errorf("a page that is current was written: %v", err)
		}
	})
	t.Run("a heading that does not name its command", func(t *testing.T) {
		reports(t, checkPage(r, replace(t, "### `massimo store info`", "### The store's numbers")), "massimo store info has no heading")
	})
	t.Run("a command without an entry", func(t *testing.T) {
		f := r
		f.cases = maps.Clone(r.cases)
		f.cases["store"] = append(slices.Clone(r.cases["store"]), "shred")
		f.cases[""] = append(slices.Clone(r.cases[""]), "colour")
		reports(t, checkPage(f, page), "massimo store shred is dispatched and has no table entry")
		reports(t, checkPage(f, page), "massimo colour is dispatched")
	})
	t.Run("an entry without a case", func(t *testing.T) {
		f := r
		f.cmds = append(slices.Clone(r.cmds), command{name: "store shred", purpose: "x", acts: actsStore})
		reports(t, checkPage(f, page), "massimo store shred is in the table and has no case")
		reports(t, checkPage(f, page), `the region "command store shred" is missing`)
		f.cmds = append(slices.Clone(r.cmds), command{name: "shred", purpose: "x", acts: actsStore, doc: docServer})
		reports(t, checkPage(f, page), "massimo shred: in no section of the overview")
		reports(t, checkPage(f, page), "massimo shred has no row in the overview")
		reports(t, checkPage(f, page), "massimo shred is in the table and nothing runs it")
	})
	t.Run("an unknown command or flag", func(t *testing.T) {
		for line, want := range map[string]string{
			"massimo frobnicate": "no command frobnicate",
			// A binary named as an argument does not make the line
			// another program's.
			"install -nosuch massimo.failed":                            "has no flag -nosuch",
			"serve -nosuch massimo-linux-arm64":                         "has no flag -nosuch",
			"-nosuch massimo.prev":                                      "no command has the flag -nosuch",
			`install -nosuch "massimo.failed"`:                          "has no flag -nosuch",
			"sudo -u _massimo massimo store shred":                      "no subcommand shred",
			"store shred":                                               "no subcommand shred",
			"massimo cube shred -addr <ip>":                             "massimo cube has no subcommand shred",
			"massimo cube status -nosuch":                               "has no flag -nosuch",
			"massimo -nosuch cube status":                               "no option -nosuch",
			"user add anna -nosuch":                                     "has no flag -nosuch",
			"-nosuch":                                                   "no command has the flag -nosuch",
			"massimo cube backup | massimo frob":                        "no command frob",
			"massimo version && massimo frob":                           "no command frob",
			"massimo version || massimo frob":                           "no command frob",
			"massimo version; massimo frob":                             "no command frob",
			"(massimo frob);":                                           "no command frob",
			"./massimo frob":                                            "no command frob",
			"/usr/bin/massimo frob":                                     "no command frob",
			"massimo.exe frob":                                          "no command frob",
			"$ MASSIMO_DATA=d massimo frob":                             "no command frob",
			"sudo massimo frob":                                         "no command frob",
			`& "C:\Program Files\Massimo\massimo.exe" -env "C:\x" frob`: "no command frob",
			"massimo store restore <file|id> -nosuch":                   "has no flag -nosuch",
			`echo "$(massimo frob)"`:                                    "no command frob",
			`C:\> massimo.exe frob`:                                     "no command frob",
			`PS C:\Users\anna> massimo frob`:                            "no command frob",
			"massimo version & massimo frob":                            "no command frob",
			"env MASSIMO_DATA=d massimo frob":                           "no command frob",
			"time -p massimo frob":                                      "no command frob",
			"nohup massimo frob":                                        "no command frob",
		} {
			for _, planted := range []string{"`" + line + "`", "```bash\n" + line + "\n```", "~~~\n" + line + "\n~~~"} {
				reports(t, checkPage(r, page+"\n"+planted+"\n"), want)
			}
		}
		// An indented block, and a fence in a block quote.
		for _, planted := range []string{"Text.\n\n    massimo frob", "> ```bash\n> massimo frob\n> ```", "> ~~~\n> massimo frob\n> ~~~"} {
			reports(t, checkPage(r, page+"\n"+planted+"\n"), "no command frob")
		}
		// Taken: an older name while the table lists it, and what is
		// another program's or no command at all.
		for _, line := range []string{"massimo status -json", "restore", "massimo cube l:", "massimo -sn <serial> cube send l:",
			"massimo version; massimo help", "massimo version;", "massimo ...", "massimo cube …", `massimo user add anna -display-name "x -y"`,
			"journalctl -u massimo -f", "sudo -u massimo ls", "install -m 755 massimo /usr/local/bin/massimo", "cp massimo massimo.prev",
			"systemctl status massimo",
			"massimo cube status 2>&1", "env", `& "C:\Program Files\Massimo\massimo.exe" version`} {
			for _, planted := range []string{"`" + line + "`", "```\n" + line + "\n```"} {
				if faults := checkPage(r, page+"\n"+planted+"\n"); len(faults) != 0 {
					t.Errorf("%s: %v", line, faults)
				}
			}
		}
	})
	t.Run("a setting's value in a default", func(t *testing.T) {
		f := r
		f.sets = maps.Clone(r.sets)
		fs := flag.NewFlagSet("cube status", flag.ContinueOnError)
		fs.String("addr", "cliprobe-massimo_cube_address", "Cube address")
		f.sets["cube status"] = fs
		f.cmds = slices.Clone(r.cmds)
		i := slices.IndexFunc(f.cmds, func(c command) bool { return c.name == "cube status" })
		f.cmds[i].defaultText = nil
		reports(t, checkSettings(f, f, page, []string{"cliprobe-massimo_cube_address"}), "shows a setting's value")
		// Declared, it is the declared text.
		f.cmds[i].defaultText = map[string]string{"addr": "MASSIMO_CUBE_ADDRESS"}
		if got := checkSettings(f, f, page, []string{"cliprobe-massimo_cube_address"}); len(got) != 0 {
			t.Errorf("declared: %v", got)
		}
	})
}
