// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"maps"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/testkit"
)

// fake is an httptest server of a few made-up ranges, answering as the
// range API does: CRLF between the lines, none after the last, and the
// body's MD5 in Content-MD5.
type fake struct {
	t      *testing.T
	ranges map[string]map[string]int // prefix → suffix → count

	mu     sync.Mutex
	asked  map[string]int // requests per prefix
	agents map[string]bool
	// spoil, where set, may answer a request itself; it reports whether
	// it did. try counts a prefix's requests from 1.
	spoil func(w http.ResponseWriter, r *http.Request, prefix string, try int, body []byte) bool
}

func newFake(t *testing.T) *fake {
	return &fake{t: t, ranges: map[string]map[string]int{}, asked: map[string]int{}, agents: map[string]bool{}}
}

// add puts a hash, 40 upper-case hex digits, into its range.
func (f *fake) add(hash string, count int) {
	p, s := hash[:5], hash[5:]
	if f.ranges[p] == nil {
		f.ranges[p] = map[string]int{}
	}
	f.ranges[p][s] = count
}

func (f *fake) body(prefix string) []byte {
	var lines []string
	for s, c := range f.ranges[prefix] {
		lines = append(lines, fmt.Sprintf("%s:%d", s, c))
	}
	slices.Sort(lines)
	return []byte(strings.Join(lines, "\r\n"))
}

func md5Of(b []byte) string {
	s := md5.Sum(b)
	return base64.StdEncoding.EncodeToString(s[:])
}

func (f *fake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	prefix, ok := strings.CutPrefix(r.URL.Path, "/range/")
	f.mu.Lock()
	f.asked[prefix]++
	try := f.asked[prefix]
	f.agents[r.UserAgent()] = true
	f.mu.Unlock()
	if !ok || f.ranges[prefix] == nil {
		http.NotFound(w, r)
		return
	}
	body := f.body(prefix)
	if f.spoil != nil && f.spoil(w, r, prefix, try, body) {
		return
	}
	w.Header().Set("Content-MD5", md5Of(body))
	w.Write(body)
}

// askedFor is how often a range was asked for.
func (f *fake) askedFor(prefix string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.asked[prefix]
}

// userAgents are those the requests named.
func (f *fake) userAgents() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Collect(maps.Keys(f.agents))
}

func (f *fake) requests() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, c := range f.asked {
		n += c
	}
	return n
}

// source serves f and gives the settings that scan it: its ranges, and
// waits short enough for a test.
func (f *fake) source() source {
	srv := httptest.NewServer(f)
	f.t.Cleanup(srv.Close)
	src := source{
		base:       srv.URL + "/range/",
		tries:      4,
		patience:   testkit.Scale(10 * time.Second),
		backoff:    time.Millisecond,
		maxBackoff: 4 * time.Millisecond,
		timeout:    testkit.Scale(10 * time.Second),
		progress:   time.Hour,
	}
	for p := range f.ranges {
		src.ranges = append(src.ranges, p)
	}
	slices.Sort(src.ranges)
	return src
}

func sha1Hex(s string) string {
	h := sha1.Sum([]byte(s))
	return strings.ToUpper(hex.EncodeToString(h[:]))
}

// made is a made-up hash: a prefix and one digit repeated.
func made(prefix, digit string) string { return prefix + strings.Repeat(digit, 35) }

// cuts is what the file should hold: each hash cut to n bytes, sorted.
func cuts(t *testing.T, n int, hashes ...string) []byte {
	t.Helper()
	var parts []string
	for _, h := range hashes {
		b, err := hex.DecodeString(h)
		if err != nil {
			t.Fatal(err)
		}
		parts = append(parts, string(b[:n]))
	}
	slices.Sort(parts)
	return []byte(strings.Join(parts, ""))
}

