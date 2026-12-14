// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package appemulator

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// The legs of CI's job Android emulator are listed once, in legs.txt, which
// the job's step reads through legs.sh; these tests hold that list to the
// suite's sources and to the job's matrix (README.md, "In CI").

const (
	androidTestDir = "../../app/android/app/src/androidTest/kotlin"
	ciWorkflow     = "../../.github/workflows/ci.yml"
	legsFile       = "tools/app-emulator/legs.txt"

	// enrollClass is run first and alone by every leg, in none of them.
	enrollClass = "EnrollTest"
)

var (
	ktPackage = regexp.MustCompile(`(?m)^package\s+([\w.]+)`)
	ktClass   = regexp.MustCompile(`^\s*(?:(?:public|internal|private|open|abstract|final|data)\s+)*class\s+(\w+)`)
	ktTest    = regexp.MustCompile(`^\s*@Test\b`)
)

// testClasses are the qualified names of the androidTest classes that
// declare @Test methods, as tally reads them: the class declared last
// before the annotation.
func testClasses(t *testing.T) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(androidTestDir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".kt") {
			return err
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		pkg := ""
		if m := ktPackage.FindSubmatch(src); m != nil {
			pkg = string(m[1])
		}
		class := ""
		sc := bufio.NewScanner(strings.NewReader(string(src)))
		for sc.Scan() {
			line := sc.Text()
			if m := ktClass.FindStringSubmatch(line); m != nil {
				class = m[1]
			}
			if ktTest.MatchString(line) && class != "" {
				if q := pkg + "." + class; !slices.Contains(out, q) {
					out = append(out, q)
				}
			}
		}
		return sc.Err()
	})
	if err != nil {
		t.Fatalf("reading the androidTest sources: %v", err)
	}
	slices.Sort(out)
	if len(out) == 0 {
		t.Fatalf("no test class found under %s", androidTestDir)
	}
	return out
}

// legNumbers are the legs legs.txt names, in its order.
func legNumbers(t *testing.T) []int {
	t.Helper()
	f, err := os.Open("legs.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var out []int
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) == 0 || strings.HasPrefix(fields[0], "#") || fields[0] == "package" {
			continue
		}
		n, err := strconv.Atoi(strings.TrimSuffix(fields[0], ":"))
		if err != nil || !strings.HasSuffix(fields[0], ":") {
			t.Fatalf("%s: a line that is neither a comment, the package nor a leg: %q", legsFile, sc.Text())
		}
		out = append(out, n)
	}
	return out
}

// legClasses runs legs.sh for the leg, as the job's step does.
func legClasses(t *testing.T, leg int) []string {
	t.Helper()
	out, err := exec.Command(bash(t), "legs.sh", strconv.Itoa(leg)).Output()
	if err != nil {
		t.Fatalf("legs.sh %d: %v", leg, err)
	}
	return strings.Split(strings.TrimSpace(string(out)), ",")
}

// TestLegsHoldEveryClass: every androidTest class with @Test methods but
// EnrollTest is in exactly one leg, and every class a leg lists exists, so
// that a class added later cannot go unrun (tally counts the tests the
// sources declare, narrowed by the leg's classes, so it would never miss
// one that no leg lists).
func TestLegsHoldEveryClass(t *testing.T) {
	declared := testClasses(t)
	legs := legNumbers(t)
	if len(legs) == 0 {
		t.Fatalf("%s lists no leg", legsFile)
	}
	in := map[string][]int{}
	for _, leg := range legs {
		for _, c := range legClasses(t, leg) {
			in[c] = append(in[c], leg)
		}
	}
	for _, c := range declared {
		short := c[strings.LastIndex(c, ".")+1:]
		if short == enrollClass {
			if len(in[c]) != 0 {
				t.Errorf("%s is in leg(s) %v: every leg runs it first and alone, so it belongs in none; remove it from %s", short, in[c], legsFile)
			}
			delete(in, c)
			continue
		}
		switch len(in[c]) {
		case 1:
		case 0:
			t.Errorf("the test class %s is in no leg, so CI would never run it: add %q to one leg's line in %s (the leg with the smallest total of its estimates)", short, short, legsFile)
		default:
			t.Errorf("the test class %s is in legs %v, and runs in each: leave it in one line of %s", short, in[c], legsFile)
		}
		delete(in, c)
	}
	for c, l := range in {
		t.Errorf("leg(s) %v of %s list %s, which is no androidTest class with @Test methods (renamed, removed, or EnrollTest's like): correct or remove it", l, legsFile, c)
	}
}

