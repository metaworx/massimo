// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package env

import (
	"bufio"
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// sources records where each variable came from, by its name's key
// (NameKey): "file" when LoadFile or ReloadFile set it, with its lines
// where the file gives it more than once (pair.source), "environment,
// overrides <file>" when it was already set (the environment wins).
// sourcesMu guards it, since serve re-reads the file while it runs.
var (
	sourcesMu sync.Mutex
	sources   = map[string]string{}
)

// NameKey is the key a variable's name is known by in a read of the
// settings file, in sources and to the program's lists of the settings
// (Known, Removed): on Windows, which takes a name in any case, its
// upper case, so that MASSIMO_X and massimo_x are one name to the read
// as they are one variable there; elsewhere the name (AP
// StartConfiguration, D53-A).
func NameKey(k string) string {
	if runtime.GOOS == "windows" {
		return strings.ToUpper(k)
	}
	return k
}

// fromFile reports whether src, a source of sources, is the file's.
func fromFile(src string) bool { return strings.HasPrefix(src, "file") }

// Source says where a variable's value came from: "file", "file, lines
// 3 and 4: the first wins" for a name the file gives more than once,
// "environment, overrides <file>", or "environment" for one the file did
// not mention.
func Source(name string) string {
	sourcesMu.Lock()
	defer sourcesMu.Unlock()
	if s := sources[NameKey(name)]; s != "" {
		return s
	}
	return "environment"
}

// defaultFile is the env file File returns without MASSIMO_ENV_FILE.
var defaultFile = ".env"

// SetDefaultFile makes path the env file File returns without
// MASSIMO_ENV_FILE, in place of ".env" in the current directory: the
// service's settings file for the service user (cmd/massimo). It is
// not MASSIMO_ENV_FILE itself, which config would show as set by the
// environment and child processes would inherit. Call it at the start,
// before the file is read.
func SetDefaultFile(path string) { defaultFile = path }

// File returns the env file to read: MASSIMO_ENV_FILE, else the default
// file, ".env" in the current directory unless SetDefaultFile named
// another.
func File() string {
	if f := os.Getenv(FileVar); f != "" {
		return f
	}
	return defaultFile
}

// A Note is a line of the settings file that a read set aside, which
// sets nothing: a later line of a name the file gives again, a line
// without a name, a MASSIMO_ENV_FILE line, a known name in another
// case but on Windows, and for ReadFileLenient a line that is not
// KEY=VALUE. Its Text names the lines by their numbers and never quotes
// a value, which may be a secret; it reads after "the settings file: ".
type Note struct {
	// Lines are the numbers of the lines it is about, in the file's
	// order: for a name given more than once every line of it, the
	// first the one that wins.
	Lines []int
	// Name is the variable the lines give, a known name in another case
	// by its upper case, "" for a line without one and for a name that
	// is no variable's (varName), which may be part of a secret wrapped
	// onto a line of its own.
	Name string
	// Text says what the read did with them: "MASSIMO_X is given on
	// lines 3 and 4; the first wins", "lines 3 and 4 give the same name;
	// the first wins" for a name that is no variable's, "line 7 has no
	// name before its =, ignored", "line 2 sets MASSIMO_ENV_FILE,
	// ignored: name the file with -env", "line 5 is not KEY=VALUE: serve
	// refuses the file until it is fixed", "line 6 sets MASSIMO_LISTEN in
	// another case, ignored: names are upper case".
	Text string
}

// pair is the line of a name that wins, the file's first of it, with
// the numbers of every line that gives the name.
type pair struct {
	k, v  string
	lines []int
}

// source is what Source says of a variable the pair set: "file", or
// "file, lines 3 and 4: the first wins".
func (p pair) source() string {
	if len(p.lines) < 2 {
		return "file"
	}
	return "file, lines " + lineList(p.lines) + ": the first wins"
}

// lineList names line numbers as a sentence does: "3", "3 and 4",
// "3, 4 and 7".
func lineList(lines []int) string {
	s := make([]string, len(lines))
	for i, n := range lines {
		s[i] = strconv.Itoa(n)
	}
	if len(s) < 2 {
		return strings.Join(s, "")
	}
	return strings.Join(s[:len(s)-1], ", ") + " and " + s[len(s)-1]
}

// varName reports whether k is a variable's name as settings files write
// one, [A-Z_][A-Z0-9_]*, which a note may quote: anything else before a
// line's = may be part of a secret, a value wrapped onto a line of its
// own (base64 and hex hold lower-case letters), and is named by its
// lines alone.
func varName(k string) bool {
	for i, c := range k {
		if c != '_' && (c < 'A' || c > 'Z') && (i == 0 || c < '0' || c > '9') {
			return false
		}
	}
	return k != ""
}

// headSize is how much of the file readFile looks at before its lines:
// bufio's default buffer.
const headSize = 4096

// ErrUTF16 is the error of a settings file in UTF-16 text, which a start
// refuses: "<file>: UTF-16 text, save it as UTF-8", or "<file>:<n>: …"
// for lines of it after UTF-8 ones (readFile). massimo install refuses
// such a -settings file before it writes anything, as it refuses every
// file ReadFile does not read, a missing one too (internal/install).
var ErrUTF16 = errors.New("UTF-16 text, save it as UTF-8")

// ErrNotKeyValue is the error of a line of the settings file that is
// not KEY=VALUE, which a start refuses: "<file>:<n>: expected
// KEY=VALUE".
var ErrNotKeyValue = errors.New("expected KEY=VALUE")

// FileError is the error of a read of the settings file that was opened
// and whose text the read does not take, or that it could not read on:
// Path is the file, Line the number of the line, 0 for the file as a
// whole, and Err why, which errors.Is finds: ErrNotKeyValue, ErrUTF16,
// bufio.ErrTooLong for a line too long to read, or the system's error
// of the read. The server says the first three by a code (AP
// ErrorCauses, D6-A).
type FileError struct {
	Path string
	Line int
	Err  error
}

// Error is "<file>:<n>: <why>", or "<file>: <why>" for the file as a
// whole. It never quotes the line, which may hold a secret.
func (e *FileError) Error() string {
	if e.Line == 0 {
		return e.Path + ": " + e.Err.Error()
	}
	return e.Path + ":" + strconv.Itoa(e.Line) + ": " + e.Err.Error()
}

// Unwrap is Err.
func (e *FileError) Unwrap() error { return e.Err }

// utf8BOM is the UTF-8 byte order mark, which Windows' editors and
// PowerShell write at the start of a file.
var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

// utf16Text reports whether head, the first bytes of a file, is UTF-16
// text throughout, as PowerShell 5.1's > writes it: a UTF-16 byte order
// mark of either order, or a NUL byte in the first line, which UTF-16
// gives every ASCII character. The line's end counts, as UTF-16LE's
// newline is "\n" and then its NUL. Lines that >> appends in UTF-16 to a
// UTF-8 file are refused by readFile, at the first of them.
func utf16Text(head []byte) bool {
	if bytes.HasPrefix(head, []byte{0xFF, 0xFE}) || bytes.HasPrefix(head, []byte{0xFE, 0xFF}) {
		return true
	}
	if i := bytes.IndexByte(head, '\n'); i >= 0 {
		head = head[:min(i+2, len(head))]
	}
	return bytes.IndexByte(head, 0) >= 0
}

// readFile parses path whole, for LoadFile, ReloadFile, ReadFile and
// ReadFileLenient alike, so that a start, a reload and an install take
// the same lines: the line of each name that wins, in the file's order,
// and the notes of the lines it set aside, in the order of their first
// lines (Note). A missing file is os.ErrNotExist, and every error once
// the file is open is a *FileError. A UTF-8 byte order
// mark at the start is skipped; UTF-16 text is refused as ErrUTF16, a
// file of it (utf16Text) as a line holding a NUL byte, which is named by
// its number. A line that does not parse, or that the read stops at (one
// too long for the scanner, a read error), is named by the file and its
// number, never quoted: it may hold a secret, a value wrapped onto a
// line of its own, and the error is shown at the start and in serve's
// log. A lenient read skips a line that is not KEY=VALUE, with a note,
// where the others stop; the rest it refuses as they do.
//
// The first line of a name wins, an empty one too; its note quotes the
// name as that line writes it, and only where it is a variable's
// (varName). On Windows a name in another case is the same name
// (NameKey), as it is the same variable there; elsewhere a name the
// program knows in upper case alone (Known) is ignored, a Cube's line
// too, as PerCubeValue ignores one in the environment, its note naming
// it in upper case, a known variable's name (D53-A). A line without a
// name is ignored. A MASSIMO_ENV_FILE line is ignored, in any case, as
// Windows takes the name: the file File names stays the one the start
// read, where a reload of another file would take its token as the
// owner's key.
func readFile(path string, lenient bool) ([]pair, []Note, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	r := bufio.NewReader(f)
	head, err := r.Peek(headSize)
	if err != nil && err != io.EOF {
		return nil, nil, &FileError{Path: path, Line: 1, Err: err}
	}
	if utf16Text(head) {
		return nil, nil, &FileError{Path: path, Err: ErrUTF16}
	}
	if bytes.HasPrefix(head, utf8BOM) {
		r.Discard(len(utf8BOM))
	}
	var (
		pairs []pair
		notes []Note
		index = map[string]int{} // a name's pair
	)
	sc := bufio.NewScanner(r)
	n := 1 // the line read, or the one the read stopped at
	for ; sc.Scan(); n++ {
		if bytes.IndexByte(sc.Bytes(), 0) >= 0 {
			return nil, nil, &FileError{Path: path, Line: n, Err: ErrUTF16}
		}
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		k, v, ok := strings.Cut(line, "=")
		switch {
		case !ok && lenient:
			notes = append(notes, Note{Lines: []int{n}, Text: fmt.Sprintf("line %d is not KEY=VALUE: serve refuses the file until it is fixed", n)})
			continue
		case !ok:
			return nil, nil, &FileError{Path: path, Line: n, Err: ErrNotKeyValue}
		}
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		if len(v) >= 2 && (v[0] == '"' && v[len(v)-1] == '"' || v[0] == '\'' && v[len(v)-1] == '\'') {
			v = v[1 : len(v)-1]
		}
		i, again := index[NameKey(k)]
		switch {
		case k == "":
			notes = append(notes, Note{Lines: []int{n}, Text: fmt.Sprintf("line %d has no name before its =, ignored", n)})
		case strings.EqualFold(k, FileVar):
			notes = append(notes, Note{Lines: []int{n}, Name: k, Text: fmt.Sprintf("line %d sets %s, ignored: name the file with -env", n, FileVar)})
		case again:
			pairs[i].lines = append(pairs[i].lines, n)
		case runtime.GOOS != "windows" && !Known(k) && Known(strings.ToUpper(k)):
			notes = append(notes, Note{Lines: []int{n}, Name: strings.ToUpper(k),
				Text: fmt.Sprintf("line %d sets %s in another case, ignored: names are upper case", n, strings.ToUpper(k))})
		default:
			index[NameKey(k)] = len(pairs)
			pairs = append(pairs, pair{k, v, []int{n}})
		}
	}
	if err := sc.Err(); err != nil {
		return nil, nil, &FileError{Path: path, Line: n, Err: err}
	}
	for _, p := range pairs {
		switch {
		case len(p.lines) < 2:
		case varName(p.k):
			notes = append(notes, Note{Lines: p.lines, Name: p.k, Text: fmt.Sprintf("%s is given on lines %s; the first wins", p.k, lineList(p.lines))})
		default: // what is before its = may be a secret's
			notes = append(notes, Note{Lines: p.lines, Text: fmt.Sprintf("lines %s give the same name; the first wins", lineList(p.lines))})
		}
	}
	slices.SortStableFunc(notes, func(a, b Note) int { return cmp.Compare(a.Lines[0], b.Lines[0]) })
	return pairs, notes, nil
}

// ReadFile reads the settings file at path as LoadFile and ReloadFile
// do, and sets nothing: the value of each name by its key (NameKey),
// its first line's, and the notes on the lines the read set aside
// (readFile). A missing file is os.ErrNotExist, UTF-16 text ErrUTF16,
// any other error LoadFile's. It is what serve reads, for a check of
// it: massimo install refuses a -settings file it returns an error for,
// os.ErrNotExist too (internal/install).
func ReadFile(path string) (map[string]string, []Note, error) {
	return values(readFile(path, false))
}

// ReadFileLenient reads the settings file at path as ReadFile does, but
// skips a line that is not KEY=VALUE, where a start stops, with a note:
// "line 3 is not KEY=VALUE: serve refuses the file until it is fixed".
// UTF-16 text is ErrUTF16 still, and a line too long to read, or a read
// error, the error ReadFile returns. massimo install checks the settings
// with it (internal/install), so that it sees what serve sees, and the
// settings of a file it keeps that serve refuses for one line: a
// re-install does not fail on it.
func ReadFileLenient(path string) (map[string]string, []Note, error) {
	return values(readFile(path, true))
}

// values is the value of each name of pairs, for ReadFile and
// ReadFileLenient, by its key (NameKey): on Windows a name in another
// case is found by its upper case, as the start reads it there.
func values(pairs []pair, notes []Note, err error) (map[string]string, []Note, error) {
	if err != nil {
		return nil, nil, err
	}
	vars := make(map[string]string, len(pairs))
	for _, p := range pairs {
		vars[NameKey(p.k)] = p.v
	}
	return vars, notes, nil
}

// LoadFile reads KEY=VALUE lines from path and sets them in the process
// environment unless the variable is already set. It exists so that secrets
// such as the Cube key never have to be typed on a command line, where they
// would end up in the shell history. Blank lines and # comments are
// ignored; an optional "export " prefix and surrounding quotes are stripped.
// The first line of a name wins; the lines it sets aside, a later line
// of a name, a line without a name and a MASSIMO_ENV_FILE line, are
// returned as notes (readFile). A missing file is neither an error nor a
// note.
func LoadFile(path string) ([]Note, error) {
	pairs, notes, err := readFile(path, false)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	sourcesMu.Lock()
	defer sourcesMu.Unlock()
	for _, p := range pairs {
		if os.Getenv(p.k) == "" {
			os.Setenv(p.k, p.v)
			sources[NameKey(p.k)] = p.source()
		} else {
			sources[NameKey(p.k)] = "environment, overrides " + path
		}
	}
	return notes, nil
}

// ReloadFile reads path again while the program runs, as LoadFile
// would at a start: a variable the file set takes its new value, or is
// unset once the file drops it; one the file names now and the process
// environment had not set is set from it; one the environment set before
// the file stays as it is. The file is parsed whole first, so a parse
// error, or a missing file (an editor may be replacing it), changes
// nothing and is returned; a parse error is the one LoadFile returns,
// the line named by its number, never quoted (readFile). It takes the
// lines LoadFile takes, the first of a name, and returns the names whose
// value changed, sorted, each by its key (NameKey), so that a caller
// compares them with the names it knows, on Windows too, and the notes
// LoadFile returns. On Windows a variable keeps the spelling it was set
// with when the file names it in another case: spelling it anew would
// unset it first, and a Getenv between would find it unset (AP
// StartConfiguration, D54-A).
func ReloadFile(path string) (changed []string, notes []Note, err error) {
	pairs, notes, err := readFile(path, false)
	if err != nil {
		return nil, nil, err
	}
	sourcesMu.Lock()
	defer sourcesMu.Unlock()
	named := map[string]bool{} // by NameKey, as sources
	for _, p := range pairs {
		key := NameKey(p.k)
		named[key] = true
		src := sources[key]
		if strings.HasPrefix(src, "environment") || src == "" && os.Getenv(p.k) != "" {
			sources[key] = "environment, overrides " + path
			continue
		}
		if os.Getenv(p.k) != p.v {
			os.Setenv(p.k, p.v)
			changed = append(changed, key)
		}
		sources[key] = p.source()
	}
	for k, src := range sources {
		if fromFile(src) && !named[k] {
			os.Unsetenv(k)
			delete(sources, k)
			changed = append(changed, k)
		}
	}
	sort.Strings(changed)
	return slices.Compact(changed), notes, nil
}
