// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package packaging

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// indexRoutes is gh as build.sh --apt-index newest calls it: the releases
// from $FAKE_GH/releases.json, an index from $FAKE_GH/<tag>/.
var indexRoutes = fakeRoutes{
	paths: `"GET repos/"*"/releases?"*) [ ! -e "$FAKE_GH/fail-list" ] || fail "HTTP 502"; answer_pages . "$FAKE_GH/releases.json" ;;`,
	commands: `"release download "*) dir=""; tag="$3"; while [ $# -gt 0 ]; do [ "$1" != --dir ] || dir="$2"; shift; done
	cp "$FAKE_GH/$tag/massimo-apt-index.tar.gz" "$dir/"; exit 0 ;;`,
}

// aptIndex writes a release's apt index with the one suite named.
func aptIndex(t *testing.T, file, suite string) {
	t.Helper()
	deb := []byte("a package of " + suite)
	sum := sha256.Sum256(deb)
	var b bytes.Buffer
	gz := gzip.NewWriter(&b)
	tw := tar.NewWriter(gz)
	for name, body := range map[string]string{
		"apt/pool.tsv":                      "pool/" + suite + "/x.deb\t" + hex.EncodeToString(sum[:]) + "\tincluded\n",
		"apt/pool/" + suite + "/x.deb":      string(deb),
		"apt/dists/" + suite + "/InRelease": suite,
	} {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(body))}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := errors.Join(tw.Close(), gz.Close()); err != nil {
		t.Fatal(err)
	}
	writeTreeFile(t, file, b.Bytes())
}

// TestSiteNewestAptIndex: build.sh takes the apt index made last, so that an
// older line's patch published after a newer release, which holds that
// release too, is the one served; a listing that fails is exit 1, and no
// release with an index is exit 3.
func TestSiteNewestAptIndex(t *testing.T) {
	bash := scriptShell(t)
	indexed := func(tag, at string) map[string]any {
		return map[string]any{"tag_name": tag, "draft": false,
			"assets": []any{map[string]any{"name": "massimo-apt-index.tar.gz", "created_at": at}}}
	}
	older := indexed("v0.18.1", "2026-03-01T00:00:00Z")
	newer := indexed("v0.19.0", "2026-02-01T00:00:00Z")
	for _, tc := range []struct {
		name     string
		releases []any
		failList bool
		code     int
		suite    string
	}{
		{name: "the older line's patch, published later", releases: []any{newer, older}, suite: "older"},
		{name: "the newer one alone", releases: []any{newer}, suite: "newer"},
		{name: "a failed listing", releases: []any{newer}, failList: true, code: 1},
		{name: "no index", releases: []any{}, code: 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeFakeGH(t, dir, indexRoutes)
			writeJSON(t, filepath.Join(dir, "releases.json"), tc.releases)
			aptIndex(t, filepath.Join(dir, "v0.18.1", "massimo-apt-index.tar.gz"), "older")
			aptIndex(t, filepath.Join(dir, "v0.19.0", "massimo-apt-index.tar.gz"), "newer")
			if tc.failList {
				writeTreeFile(t, filepath.Join(dir, "fail-list"), nil)
			}
			out := filepath.Join(dir, "site")
			cmd := exec.Command(bash, "site/build.sh", "--out", out, "--apt-index", "newest", "--no-fdroid", "--no-docs", "--no-rolling")
			cmd.Env = append(os.Environ(), "PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"), "FAKE_GH="+dir)
			log, err := cmd.CombinedOutput()
			var exit *exec.ExitError
			code := 0
			if errors.As(err, &exit) {
				code = exit.ExitCode()
			} else if err != nil {
				t.Fatal(err)
			}
			if code != tc.code {
				t.Fatalf("exit %d, want %d\n%s", code, tc.code, log)
			}
			if tc.suite == "" {
				return
			}
			if got, err := os.ReadFile(filepath.Join(out, "apt", "dists", tc.suite, "InRelease")); err != nil || string(got) != tc.suite {
				t.Errorf("the site has not the %s index: %q, %v\n%s", tc.suite, got, err, log)
			}
		})
	}
}