// scanTo runs the tool against src into a new file and returns the file's
// bytes and what was printed.
func scanTo(t *testing.T, src source, args ...string) ([]byte, string) {
	t.Helper()
	out := filepath.Join(t.TempDir(), "common.bin")
	var stdout, stderr bytes.Buffer
	if err := run(context.Background(), append([]string{"-o", out}, args...), src, &stdout, &stderr); err != nil {
		t.Fatalf("run: %v\n%s", err, stderr.String())
	}
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	return b, stdout.String()
}

// scanFails runs the tool and expects an error, and no file written: the
// one that stood there stays, and nothing is left beside it.
func scanFails(t *testing.T, ctx context.Context, src source, args ...string) error {
	t.Helper()
	dir := t.TempDir()
	out := filepath.Join(dir, "common.bin")
	if err := os.WriteFile(out, []byte("before"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout bytes.Buffer
	err := run(ctx, append([]string{"-o", out}, args...), src, &stdout, io.Discard)
	if err == nil {
		t.Fatalf("run succeeded:\n%s", stdout.String())
	}
	if b, _ := os.ReadFile(out); string(b) != "before" {
		t.Errorf("the output file was changed: %q", b)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Errorf("files left behind: %v", entries)
	}
	return err
}

func wantLines(t *testing.T, printed string, lines ...string) {
	t.Helper()
	have := map[string]bool{}
	for _, l := range strings.Split(printed, "\n") {
		have[strings.Join(strings.Fields(l), " ")] = true
	}
	for _, l := range lines {
		if !have[l] {
			t.Errorf("not printed: %q in\n%s", l, printed)
		}
	}
}

// The top N are taken across the ranges, cut and written in the hashes'
// order, whatever their counts' order.
func TestTopAcrossRanges(t *testing.T) {
	f := newFake(t)
	f.add(made("00000", "1"), 5)
	f.add(made("00000", "2"), 900)
	f.add(made("00001", "3"), 70)
	f.add(made("00001", "4"), 1)
	f.add(made("ABCDE", "5"), 1000)
	f.add(made("ABCDE", "6"), 6)
	f.add(made("FFFFF", "7"), 80)
	before := time.Now().UTC()
	got, printed := scanTo(t, f.source(), "-n", "4", "-workers", "3")
	date, _, _ := strings.Cut(strings.TrimPrefix(printed, "date: "), "\n")
	testkit.DayBetween(t, "the date printed", date, before, time.Now())
	want := cuts(t, 5, made("00000", "2"), made("00001", "3"), made("ABCDE", "5"), made("FFFFF", "7"))
	if !bytes.Equal(got, want) {
		t.Errorf("file %x, want %x", got, want)
	}
	wantLines(t, printed,
		"ranges read: 4",
		"entries seen: 7",
		"entries written: 4, of 5 bytes each",
		"count of the N-th (N = 4): 70",
		fmt.Sprintf("file's SHA-256: %x", sha256.Sum256(want)),
	)
	if strings.Contains(printed, "short list") {
		t.Errorf("a short list is spoken of without one:\n%s", printed)
	}
	if got := f.userAgents(); !slices.Equal(got, []string{"pwnedtop"}) {
		t.Errorf("User-Agent %q, want pwnedtop alone", got)
	}
}

// Ties at the N-th count are broken by the hashes' order, however the
// ranges arrive.
func TestTies(t *testing.T) {
	f := newFake(t)
	f.add(made("00000", "9"), 100)
	for _, p := range []string{"00001", "00002", "00003", "00004"} {
		f.add(made(p, "B"), 7)
		f.add(made(p, "A"), 7)
	}
	got, printed := scanTo(t, f.source(), "-n", "4")
	want := cuts(t, 5, made("00000", "9"), made("00001", "A"), made("00001", "B"), made("00002", "A"))
	if !bytes.Equal(got, want) {
		t.Errorf("file %x, want %x", got, want)
	}
	wantLines(t, printed, "count of the N-th (N = 4): 7")
}

// Of far more entries than the heap holds, with many of the same count
// where it is cut, the file is what sorting all of them gives.
func TestFarMoreThanHeld(t *testing.T) {
	const n = 50 // the heap holds 150
	f := newFake(t)
	r := rand.New(rand.NewPCG(1, 2))
	type line struct {
		hash  string
		count int
	}
	var all []line
	for i := range 3000 {
		l := line{fmt.Sprintf("%05X", i%40) + sha1Hex(fmt.Sprint(i))[:35], 1 + r.IntN(6)}
		f.add(l.hash, l.count)
		all = append(all, l)
	}
	slices.SortFunc(all, func(a, b line) int {
		if a.count != b.count {
			return b.count - a.count
		}
		return strings.Compare(a.hash, b.hash)
	})
	if all[n-1].count != all[n+100].count {
		t.Fatal("no tie where the heap is cut")
	}
	var top []string
	for _, l := range all[:n] {
		top = append(top, l.hash)
	}
	got, printed := scanTo(t, f.source(), "-n", fmt.Sprint(n), "-workers", "8")
	if want := cuts(t, 5, top...); !bytes.Equal(got, want) {
		t.Errorf("file %x, want %x", got, want)
	}
	wantLines(t, printed, "entries seen: 3000", fmt.Sprintf("count of the N-th (N = %d): %d", n, all[n-1].count))
}

// The heap keeps the commonest, in whatever order the entries come.
func TestTopListAnyOrder(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	var all []entry
	for i := range 500 {
		all = append(all, entry{hash: sha1.Sum([]byte(fmt.Sprint(i))), count: uint64(1 + r.IntN(5))})
	}
	sorted := slices.Clone(all)
	slices.SortFunc(sorted, rank)
	for _, size := range []int{1, 2, 10, 99, 500, 600} {
		for range 20 {
			r.Shuffle(len(all), func(i, j int) { all[i], all[j] = all[j], all[i] })
			top := newTopList(size)
			for _, e := range all {
				top.add(e)
			}
			got := slices.Clone(top.entries)
			slices.SortFunc(got, rank)
			if want := sorted[:min(size, len(sorted))]; !slices.Equal(got, want) {
				t.Fatalf("a heap of %d holds %d entries that are not the commonest", size, len(got))
			}
		}
	}
}

// -bytes sets the cut; two hashes that are one when cut are written once,
// and the next one takes the free place.
func TestCut(t *testing.T) {
	f := newFake(t)
	a, b := "00000AAA"+strings.Repeat("1", 32), "00000AAA"+strings.Repeat("2", 32)
	f.add(a, 50)
	f.add(b, 40)
	f.add(made("00001", "3"), 30)
	f.add(made("00001", "4"), 20)
	got, printed := scanTo(t, f.source(), "-n", "2", "-bytes", "4")
	if want := cuts(t, 4, a, made("00001", "3")); !bytes.Equal(got, want) {
		t.Errorf("file %x, want %x", got, want)
	}
	wantLines(t, printed, "entries written: 2, of 4 bytes each", "count of the N-th (N = 2): 30")
}

// A scan that holds fewer than N entries writes nothing.
func TestTooFew(t *testing.T) {
	f := newFake(t)
	f.add(made("00000", "1"), 5)
	err := scanFails(t, context.Background(), f.source(), "-n", "2")
	if !strings.Contains(err.Error(), "1 of the 2") {
		t.Errorf("error %v", err)
	}
}

// The short list's lines of fewer than 8 code points are left out, as
// written and lower-cased; its longer lines are not. Its lines may end in
// CRLF, be no UTF-8, or be very long.
func TestShortList(t *testing.T) {
	long := strings.Repeat("x", 3<<20)
	lines := []string{
		"123456",
		"Dragon",         // as written and as "dragon"
		"seven77",        // 7 code points
		"ééééééé",        // 7 code points, 14 bytes
		"p\xe4ss",        // not UTF-8
		"password",       // 8: stays
		"éééééééé",       // 8: stays
		"\xff\xfe345678", // 8, two of them not UTF-8: stays
		long,             // stays
		"",               // empty: no password
		"abc123",         // after the long line, still read
	}
	list := filepath.Join(t.TempDir(), "list.txt")
	content := []byte(strings.Join(lines, "\r\n") + "\r\nlast") // no line end after the last
	if err := os.WriteFile(list, content, 0o644); err != nil {
		t.Fatal(err)
	}
	out := []string{"123456", "Dragon", "dragon", "seven77", "ééééééé", "p\xe4ss", "abc123", "last"}
	stay := []string{"password", "éééééééé", "\xff\xfe345678", long, "DRAGON", "123456\r"}
	f := newFake(t)
	for _, p := range out {
		f.add(sha1Hex(p), 1000)
	}
	var kept []string
	for _, p := range stay {
		f.add(sha1Hex(p), 10)
		kept = append(kept, sha1Hex(p))
	}
	got, printed := scanTo(t, f.source(), "-n", fmt.Sprint(len(stay)), "-short-list", list)
	if want := cuts(t, 5, kept...); !bytes.Equal(got, want) {
		t.Errorf("file %x, want %x", got, want)
	}
	wantLines(t, printed,
		fmt.Sprintf("short list's SHA-256: %x", sha256.Sum256(content)),
		"short list's lines: 12",
		"of them short: 7",
		"entries left out: 8",
	)
}

// A short list that cannot be read, or holds no short line, stops the run
// before a range is asked for.
func TestShortListRefused(t *testing.T) {
	dir := t.TempDir()
	onlyLong := filepath.Join(dir, "long.txt")
	empty := filepath.Join(dir, "empty.txt")
	os.WriteFile(onlyLong, []byte("password\nlongenough\n"), 0o644)
	blanks := filepath.Join(dir, "blanks.txt")
	os.WriteFile(blanks, []byte("password\n\n\r\nlongenough\n\n"), 0o644)
	os.WriteFile(empty, nil, 0o644)
	for name, path := range map[string]string{
		"missing":       filepath.Join(dir, "none.txt"),
		"a directory":   dir,
		"no short line": onlyLong,
		"blank lines":   blanks,
		"empty":         empty,
	} {
		t.Run(name, func(t *testing.T) {
			f := newFake(t)
			f.add(made("00000", "1"), 5)
			err := scanFails(t, context.Background(), f.source(), "-n", "1", "-short-list", path)
			if !strings.Contains(err.Error(), "short list") {
				t.Errorf("error %v", err)
			}
			if n := f.requests(); n != 0 {
				t.Errorf("%d requests before the list was refused", n)
			}
		})
	}
}

// An answer that is not as it should be is asked for again.
func TestTriedAgain(t *testing.T) {
	for name, spoil := range map[string]func(w http.ResponseWriter, r *http.Request, body []byte){
		"another MD5": func(w http.ResponseWriter, r *http.Request, body []byte) {
			w.Header().Set("Content-MD5", md5Of([]byte("other")))
			w.Write(body)
		},
		"no MD5": func(w http.ResponseWriter, r *http.Request, body []byte) { w.Write(body) },
		"status 503": func(w http.ResponseWriter, r *http.Request, body []byte) {
			w.Header().Set("Content-MD5", md5Of(body))
			w.WriteHeader(http.StatusServiceUnavailable)
			w.Write(body)
		},
		"cut off": func(w http.ResponseWriter, r *http.Request, body []byte) {
			w.Header().Set("Content-MD5", md5Of(body))
			w.Header().Set("Content-Length", fmt.Sprint(len(body)))
			w.Write(body[:len(body)/2])
		},
		"not the lines": func(w http.ResponseWriter, r *http.Request, body []byte) {
			page := []byte("<html>busy</html>")
			w.Header().Set("Content-MD5", md5Of(page))
			w.Write(page)
		},
		"no line": func(w http.ResponseWriter, r *http.Request, body []byte) {
			w.Header().Set("Content-MD5", md5Of(nil))
		},
		"no answer in time": func(w http.ResponseWriter, r *http.Request, body []byte) {
			<-r.Context().Done()
		},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFake(t)
			f.add(made("00000", "1"), 5)
			f.add(made("00001", "2"), 9)
			f.spoil = func(w http.ResponseWriter, r *http.Request, prefix string, try int, body []byte) bool {
				if prefix != "00001" || try > 2 {
					return false
				}
				spoil(w, r, body)
				return true
			}
			src := f.source()
			if name == "no answer in time" {
				// The two spoiled tries wait it out; it is also the time
				// the good answers have, so it takes the scale.
				src.timeout = testkit.Scale(time.Second)
			}
			got, printed := scanTo(t, src, "-n", "2")
			if want := cuts(t, 5, made("00000", "1"), made("00001", "2")); !bytes.Equal(got, want) {
				t.Errorf("file %x, want %x", got, want)
			}
			if n := f.askedFor("00001"); n != 3 {
				t.Errorf("range 00001 asked %d times, want 3", n)
			}
			wantLines(t, printed, "entries seen: 2")
		})
	}
}

