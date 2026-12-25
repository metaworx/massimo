// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// Package seccomp holds the tests that keep the core, the server inside the
// Android app (docs/app.md, "The core"), from making a system call that
// Android's filter does not allow.
//
// An app process on Android runs under a seccomp filter: a system call that
// it does not allow does not return an error, it ends the process with
// SIGSYS. The core is built for GOOS=android, which satisfies the build
// tags and the file suffixes of linux, so code written for a Linux server
// is in it unless a build constraint leaves it out. The tests read what the
// Go tool says the core is built from, as gomobile builds it
// (CGO_ENABLED=1, which go list needs no C compiler for), and, where a test
// links the core, what the linker keeps.
//
// The policy is bionic's, libc/SECCOMP_BLOCKLIST_APP.TXT and
// SECCOMP_BLOCKLIST_COMMON.TXT (Android 9 to 15; Android 8's
// SECCOMP_BLACKLIST.TXT lacks adjtimex and clock_adjtime), read from
// AOSP's sources and not run on a phone: what a system call does on a
// device is not known without one.
package seccomp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// goPackage is what go list says of a package.
type goPackage struct {
	ImportPath        string
	Dir               string
	Standard          bool
	GoFiles, CgoFiles []string
}

// goCommand is the go command, or the test's end where there is none.
func goCommand(t *testing.T) string {
	t.Helper()
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Skip("no go command")
	}
	return goTool
}

// repoRoot is the root of the repository, which the test's directory,
// app/core/seccomp, lies three levels below.
func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return root
}

// buildEnv is the environment of a go command for the target as gomobile
// builds the core: cgo on, and none of the caller's flags.
func buildEnv(goos, goarch string) []string {
	return append(os.Environ(), "GOOS="+goos, "GOARCH="+goarch, "CGO_ENABLED=1", "GOFLAGS=")
}

// coreDeps are the packages the core is built from for the target: go list
// -deps of app/core, which holds the files the target's build constraints
// keep. -e lets it list while the web UI's bundle, which internal/server
// embeds, is not built.
func coreDeps(t *testing.T, goos, goarch string) []goPackage {
	t.Helper()
	cmd := exec.Command(goCommand(t), "list", "-e", "-deps", "-json=ImportPath,Dir,Standard,GoFiles,CgoFiles", "go.metaworx.ch/massimo/app/core")
	cmd.Dir = repoRoot(t)
	cmd.Env = buildEnv(goos, goarch)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list -deps for %s/%s: %v\n%s", goos, goarch, err, stderr.Bytes())
	}
	var pkgs []goPackage
	for dec := json.NewDecoder(bytes.NewReader(out)); dec.More(); {
		var p goPackage
		if err := dec.Decode(&p); err != nil {
			t.Fatalf("go list -deps for %s/%s: %v", goos, goarch, err)
		}
		pkgs = append(pkgs, p)
	}
	if !slices.ContainsFunc(pkgs, func(p goPackage) bool { return p.ImportPath == "go.metaworx.ch/massimo/internal/server" }) ||
		!slices.ContainsFunc(pkgs, func(p goPackage) bool { return p.ImportPath == "go.metaworx.ch/massimo/internal/serve" }) {
		t.Fatalf("go list -deps for %s/%s found %d packages, and not the server's: it found too little", goos, goarch, len(pkgs))
	}
	return pkgs
}

// scanned are the packages whose wrappers of the blocked system calls the
// scan looks for: x/sys/unix's and the standard library's syscall, which
// carry a call's name as the Go tool spells it, and SYS_ its number's.
var scanned = []string{"golang.org/x/sys/unix", "syscall"}

