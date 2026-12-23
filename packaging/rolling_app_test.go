// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package packaging

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// The Android app of the rolling builds (AP MobileApp, Block 24): a devel
// build makes the nightly's app too, build.yml's job Android app as the
// nightly build's, signed in release.yml's job rolling with the rolling app
// key, as massimo-android-devel.apk on release/devel and
// massimo-android-nightly.apk on release/nightly. The steps' scripts run
// here as GitHub runs them, with the programs they call replaced by stubs,
// and their conditions are evaluated; what a run of GitHub's own would show
// (Gradle, apksigner, the release) is not here.

// wfStep is a step of a workflow's job, the fields these tests read.
type wfStep struct {
	ID   string         `yaml:"id"`
	Name string         `yaml:"name"`
	If   string         `yaml:"if"`
	Uses string         `yaml:"uses"`
	With map[string]any `yaml:"with"`
}

// wfJob is a job of a workflow, the fields these tests read.
type wfJob struct {
	If      string            `yaml:"if"`
	Outputs map[string]string `yaml:"outputs"`
	Steps   []wfStep          `yaml:"steps"`
}

// parsedJob returns the job of the workflow file with the id given.
func parsedJob(t *testing.T, file, id string) wfJob {
	t.Helper()
	var wf struct {
		Jobs map[string]wfJob `yaml:"jobs"`
	}
	if err := yaml.Unmarshal([]byte(readWorkflow(t, file)), &wf); err != nil {
		t.Fatalf("%s: %v", file, err)
	}
	job, ok := wf.Jobs[id]
	if !ok {
		t.Fatalf("%s has no job %s", file, id)
	}
	return job
}

// step returns the step of the job that has the field given at the value,
// "id" or "name".
func (j wfJob) step(t *testing.T, field, value string) wfStep {
	t.Helper()
	for _, s := range j.Steps {
		if field == "id" && s.ID == value || field == "name" && s.Name == value {
			return s
		}
	}
	t.Fatalf("the job has no step with %s %q", field, value)
	return wfStep{}
}

// ifToken is a word of a condition: an operator, a bracket, a string or a
// name of a context's value.
var ifToken = regexp.MustCompile(`^\s*(\|\||&&|==|!=|\(|\)|!|'[^']*'|[A-Za-z0-9_.-]+)`)

// ifEval evaluates a condition of a workflow over the values of its
// contexts, for the subset of GitHub's expressions the rolling steps use:
// ||, &&, !, == and != between a name or a string, and brackets. A name
// the test does not give stops the test: a condition may not read what it
// has not been shown.
type ifEval struct {
	t    *testing.T
	cond string
	ctx  map[string]string
	toks []string
	at   int
}

// holds reports whether the condition is true over the context's values;
// an empty condition is.
func holds(t *testing.T, cond string, ctx map[string]string) bool {
	t.Helper()
	cond = strings.TrimSpace(cond)
	if cond == "" {
		return true
	}
	cond = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(cond, "${{"), "}}"))
	e := &ifEval{t: t, cond: cond, ctx: ctx}
	for rest := cond; rest != ""; {
		m := ifToken.FindStringSubmatch(rest)
		if m == nil {
			t.Fatalf("condition %q: cannot read %q", cond, rest)
		}
		e.toks = append(e.toks, m[1])
		rest = strings.TrimSpace(rest[len(m[0]):])
	}
	v := e.or()
	if e.at != len(e.toks) {
		t.Fatalf("condition %q: %q is left over", cond, e.toks[e.at:])
	}
	return v
}

func (e *ifEval) peek() string {
	if e.at < len(e.toks) {
		return e.toks[e.at]
	}
	return ""
}

func (e *ifEval) or() bool {
	v := e.and()
	for e.peek() == "||" {
		e.at++
		r := e.and()
		v = v || r
	}
	return v
}

func (e *ifEval) and() bool {
	v := e.not()
	for e.peek() == "&&" {
		e.at++
		r := e.not()
		v = v && r
	}
	return v
}

func (e *ifEval) not() bool {
	if e.peek() == "!" {
		e.at++
		return !e.not()
	}
	return e.compare()
}

