// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

//go:build windows

package install

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"

	"go.metaworx.ch/massimo/internal/testkit"
)

// A re-install stops the service and replaces massimo.exe. The service
// reports stopped just before its process exits, and until it has, a
// rename over its image is refused with access denied: CI's Windows
// service job failed so at the second massimo install. stopService
// itself needs the service manager and an administrator, and that job
// is its test; these test its parts with a child process holding its
// image, as the service's process does.
//
// The child lives until the test lets it go, not for a time of its own:
// a check that needs it running comes while it surely runs, however slow
// the runner. Its earlier fixed life of 500 ms ran out on CI's Windows
// runner before the check of the rename it refuses (AP SteadyTests,
// Block 27).

// childCeiling is the environment variable that makes the test binary
// the child: it says up and lives until its stdin ends, which letGo
// closes, or that many milliseconds have passed, the ceiling for a test
// that never lets it go and a cleanup that did not end it.
const childCeiling = "MASSIMO_TEST_CHILD_MS"

func TestHelperChild(t *testing.T) {
	ms, err := strconv.Atoi(os.Getenv(childCeiling))
	if err != nil {
		t.Skip("only as the child of the tests in this file")
	}
	os.Stdout.WriteString("up\n")
	ended := make(chan struct{})
	go func() {
		io.Copy(io.Discard, os.Stdin) // until the test closes it, or exits
		close(ended)
	}()
	select {
	case <-ended:
	// Built by hand, not through Scale: the parent scales the ceiling and tells
	// the child through MASSIMO_TEST_CHILD_MS.
	case <-time.After(time.Duration(ms) * time.Millisecond):
	}
	os.Exit(0)
}

// A child is a copy of the test binary that startChild runs: a process
// holding its image, exe, until the test lets it go.
type child struct {
	cmd   *exec.Cmd
	exe   string
	stdin io.Closer
}

// letGo lets the child exit: it closes the child's stdin, whose end the
// child waits for. A second call does nothing.
func (c *child) letGo() { c.stdin.Close() }

// startChild runs a copy of the test binary and returns once it runs; the
// copy is the image it holds until letGo, or for a scaled minute at most.
// The cleanup lets it go and ends it.
func startChild(t *testing.T) *child {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(t.TempDir(), "child.exe")
	if err := os.WriteFile(exe, b, 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe, "-test.run=^TestHelperChild$")
	cmd.Env = append(os.Environ(), childCeiling+"="+strconv.Itoa(int(testkit.Scale(time.Minute)/time.Millisecond)))
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	c := &child{cmd: cmd, exe: exe, stdin: in}
	said := testkit.NewWatch[testkit.Record](nil)
	read := make(chan struct{})
	go func() {
		defer close(read)
		said.End(fmt.Errorf("the child's output ended: %v", testkit.ReadLog(said, out)))
	}()
	t.Cleanup(func() { // before t.TempDir removes the image
		c.letGo()
		cmd.Process.Kill()
		<-read // every line read before Wait, which closes the pipe
		cmd.Wait()
	})
	if r, _ := said.Await(t, 0, "the child's first line", nil); r.Line != "up" {
		t.Fatalf("the child said %q", r.Line)
	}
	return c
}

// renameHeld reports whether a rename failed because another process
// holds a file: the image of a running process refuses a rename over it
// with access denied, a file open without delete sharing with a sharing
// violation.
func renameHeld(err error) bool {
	return errors.Is(err, windows.ERROR_ACCESS_DENIED) || errors.Is(err, windows.ERROR_SHARING_VIOLATION)
}

// refusedWhileRunning checks the condition the tests rest on: a plain
// rename over the running child's image is refused.
func refusedWhileRunning(t *testing.T, exe string) {
	t.Helper()
	tmp := exe + ".plain"
	if err := os.WriteFile(tmp, []byte("plain"), 0o755); err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp)
	if err := os.Rename(tmp, exe); err == nil || !renameHeld(err) {
		t.Fatalf("a rename over a running image: %v, want access denied", err)
	}
}

func TestWriteAtomicOverAnExitingImage(t *testing.T) {
	c := startChild(t)
	exe := c.exe
	refusedWhileRunning(t, exe)
	// Built by hand, not through Scale: let go as the write starts, so that its
	// first renames meet the image the child still holds and it retries until
	// the child has exited. The delay only makes that likely; a write after the
	// exit passes too.
	time.AfterFunc(100*time.Millisecond, c.letGo)
	start := time.Now()
	if err := writeAtomic(exe, []byte("new binary"), 0o755); err != nil {
		t.Fatalf("writeAtomic over the image of a process about to exit: %v", err)
	}
	t.Logf("replaced after %s", time.Since(start).Round(time.Millisecond))
	if b, err := os.ReadFile(exe); err != nil || string(b) != "new binary" {
		t.Fatalf("the target holds %q, %v", b, err)
	}
}

func TestWriteAtomicGivesUpOnAHeldImage(t *testing.T) {
	wait := renameHeldWait
	renameHeldWait = 300 * time.Millisecond
	defer func() { renameHeldWait = wait }()
	exe := startChild(t).exe // never let go
	refusedWhileRunning(t, exe)
	start := time.Now()
	err := writeAtomic(exe, []byte("new binary"), 0o755)
	if err == nil || !renameHeld(err) {
		t.Fatalf("writeAtomic over a running image: %v, want access denied", err)
	}
	if d := time.Since(start); d < renameHeldWait {
		t.Errorf("gave up after %s, before renameHeldWait (%s)", d, renameHeldWait)
	}
	if b, err := os.ReadFile(exe); err != nil || !strings.HasPrefix(string(b), "MZ") {
		t.Errorf("the image changed: %.8q, %v", b, err)
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(exe), "."+filepath.Base(exe)+".*.tmp")); len(left) != 0 {
		t.Errorf("the temp file is left: %v", left)
	}
}

func TestWaitExitReturnsOnceTheProcessExited(t *testing.T) {
	if openProcess(0) != 0 {
		t.Fatal("openProcess(0) opened something")
	}
	c := startChild(t)
	pid := uint32(c.cmd.Process.Pid)
	h := openProcess(pid)
	if h == 0 {
		t.Fatal("cannot open the child")
	}
	defer windows.CloseHandle(h)
	// openProcess asks for nothing but waiting; the exit code needs more.
	q, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(q)
	c.letGo() // it exits while waitExit waits
	if err := waitExit(h, pid, testkit.Scale(10*time.Second)); err != nil {
		t.Fatal(err)
	}
	var code uint32
	if err := windows.GetExitCodeProcess(q, &code); err != nil {
		t.Fatal(err)
	}
	if code != 0 { // STILL_ACTIVE, 259, while it runs
		t.Fatalf("the child's exit code is %d after waitExit", code)
	}
}

func TestWaitExitTimesOut(t *testing.T) {
	pid := uint32(startChild(t).cmd.Process.Pid) // never let go
	h := openProcess(pid)
	if h == 0 {
		t.Fatal("cannot open the child")
	}
	defer windows.CloseHandle(h)
	err := waitExit(h, pid, 200*time.Millisecond)
	if err == nil || !strings.Contains(err.Error(), "did not exit within") {
		t.Fatalf("waitExit on a running process: %v", err)
	}
}
