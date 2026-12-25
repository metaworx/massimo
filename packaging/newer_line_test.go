// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package packaging

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// newerCommit is the commit the newer release's manifest names.
const newerCommit = "0123456789abcdef0123456789abcdef01234567"

// apiAsset and apiRelease are a release as the API lists it.
type apiAsset struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type apiRelease struct {
	Tag    string     `json:"tag_name"`
	Draft  bool       `json:"draft"`
	Assets []apiAsset `json:"assets"`
}

// releaseRoutes is gh as numbered-releases.sh and newer-line.sh call it: the
// releases from $FAKE_GH/releases.json, an asset from $FAKE_GH/<tag>/<name>.
var releaseRoutes = fakeRoutes{
	each: `logcall`,
	paths: `
"GET repos/"*"/releases?"*) [ ! -e "$FAKE_GH/fail-list" ] || fail "HTTP 502"; answer_pages . "$FAKE_GH/releases.json" ;;
"GET https://api.example.invalid/assets/"*)
	[ "$accept" = "Accept: application/octet-stream" ] || fail "asked for the asset's JSON, not its bytes"
	f="$FAKE_GH/${path#*assets/}"; [ -e "$f" ] || not_found; cat "$f" ;;
`,
}

// release is a release of the fake's list carrying the assets named.
func release(tag string, assets ...string) apiRelease {
	r := apiRelease{Tag: tag, Assets: []apiAsset{}}
	for _, a := range assets {
		r.Assets = append(r.Assets, apiAsset{Name: a, URL: "https://api.example.invalid/assets/" + tag + "/" + a})
	}
	return r
}

// newerLineTree is a tree with the scripts and a release key of the test's
// own, and the fake gh's directory.
type newerLineTree struct {
	root, gh, bash string
	key            ed25519.PrivateKey
}

func newNewerLineTree(t *testing.T) newerLineTree {
	t.Helper()
	bash := scriptShell(t)
	if runtime.GOOS != "linux" {
		t.Skip("the release runs on Linux, which has dpkg")
	}
	for _, tool := range []string{"dpkg", "openssl"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip("no " + tool)
		}
	}
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		t.Fatal(err)
	}
	tree := newerLineTree{root: t.TempDir(), bash: bash, key: key}
	tree.gh = filepath.Join(tree.root, "gh")
	files := map[string][]byte{"internal/update/release-key.pem": pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der})}
	for _, name := range []string{"newer-line.sh", "numbered-releases.sh", "newer-release.sh"} {
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		files["packaging/"+name] = b
	}
	for name, b := range files {
		writeTreeFile(t, filepath.Join(tree.root, name), b)
	}
	if err := os.MkdirAll(tree.gh, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFakeGH(t, tree.gh, releaseRoutes)
	return tree
}

// writeTreeFile writes an executable file, its directories first.
func writeTreeFile(t *testing.T, file string, b []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, b, 0o755); err != nil {
		t.Fatal(err)
	}
}

// manifest publishes a release's manifest, signed with key.
func (tree newerLineTree) manifest(t *testing.T, tag, body string, key ed25519.PrivateKey) {
	t.Helper()
	writeTreeFile(t, filepath.Join(tree.gh, tag, "massimo-release.json"), []byte(body))
	sig := base64.StdEncoding.EncodeToString(ed25519.Sign(key, []byte(body))) + "\n"
	writeTreeFile(t, filepath.Join(tree.gh, tag, "massimo-release.json.sig"), []byte(sig))
}