func (e *ifEval) compare() bool {
	if e.peek() == "(" {
		e.at++
		v := e.or()
		if e.peek() != ")" {
			e.t.Fatalf("condition %q: no closing bracket", e.cond)
		}
		e.at++
		return v
	}
	l := e.operand()
	if op := e.peek(); op == "==" || op == "!=" {
		e.at++
		return strings.EqualFold(l, e.operand()) == (op == "==")
	}
	return l != "" && l != "false" && l != "0"
}

func (e *ifEval) operand() string {
	tok := e.peek()
	if tok == "" || strings.ContainsAny(tok[:1], "|&=!()") {
		e.t.Fatalf("condition %q: an operand is missing at %q", e.cond, tok)
	}
	e.at++
	if strings.HasPrefix(tok, "'") {
		return tok[1 : len(tok)-1]
	}
	if tok == "true" || tok == "false" {
		return tok
	}
	v, ok := e.ctx[tok]
	if !ok {
		e.t.Fatalf("condition %q reads %s, which the test does not give", e.cond, tok)
	}
	return v
}

// TestRollingAppConditions: build.yml's job Android app runs for a
// release, the nightly build and the devel build, and for no other; and
// release.yml's rolling downloads, signs and reports the app of a devel
// build as it does a nightly build's, and not where the key, the file or
// the signing is missing.
func TestRollingAppConditions(t *testing.T) {
	app := parsedJob(t, "build.yml", "app")
	for kind, want := range map[string]bool{"release": true, "nightly": true, "devel": true, "skip": false, "": false} {
		if got := holds(t, app.If, map[string]string{"needs.meta.outputs.kind": kind}); got != want {
			t.Errorf("build.yml's Android app for kind %q: runs %v, want %v", kind, got, want)
		}
	}

	rolling := parsedJob(t, "release.yml", "rolling")
	download := rolling.step(t, "id", "app")
	sign := rolling.step(t, "id", "app-sign")
	none := rolling.step(t, "name", "No rolling app")
	for kind, want := range map[string]bool{"devel": true, "nightly": true, "release": false} {
		if got := holds(t, rolling.If, map[string]string{"inputs.kind": kind}); got != want {
			t.Errorf("rolling for kind %q: runs %v, want %v", kind, got, want)
		}
		ctx := func(outcome, key, signed string) map[string]string {
			return map[string]string{
				"inputs.kind": kind, "steps.app.outcome": outcome, "env.HAS_APP_KEY": key,
				"steps.app-sign.outputs.signed": signed,
			}
		}
		for _, tc := range []struct {
			what string
			got  bool
			want bool
		}{
			{"the app's download", holds(t, download.If, ctx("", "", "")), want},
			{"the signing, with the file and the key", holds(t, sign.If, ctx("success", "true", "")), want},
			{"the signing, the build's file not downloaded", holds(t, sign.If, ctx("failure", "true", "")), false},
			{"the signing, without the key's secrets", holds(t, sign.If, ctx("success", "false", "")), false},
			{"the warning, nothing signed", holds(t, none.If, ctx("success", "true", "")), want},
			{"the warning, the app signed", holds(t, none.If, ctx("success", "true", "true")), false},
		} {
			if tc.got != tc.want {
				t.Errorf("kind %q, %s: %v, want %v", kind, tc.what, tc.got, tc.want)
			}
		}
	}
}