// ciEmulatorJob is the text of the job emulator in ci.yml: from its key to
// the next job's.
func ciEmulatorJob(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(ciWorkflow)
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	i := strings.Index(src, "\n  emulator:\n")
	if i < 0 {
		t.Fatal("no job emulator in ci.yml")
	}
	job := src[i+1:]
	if j := regexp.MustCompile(`\n  [a-z][\w-]*:\n`).FindStringIndex(job[len("  emulator:\n"):]); j != nil {
		job = job[:len("  emulator:\n")+j[0]]
	}
	return job
}

// TestLegsAreTheJobsMatrix: the job's matrix runs the legs legs.txt names,
// its name says how many they are, and each leg's artifact has a name of
// its own, so that a leg that is added or taken away in one place only
// fails here.
func TestLegsAreTheJobsMatrix(t *testing.T) {
	legs := legNumbers(t)
	job := ciEmulatorJob(t)

	m := regexp.MustCompile(`(?m)^\s+leg:\s*\[([^\]]*)\]`).FindStringSubmatch(job)
	if m == nil {
		t.Fatalf("the job emulator in ci.yml has no matrix `leg: [ 1, 2, ... ]`; it takes its legs from %s", legsFile)
	}
	var matrix []int
	for _, f := range strings.Split(m[1], ",") {
		n, err := strconv.Atoi(strings.TrimSpace(f))
		if err != nil {
			t.Fatalf("the job's matrix leg %q is no number", f)
		}
		matrix = append(matrix, n)
	}
	if !slices.Equal(matrix, legs) {
		t.Errorf("the job's matrix runs legs %v, %s names %v: make them the same", matrix, legsFile, legs)
	}

	name := regexp.MustCompile(`(?m)^    name: .*/(\d+)\)`).FindStringSubmatch(job)
	if name == nil {
		t.Errorf("the job's name does not end in the count of legs (\"Android emulator (${{ matrix.leg }}/%d)\")", len(legs))
	} else if n, _ := strconv.Atoi(name[1]); n != len(legs) {
		t.Errorf("the job's name says %d legs, %s names %d", n, legsFile, len(legs))
	}

	if got := strings.Count(job, "name: app-emulator-results-${{ matrix.leg }}"); got != 2 {
		t.Errorf("the job uploads its results as app-emulator-results-${{ matrix.leg }} in 2 steps, found %d: the legs' artifacts need names of their own", got)
	}
	if !strings.Contains(job, "tools/app-emulator/legs.sh") {
		t.Error("the job's step does not take its classes from tools/app-emulator/legs.sh")
	}
}

// TestLegsScriptRefusesAnUnknownLeg: a leg that legs.txt does not name
// fails the step, instead of running the whole suite in every leg.
func TestLegsScriptRefusesAnUnknownLeg(t *testing.T) {
	for _, leg := range []string{"0", "99", "x"} {
		if out, err := exec.Command(bash(t), "legs.sh", leg).CombinedOutput(); err == nil {
			t.Errorf("legs.sh %s succeeded with %q", leg, out)
		}
	}
	if out, err := exec.Command(bash(t), "legs.sh").CombinedOutput(); err == nil {
		t.Errorf("legs.sh without a leg succeeded with %q", out)
	}
}