// A range that fails at every try stops the run with its name.
func TestFailsAtEveryTry(t *testing.T) {
	f := newFake(t)
	for i := range 50 {
		f.add(made(fmt.Sprintf("%05X", i), "1"), 5)
	}
	f.spoil = func(w http.ResponseWriter, r *http.Request, prefix string, try int, body []byte) bool {
		if prefix != "00007" {
			return false
		}
		w.Header().Set("Content-MD5", md5Of([]byte("other")))
		w.Write(body)
		return true
	}
	// One worker takes the ranges in their order, so what is asked for is
	// known: a second one could read all the others meanwhile.
	err := scanFails(t, context.Background(), f.source(), "-n", "1", "-workers", "1")
	if !strings.Contains(err.Error(), "range 00007") || !strings.Contains(err.Error(), "Content-MD5") {
		t.Errorf("error %v, want the range and the cause", err)
	}
	if n := f.askedFor("00007"); n != 4 {
		t.Errorf("range 00007 asked %d times, want 4", n)
	}
	if n := f.requests(); n != 11 {
		t.Errorf("%d requests, want 7 good ranges and 4 tries: the run went on after the failure", n)
	}
}

// scanning runs the tool in the background, its progress to stderr, and
// gives the watch of its end: the error it returned. The run ends with the
// test at the latest.
func scanning(t *testing.T, src source, stderr io.Writer, args ...string) *testkit.Watch[error] {
	t.Helper()
	args = append([]string{"-o", filepath.Join(t.TempDir(), "common.bin")}, args...)
	ctx := t.Context()
	end := make(chan error, 1)
	go func() { end <- run(ctx, args, src, io.Discard, stderr) }()
	return testkit.ChanWatch(t, end, nil)
}

