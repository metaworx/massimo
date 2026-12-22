// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package packaging

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"text/template"

	"go.metaworx.ch/massimo/internal/credits"
)

// makeIn runs the repository's Makefile with args in env (the machine's
// environment but for make's own variables, which a test run under make
// would pass on), and returns its output and whether it succeeded; it
// skips where the machine has no make.
func makeIn(t *testing.T, env []string, args ...string) (string, bool) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the apps' cores are bound on Linux and macOS")
	}
	makeCmd, err := exec.LookPath("make")
	if err != nil {
		t.Skip("no make")
	}
	top, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(makeCmd, append([]string{"--no-print-directory", "-C", top}, args...)...)
	for _, kv := range os.Environ() {
		if k, _, _ := strings.Cut(kv, "="); k != "MAKEFLAGS" && k != "MFLAGS" && k != "MAKELEVEL" && k != "MAKEOVERRIDES" {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	cmd.Env = append(cmd.Env, env...)
	out, err := cmd.CombinedOutput()
	return string(out), err == nil
}

// bindLine is the line of the dry run of a target (make -n) that runs
// gomobile bind.
func bindLine(t *testing.T, env []string, args ...string) string {
	t.Helper()
	out, ok := makeIn(t, env, append([]string{"-n"}, args...)...)
	if !ok {
		t.Fatalf("make -n %s:\n%s", strings.Join(args, " "), out)
	}
	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, "gomobile bind") {
			return line
		}
	}
	t.Fatalf("make -n %s runs no gomobile bind:\n%s", strings.Join(args, " "), out)
	return ""
}

// ldflagsOf is the value of the -ldflags="..." of a bind line.
func ldflagsOf(t *testing.T, line string) string {
	t.Helper()
	m := regexp.MustCompile(`-ldflags="([^"]*)"`).FindStringSubmatch(line)
	if m == nil {
		t.Fatalf("no -ldflags=\"...\" in %s", line)
	}
	return m[1]
}

// pageSize is the linker flag that gives a library the 16 KB pages that
// Android 15 maps it in, and lint's Aligned16KB asks of an app that
// targets it.
const pageSize = "-extldflags=-Wl,-z,max-page-size=16384"

// TestAppCoreAndroidBindHas16KBPages: the Android bind passes the
// linker's page size inside its -ldflags, beside the flags that make the
// .aar the same bytes at any path (-s -w, no build ID, no build
// information), and the iOS bind does not (AP MobileApp v2.0, Block 7).
func TestAppCoreAndroidBindHas16KBPages(t *testing.T) {
	android := ldflagsOf(t, bindLine(t, nil, "app-core-android"))
	wants(t, "the Android bind's -ldflags", android, pageSize, "-s -w", "-buildid=", "-X=runtime.modinfo=")
	ios := ldflagsOf(t, bindLine(t, nil, "app-core-ios"))
	wants(t, "the iOS bind's -ldflags", ios, "-s -w", "-buildid=", "-X=runtime.modinfo=")
	lacks(t, "the iOS bind's -ldflags", ios, "max-page-size", "extldflags")
}

// TestAppCoreAndroidTargets: the Android bind builds the four ABIs
// (gomobile's android) unless APP_CORE_ANDROID_TARGETS names others, as
// an emulator's x86-64 alone; the iOS bind does not read it.
func TestAppCoreAndroidTargets(t *testing.T) {
	for _, tc := range []struct{ name, set, want string }{
		{"default", "", " -target android -androidapi 26 "},
		{"one", "APP_CORE_ANDROID_TARGETS=android/amd64", " -target android/amd64 -androidapi 26 "},
		{"two", "APP_CORE_ANDROID_TARGETS=android/arm64,android/amd64", " -target android/arm64,android/amd64 -androidapi 26 "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var env []string
			if tc.set != "" {
				env = []string{tc.set}
			}
			line := bindLine(t, env, "app-core-android")
			wants(t, "the Android bind", line, tc.want)
			if ios := bindLine(t, env, "app-core-ios"); !strings.Contains(ios, " -target ios,iossimulator ") {
				t.Errorf("the iOS bind follows APP_CORE_ANDROID_TARGETS: %s", ios)
			}
		})
	}
}