// blocked are the names of the system calls that Android's filter blocks
// for an app, as either package spells them: setting the clock, mounting,
// changing the process's identity, rebooting and the rest of bionic's
// blocklist. A call of one in code that Android runs ends the app, so none
// is in the core.
var blocked = []string{
	"Adjtimex", "ClockAdjtime", "ClockSettime", "Settimeofday", "Acct", "Syslog",
	"Chroot", "InitModule", "DeleteModule", "Mount", "Unmount", "Swapon", "Swapoff",
	"Setdomainname", "Sethostname", "Reboot",
	"Setuid", "Setgid", "Setreuid", "Setregid", "Setresuid", "Setresgid",
	"Setfsuid", "Setfsgid", "Setgroups",
	"SYS_ADJTIMEX", "SYS_CLOCK_ADJTIME", "SYS_CLOCK_SETTIME", "SYS_SETTIMEOFDAY",
	"SYS_ACCT", "SYS_SYSLOG", "SYS_CHROOT", "SYS_INIT_MODULE", "SYS_DELETE_MODULE",
	"SYS_MOUNT", "SYS_UMOUNT2", "SYS_SWAPON", "SYS_SWAPOFF", "SYS_SETDOMAINNAME",
	"SYS_SETHOSTNAME", "SYS_REBOOT",
	"SYS_SETUID", "SYS_SETGID", "SYS_SETREUID", "SYS_SETREGID", "SYS_SETRESUID",
	"SYS_SETRESGID", "SYS_SETFSUID", "SYS_SETFSGID", "SYS_SETGROUPS",
}

// skipped says whether a package is left out of the scan: the standard
// library, which Go's own port to Android keeps to what Android allows,
// golang.org/x/sys, which defines the wrappers, and modernc.org, SQLite's
// C library as Go, whose system calls are its own and not ours to change
// (docs/app.md, "The core" says what the audit found of them).
func skipped(p goPackage) bool {
	return p.Standard || strings.HasPrefix(p.ImportPath, "golang.org/x/sys") || strings.HasPrefix(p.ImportPath, "modernc.org/")
}

// blockedCalls are the places, file:line and the call, where the files use
// a wrapper of a blocked system call.
func blockedCalls(t *testing.T, files []string) []string {
	t.Helper()
	var found []string
	for _, path := range files {
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		names := map[string]bool{} // the names the scanned packages are imported by
		for _, imp := range f.Imports {
			pkg, err := strconv.Unquote(imp.Path.Value)
			if err != nil || !slices.Contains(scanned, pkg) {
				continue
			}
			local := filepath.Base(pkg)
			if imp.Name != nil {
				local = imp.Name.Name
			}
			names[local] = true
		}
		if len(names) == 0 {
			continue
		}
		ast.Inspect(f, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if x, ok := sel.X.(*ast.Ident); ok && names[x.Name] && slices.Contains(blocked, sel.Sel.Name) {
				found = append(found, fmt.Sprintf("%s:%d %s.%s", path, fset.Position(sel.Pos()).Line, x.Name, sel.Sel.Name))
			}
			return true
		})
	}
	return found
}

// filesOf are the paths of the Go files of the packages the scan covers.
func filesOf(pkgs []goPackage) []string {
	var files []string
	for _, p := range pkgs {
		if skipped(p) {
			continue
		}
		for _, f := range slices.Concat(p.GoFiles, p.CgoFiles) {
			files = append(files, filepath.Join(p.Dir, f))
		}
	}
	return files
}

// No file the core is built from for Android calls a system call that
// Android's filter blocks. internal/server asked adjtimex for the clock's
// state (clock_linux.go, the second factor's clock check), which ends the
// app on Android 9 and later: GET /api/v1/system, which the web UI polls
// every two seconds, made the call. With the file's constraint
// "!android" taken out, the Android file sets hold it and this test fails.
func TestTheCoreCallsNoSystemCallAndroidBlocks(t *testing.T) {
	t.Parallel()
	for _, target := range [][2]string{{"android", "arm64"}, {"android", "arm"}} {
		t.Run(target[0]+"-"+target[1], func(t *testing.T) {
			t.Parallel()
			files := filesOf(coreDeps(t, target[0], target[1]))
			if len(files) < 150 {
				t.Fatalf("the scan found %d files: it found too little", len(files))
			}
			for _, found := range blockedCalls(t, files) {
				t.Errorf("the core for %s/%s calls a system call that Android's filter blocks: %s", target[0], target[1], found)
			}
		})
	}
}

