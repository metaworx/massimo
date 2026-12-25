// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package packaging

import (
	"archive/zip"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// writeZip writes an APK or an AAB of the test's own at path: a zip that
// holds the entries named, each with its name as its content.
func writeZip(t *testing.T, path string, entries ...string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z := zip.NewWriter(f)
	for _, name := range entries {
		w, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(name)); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
}

// TestAppLibs: packaging/app-libs.sh passes an app that holds no library of
// the core, whatever other native library it holds, and fails one that
// holds it, of any ABI, in an APK or an AAB; it passes an add-on that holds
// the core's library of the ABIs named and no native library of another,
// and fails one with none, with another ABI, without the library of one
// named, or one it cannot list (AP MobileApp v2.0, Block 7, D204-J).
func TestAppLibs(t *testing.T) {
	bash := scriptShell(t)
	if _, err := exec.LookPath("unzip"); err != nil {
		t.Skip("no unzip")
	}
	script, err := filepath.Abs("app-libs.sh")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	apk := func(name string, libs ...string) string {
		t.Helper()
		path := filepath.Join(dir, name)
		writeZip(t, path, append([]string{"classes.dex", "assets/lib/x86/libgojni.so.txt"}, libs...)...)
		return path
	}
	const (
		arm64 = "lib/arm64-v8a/libgojni.so"
		x8664 = "lib/x86_64/libgojni.so"
		four  = "armeabi-v7a,arm64-v8a,x86,x86_64"
	)
	all := []string{"lib/armeabi-v7a/libgojni.so", arm64, "lib/x86/libgojni.so", x8664}
	bare := apk("bare.apk")
	other := apk("other-lib.apk", "lib/arm64-v8a/libandroidx.graphics.path.so")
	core := apk("core.apk", arm64)
	coreAndOther := apk("core-and-other.apk", arm64, "lib/arm64-v8a/libx.so")
	aab := apk("core.aab", "base/lib/arm64-v8a/libgojni.so")
	notZip := filepath.Join(dir, "not-a.apk")
	if err := os.WriteFile(notZip, []byte("unsigned\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		args []string
		ok   bool
		says string
	}{
		{"an app without any library", []string{"none", bare}, true, "holds no library of the core"},
		{"an app with another library", []string{"none", other}, true, "holds no library of the core"},
		{"an app with the core", []string{"none", core}, false, "holds the core's library, which the add-on Massimo Server alone carries: " + arm64},
		{"an app with the core of x86", []string{"none", apk("app-x86.apk", "lib/x86/libgojni.so")}, false, "lib/x86/libgojni.so"},
		{"an AAB with the core", []string{"none", aab}, false, "base/lib/arm64-v8a/libgojni.so"},
		{"the second of two files with the core", []string{"none", bare, core}, false, "core.apk holds the core's library"},
		{"a file that is no zip", []string{"none", notZip}, false, "cannot be listed"},
		{"a file that is not there", []string{"none", filepath.Join(dir, "gone.apk")}, false, "cannot be listed"},

		{"a release's add-on", []string{"core", "arm64-v8a", core}, true, "holds the core's library for arm64-v8a alone"},
		{"one with a second library of arm64", []string{"core", "arm64-v8a", coreAndOther}, true, ""},
		{"an AAB of arm64", []string{"core", "arm64-v8a", aab}, true, ""},
		{"no library at all", []string{"core", "arm64-v8a", bare}, false, "for no ABI, and not for arm64-v8a alone"},
		{"a second ABI", []string{"core", "arm64-v8a", apk("two.apk", arm64, x8664)}, false, "arm64-v8a,x86_64, and not for arm64-v8a alone"},
		{"another ABI alone", []string{"core", "arm64-v8a", apk("x86.apk", x8664)}, false, "x86_64, and not for arm64-v8a alone"},
		{"another library of another ABI", []string{"core", "arm64-v8a", apk("foreign.apk", arm64, "lib/x86/libx.so")}, false, "arm64-v8a,x86, and not for"},
		{"arm64 without the core", []string{"core", "arm64-v8a", other}, false, "holds no lib/arm64-v8a/libgojni.so"},
		{"CI's add-on, the four ABIs", []string{"core", four, apk("four.apk", all...)}, true, "holds the core's library for arm64-v8a,armeabi-v7a,x86,x86_64 alone"},
		{"three of the four", []string{"core", four, apk("three.apk", all[:3]...)}, false, "and not for"},

		{"no arguments", nil, false, "usage:"},
		{"a mode of no kind", []string{"some", core}, false, "usage:"},
		{"no file", []string{"none"}, false, "usage:"},
		{"core without a file", []string{"core", "arm64-v8a"}, false, "usage:"},
		{"an ABI that is no name", []string{"core", "arm64-v8a, x86", core}, false, "usage:"},
		{"a pattern as an ABI", []string{"core", "arm.*", core}, false, "usage:"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, err := exec.Command(bash, append([]string{script}, tc.args...)...).CombinedOutput()
			if _, exit := err.(*exec.ExitError); err != nil && !exit {
				t.Fatal(err)
			}
			if (err == nil) != tc.ok || !strings.Contains(string(out), tc.says) {
				t.Errorf("app-libs.sh %q passed %v, want %v with %q:\n%s", tc.args, err == nil, tc.ok, tc.says, out)
			}
		})
	}
}
