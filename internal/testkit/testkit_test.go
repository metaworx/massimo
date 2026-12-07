// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package testkit

import (
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// recorder is a test that records its failure instead of failing: its
// Fatalf ends the goroutine it runs in, as the real one does.
type recorder struct {
	testing.TB
	failed string
}

func (r *recorder) Helper() {}

func (r *recorder) Fatalf(format string, args ...any) {
	r.failed = fmt.Sprintf(format, args...)
	runtime.Goexit()
}

// run calls f with a recorder in a goroutine of its own and returns the
// failure f met, if any.
func run(t *testing.T, f func(tb testing.TB)) string {
	t.Helper()
	r := &recorder{TB: t}
	done := make(chan struct{})
	go func() {
		defer close(done)
		f(r)
	}()
	<-done
	return r.failed
}

// after returns a condition that holds from the n-th check on.
func after(n int) func() bool {
	var calls atomic.Int64
	return func() bool { return calls.Add(1) >= int64(n) }
}

// The scale is 1 without a value, the number given otherwise, and
// nothing that is not a positive number.
func TestParseScale(t *testing.T) {
	for _, c := range []struct {
		v    string
		want float64
	}{{"", 1}, {"1", 1}, {"2", 2}, {"4", 4}, {"0.5", 0.5}, {"1.5", 1.5}} {
		if got, err := parseScale(c.v); err != nil || got != c.want {
			t.Errorf("%q: %v, %v; want %v", c.v, got, err, c.want)
		}
	}
	for _, v := range []string{"0", "-1", "two", "NaN", "Inf", "+Inf", " 2"} {
		if got, err := parseScale(v); err == nil {
			t.Errorf("%q: %v and no error", v, got)
		}
	}
}

// Scale multiplies by the scale this run was given, or by the one the
// host's load gave where none was.
func TestScale(t *testing.T) {
	s := scale()
	if v := os.Getenv(ScaleVar); v != "" {
		want, err := strconv.ParseFloat(v, 64)
		if err != nil {
			t.Fatal(err)
		}
		if s.f != want {
			t.Errorf("the scale %v with %s=%q", s.f, ScaleVar, v)
		}
	} else if s.f < 1 || s.f > maxLoadScale {
		t.Errorf("the load's scale %v, want 1 to %d", s.f, maxLoadScale)
	}
	if got := Scale(time.Second); got != time.Duration(s.f*float64(time.Second)) {
		t.Errorf("Scale(1s) = %v at %s", got, s.said)
	}
}

// A value of ScaleVar wins, and the load is not read then; without one
// the scale is the host's load per core where that is above 1, to the
// hundredth and at most maxLoadScale, and 1 where no load was read. Each
// says where it came from.
func TestRunScale(t *testing.T) {
	load := func(avg float64, cpus int, ok bool) func() (float64, int, bool) {
		return func() (float64, int, bool) { return avg, cpus, ok }
	}
	unread := func() (float64, int, bool) {
		t.Error("the load read with a scale given")
		return 0, 0, false
	}
	for i, c := range []struct {
		v    string
		load func() (float64, int, bool)
		want float64
		said string
	}{
		{"2", unread, 2, "scale 2 from MASSIMO_TEST_SCALE"},
		{"1", unread, 1, "scale 1 from MASSIMO_TEST_SCALE"},
		{"0.5", unread, 0.5, "scale 0.5 from MASSIMO_TEST_SCALE"},
		{"", load(28, 16, true), 1.75, "scale 1.75 from the host's load per core"},
		{"", load(30, 16, true), 1.88, "scale 1.88 from the host's load per core"},
		{"", load(16, 16, true), 1, "scale 1: MASSIMO_TEST_SCALE unset, the host's load per core 1.00"},
		{"", load(5.82, 16, true), 1, "scale 1: MASSIMO_TEST_SCALE unset, the host's load per core 0.36"},
		{"", load(32, 4, true), 8, "scale 8 from the host's load per core, 8.00, at its ceiling"},
		{"", load(200, 16, true), 8, "scale 8 from the host's load per core, 12.50, at its ceiling"},
		{"", load(0, 0, false), 1, "scale 1: MASSIMO_TEST_SCALE unset, the host's load not read"},
		{"", load(30, 0, true), 1, "scale 1: MASSIMO_TEST_SCALE unset, the host's load not read"},
	} {
		s, err := runScale(c.v, c.load)
		if err != nil || s.f != c.want || s.said != c.said {
			t.Errorf("case %d, %q: %v %q, %v; want %v %q", i, c.v, s.f, s.said, err, c.want, c.said)
		}
	}
	if s, err := runScale("0", unread); err == nil {
		t.Errorf("a scale of 0: %+v and no error", s)
	}
}

// The one-minute load average is the first field of /proc/loadavg.
func TestParseLoad(t *testing.T) {
	if avg, ok := parseLoad("27.93 21.04 12.67 9/2059 1097144\n"); !ok || avg != 27.93 {
		t.Errorf("a load of 27.93: %v, %v", avg, ok)
	}
	for _, s := range []string{"", "\n", "x 1 2", "-1 2 3", "NaN 1 2", "Inf 1 2"} {
		if avg, ok := parseLoad(s); ok {
			t.Errorf("%q: %v", s, avg)
		}
	}
}

// The host's load and its CPUs are read on Linux, where the file is
// there to read; elsewhere, nothing is.
func TestHostLoad(t *testing.T) {
	avg, cpus, ok := hostLoad()
	_, err := os.ReadFile(loadavg)
	if want := runtime.GOOS == "linux" && err == nil; ok != want {
		t.Fatalf("read %v, want %v (%s: %v)", ok, want, runtime.GOOS, err)
	}
	if ok && (avg < 0 || cpus != runtime.NumCPU()) {
		t.Errorf("a load of %v on %d CPUs, the runtime counting %d", avg, cpus, runtime.NumCPU())
	}
}

// A wait's failure begins with how long it waited, the scale it used and
// where that came from.
func TestTimedOut(t *testing.T) {
	s := scale()
	if got, want := TimedOut(10*time.Second), "timed out after 10s ("+s.said+")"; got != want {
		t.Errorf("%q, want %q", got, want)
	}
	if !strings.HasPrefix(s.said, "scale "+formatScale(s.f)) {
		t.Errorf("the scale said %q, not its value %v", s.said, s.f)
	}
}

// Eventually returns once the condition holds, and fails with what it
// waited for and how long where it does not.
func TestEventually(t *testing.T) {
	if f := run(t, func(tb testing.TB) { Eventually(tb, "the third check", after(3), Every(time.Millisecond)) }); f != "" {
		t.Errorf("a condition that comes to hold: %q", f)
	}
	f := run(t, func(tb testing.TB) {
		Eventually(tb, "nothing", func() bool { return false }, For(20*time.Millisecond), Every(time.Millisecond))
	})
	if want := fmt.Sprintf("%s waiting for nothing", TimedOut(Scale(20*time.Millisecond))); f != want {
		t.Errorf("a condition that never holds: %q, want %q", f, want)
	}
}

// Eventually checks the condition once more after its time is up, so
// that a condition met during the last tick counts.
func TestEventuallyChecksAtTheEnd(t *testing.T) {
	start := time.Now()
	d := Scale(30 * time.Millisecond)
	f := run(t, func(tb testing.TB) {
		Eventually(tb, "the end", func() bool { return time.Since(start) >= d }, For(30*time.Millisecond), Every(time.Hour))
	})
	if f != "" {
		t.Errorf("met during the last tick: %q", f)
	}
}

// Within says whether the condition held in time, and fails nothing.
func TestWithin(t *testing.T) {
	if !Within(time.Second, after(2)) {
		t.Error("a condition that comes to hold")
	}
	if Within(20*time.Millisecond, func() bool { return false }) {
		t.Error("a condition that never holds")
	}
}

// Never passes where the condition stays false until the end, and fails
// where it holds first, where it holds at the end, or where the end does
// not come.
func TestNever(t *testing.T) {
	if f := run(t, func(tb testing.TB) {
		Never(tb, "a second line", func() bool { return false }, after(3), Every(time.Millisecond))
	}); f != "" {
		t.Errorf("nothing before the end: %q", f)
	}
	if f := run(t, func(tb testing.TB) {
		Never(tb, "a second line", after(2), after(5), Every(time.Millisecond))
	}); f != "came, and was not to: a second line" {
		t.Errorf("the thing before the end: %q", f)
	}
	// cond false at the first check, true at the second: the one after the end held
	var checks atomic.Int64
	if f := run(t, func(tb testing.TB) {
		Never(tb, "a second line", func() bool { return checks.Add(1) >= 2 }, func() bool { return true })
	}); f != "came, and was not to: a second line" {
		t.Errorf("the thing as the end comes: %q", f)
	}
	f := run(t, func(tb testing.TB) {
		Never(tb, "a second line", func() bool { return false }, func() bool { return false }, For(20*time.Millisecond), Every(time.Millisecond))
	})
	if want := fmt.Sprintf("%s waiting for the end of the check for a second line", TimedOut(Scale(20*time.Millisecond))); f != want {
		t.Errorf("no end: %q, want %q", f, want)
	}
}

// testOnly are the import paths of the packages only tests import, each
// with the packages under it: the kit, and the fake push receiver. They
// are the Go packages GUIDELINES/config.ini takes out of project.shipped.
var testOnly = []string{
	"go.metaworx.ch/massimo/internal/testkit",
	"go.metaworx.ch/massimo/internal/push/pushtest",
}

// The kit and the fake push receiver are test code: no file of the
// module but a test, or one of such a package's own, imports one of them
// or a package under it, so that nothing shipped waits as a test does
// or links the test's push service, and the shipped paths may leave them
// out.
func TestOnlyTestsImportTheKit(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("no module root at %s: %v", root, err)
	}
	mod, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	module := modulePath(mod)
	// A test-only package's own files may import it, and each other.
	var own []string
	for _, p := range testOnly {
		rel, ok := strings.CutPrefix(p, module+"/")
		if !ok {
			t.Fatalf("%s is not a package of the module %s", p, module)
		}
		dir := filepath.Join(root, filepath.FromSlash(rel))
		if _, err := os.Stat(dir); err != nil {
			t.Fatalf("no package %s at %s: %v", p, dir, err)
		}
		own = append(own, dir+string(filepath.Separator))
	}
	seen := 0
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			// As the go tool: no directory whose name starts with . or _,
			// no testdata (other worktrees live under .claude), and not
			// the guidelines, which hold no Go of the module.
			name := d.Name()
			if path != root && (strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") || name == "testdata" || name == "node_modules" || name == "GUIDELINES") {
				return filepath.SkipDir
			}
			return nil
		}
		// The kit's own packages build on each other (cubewatch on the kit).
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") || slices.ContainsFunc(own, func(dir string) bool { return strings.HasPrefix(path, dir) }) {
			return nil
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		seen++
		for _, imp := range f.Imports {
			p, _ := strconv.Unquote(imp.Path.Value)
			if slices.ContainsFunc(testOnly, func(o string) bool { return p == o || strings.HasPrefix(p, o+"/") }) {
				rel, _ := filepath.Rel(root, path)
				t.Errorf("%s imports %s, which only tests may", rel, p)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if seen < 100 {
		t.Fatalf("only %d files read under %s: the walk missed the module", seen, root)
	}
}

// modulePath is the path a go.mod's module line names.
func modulePath(mod []byte) string {
	for line := range strings.Lines(string(mod)) {
		if p, ok := strings.CutPrefix(strings.TrimSpace(line), "module "); ok {
			return strings.Trim(strings.TrimSpace(p), `"`)
		}
	}
	return ""
}
