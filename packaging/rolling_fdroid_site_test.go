// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package packaging

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The site and CI's part of the rolling F-Droid repository (AP MobileApp,
// Block 24, part 4): site.yml asks build.sh for the newest rolling index in
// every run, and ci.yml's Debian package job runs the rolling repository's
// two tests. The step's script runs here as GitHub runs it, with build.sh
// replaced by a stub that logs its arguments.

// TestRollingFdroidSite: site.yml's build step asks build.sh for the newest
// rolling index in every run, with the apt repository and the numbered
// F-Droid repository's two ways (a release's artifact, the newest index),
// and ci.yml's Debian package job runs both tests of the rolling repository
// beside the numbered one's.
func TestRollingFdroidSite(t *testing.T) {
	build := stepScript(t, "site.yml", "Build the site")
	for _, tc := range []struct {
		name, apt, fdroid string
		want              string
	}{
		{"the newest of both", "", "", "--out site --apt-index newest --fdroid-index newest --fdroid-rolling-index newest"},
		{"a release's repositories", "apt", "fdroid", "--out site --apt apt-built --fdroid fdroid-built --fdroid-rolling-index newest"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir, env := rollingTree(t)
			stub := "#!/usr/bin/env bash\necho \"$*\" >>\"$STUB_LOG/build\"\n"
			if err := os.MkdirAll(filepath.Join(dir, "packaging/site"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "packaging/site/build.sh"), []byte(stub), 0o755); err != nil {
				t.Fatal(err)
			}
			outputs := runRollingStep(t, dir, env, build, "APT_ARTIFACT="+tc.apt, "FDROID_ARTIFACT="+tc.fdroid, "GH_TOKEN=token")
			if got := readLog(t, dir, "build"); !slices.Equal(got, []string{tc.want}) {
				t.Errorf("build.sh was called as %q, want %q", got, tc.want)
			}
			if outputs["built"] != "true" {
				t.Errorf("outputs are %v, want built=true", outputs)
			}
		})
	}

	deb := stepScript(t, "ci.yml", "Make and sign the F-Droid repositories with throwaway keys")
	for _, target := range []string{"make fdroid-test\n", "make fdroid-rolling-test\n", "make fdroid-rolling-site-test\n"} {
		if !strings.Contains(deb, target) {
			t.Errorf("ci.yml's Debian package job does not run %q", strings.TrimSpace(target))
		}
	}
}

// The stand-ins of TestRollingFdroidTestsShareOneVenv: python3 makes a
// virtual environment whose pip logs, and make logs what it was asked for
// and the FDROID_VENV it was given.
const (
	stubVenvPython = `#!/usr/bin/env bash
printf 'python3 %s\n' "$*" >>"$STUB_LOG/venv"
[ "$1 $2" = "-m venv" ] || exit 2
mkdir -p "$3/bin"
printf '#!/usr/bin/env bash\nprintf "pip %%s\\n" "$*" >>"$STUB_LOG/venv"\n' >"$3/bin/pip"
chmod +x "$3/bin/pip"
`
	stubVenvMake = `#!/usr/bin/env bash
printf '%s %s\n' "$*" "${FDROID_VENV:-unset}" >>"$STUB_LOG/make"
`
)

// TestRollingFdroidTestsShareOneVenv: ci.yml's step makes ONE virtual
// environment, installs fdroidserver into it from the hashed requirements
// and gives it to the three tests as FDROID_VENV, which each makes for
// itself only where it is run alone, so that the install is not made three
// times.
func TestRollingFdroidTestsShareOneVenv(t *testing.T) {
	deb := stepScript(t, "ci.yml", "Make and sign the F-Droid repositories with throwaway keys")
	dir, env := rollingTree(t)
	for name, content := range map[string]string{"bin/python3": stubVenvPython, "bin/make": stubVenvMake} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(dir, "sdk/build-tools/36.0.0"), 0o755); err != nil {
		t.Fatal(err)
	}
	tmp := filepath.Join(dir, "tmp")
	runRollingStep(t, dir, env, deb, "JAVA_HOME_17_X64="+dir+"/jdk", "ANDROID_HOME="+dir+"/sdk")
	venv := filepath.Join(tmp, "fdroid-venv")
	wantVenv := []string{
		"python3 -m venv " + venv,
		"pip install --disable-pip-version-check -q --timeout 120 --retries 5 --require-hashes -r packaging/fdroid/requirements.txt",
	}
	if got := readLog(t, dir, "venv"); !slices.Equal(got, wantVenv) {
		t.Errorf("the step made the environment as %q, want %q", got, wantVenv)
	}
	wantMake := []string{"fdroid-test " + venv, "fdroid-rolling-test " + venv, "fdroid-rolling-site-test " + venv}
	if got := readLog(t, dir, "make"); !slices.Equal(got, wantMake) {
		t.Errorf("the step ran %q, want %q", got, wantMake)
	}
}