// The range that stops the run also stops what the other workers have under
// way.
func TestFailureStopsTheOthers(t *testing.T) {
	f := newFake(t)
	f.add(made("00000", "1"), 5)
	f.add(made("00001", "2"), 5)
	var failing testkit.Gate
	f.spoil = func(w http.ResponseWriter, r *http.Request, prefix string, try int, body []byte) bool {
		if prefix == "00000" {
			// Never answered: it ends only when the tool gives it up.
			<-r.Context().Done()
			return true
		}
		failing.Pass()
		w.WriteHeader(http.StatusNotFound)
		return true
	}
	src := f.source()
	src.timeout = testkit.Scale(time.Minute) // far beyond the wait for the end
	release := failing.Hold()
	t.Cleanup(release)
	end := scanning(t, src, io.Discard, "-n", "1", "-workers", "2")
	// 00001 fails only once both are under way.
	failing.Held(t, "range 00001's request")
	testkit.Eventually(t, "range 00000's request", func() bool { return f.askedFor("00000") == 1 })
	release()
	err, _ := end.Await(t, 0, "the run's end, the request under way given up", nil)
	if err == nil || !strings.Contains(err.Error(), "range 00001") {
		t.Errorf("error %v, want range 00001's", err)
	}
	if n := f.askedFor("00000"); n != 1 {
		t.Errorf("range 00000 asked %d times, want 1", n)
	}
}