// TestRollingAppWiring: release.yml's rolling hands on whether it
// published, as the output published of its step Publish, for the jobs
// that follow a published build; the artifact signed names the APK of the
// build's own flavour; build.yml hands the unsigned app on as release-app.
func TestRollingAppWiring(t *testing.T) {
	rolling := parsedJob(t, "release.yml", "rolling")
	rolling.step(t, "id", "publish")
	if got, want := rolling.Outputs["published"], "${{ steps.publish.outputs.published }}"; got != want {
		t.Errorf("rolling's output published is %q, want %q", got, want)
	}
	var signed []wfStep
	for _, s := range rolling.Steps {
		if strings.HasPrefix(s.Uses, "actions/upload-artifact@") && s.With["name"] == "signed" {
			signed = append(signed, s)
		}
	}
	if len(signed) != 1 {
		t.Fatalf("rolling has %d steps that upload the artifact signed, want 1", len(signed))
	}
	path := fmt.Sprint(signed[0].With["path"])
	if !strings.Contains(path, "dist/massimo-android-${{ inputs.flavour }}.apk\n") || strings.Contains(path, "massimo-android-nightly") {
		t.Errorf("the artifact signed holds %q, want the APK of the flavour built", path)
	}

	var handed bool
	for _, s := range parsedJob(t, "build.yml", "app").Steps {
		handed = handed || strings.HasPrefix(s.Uses, "actions/upload-artifact@") && s.With["name"] == "release-app"
	}
	if !handed {
		t.Error("build.yml's Android app does not hand its files on as the artifact release-app")
	}
}

// A stub program of the rolling steps' tree: each logs its call to a file
// of $STUB_LOG, and what it must be given is checked.
const (
	stubSHA256Sum = `#!/usr/bin/env bash
for f in "$@"; do printf '%064d  %s\n' "${#f}" "$f"; done
`
	stubGradlew = `#!/usr/bin/env bash
set -eu
echo "$*" >>"$STUB_LOG/gradle"
mkdir -p app/build/outputs/apk/nightly/release
echo unsigned >app/build/outputs/apk/nightly/release/app-nightly-release-unsigned.apk
`
	stubAppVersion = `#!/usr/bin/env bash
set -eu
[ "$1" = describe ] || { echo "app-version stub: $*" >&2; exit 2; }
echo "describe $2" >>"$STUB_LOG/app-version"
echo "0.19.0-0.dev-5-gabcdef0 19000005"
`
	stubAppSign = `#!/usr/bin/env bash
set -eu
{ [ "$#" -eq 6 ] && [ "$1" = apk ]; } || { echo "app-sign stub: $*" >&2; exit 2; }
[ -f "$2" ] || { echo "app-sign stub: $2 is missing" >&2; exit 1; }
{ [ -n "${APP_KS_PASS:-}" ] && [ -f "$4" ] && [ "$5" = rolling ] && [ -f "$6" ]; } || { echo "app-sign stub: $*" >&2; exit 3; }
echo "$2 $3" >>"$STUB_LOG/app-sign"
cp "$2" "$3"
`
	stubReleaseAssets = `#!/usr/bin/env bash
echo "$*" >>"$STUB_LOG/release-assets"
`
	// The release's tag: not there with STUB_NO_TAG, a commit after the
	// build's with STUB_TAG_AFTER, before it otherwise.
	stubGit = `#!/usr/bin/env bash
case "$1" in
fetch) ;;
rev-parse) [ -z "${STUB_NO_TAG:-}" ] || exit 1; echo 1111111111111111111111111111111111111111 ;;
merge-base) [ -n "${STUB_TAG_AFTER:-}" ] ;;
*) echo "git stub: $*" >&2; exit 2 ;;
esac
`
	// The release's assets are the lines of $STUB_ASSETS.
	stubGH = `#!/usr/bin/env bash
echo "$*" >>"$STUB_LOG/gh"
case "$1 $2" in
"release view") cat "$STUB_ASSETS" ;;
"release delete-asset") echo "$4" >>"$STUB_LOG/deleted" ;;
"release create" | "release upload" | "release edit" | "api -X") ;;
*) echo "gh stub: $*" >&2; exit 2 ;;
esac
`
)

