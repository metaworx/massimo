// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/install"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/update"
)

// fakeApt stands in for apt-get and dpkg-query: it records each command
// line and answers from the script, one reply per apt-get call in turn;
// dpkg-query answers with before until apt-get install ran, then after.
// The keyring package's install alone answers with keyring, and where
// givesKey is set brings the rolling keyring.
type fakeApt struct {
	before, after string
	updates       []aptReply // apt-get update, in turn; the last one repeats
	install       aptReply
	keyring       aptReply
	givesKey      bool
	calls         []string
	installed     bool
}

type aptReply struct {
	out string
	err error
}

func (f *fakeApt) run(_ context.Context, name string, args ...string) ([]byte, error) {
	f.calls = append(f.calls, name+" "+strings.Join(args, " "))
	switch {
	case name == "dpkg-query":
		if f.installed {
			return []byte(f.after), nil
		}
		return []byte(f.before), nil
	case name == "apt-get" && args[0] == "update":
		r := aptReply{}
		if len(f.updates) > 0 {
			r = f.updates[0]
			if len(f.updates) > 1 {
				f.updates = f.updates[1:]
			}
		}
		return []byte(r.out), r.err
	case name == "apt-get" && slices.Equal(args, aptKeyringArgs):
		if f.keyring.err == nil && f.givesKey {
			if err := os.WriteFile(aptRollingKeyring, []byte("key"), 0o644); err != nil {
				return nil, err
			}
		}
		return []byte(f.keyring.out), f.keyring.err
	case name == "apt-get" && args[0] == "install":
		if f.install.err == nil {
			f.installed = true
		}
		return []byte(f.install.out), f.install.err
	}
	return nil, fmt.Errorf("unexpected %s", name)
}