// A failure that passes, as a network's or a busy server's, is waited out
// far beyond the tries a wrong answer gets.
func TestOutageOutlasted(t *testing.T) {
	for name, spoil := range map[string]func(w http.ResponseWriter){
		"status 503": func(w http.ResponseWriter) { w.WriteHeader(http.StatusServiceUnavailable) },
		"status 429": func(w http.ResponseWriter) { w.WriteHeader(http.StatusTooManyRequests) },
		"connection dropped": func(w http.ResponseWriter) {
			panic(http.ErrAbortHandler)
		},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFake(t)
			f.add(made("00000", "1"), 5)
			f.spoil = func(w http.ResponseWriter, r *http.Request, prefix string, try int, body []byte) bool {
				if try > 12 {
					return false
				}
				spoil(w)
				return true
			}
			got, _ := scanTo(t, f.source(), "-n", "1")
			if want := cuts(t, 5, made("00000", "1")); !bytes.Equal(got, want) {
				t.Errorf("file %x, want %x", got, want)
			}
		})
	}
}

// One that does not pass stops the run when the patience is at its end.
func TestOutageTooLong(t *testing.T) {
	busy := newFake(t)
	busy.add(made("00000", "1"), 5)
	busy.spoil = func(w http.ResponseWriter, r *http.Request, prefix string, try int, body []byte) bool {
		w.WriteHeader(http.StatusServiceUnavailable)
		return true
	}
	gone := httptest.NewServer(http.NotFoundHandler())
	gone.Close()
	refused := busy.source()
	refused.base = gone.URL + "/range/"
	for name, src := range map[string]source{"status 503": busy.source(), "connection refused": refused} {
		t.Run(name, func(t *testing.T) {
			src.patience = 100 * time.Millisecond
			start := time.Now()
			err := scanFails(t, context.Background(), src, "-n", "1")
			if !strings.Contains(err.Error(), "range 00000: still failing after") {
				t.Errorf("error %v", err)
			}
			if d := time.Since(start); d < src.patience {
				t.Errorf("gave up after %s", d)
			}
		})
	}
}

