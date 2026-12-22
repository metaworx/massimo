// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package packaging

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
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