// TestAppCoreAndroidNamesWhatIsMissing: a machine without an NDK or an
// SDK platform is told so before anything is built, in the words of the
// target (docs/app.md, "The core").
func TestAppCoreAndroidNamesWhatIsMissing(t *testing.T) {
	sdk := t.TempDir()
	env := []string{"ANDROID_HOME=" + sdk, "ANDROID_NDK_HOME="}
	out, ok := makeIn(t, env, "-o", "ui", "app-core-android")
	if ok {
		t.Fatalf("make app-core-android passed without an NDK:\n%s", out)
	}
	wants(t, "the message without an NDK", out, "app-core-android: no Android NDK: set ANDROID_NDK_HOME, or install one under ANDROID_HOME/ndk/")
	ndk := t.TempDir()
	out, ok = makeIn(t, append(env, "ANDROID_NDK_HOME="+ndk), "-o", "ui", "app-core-android")
	if ok {
		t.Fatalf("make app-core-android passed without an SDK platform:\n%s", out)
	}
	wants(t, "the message without a platform", out, "app-core-android: no Android SDK platform (platforms/android-<n>/android.jar) under ANDROID_HOME")
}

// fakeGoList is the environment that puts a go command first on the PATH
// which answers a go list of the core, whatever flags it has, with out and
// the exit status given, and hands every other go command to the real one.
func fakeGoList(t *testing.T, out string, status int) []string {
	t.Helper()
	realGo, err := exec.LookPath("go")
	if err != nil {
		t.Skip("no go command")
	}
	dir := t.TempDir()
	script := "#!/bin/sh\n" +
		"case \"$*\" in\n" +
		"*./app/core*) printf '%s\\n' \"$FAKE_GO_LIST\"; exit \"$FAKE_GO_STATUS\" ;;\n" +
		"esac\n" +
		"exec \"$REAL_GO\" \"$@\"\n"
	if err := os.WriteFile(filepath.Join(dir, "go"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return []string{"PATH=" + dir + string(os.PathListSeparator) + os.Getenv("PATH"), "REAL_GO=" + realGo,
		"FAKE_GO_LIST=" + out, "FAKE_GO_STATUS=" + strconv.Itoa(status)}
}

// TestAppCoreCreditsNeedAGoListThatSucceeded: the modules the bind hands the
// credits are those of a go list that succeeded. One that failed after it had
// named some modules gives no bind and says so in the words of the target,
// as one that named none does, and not a bind with a part of the list, which
// the -X of the credits would carry without a word (AP MobileApp v2.0,
// Block 7).
func TestAppCoreCreditsNeedAGoListThatSucceeded(t *testing.T) {
	for _, target := range []string{"app-core-android", "app-core-ios"} {
		t.Run(target, func(t *testing.T) {
			line := bindLine(t, fakeGoList(t, "example.org/b@v2.0.0\nexample.org/a@v1.0.0", 0), target)
			wants(t, "the bind's -ldflags after a go list that succeeded", ldflagsOf(t, line), "-X=go.metaworx.ch/massimo/internal/credits.coreModules=example.org/a@v1.0.0,example.org/b@v2.0.0,")
			for _, tc := range []struct{ name, out string }{
				{"part of the modules", "example.org/a@v1.0.0"},
				{"none", ""},
			} {
				out, ok := makeIn(t, fakeGoList(t, tc.out, 1), "-n", target)
				if ok {
					t.Errorf("a go list that failed with %s gave a bind:\n%s", tc.name, out)
				}
				wants(t, "make -n "+target+" after a go list that failed with "+tc.name, out, target+": go list failed or found no module of the core")
				lacks(t, "make -n "+target+" after a go list that failed with "+tc.name, out, "gomobile bind")
			}
		})
	}
}

// moduleTemplate is the Makefile's APP_CORE_MODULE, the go list template
// that gives a module of the core as path@version for the credits.
func moduleTemplate(t *testing.T) *template.Template {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^APP_CORE_MODULE = (.+)$`).FindSubmatch(b)
	if m == nil {
		t.Fatal("the Makefile has no APP_CORE_MODULE")
	}
	tpl, err := template.New("module").Parse(string(m[1]))
	if err != nil {
		t.Fatal(err)
	}
	return tpl
}

// TestAppCoreModuleTemplate: what the template says of each kind of
// package go list -deps finds: a module as path@version; a module that
// go.mod's replace gives a release of another module the replacement's
// version, and one that it gives a directory the version go.mod requires
// (internal/credits' built does the same); nothing for the main module's
// packages and the standard library's.
func TestAppCoreModuleTemplate(t *testing.T) {
	type module struct {
		Path, Version string
		Main          bool
		Replace       *module
	}
	type pkg struct{ Module *module }
	tpl := moduleTemplate(t)
	for _, tc := range []struct {
		name string
		in   pkg
		want string
	}{
		{"module", pkg{&module{Path: "example.org/a", Version: "v1.2.0"}}, "example.org/a@v1.2.0"},
		{"pseudo-version", pkg{&module{Path: "example.org/b", Version: "v0.0.0-20261105190815-95be04a983b8"}}, "example.org/b@v0.0.0-20261105190815-95be04a983b8"},
		{"release replaced", pkg{&module{Path: "example.org/c", Version: "v1.0.0", Replace: &module{Path: "example.org/other", Version: "v1.0.1-patched"}}}, "example.org/c@v1.0.1-patched"},
		{"directory replaced", pkg{&module{Path: "example.org/d", Version: "v0.5.0", Replace: &module{Path: "./third_party/d"}}}, "example.org/d@v0.5.0"},
		{"main module", pkg{&module{Path: "go.metaworx.ch/massimo", Main: true}}, ""},
		{"standard library", pkg{}, ""},
	} {
		var out bytes.Buffer
		if err := tpl.Execute(&out, tc.in); err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if out.String() != tc.want {
			t.Errorf("%s: %q, want %q", tc.name, out.String(), tc.want)
		}
	}
}

// goOut runs the go command in the repository's top with the environment
// additions and returns its standard output; a failure fails the test.
func goOut(t *testing.T, env []string, args ...string) string {
	t.Helper()
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Skip("no go command")
	}
	top, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(goTool, args...)
	cmd.Dir = top
	cmd.Env = append(os.Environ(), env...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go %s: %v\n%s", strings.Join(args, " "), err, stderr.String())
	}
	return string(out)
}

// TestAppCoreCreditsShowVersions: a program linked with the flags each
// bind of the Makefile gives the core has no build information, as the
// core has none, and its credits still name every module the core links
// with the version go.mod gives it, which is what the page of the server
// in the app shows: golang.org/x/mobile, which the massimo binary does not
// link, among them, and no module the core does not link.
func TestAppCoreCreditsShowVersions(t *testing.T) {
	for _, tc := range []struct{ target, goos, bind string }{
		{"app-core-android", "android", "golang.org/x/mobile/bind/java"},
		{"app-core-ios", "ios", "golang.org/x/mobile/bind/objc"},
	} {
		t.Run(tc.target, func(t *testing.T) {
			ldflags := ldflagsOf(t, bindLine(t, nil, tc.target))
			dir := t.TempDir()
			bin := filepath.Join(dir, "creditsjson")
			goOut(t, []string{"GOOS=", "GOARCH=", "GOARM=", "CGO_ENABLED=0"}, "build", "-ldflags", ldflags, "-o", bin, "./packaging/testdata/creditsjson")
			cmd := exec.Command(bin)
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			served, err := cmd.Output()
			if err != nil {
				t.Fatalf("the program: %v\n%s", err, stderr.String())
			}
			if got := strings.TrimSpace(stderr.String()); got != "buildinfo=false" {
				t.Fatalf("the program says %q, want buildinfo=false: the flags leave the build information out", got)
			}
			list, err := credits.Parse(served)
			if err != nil {
				t.Fatal(err)
			}
			// What go list says the core links, with the versions go.mod gives.
			want := map[string]string{}
			listed := goOut(t, []string{"GOOS=" + tc.goos, "GOARCH=arm64", "CGO_ENABLED=1"}, "list", "-deps", "-f",
				"{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}}{{end}}{{end}}", "./app/core", tc.bind)
			for _, line := range strings.Split(listed, "\n") {
				if path, version, ok := strings.Cut(line, " "); ok {
					want[path] = version
				}
			}
			if len(want) < 30 || want["golang.org/x/mobile"] == "" {
				t.Fatalf("go list found %d modules of the core, golang.org/x/mobile among them: %v", len(want), want["golang.org/x/mobile"] != "")
			}
			for _, e := range list.Entries {
				if e.Kind != credits.KindModule {
					continue
				}
				if e.Version != want[e.Name] {
					t.Errorf("%s: version %q in the credits, want %q (empty where the core does not link the module)", e.Name, e.Version, want[e.Name])
				}
				delete(want, e.Name)
			}
			for path := range want {
				t.Errorf("%s is linked into the core and has no entry in the credits", path)
			}
		})
	}
}