// run runs the script of packaging given for v0.18.1 and returns its stdout,
// stderr, the step's summary and whether it succeeded.
func (tree newerLineTree) run(t *testing.T, releases []apiRelease) (out, stderr, summary string, ok bool) {
	t.Helper()
	writeJSON(t, filepath.Join(tree.gh, "releases.json"), releases)
	sum := filepath.Join(tree.root, "summary.md")
	_ = os.Remove(sum)
	cmd := exec.Command(tree.bash, filepath.Join(tree.root, "packaging", "newer-line.sh"), "v0.18.1", "massimo-apt-index.tar.gz")
	cmd.Env = append(os.Environ(), "PATH="+tree.gh+string(os.PathListSeparator)+os.Getenv("PATH"),
		"FAKE_GH="+tree.gh, "GITHUB_REPOSITORY=metaworx/massimo", "GITHUB_STEP_SUMMARY="+sum)
	var o, e strings.Builder
	cmd.Stdout, cmd.Stderr = &o, &e
	err := cmd.Run()
	b, _ := os.ReadFile(sum)
	return o.String(), e.String(), string(b), err == nil
}

// TestNewerLine: newer-line.sh keeps the run's own tree where no newer release
// is out, takes the commit of the newest newer release that carries the index
// from its signed manifest, and fails on anything that does not check out.
func TestNewerLine(t *testing.T) {
	const index, man, sig = "massimo-apt-index.tar.gz", "massimo-release.json", "massimo-release.json.sig"
	good := `{"tag": "v0.19.0", "commit": "` + newerCommit + `"}`
	newer := []apiRelease{release("v0.18.1", index), release("v0.19.0", index, man, sig)}
	own := "state=own\ndir=.\ncommit=\ntag=\n"
	chosen := "state=newer\ndir=newer-line\ncommit=" + newerCommit + "\ntag=v0.19.0\n"
	for _, tc := range []struct {
		name     string
		releases []apiRelease
		manifest string // v0.19.0's; "" for none
		foreign  bool   // signed by another key
		failList bool
		want     string // stdout of a success
		failure  string // in stderr of a failure
	}{
		{name: "no newer release", releases: []apiRelease{release("v0.18.1", index), release("v0.17.0")}, want: own},
		{name: "a draft and a rolling release are none", releases: []apiRelease{{Tag: "v0.19.0", Draft: true, Assets: []apiAsset{}}, release("release/devel", index)}, want: own},
		{name: "a newer release", releases: newer, manifest: good, want: chosen},
		{name: "the newest that carries the index", releases: append([]apiRelease{release("v0.20.0-alpha.1")}, newer...), manifest: good, want: chosen},
		{name: "none carries the index", releases: []apiRelease{release("v0.19.0", man, sig)}, want: "state=none\ndir=.\ncommit=\ntag=\n"},
		{name: "another release's manifest", releases: newer, manifest: `{"tag": "v0.18.0", "commit": "` + newerCommit + `"}`, failure: "v0.18.0's"},
		{name: "no manifest", releases: []apiRelease{release("v0.19.0", index)}, failure: "has no massimo-release.json"},
		{name: "no signature", releases: []apiRelease{release("v0.19.0", index, man)}, manifest: good, failure: "has no massimo-release.json.sig"},
		{name: "a foreign signature", releases: newer, manifest: good, foreign: true, failure: "not signed by the release key"},
		{name: "a short commit", releases: newer, manifest: `{"tag": "v0.19.0", "commit": "0123abc"}`, failure: "no full commit"},
		{name: "a ref as the commit", releases: newer, manifest: `{"tag": "v0.19.0", "commit": "` + newerCommit + `\nmain"}`, failure: "no full commit"},
		{name: "no commit", releases: newer, manifest: `{"tag": "v0.19.0"}`, failure: "names no commit"},
		{name: "a manifest not downloaded", releases: newer, failure: "is not downloaded"},
		{name: "a failed listing", releases: newer, failList: true, failure: "not listed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tree := newNewerLineTree(t)
			key := tree.key
			if tc.foreign {
				_, key, _ = ed25519.GenerateKey(rand.Reader)
			}
			if tc.manifest != "" {
				tree.manifest(t, "v0.19.0", tc.manifest, key)
			}
			if tc.failList {
				writeTreeFile(t, filepath.Join(tree.gh, "fail-list"), nil)
			}
			out, stderr, summary, ok := tree.run(t, tc.releases)
			if tc.failure != "" {
				if ok || out != "" || !strings.Contains(stderr, tc.failure) {
					t.Errorf("ok %v, stdout %q, stderr %q; want a failure saying %q", ok, out, stderr, tc.failure)
				}
				return
			}
			if !ok || out != tc.want {
				t.Errorf("ok %v: %q, want %q\n%s", ok, out, tc.want, stderr)
			}
			if tc.want == chosen {
				wants(t, "the summary", summary, "v0.19.0", newerCommit)
			}
		})
	}
}

