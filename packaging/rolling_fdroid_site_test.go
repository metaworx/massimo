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