// The scan sees such a call where it is built: the same scan of the core for
// Linux finds the adjtimex of clock_linux.go. Without this the test above
// could pass for want of looking.
func TestTheScanSeesAdjtimexOnLinux(t *testing.T) {
	t.Parallel()
	found := blockedCalls(t, filesOf(coreDeps(t, "linux", "arm64")))
	if !slices.ContainsFunc(found, func(s string) bool {
		return strings.Contains(s, filepath.Join("internal", "server", "clock_linux.go")) && strings.HasSuffix(s, " unix.Adjtimex")
	}) {
		t.Errorf("the scan of the core for linux/arm64 found %q, and not unix.Adjtimex in internal/server/clock_linux.go", found)
	}
}

// linkedSymbols are the symbols of the program that go build makes of
// pkg, a package of testdata/, for Android on arm64 without cgo (the
// Go code of the core is the same with cgo, which adds the C runtime's
// own and no program start), as the linker kept them: one that no
// reachable code calls is not there.
func linkedSymbols(t *testing.T, pkg string) map[string]bool {
	t.Helper()
	goTool, root := goCommand(t), repoRoot(t)
	exe := filepath.Join(t.TempDir(), pkg)
	build := exec.Command(goTool, "build", "-o", exe, "./app/core/seccomp/testdata/"+pkg)
	build.Dir = root
	build.Env = append(os.Environ(), "GOOS=android", "GOARCH=arm64", "CGO_ENABLED=0", "GOFLAGS=")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build %s for android/arm64: %v\n%s", pkg, err, out)
	}
	out, err := exec.Command(goTool, "tool", "nm", exe).Output()
	if err != nil {
		t.Fatalf("go tool nm %s: %v", pkg, err)
	}
	symbols := map[string]bool{}
	for _, line := range strings.Split(string(out), "\n") {
		if f := strings.Fields(line); len(f) >= 3 {
			symbols[f[2]] = true
		}
	}
	if len(symbols) < 5000 || !symbols["go.metaworx.ch/massimo/internal/serve.Open"] {
		t.Fatalf("go tool nm found %d symbols in %s, and not serve.Open, which the core starts the server by: it found too little", len(symbols), pkg)
	}
	return symbols
}

// startsNoProgram are the symbols by which a Go program starts another, or
// looks a process up by its id: os.StartProcess and what it calls, which
// probe pidfd_send_signal first, and os/exec over it, and adjtimex. On
// Android 8 to 11 the filter does not allow pidfd_send_signal, and Go's
// start of a program has the SIGSYS that follows ended only by a handler
// that a library built for an app does not install (golang/go issue
// 70508), so the first program the core started would end the app. The
// filter leaves them to be: a call does not return an error, it ends the
// process.
var startsNoProgram = []string{
	"os.StartProcess", "os.startProcess", "os.findProcess", "os.ensurePidfd", "os.pidfdFind",
	"os.(*Process).signal", "os.(*Process).wait", "os/exec.(*Cmd).Start", "syscall.forkExec",
	"golang.org/x/sys/unix.Adjtimex",
}

// The core as it is linked for Android starts no program and looks no
// process up: nothing it runs reaches os.StartProcess, os/exec or the
// pidfd probe, which the filter of Android 8 to 11 ends the app on. The
// DNS-01 hook of a certificate (internal/certs, hook_android.go) was the
// one that did; the update's and the installer's starts are in packages the
// server links but never calls. A test links the core, as linkedSymbols
// says, and finds none of the symbols; a second program that starts a
// program itself has all of them, which shows the names are those of this
// Go. It fails with hook_android.go's constraints taken out, where the hook
// is run again.
func TestTheCoreLinksNoProgramStartForAndroid(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("links the core for Android: the full run")
	}
	core, control := linkedSymbols(t, "linkcore"), linkedSymbols(t, "linkcontrol")
	for _, name := range startsNoProgram {
		if !control[name] {
			t.Errorf("a program that starts a program links no %s: the test's name for it is not this Go's", name)
		}
		if core[name] {
			t.Errorf("the core linked for android/arm64 holds %s: a program start or adjtimex is reachable in it", name)
		}
	}
}