// rollingTree makes the directory the steps run in, as the job's checkout
// holds it, with the stub programs on the PATH of the env returned: the
// build's files in dist, the app's certificate, and no APK yet.
func rollingTree(t *testing.T) (dir string, env []string) {
	t.Helper()
	dir = t.TempDir()
	put := func(name, content string, mode os.FileMode) {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), mode); err != nil {
			t.Fatal(err)
		}
	}
	put("bin/sha256sum", stubSHA256Sum, 0o755)
	put("bin/git", stubGit, 0o755)
	put("bin/gh", stubGH, 0o755)
	put("app/android/gradlew", stubGradlew, 0o755)
	put("packaging/app-version.sh", stubAppVersion, 0o755)
	put("packaging/app-sign.sh", stubAppSign, 0o755)
	put("packaging/release-assets.sh", stubReleaseAssets, 0o755)
	put("app/android/signing/rolling-cert.pem", "certificate\n", 0o644)
	for _, f := range []string{"massimo-linux-amd64", "massimo-release.json", "massimo-release.json.sig", "massimo_1.0_amd64.deb", "SHA256SUMS", "SHA256SUMS.sig"} {
		put("dist/"+f, f+"\n", 0o644)
	}
	for _, d := range []string{"log", "tmp"} {
		if err := os.MkdirAll(filepath.Join(dir, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	env = []string{
		"PATH=" + filepath.Join(dir, "bin") + string(os.PathListSeparator) + os.Getenv("PATH"),
		"STUB_LOG=" + filepath.Join(dir, "log"),
		"STUB_ASSETS=" + filepath.Join(dir, "assets"),
		"TMPDIR=" + filepath.Join(dir, "tmp"),
		"RUNNER_TEMP=" + filepath.Join(dir, "tmp"),
	}
	return dir, env
}

// runRollingStep runs the script of a step in dir as GitHub's default shell
// does (bash -e), with the env and the extra variables, and returns what it
// wrote to GITHUB_OUTPUT.
func runRollingStep(t *testing.T, dir string, env []string, script string, extra ...string) map[string]string {
	t.Helper()
	file := filepath.Join(dir, "steps", "step.sh")
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("set -e\n"+script), 0o644); err != nil {
		t.Fatal(err)
	}
	outputs, log, err := runWithOutputs(t, dir, file, append(slices.Clone(env), extra...))
	if err != nil {
		t.Fatalf("%v\n%s", err, log)
	}
	return outputs
}

// readLog returns the lines of a stub's log in dir, none where it has not
// been called.
func readLog(t *testing.T, dir, name string) []string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, "log", name))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(b)), "\n")
}

// exists reports whether the file of dir is there.
func exists(dir, name string) bool {
	_, err := os.Stat(filepath.Join(dir, name))
	return err == nil
}