// TestAptReleasesChanged: apt-build lists the releases before it builds and
// again before it attaches the index, and attaches nothing where a release
// appeared in between or the listing fails.
func TestAptReleasesChanged(t *testing.T) {
	bash := scriptShell(t)
	script := stepScript(t, "release.yml", "Attach the signed index to the release")
	// Listed first, before the choice and publish.sh's own listing: a release
	// published in between is then a change.
	job := workflowJob(t, readWorkflow(t, "release.yml"), "apt-build")
	before := strings.Index(job, `packaging/numbered-releases.sh --tags > "$RUNNER_TEMP/releases.before"`)
	choose := strings.Index(job, "packaging/newer-line.sh ")
	publish := strings.Index(job, "packaging/apt/publish.sh")
	if before < 0 || choose < before || publish < choose {
		t.Errorf("apt-build lists at %d, chooses at %d, publishes at %d: want that order", before, choose, publish)
	}
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name     string
		now      []string
		failList bool
		attached bool
	}{
		{name: "the same releases", now: []string{"v0.19.0", "v0.18.1"}, attached: true},
		{name: "a release appeared", now: []string{"v0.19.1", "v0.19.0", "v0.18.1"}},
		{name: "a failed listing", now: []string{"v0.19.0", "v0.18.1"}, failList: true},
	} {
		dir := t.TempDir()
		writeFakeGH(t, dir, fakeRoutes{paths: releaseRoutes.paths,
			commands: `"release upload "*) echo "$*" >>"$FAKE_GH/uploads"; exit 0 ;;`})
		releases := []apiRelease{}
		for _, tag := range tc.now {
			releases = append(releases, release(tag))
		}
		releases = append(releases, apiRelease{Tag: "release/devel", Assets: []apiAsset{}})
		writeJSON(t, filepath.Join(dir, "releases.json"), releases)
		writeTreeFile(t, filepath.Join(dir, "releases.before"), []byte("v0.18.1\nv0.19.0\n"))
		if tc.failList {
			writeTreeFile(t, filepath.Join(dir, "fail-list"), nil)
		}
		cmd := exec.Command(bash, "-e", "-c", script)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"),
			"FAKE_GH="+dir, "GITHUB_REPOSITORY=metaworx/massimo", "RUNNER_TEMP="+dir, "TAG=v0.18.1")
		out, err := cmd.CombinedOutput()
		_, uploaded := os.Stat(filepath.Join(dir, "uploads"))
		if (err == nil) != tc.attached || (uploaded == nil) != tc.attached {
			t.Errorf("%s: %v, uploaded %v, want %v\n%s", tc.name, err, uploaded == nil, tc.attached, out)
		}
	}
}

// TestSiteForAnOlderLine: the site is deployed for a release of an older line
// too, its repositories holding every release.
func TestSiteForAnOlderLine(t *testing.T) {
	wf := readWorkflow(t, "release.yml")
	lacks(t, "release.yml", wf, "outputs.newest", "steps.newest", `"newest=`)
	site := workflowJob(t, wf, "site")
	cond, _, _ := strings.Cut(site, "permissions:")
	lacks(t, "Site's condition", cond, "newest")
	wants(t, "Sign and publish", workflowJob(t, wf, "sign"), "NEWER_OF_FLAVOUR=")
}

// TestSiteTakesTheIndexMadeLast: a release's Site hands site.yml no artifact,
// so that a re-run of an older release's run deploys nothing stale over a
// newer release.
func TestSiteTakesTheIndexMadeLast(t *testing.T) {
	site := workflowJob(t, readWorkflow(t, "release.yml"), "site")
	wants(t, "Site", site, "      apt-artifact: ''\n", "      fdroid-artifact: ''\n")
}