// Where the file cannot be written after the scan, the list is saved in the
// temporary directory, which the error names.
func TestSavedAside(t *testing.T) {
	out := filepath.Join(t.TempDir(), "common.bin")
	spare := t.TempDir()
	t.Setenv("TMPDIR", spare)
	t.Setenv("TMP", spare) // Windows
	f := newFake(t)
	f.add(made("00000", "1"), 5)
	f.spoil = func(w http.ResponseWriter, r *http.Request, prefix string, try int, body []byte) bool {
		// A directory takes the file's name while the scan runs.
		os.Mkdir(out, 0o755)
		return false
	}
	var stdout bytes.Buffer
	err := run(context.Background(), []string{"-o", out, "-n", "1"}, f.source(), &stdout, io.Discard)
	if err == nil {
		t.Fatal("run succeeded")
	}
	saved, _ := filepath.Glob(filepath.Join(spare, "pwnedtop-*.bin"))
	if len(saved) != 1 {
		t.Fatalf("saved %q; error %v", saved, err)
	}
	if !strings.Contains(err.Error(), saved[0]) {
		t.Errorf("error %v does not name %s", err, saved[0])
	}
	want := cuts(t, 5, made("00000", "1"))
	if b, _ := os.ReadFile(saved[0]); !bytes.Equal(b, want) {
		t.Errorf("saved %x, want %x", b, want)
	}
	wantLines(t, stdout.String(), "file: "+saved[0], fmt.Sprintf("file's SHA-256: %x", sha256.Sum256(want)))
}

// The API sends the ranges gzipped where asked to, with the MD5 of the
// bytes before.
func TestGzip(t *testing.T) {
	f := newFake(t)
	f.add(made("00000", "1"), 5)
	gzipped := false
	f.spoil = func(w http.ResponseWriter, r *http.Request, prefix string, try int, body []byte) bool {
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			return false
		}
		gzipped = true
		w.Header().Set("Content-MD5", md5Of(body))
		w.Header().Set("Content-Encoding", "gzip")
		z := gzip.NewWriter(w)
		z.Write(body)
		z.Close()
		return true
	}
	got, _ := scanTo(t, f.source(), "-n", "1")
	if !gzipped {
		t.Error("gzip was not asked for")
	}
	if want := cuts(t, 5, made("00000", "1")); !bytes.Equal(got, want) {
		t.Errorf("file %x, want %x", got, want)
	}
}