// aptHelper sets up a box apt owns massimo on, with f standing in for
// apt; it returns the request and status files.
func aptHelper(t *testing.T, f *fakeApt) (request, status string) {
	t.Helper()
	testkit.Swapping(t)
	oldPackaged, oldRun, oldSource, oldVersion := packaged, aptRun, aptSourcePath, version
	oldWait, oldEvery, oldHealth := aptLockWait, aptLockEvery, healthEvery
	t.Cleanup(func() {
		packaged, aptRun, aptSourcePath, version = oldPackaged, oldRun, oldSource, oldVersion
		aptLockWait, aptLockEvery, healthEvery = oldWait, oldEvery, oldHealth
	})
	packaged = func() (install.Manager, bool) {
		return install.Manager{Name: "apt", Command: "sudo apt update && sudo apt install massimo"}, true
	}
	aptRun = f.run
	dir := t.TempDir()
	aptSourcePath = filepath.Join(dir, "massimo.sources")
	if err := os.WriteFile(aptSourcePath, []byte("Types: deb\nSuites: alpha\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	version = "v" + strings.ReplaceAll(f.before, "~", "-")
	aptLockEvery, healthEvery = time.Millisecond, 10*time.Millisecond
	request, status = filepath.Join(dir, "update-request"), filepath.Join(dir, "status.json")
	// The channel of the request is the server's; apt follows its suite.
	if err := update.WriteRequest(request, "main"); err != nil {
		t.Fatal(err)
	}
	return request, status
}

// healthServer answers /healthz with the version given.
func healthServer(t *testing.T, tag string) string {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"ok":true,"version":"massimo %s (go)"}`, tag)
	}))
	t.Cleanup(ts.Close)
	return ts.URL + "/healthz"
}

func readStatus(t *testing.T, path string) update.Status {
	t.Helper()
	st, err := update.ReadStatus(path)
	if err != nil {
		t.Fatal(err)
	}
	return st
}

// TestAptUpdateRunsTheFixedCommands: the helper runs exactly the two apt
// commands, whatever the request says, and reports the version apt
// installed once the server runs it.
func TestAptUpdateRunsTheFixedCommands(t *testing.T) {
	f := &fakeApt{before: "0.12.0~alpha.1", after: "0.13.0~alpha.1"}
	req, status := aptHelper(t, f)
	health := healthServer(t, "v0.13.0-alpha.1")
	if err := runUpdate([]string{"-request", req, "-status", status, "-health", health}); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"dpkg-query -W --showformat=${Version} massimo",
		"apt-get update -q -o Dir::Etc::sourcelist=/etc/apt/sources.list.d/massimo.sources -o Dir::Etc::sourceparts=- -o APT::Get::List-Cleanup=0",
		"apt-get install -y -q --only-upgrade -o Dpkg::Options::=--force-confdef -o Dpkg::Options::=--force-confold -o DPkg::Lock::Timeout=120 massimo massimo-archive-keyring",
		"dpkg-query -W --showformat=${Version} massimo",
	}
	if !reflect.DeepEqual(f.calls, want) {
		t.Fatalf("ran\n%s\nwant\n%s", strings.Join(f.calls, "\n"), strings.Join(want, "\n"))
	}
	st := readStatus(t, status)
	if st.State != "done" || st.From != "v0.12.0-alpha.1" || st.To != "v0.13.0-alpha.1" {
		t.Fatalf("status %+v", st)
	}
	if _, err := os.Stat(req); !os.IsNotExist(err) {
		t.Fatalf("the request was not taken: %v", err)
	}
}

// TestAptUpdateNothingNewer: the GitHub release can be out before the
// apt repository has it.
func TestAptUpdateNothingNewer(t *testing.T) {
	f := &fakeApt{before: "0.12.0~alpha.1", after: "0.12.0~alpha.1"}
	req, status := aptHelper(t, f)
	if err := runUpdate([]string{"-request", req, "-status", status, "-health", healthServer(t, "v0.12.0-alpha.1")}); err != nil {
		t.Fatal(err)
	}
	if st := readStatus(t, status); st.State != "up-to-date" || !strings.Contains(st.Message, "apt has nothing newer") {
		t.Fatalf("status %+v", st)
	}
}

// TestAptUpdateWaitsForTheListsLock: apt-get update does not wait for
// the lock itself, so the helper tries again.
func TestAptUpdateWaitsForTheListsLock(t *testing.T) {
	locked := aptReply{"E: Could not get lock /var/lib/apt/lists/lock. It is held by process 4242 (apt-get)\nE: Unable to lock directory /var/lib/apt/lists/", errors.New("exit status 100")}
	f := &fakeApt{before: "0.12.0~alpha.1", after: "0.13.0~alpha.1", updates: []aptReply{locked, locked, {}}}
	req, status := aptHelper(t, f)
	if err := runUpdate([]string{"-request", req, "-status", status}); err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(strings.Join(f.calls, "\n"), "apt-get update"); n != 3 {
		t.Fatalf("apt-get update ran %d times, want 3", n)
	}
	if st := readStatus(t, status); st.State != "done" || st.To != "v0.13.0-alpha.1" {
		t.Fatalf("status %+v", st)
	}
}

// TestAptUpdateBusy: a lock that stays taken is reported, and nothing is
// installed.
func TestAptUpdateBusy(t *testing.T) {
	testkit.Swapping(t)
	locked := aptReply{"E: Could not get lock /var/lib/apt/lists/lock. It is held by process 4242 (apt-get)", errors.New("exit status 100")}
	f := &fakeApt{before: "0.12.0~alpha.1", after: "0.13.0~alpha.1", updates: []aptReply{locked}}
	req, status := aptHelper(t, f)
	aptLockWait = 20 * time.Millisecond
	err := runUpdate([]string{"-request", req, "-status", status})
	if !errors.Is(err, errAptBusy) {
		t.Fatalf("got %v", err)
	}
	if f.installed || strings.Contains(strings.Join(f.calls, "\n"), "apt-get install") {
		t.Fatal("installed while apt was busy")
	}
	if st := readStatus(t, status); st.State != "failed" || !strings.Contains(st.Message, "apt is busy") {
		t.Fatalf("status %+v", st)
	}
	// The dpkg lock, once apt-get install's own wait ran out, reads the same.
	f = &fakeApt{before: "0.12.0~alpha.1", install: aptReply{"E: Unable to acquire the dpkg frontend lock (/var/lib/dpkg/lock-frontend), is another process using it?", errors.New("exit status 100")}}
	req, status = aptHelper(t, f)
	if err := runUpdate([]string{"-request", req, "-status", status}); !errors.Is(err, errAptBusy) {
		t.Fatalf("install: got %v", err)
	}
}

// TestAptUpdateFailures: apt's own error lines reach the status, and a
// source apt could not fetch is not "nothing newer".
func TestAptUpdateFailures(t *testing.T) {
	for _, c := range []struct {
		name string
		f    *fakeApt
		want string
	}{
		{"install", &fakeApt{before: "0.12.0~alpha.1", install: aptReply{"Reading package lists...\nE: Sub-process /usr/bin/dpkg returned an error code (1)", errors.New("exit status 100")}},
			"apt-get install: exit status 100: E: Sub-process /usr/bin/dpkg returned an error code (1)"},
		{"fetch", &fakeApt{before: "0.12.0~alpha.1", updates: []aptReply{{"W: Failed to fetch https://massimo.example.invalid/apt/dists/alpha/InRelease  Could not resolve host", nil}}},
			"apt-get update: the source could not be fetched: W: Failed to fetch"},
		{"not installed", &fakeApt{before: ""}, "the package massimo is not installed"},
	} {
		t.Run(c.name, func(t *testing.T) {
			req, status := aptHelper(t, c.f)
			err := runUpdate([]string{"-request", req, "-status", status})
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("got %v, want %q", err, c.want)
			}
			if st := readStatus(t, status); st.State != "failed" || !strings.Contains(st.Message, c.want) {
				t.Fatalf("status %+v", st)
			}
		})
	}
}

// TestAptUpdateHealthFails: apt installed it, the server does not run
// it; nothing is downgraded, and the status names the way back.
func TestAptUpdateHealthFails(t *testing.T) {
	f := &fakeApt{before: "0.12.0~alpha.1", after: "0.13.0~alpha.1"}
	req, status := aptHelper(t, f)
	health := healthServer(t, "v0.12.0-alpha.1")
	err := runUpdate([]string{"-request", req, "-status", status, "-health", health, "-health-timeout", "50ms"})
	if err == nil {
		t.Fatal("a server on the old version passed")
	}
	st := readStatus(t, status)
	if st.State != "failed" || st.To != "v0.13.0-alpha.1" ||
		!strings.Contains(st.Message, "apt installed v0.13.0-alpha.1") || !strings.Contains(st.Message, "sudo apt install massimo=0.12.0~alpha.1") {
		t.Fatalf("status %+v", st)
	}
	if strings.Count(strings.Join(f.calls, "\n"), "apt-get install") != 1 {
		t.Fatalf("apt ran again: %v", f.calls)
	}
}

// TestAptUpdateNeedsTheSource: without the massimo source apt is not
// asked at all.
func TestAptUpdateNeedsTheSource(t *testing.T) {
	f := &fakeApt{before: "0.12.0~alpha.1", after: "0.13.0~alpha.1"}
	req, status := aptHelper(t, f)
	os.Remove(aptSourcePath)
	err := runUpdate([]string{"-request", req, "-status", status})
	if err == nil || !strings.Contains(err.Error(), install.AptSource) {
		t.Fatalf("got %v", err)
	}
	if len(f.calls) != 0 {
		t.Fatalf("ran %v", f.calls)
	}
	if st := readStatus(t, status); st.State != "failed" || !strings.Contains(st.Message, install.AptSource) {
		t.Fatalf("status %+v", st)
	}
}

// TestAptUpdateOnlyAsTheHelper: run by hand, update still leaves the
// install to apt and runs nothing.
func TestAptUpdateOnlyAsTheHelper(t *testing.T) {
	f := &fakeApt{before: "0.12.0~alpha.1", after: "0.13.0~alpha.1"}
	_, status := aptHelper(t, f)
	err := runUpdate([]string{"-yes", "-status", status})
	if err == nil || !strings.Contains(err.Error(), "managed by apt") {
		t.Fatalf("got %v", err)
	}
	if len(f.calls) != 0 {
		t.Fatalf("ran %v", f.calls)
	}
}

// TestMakeVersionTags: the Makefile's VERSION and FLAVOUR count a version
// tag alone. A repository of its own carries v0.1.0-alpha.1 and, on later
// commits, tags that only look like one. git describe takes a glob, which
// cannot refuse a label without its number (v1.2.3-rc); a tag push of one
// stops at build.yml's flavour check.
func TestMakeVersionTags(t *testing.T) {
	t.Parallel()
	makeCmd, err := exec.LookPath("make")
	if err != nil {
		t.Skip("no make")
	}
	gitCmd, err := exec.LookPath("git")
	if err != nil {
		t.Skip("no git")
	}
	makefile, err := filepath.Abs(filepath.Join("..", "..", "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command(gitCmd, args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
			"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.invalid",
			"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.invalid")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %s: %v: %s", strings.Join(args, " "), err, out)
		}
		return strings.TrimSpace(string(out))
	}
	version := func() string {
		t.Helper()
		out, err := exec.Command(makeCmd, "-s", "--no-print-directory", "-C", dir, "-f", makefile, "version").CombinedOutput()
		if err != nil {
			t.Fatalf("make version: %v: %s", err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "-q")
	git("commit", "-q", "--allow-empty", "-m", "first")
	git("tag", "v0.1.0-alpha.1")
	if got := version(); got != "v0.1.0-alpha.1 alpha" {
		t.Errorf("at v0.1.0-alpha.1: %q, want %q", got, "v0.1.0-alpha.1 alpha")
	}
	for _, tag := range []string{"v1.2", "verification-test"} {
		git("commit", "-q", "--allow-empty", "-m", tag)
		git("tag", tag)
	}
	head := git("rev-parse", "--short", "HEAD")
	if want, got := "v0.1.0-alpha.1-2-g"+head+" devel", version(); got != want {
		t.Errorf("after tags that are no version: %q, want %q", got, want)
	}

	// A release line above the nearest tag's, which the repository itself
	// holds (packaging/version.sh reads the repository it is run for, not
	// the Makefile's own): the build is named for the line, flavour devel
	// all the same, and DEBVER makes of that name the Debian version that
	// sorts below the line's first alpha and above the lines before it.
	if err := os.MkdirAll(filepath.Join(dir, "packaging"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "packaging", "line"), []byte("0.2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git("add", "packaging/line")
	git("commit", "-q", "-m", "the line moves on")
	head = git("rev-parse", "--short", "HEAD")
	count := git("rev-list", "--count", "HEAD")
	if want, got := "v0.2.0-0.dev-"+count+"-g"+head+" devel", version(); got != want {
		t.Errorf("on a line above the tag's: %q, want %q", got, want)
	}
	out, err := exec.Command(makeCmd, "-s", "--no-print-directory", "-C", dir, "-f", makefile, "debver").CombinedOutput()
	if err != nil {
		t.Fatalf("make debver: %v: %s", err, out)
	}
	if want, got := "0.2.0~0.dev+"+count+".g"+head, strings.TrimSpace(string(out)); got != want {
		t.Errorf("DEBVER on a line above the tag's: %q, want %q", got, want)
	}
	// A line the tag has reached is no line above it.
	if err := os.WriteFile(filepath.Join(dir, "packaging", "line"), []byte("0.1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git("add", "packaging/line")
	git("commit", "-q", "-m", "the line moves back")
	head = git("rev-parse", "--short", "HEAD")
	since := git("rev-list", "--count", "v0.1.0-alpha.1..HEAD")
	if want, got := "v0.1.0-alpha.1-"+since+"-g"+head+" devel", version(); got != want {
		t.Errorf("on the tag's own line: %q, want %q", got, want)
	}
}

// TestDebVersion: the Makefile's DEBVER for each form git describe gives,
// which update.DebTag reads back to the version the binary reports, and,
// where dpkg is installed, the order apt sees: a build between tags
// after the tag it follows and before the next one, so that apt never
// takes it back to its tag.
func TestDebVersion(t *testing.T) {
	t.Parallel()
	makeCmd, err := exec.LookPath("make")
	if err != nil {
		t.Skip("no make")
	}
	for version, deb := range map[string]string{
		"v0.13.0-alpha.2":                  "0.13.0~alpha.2",
		"v0.13.0-alpha.2-3-gabc1234":       "0.13.0~alpha.2+3.gabc1234",
		"v0.13.0-alpha.2-3-gabc1234-dirty": "0.13.0~alpha.2+3.gabc1234.dirty",
		"v0.13.0-alpha.2-dirty":            "0.13.0~alpha.2+dirty",
		"v1.0.0":                           "1.0.0",
		"v1.0.0-3-gabc1234":                "1.0.0+3.gabc1234",
		// A build named for a line that has no tag yet (packaging/version.sh).
		"v0.19.0-0.dev-4242-g1a2b3c4d":       "0.19.0~0.dev+4242.g1a2b3c4d",
		"v0.19.0-0.dev-4242-g1a2b3c4d-dirty": "0.19.0~0.dev+4242.g1a2b3c4d.dirty",
	} {
		out, err := exec.Command(makeCmd, "-s", "--no-print-directory", "-C", filepath.Join("..", ".."), "debver", "VERSION="+version).CombinedOutput()
		if err != nil {
			t.Fatalf("make debver VERSION=%s: %v: %s", version, err, out)
		}
		if got := strings.TrimSpace(string(out)); got != deb {
			t.Errorf("DEBVER of %s = %q, want %q", version, got, deb)
		}
		if got := update.DebTag(deb); got != version {
			t.Errorf("DebTag(%q) = %q, want %q", deb, got, version)
		}
	}
	dpkg, err := exec.LookPath("dpkg")
	if err != nil {
		return
	}
	for _, o := range [][2]string{
		{"0.13.0~alpha.2", "0.13.0~alpha.2+3.gabc1234"},
		{"0.13.0~alpha.2+3.gabc1234", "0.13.0~alpha.2+12.gabc1234"},
		{"0.13.0~alpha.2+3.gabc1234", "0.13.0~alpha.2+3.gabc1234.dirty"},
		{"0.13.0~alpha.2+12.gabc1234", "0.13.0~alpha.3"},
		{"0.13.0~alpha.2+12.gabc1234", "0.13.0"},
		{"0.13.0~alpha.2+12.gabc1234", "0.14.0~alpha.1"},
		{"1.0.0", "1.0.0+3.gabc1234"},
		{"1.0.0+3.gabc1234", "1.0.1~alpha.1"},
		{"0.13.0~alpha.2~3~gabc1234", "0.13.0~alpha.2+3.gabc1234"},
		// A build of the line main has moved on to: above every release of
		// the line before it, and every later one above the one before,
		// but below the line's first alpha, as its tag's 0.dev says.
		{"0.18.0", "0.19.0~0.dev+4242.g1a2b3c4d"},
		{"0.18.0~alpha.3+12.gabc1234", "0.19.0~0.dev+1.g1a2b3c4d"},
		{"0.18.9", "0.19.0~0.dev+1.g1a2b3c4d"},
		{"0.19.0~0.dev+9.g1a2b3c4d", "0.19.0~0.dev+10.g1a2b3c4d"},
		{"0.19.0~0.dev+4242.g1a2b3c4d", "0.19.0~0.dev+4242.g1a2b3c4d.dirty"},
		{"0.19.0~0.dev+4242.g1a2b3c4d.dirty", "0.19.0~alpha.1"},
		{"0.19.0~0.dev+4242.g1a2b3c4d", "0.19.0~alpha.1"},
		{"0.19.0~alpha.1", "0.19.0"},
	} {
		if err := exec.Command(dpkg, "--compare-versions", o[0], "lt", o[1]).Run(); err != nil {
			t.Errorf("dpkg does not sort %s before %s: %v", o[0], o[1], err)
		}
	}
}

// aptSnippet is the source packaging/apt/publish.sh writes for alpha.
const aptSnippet = "# The Massimo apt repository\nTypes: deb\nURIs: https://massimo.metaworx.ch/apt\nSuites: alpha\nComponents: main\nSigned-By: /usr/share/keyrings/massimo-archive-keyring.gpg\n"

// aptSwitchHelper is aptHelper with the source as publish.sh writes it,
// a request for channel, and the rolling keyring there or not.
func aptSwitchHelper(t *testing.T, f *fakeApt, source, channel string, rollingKey bool) (request, status string) {
	t.Helper()
	testkit.Swapping(t)
	request, status = aptHelper(t, f)
	oldKeyring := aptRollingKeyring
	t.Cleanup(func() { aptRollingKeyring = oldKeyring })
	aptRollingKeyring = filepath.Join(t.TempDir(), "massimo-rolling-archive-keyring.gpg")
	if rollingKey {
		if err := os.WriteFile(aptRollingKeyring, []byte("key"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(aptSourcePath, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := update.WriteRequest(request, channel); err != nil {
		t.Fatal(err)
	}
	return request, status
}

func readSource(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(aptSourcePath)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// TestAptUpdateSwitchesTheSuite: a request for devel points the source at
// the suite devel and the rolling keyring, then runs the same commands;
// back to alpha, nothing newer is installed and nothing downgraded.
func TestAptUpdateSwitchesTheSuite(t *testing.T) {
	f := &fakeApt{before: "0.14.0~alpha.1", after: "0.14.0~alpha.1+5.gabc1234"}
	req, status := aptSwitchHelper(t, f, aptSnippet, "devel", true)
	if err := runUpdate([]string{"-request", req, "-status", status}); err != nil {
		t.Fatal(err)
	}
	want := strings.NewReplacer("Suites: alpha", "Suites: devel", install.AptKeyring, install.AptRollingKeyring).Replace(aptSnippet)
	if got := readSource(t); got != want {
		t.Fatalf("source\n%s\nwant\n%s", got, want)
	}
	if st := readStatus(t, status); st.State != "done" || st.Channel != "devel" {
		t.Fatalf("status %+v", st)
	}
	if n := len(f.calls); n != 4 {
		t.Fatalf("ran %v", f.calls)
	}

	f = &fakeApt{before: "0.14.0~alpha.1+5.gabc1234", after: "0.14.0~alpha.1+5.gabc1234"}
	req, status = aptSwitchHelper(t, f, want, "alpha", true)
	if err := runUpdate([]string{"-request", req, "-status", status}); err != nil {
		t.Fatal(err)
	}
	if got := readSource(t); got != aptSnippet {
		t.Fatalf("back to alpha:\n%s", got)
	}
	if st := readStatus(t, status); st.State != "up-to-date" || !strings.Contains(st.Message, "follows the suite alpha now") {
		t.Fatalf("status %+v", st)
	}
	if !strings.Contains(strings.Join(f.calls, "\n"), "--only-upgrade") {
		t.Fatalf("ran %v", f.calls)
	}
}

// TestAptUpdateFetchesTheRollingKey: a box on alpha whose keyring
// package predates the rolling key asks for devel; the helper fetches
// alpha, upgrades the keyring package from there, which brings the key,
// then switches and installs as before.
func TestAptUpdateFetchesTheRollingKey(t *testing.T) {
	f := &fakeApt{before: "0.15.0~alpha.1", after: "0.15.0~alpha.1+59.ge9a86b3", givesKey: true}
	req, status := aptSwitchHelper(t, f, aptSnippet, "devel", false)
	if err := runUpdate([]string{"-request", req, "-status", status}); err != nil {
		t.Fatal(err)
	}
	if got := readSource(t); !strings.Contains(got, "Suites: devel") || !strings.Contains(got, install.AptRollingKeyring) {
		t.Fatalf("source\n%s", got)
	}
	if st := readStatus(t, status); st.State != "done" || st.Channel != "devel" {
		t.Fatalf("status %+v", st)
	}
	// alpha fetched and the keyring upgraded, then devel fetched and both
	// packages upgraded
	var apt []string
	for _, c := range f.calls {
		if strings.HasPrefix(c, "apt-get ") {
			apt = append(apt, c)
		}
	}
	line := func(args []string) string { return "apt-get " + strings.Join(args, " ") }
	want := []string{line(aptUpdateArgs), line(aptKeyringArgs), line(aptUpdateArgs), line(aptInstallArgs)}
	if !reflect.DeepEqual(apt, want) {
		t.Fatalf("apt ran\n%s\nwant\n%s", strings.Join(apt, "\n"), strings.Join(want, "\n"))
	}
}

// TestAptUpdateSwitchFailures: the source stays as it was where the switch
// cannot be made, and goes back where apt cannot fetch the new suite.
func TestAptUpdateSwitchFailures(t *testing.T) {
	two := strings.Replace(aptSnippet, "Suites: alpha", "Suites: alpha beta", 1)
	for _, c := range []struct {
		name, source, channel string
		rollingKey            bool
		updates               []aptReply
		keyring               aptReply
		want                  string
		ran                   bool
	}{
		{"not the README's", two, "beta", true, nil, aptReply{}, "set its Suites: line to beta by hand", false},
		// the suite alpha has no keyring package with the rolling key yet
		{"no rolling key", aptSnippet, "nightly", false, nil, aptReply{}, "even upgraded from the suite alpha", true},
		{"keyring upgrade fails", aptSnippet, "devel", false, nil, aptReply{"E: Sub-process /usr/bin/dpkg returned an error code (1)", errors.New("exit status 100")},
			"apt-get install massimo-archive-keyring: exit status 100", true},
		{"fetch fails", aptSnippet, "beta", true, []aptReply{{"E: The repository 'x beta InRelease' does not have a Release file.", errors.New("exit status 100")}}, aptReply{},
			"is back on the suite alpha", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := &fakeApt{before: "0.14.0~alpha.1", updates: c.updates, keyring: c.keyring}
			req, status := aptSwitchHelper(t, f, c.source, c.channel, c.rollingKey)
			err := runUpdate([]string{"-request", req, "-status", status})
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("got %v, want %q", err, c.want)
			}
			if got := readSource(t); got != c.source {
				t.Fatalf("the source changed:\n%s", got)
			}
			if st := readStatus(t, status); st.State != "failed" || !strings.Contains(st.Message, c.want) {
				t.Fatalf("status %+v", st)
			}
			if ran := strings.Contains(strings.Join(f.calls, "\n"), "apt-get update"); ran != c.ran {
				t.Fatalf("apt-get update ran: %v, want %v (%v)", ran, c.ran, f.calls)
			}
		})
	}
}