// TestRollingBuildCarriesTheApp: the build step of a devel build and of a
// nightly build makes the nightly app at one version, its unsigned APK
// named for its build; the signing step signs that file under the build's
// name, with the rolling app key and its certificate, and puts the signed
// file among the build's with its line in SHA256SUMS; the Publish step
// uploads the APK with the others, keeps the release's rolling F-Droid
// index and the apt index where it deletes the files the build lacks,
// deletes those, and reports that it published.
func TestRollingBuildCarriesTheApp(t *testing.T) {
	build := stepScript(t, "build.yml", "Build the app, unsigned")
	sign := stepScript(t, "release.yml", "Sign the rolling app")
	publish := stepScript(t, "release.yml", "Publish")
	for _, flavour := range []string{"devel", "nightly"} {
		t.Run(flavour, func(t *testing.T) {
			dir, env := rollingTree(t)
			runRollingStep(t, dir, env, build, "KIND="+flavour, "TAG=", "SHA=abcdef0", "JAVA_HOME_17_X64=/jdk17")
			if !exists(dir, "app-dist/massimo-android-"+flavour+"-unsigned.apk") {
				t.Errorf("the build made no app-dist/massimo-android-%s-unsigned.apk", flavour)
			}
			for _, other := range []string{"devel", "nightly"} {
				if other != flavour && exists(dir, "app-dist/massimo-android-"+other+"-unsigned.apk") {
					t.Errorf("the %s build made the %s build's file", flavour, other)
				}
			}
			want := []string{"--no-daemon --no-build-cache --console=plain :app:assembleNightlyRelease -Pmassimo.version=0.19.0-0.dev-5-gabcdef0 -Pmassimo.versionCode=19000005"}
			if got := readLog(t, dir, "gradle"); !slices.Equal(got, want) {
				t.Errorf("Gradle was called as %q, want %q: the version is the commit's, the same for both builds", got, want)
			}

			outputs := runRollingStep(t, dir, env, sign, "FLAVOUR="+flavour, "APP_KEYSTORE=QUFBQQ==", "APP_KEYSTORE_PASSWORD=secret")
			apk := "massimo-android-" + flavour + ".apk"
			if outputs["signed"] != "true" || !exists(dir, "dist/"+apk) {
				t.Errorf("the signing step: outputs %v, dist/%s there %v", outputs, apk, exists(dir, "dist/"+apk))
			}
			sums, err := os.ReadFile(filepath.Join(dir, "dist", "SHA256SUMS"))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(sums), "  "+apk+"\n") {
				t.Errorf("SHA256SUMS has no line for %s:\n%s", apk, sums)
			}

			assets := []string{
				"massimo-linux-amd64", "massimo-release.json", "massimo-release.json.sig", apk, "massimo_1.0_amd64.deb",
				"SHA256SUMS", "SHA256SUMS.sig", "massimo-apt-index.tar.gz", "massimo-fdroid-rolling-index.tar.gz",
				"massimo_0.9_amd64.deb", "stale.txt",
			}
			if err := os.WriteFile(filepath.Join(dir, "assets"), []byte(strings.Join(assets, "\n")+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			outputs = runRollingStep(t, dir, env, publish, "FLAVOUR="+flavour, "RELEASE=release/"+flavour, "VERSION=0.19.0-0.dev-5-gabcdef0",
				"SHA=2222222222222222222222222222222222222222", "GH_TOKEN=token", "TAG_KEY=", "GITHUB_REPOSITORY=owner/repo")
			if outputs["published"] != "true" {
				t.Errorf("the Publish step's outputs are %v, want published=true", outputs)
			}
			if got, want := readLog(t, dir, "deleted"), []string{"massimo_0.9_amd64.deb", "stale.txt"}; !slices.Equal(got, want) {
				t.Errorf("Publish deleted %q, want %q: the files the build lacks, and not its own, the apt index or the rolling F-Droid index", got, want)
			}
			uploaded := false
			for _, call := range readLog(t, dir, "gh") {
				uploaded = uploaded || strings.HasPrefix(call, "release upload release/"+flavour+" --clobber ") && strings.Contains(call, " dist/"+apk)
			}
			if !uploaded {
				t.Errorf("Publish uploaded no dist/%s: %q", apk, readLog(t, dir, "gh"))
			}
			if got := readLog(t, dir, "release-assets"); len(got) != 1 || !strings.Contains(got[0], " dist/"+apk) {
				t.Errorf("release-assets.sh was asked to check %q, want dist/%s among them", got, apk)
			}
		})
	}
}

// TestRollingPublishedOutput: the Publish step says published where it
// made the release or moved it to the build's commit, and says nothing
// where the release already names that commit or a later one, and then
// changes no asset.
func TestRollingPublishedOutput(t *testing.T) {
	publish := stepScript(t, "release.yml", "Publish")
	for _, tc := range []struct {
		name  string
		extra []string
		want  string
	}{
		{"the release is made", []string{"STUB_NO_TAG=1"}, "true"},
		{"the release is moved", nil, "true"},
		{"the release is at the commit or after it", []string{"STUB_TAG_AFTER=1"}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir, env := rollingTree(t)
			if err := os.WriteFile(filepath.Join(dir, "dist", "massimo-android-devel.apk"), []byte("signed\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "assets"), []byte("stale.txt\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			extra := append([]string{"FLAVOUR=devel", "RELEASE=release/devel", "VERSION=0.19.0-0.dev-5-gabcdef0",
				"SHA=2222222222222222222222222222222222222222", "GH_TOKEN=token", "TAG_KEY=", "GITHUB_REPOSITORY=owner/repo"}, tc.extra...)
			outputs := runRollingStep(t, dir, env, publish, extra...)
			if got, ok := outputs["published"]; got != tc.want || ok != (tc.want != "") {
				t.Errorf("published is %q (set %v), want %q", got, ok, tc.want)
			}
			if got := readLog(t, dir, "deleted"); tc.want == "" && got != nil {
				t.Errorf("a release left as it is lost %q", got)
			}
		})
	}
}