// A run that is interrupted, as by Ctrl-C, stops and writes nothing.
func TestInterrupted(t *testing.T) {
	f := newFake(t)
	f.add(made("00000", "1"), 5)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	f.spoil = func(w http.ResponseWriter, r *http.Request, prefix string, try int, body []byte) bool {
		cancel()
		<-r.Context().Done()
		return true
	}
	if err := scanFails(t, ctx, f.source(), "-n", "1"); !errors.Is(err, context.Canceled) {
		t.Errorf("error %v, want context.Canceled", err)
	}
}

// Progress is printed while the scan runs, on stderr.
func TestProgress(t *testing.T) {
	f := newFake(t)
	f.add(made("00000", "1"), 5)
	var answer testkit.Gate
	f.spoil = func(w http.ResponseWriter, r *http.Request, prefix string, try int, body []byte) bool {
		answer.Pass()
		return false
	}
	src := f.source()
	src.timeout = testkit.Scale(time.Minute) // the answer is held meanwhile
	src.progress = 5 * time.Millisecond
	release := answer.Hold()
	t.Cleanup(release)
	lines := testkit.NewWatch[testkit.Record](nil)
	r, stderr := io.Pipe()
	t.Cleanup(func() { stderr.Close() })
	go testkit.ReadLog(lines, r)
	end := scanning(t, src, stderr, "-n", "1")
	// The range is answered only once the progress has been printed.
	lines.Await(t, 0, "the progress", testkit.Contains("0 of 1 ranges"))
	release()
	if err, _ := end.Await(t, 0, "the run's end", nil); err != nil {
		t.Fatal(err)
	}
}

// What the flags cannot mean is refused before a range is asked for.
func TestFlagsRefused(t *testing.T) {
	dir := t.TempDir()
	ok := filepath.Join(dir, "common.bin")
	for name, args := range map[string][]string{
		"no -o":                     {},
		"-n 0":                      {"-o", ok, "-n", "0"},
		"-n huge":                   {"-o", ok, "-n", "2000000000"},
		"-bytes 0":                  {"-o", ok, "-bytes", "0"},
		"-bytes 3":                  {"-o", ok, "-bytes", "3"},
		"-bytes 21":                 {"-o", ok, "-bytes", "21"},
		"-workers 0":                {"-o", ok, "-workers", "0"},
		"an argument":               {"-o", ok, "more"},
		"-o in a missing directory": {"-o", filepath.Join(dir, "none", "common.bin")},
		"-o a directory":            {"-o", dir},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFake(t)
			f.add(made("00000", "1"), 5)
			if err := run(context.Background(), args, f.source(), io.Discard, io.Discard); err == nil {
				t.Error("run succeeded")
			}
			if n := f.requests(); n != 0 {
				t.Errorf("%d requests", n)
			}
		})
	}
}

// The real run reads all 16^5 ranges.
func TestRealSource(t *testing.T) {
	src := pwnedPasswords()
	if src.base != "https://api.pwnedpasswords.com/range/" {
		t.Errorf("base %q", src.base)
	}
	if src.patience != 30*time.Minute || src.maxBackoff != time.Minute {
		t.Errorf("patience %s, longest wait %s", src.patience, src.maxBackoff)
	}
	if n := src.count(); n != 1048576 {
		t.Errorf("%d ranges", n)
	}
	for i, want := range map[int]string{0: "00000", 1: "00001", 375462: "5BAA6", 1048575: "FFFFF"} {
		if got := src.name(i); got != want {
			t.Errorf("range %d is %q, want %q", i, got, want)
		}
	}
}
