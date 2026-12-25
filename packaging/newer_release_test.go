// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package packaging

import (
	"os/exec"
	"runtime"
	"strings"
	"testing"
)

// TestNewerRelease: newer-release.sh names the newest version tag newer than
// the one released, of one flavour where asked, so that a release of an
// older line leaves the release branch, the formula and the site alone.
func TestNewerRelease(t *testing.T) {
	t.Parallel()
	if runtime.GOOS != "linux" {
		t.Skip("the release runs on Linux, which has dpkg")
	}
	if _, err := exec.LookPath("dpkg"); err != nil {
		t.Skip("no dpkg")
	}
	const tags = "v0.17.0-alpha.1\n0123\trefs/tags/v0.17.0-alpha.2\nv0.18.0-alpha.4\n" +
		"v0.18.0-alpha.10\nrelease/devel\n"
	for _, c := range []struct {
		name, tags string
		args       []string
		want       string
	}{
		{"an older line", tags, []string{"v0.17.0-alpha.2"}, "v0.18.0-alpha.10"},
		{"an older line, its flavour", tags, []string{"v0.17.0-alpha.2", "alpha"}, "v0.18.0-alpha.10"},
		{"the newest", tags, []string{"v0.18.0-alpha.10", "alpha"}, ""},
		{"no newer one of the flavour", tags, []string{"v0.17.1-beta.1", "beta"}, ""},
		{"a release after its pre-release", "v1.0.0\n", []string{"v1.0.0-rc.1"}, "v1.0.0"},
		{"a stable flavour", "v1.0.0\nv1.1.0-alpha.1\n", []string{"v0.9.0", "stable"}, "v1.0.0"},
	} {
		cmd := exec.Command("bash", append([]string{"newer-release.sh"}, c.args...)...)
		cmd.Stdin = strings.NewReader(c.tags)
		out, err := cmd.CombinedOutput()
		if got := strings.TrimSpace(string(out)); err != nil || got != c.want {
			t.Errorf("%s: %v: %q, %v; want %q", c.name, c.args, got, err, c.want)
		}
	}
}