// TestNewerLineBothJobs: Sign the F-Droid repository signs only where it
// chooses the scripts that Index the F-Droid repository recorded.
func TestNewerLineBothJobs(t *testing.T) {
	bash := scriptShell(t)
	script := stepScript(t, "release.yml", "Check that both jobs chose the same scripts")
	const own = "89abcdef0123456789abcdef0123456789abcdef"
	for _, tc := range []struct {
		name, made, state, commit string
		ok                        bool
	}{
		{"both the run's own", own, "own", "", true},
		{"both the newer", newerCommit, "newer", newerCommit, true},
		{"a release published in between", own, "newer", newerCommit, false},
		{"the newer one gone", newerCommit, "own", "", false},
		{"no scripts here", own, "none", "", false},
		{"nothing recorded", "", "own", "", false},
		{"no commit recorded", "main\n::warning::x", "own", "", false},
	} {
		dir := t.TempDir()
		if tc.made != "" {
			writeTreeFile(t, filepath.Join(dir, "fdroid-index", "scripts-commit"), []byte(tc.made+"\n"))
		}
		cmd := exec.Command(bash, "-e", "-c", script)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "STATE="+tc.state, "COMMIT="+tc.commit, "SHA="+own)
		out, err := cmd.CombinedOutput()
		if (err == nil) != tc.ok {
			t.Errorf("%s: %v, want ok %v\n%s", tc.name, err, tc.ok, out)
		}
		lacks(t, tc.name, string(out), "::warning::x")
	}
}

// TestNewerLineWorkflow: the three jobs choose their scripts, check the
// chosen commit out without credentials and run everything that belongs to a
// line from there; no step of the signing job's choice may continue on error.
func TestNewerLineWorkflow(t *testing.T) {
	wf := readWorkflow(t, "release.yml")
	for job, scripts := range map[string][]string{
		"apt-build": {`"$SCRIPTS/packaging/apt/publish.sh" --out site`},
		"fdroid-index": {`"$SCRIPTS/packaging/fdroid/publish.sh" --out fdroid-out --cert "$SCRIPTS/app/android/signing/fdroid-cert.pem"`,
			`-r "$SCRIPTS/packaging/fdroid/requirements.txt"`, `[ ! -f "$SCRIPTS/app/android/signing/fdroid-cert.pem" ]`,
			`"${COMMIT:-$SHA}" > fdroid-out/scripts-commit`},
		"fdroid-sign": {`"$SCRIPTS/packaging/fdroid/sign.sh" --in fdroid-index`, `--cert "$SCRIPTS/app/android/signing/fdroid-cert.pem"`,
			`[ ! -f "$SCRIPTS/app/android/signing/fdroid-cert.pem" ]`},
	} {
		block := workflowJob(t, wf, job)
		wants(t, job, block, append(scripts, "packaging/newer-line.sh \"$TAG\"", "ref: ${{ steps.line.outputs.commit }}",
			"path: newer-line", "persist-credentials: false")...)
		lacks(t, job, block, "run: packaging/fdroid/", " packaging/fdroid/", " packaging/apt/publish.sh", " app/android/signing/fdroid-cert.pem --",
			"newer-release.sh")
	}
	sign := workflowJob(t, wf, "fdroid-sign")
	_, choice, ok := strings.Cut(sign, "- name: Choose the signing scripts")
	if !ok {
		t.Fatal("fdroid-sign chooses no scripts")
	}
	choice, _, _ = strings.Cut(choice, "- name: Attach the signed index")
	lacks(t, "fdroid-sign's choice", choice, "continue-on-error")
}
