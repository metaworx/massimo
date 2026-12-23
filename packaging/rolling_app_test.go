// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package packaging

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// The Android app of the rolling builds (AP MobileApp, Block 24): a devel
// build makes the nightly's app too, build.yml's job Android app as the
// nightly build's, signed in release.yml's job rolling with the rolling app
// key, as massimo-android-devel.apk on release/devel and
// massimo-android-nightly.apk on release/nightly. The add-on, Massimo Server
// (AP MobileApp v2.0, Block 7, D204-J), is built by build.yml's job of its
// own, signed with the same key as the app of its kind and published beside
// it, as massimo-server-android.apk, -nightly.apk or -devel.apk, a release's
// in release.yml's jobs app-sign and app-publish. The steps' scripts run
// here as GitHub runs them, with the programs they call replaced by stubs,
// and their conditions are evaluated; what a run of GitHub's own would show
// (Gradle, gomobile, apksigner, the release) is not here.

// wfStep is a step of a workflow's job, the fields these tests read.
type wfStep struct {
	ID              string         `yaml:"id"`
	Name            string         `yaml:"name"`
	If              string         `yaml:"if"`
	Uses            string         `yaml:"uses"`
	Run             string         `yaml:"run"`
	With            map[string]any `yaml:"with"`
	ContinueOnError bool           `yaml:"continue-on-error"`
}

// wfJob is a job of a workflow, the fields these tests read.
type wfJob struct {
	If              string            `yaml:"if"`
	Env             map[string]string `yaml:"env"`
	Outputs         map[string]string `yaml:"outputs"`
	Steps           []wfStep          `yaml:"steps"`
	ContinueOnError bool              `yaml:"continue-on-error"`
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

// artifact returns the steps of the job that use the action named, upload-
// or download-artifact, for the artifact name.
func (j wfJob) artifact(t *testing.T, action, name string) []wfStep {
	t.Helper()
	var steps []wfStep
	for _, s := range j.Steps {
		if strings.HasPrefix(s.Uses, "actions/"+action+"@") && s.With["name"] == name {
			steps = append(steps, s)
		}
	}
	return steps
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

// TestAddonConditions: build.yml's Android add-on runs where Android app
// does, in a job of its own whose failure fails no release; release.yml's
// jobs sign the add-on of a devel and a nightly build as they do the app,
// apart from it, and not where its key, its file or the signing is missing;
// a release's add-on is signed where its file and the key are there, whether
// or not the app is, and the artifact app-signed is handed on where either
// was signed, as the artifact signed is where this run published either.
func TestAddonConditions(t *testing.T) {
	build := parsedJob(t, "build.yml", "addon")
	for kind, want := range map[string]bool{"release": true, "nightly": true, "devel": true, "skip": false, "": false} {
		if got := holds(t, build.If, map[string]string{"needs.meta.outputs.kind": kind}); got != want {
			t.Errorf("build.yml's Android add-on for kind %q: runs %v, want %v", kind, got, want)
		}
	}
	if app := parsedJob(t, "build.yml", "app"); !build.ContinueOnError || !app.ContinueOnError {
		t.Error("the add-on's and the app's jobs are not both continue-on-error: a failure of one would fail the release")
	}

	rolling := parsedJob(t, "release.yml", "rolling")
	download, sign, none := rolling.step(t, "id", "addon"), rolling.step(t, "id", "addon-sign"), rolling.step(t, "name", "No rolling add-on")
	if !download.ContinueOnError || !sign.ContinueOnError {
		t.Error("the rolling add-on's download or signing can fail the job")
	}
	for kind, want := range map[string]bool{"devel": true, "nightly": true, "release": false} {
		ctx := func(outcome, key, signed string) map[string]string {
			return map[string]string{
				"inputs.kind": kind, "steps.addon.outcome": outcome, "env.HAS_APP_KEY": key,
				"steps.addon-sign.outputs.signed": signed,
			}
		}
		for _, tc := range []struct {
			what string
			got  bool
			want bool
		}{
			{"the add-on's download", holds(t, download.If, ctx("", "", "")), want},
			{"the signing, with the file and the key", holds(t, sign.If, ctx("success", "true", "")), want},
			{"the signing, the build's file not downloaded", holds(t, sign.If, ctx("failure", "true", "")), false},
			{"the signing, without the key's secrets", holds(t, sign.If, ctx("success", "false", "")), false},
			{"the warning, nothing signed", holds(t, none.If, ctx("success", "true", "")), want},
			{"the warning, the add-on signed", holds(t, none.If, ctx("success", "true", "true")), false},
		} {
			if tc.got != tc.want {
				t.Errorf("kind %q, %s: %v, want %v", kind, tc.what, tc.got, tc.want)
			}
		}
	}

	release := parsedJob(t, "release.yml", "app-sign")
	sign, none = release.step(t, "id", "addon-sign"), release.step(t, "name", "No add-on")
	if !sign.ContinueOnError {
		t.Error("the add-on's signing can fail the job, and with it the app's publishing")
	}
	upload := release.artifact(t, "upload-artifact", "app-signed")
	if len(upload) != 1 {
		t.Fatalf("Sign the Android app uploads app-signed in %d steps, want 1", len(upload))
	}
	for _, tc := range []struct {
		outcome, key string
		app, addon   string // what each signing step put out
		signs, warns bool
		uploads      bool
	}{
		{"success", "true", "true", "true", true, false, true},
		{"success", "true", "", "true", true, false, true},
		{"success", "true", "true", "", true, true, true},
		{"failure", "true", "true", "", false, true, true},
		{"success", "false", "", "", false, true, false},
		{"failure", "true", "", "", false, true, false},
	} {
		ctx := map[string]string{
			"steps.addon.outcome": tc.outcome, "env.HAS_APP_KEY": tc.key,
			"steps.sign.outputs.signed": tc.app, "steps.addon-sign.outputs.signed": tc.addon,
		}
		if got := holds(t, sign.If, ctx); got != tc.signs {
			t.Errorf("%+v: the add-on is signed %v", tc, got)
		}
		if got := holds(t, none.If, ctx); got != tc.warns {
			t.Errorf("%+v: the warning of no add-on %v", tc, got)
		}
		if got := holds(t, upload[0].If, ctx); got != tc.uploads {
			t.Errorf("%+v: app-signed is uploaded %v", tc, got)
		}
	}
	signed := rolling.artifact(t, "upload-artifact", "signed")
	if len(signed) != 1 {
		t.Fatalf("rolling uploads signed in %d steps, want 1", len(signed))
	}
	for _, tc := range []struct {
		app, addon, published string
		want                  bool
	}{
		{"true", "true", "true", true},
		{"", "true", "true", true},
		{"true", "", "true", true},
		{"", "", "true", false},
		{"true", "true", "", false},
	} {
		ctx := map[string]string{
			"steps.app-sign.outputs.signed": tc.app, "steps.addon-sign.outputs.signed": tc.addon,
			"steps.publish.outputs.published": tc.published,
		}
		if got := holds(t, signed[0].If, ctx); got != tc.want {
			t.Errorf("%+v: rolling uploads signed %v", tc, got)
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

	if !strings.Contains(path, "dist/massimo-server-android-${{ inputs.flavour }}.apk\n") {
		t.Errorf("the artifact signed holds %q, want the add-on's APK of the flavour built", path)
	}

	for job, name := range map[string]string{"app": "release-app", "addon": "release-addon"} {
		if got := parsedJob(t, "build.yml", job).artifact(t, "upload-artifact", name); len(got) != 1 {
			t.Errorf("build.yml's job %s does not hand its files on as the artifact %s", job, name)
		}
	}
	for _, job := range []string{"app-sign", "rolling"} {
		if got := parsedJob(t, "release.yml", job).artifact(t, "download-artifact", "release-addon"); len(got) != 1 || got[0].With["path"] != "addon-dist" || !got[0].ContinueOnError {
			t.Errorf("release.yml's %s does not take release-addon into addon-dist, going on without it: %+v", job, got)
		}
	}
	// What publish takes: the app's files and the add-on's, with the sums.
	published := parsedJob(t, "release.yml", "app-publish").artifact(t, "upload-artifact", "signed")
	if len(published) != 1 {
		t.Fatalf("Publish the Android app uploads signed in %d steps, want 1", len(published))
	}
	wants(t, "Publish the Android app's artifact signed", fmt.Sprint(published[0].With["path"]),
		"signed/massimo-android*\n", "signed/massimo-server-android*\n", "signed/SHA256SUMS")
}

// A stub program of the rolling steps' tree: each logs its call to a file
// of $STUB_LOG, and what it must be given is checked.
const (
	stubSHA256Sum = `#!/usr/bin/env bash
for f in "$@"; do printf '%064d  %s\n' "${#f}" "$f"; done
`
	// Gradle leaves the APK (and the AAB) of each task, as AGP names it, from
	// the files of $STUB_APP and $STUB_ADDON; it runs in app/android.
	stubGradlew = `#!/usr/bin/env bash
set -eu
echo "$*" >>"$STUB_LOG/gradle"
make_of() { # <module> <task's variant> <directory> <file> <source>
	case " $tasks " in *" :$1:$2 "*) mkdir -p "$1/build/outputs/$3" && cp "$5" "$1/build/outputs/$3/$4" ;; esac
}
tasks="$*"
make_of app assembleFossRelease apk/foss/release app-foss-release-unsigned.apk "$STUB_APP"
make_of app bundlePlayRelease bundle/playRelease app-play-release.aab "$STUB_APP"
make_of app assembleNightlyRelease apk/nightly/release app-nightly-release-unsigned.apk "$STUB_APP"
make_of server assembleFossRelease apk/foss/release server-foss-release-unsigned.apk "$STUB_ADDON"
make_of server assembleNightlyRelease apk/nightly/release server-nightly-release-unsigned.apk "$STUB_ADDON"
`
	stubMake = `#!/usr/bin/env bash
echo "$*" >>"$STUB_LOG/make"
`
	stubAppVersion = `#!/usr/bin/env bash
set -eu
case "$1" in
check) echo "check $2" >>"$STUB_LOG/app-version" ;;
describe)
	echo "describe $2" >>"$STUB_LOG/app-version"
	echo "0.19.0-0.dev-5-gabcdef0 19000005"
	;;
*) echo "app-version stub: $*" >&2; exit 2 ;;
esac
`
	// The key's alias is the rolling key's unless $STUB_ALIAS says.
	stubAppSign = `#!/usr/bin/env bash
set -eu
{ [ "$#" -eq 6 ] && [ "$1" = apk ]; } || { echo "app-sign stub: $*" >&2; exit 2; }
[ -f "$2" ] || { echo "app-sign stub: $2 is missing" >&2; exit 1; }
{ [ -n "${APP_KS_PASS:-}" ] && [ -f "$4" ] && [ "$5" = "${STUB_ALIAS:-rolling}" ] && [ -f "$6" ]; } || { echo "app-sign stub: $*" >&2; exit 3; }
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
	// The release's assets are the lines of $STUB_ASSETS, or the files of the
	// directory $STUB_RELEASE, which a download reads and an upload writes.
	stubGH = `#!/usr/bin/env bash
echo "$*" >>"$STUB_LOG/gh"
case "$1 $2" in
"release view") if [ -n "${STUB_RELEASE:-}" ]; then ls "$STUB_RELEASE"; else cat "$STUB_ASSETS"; fi ;;
"release delete-asset") echo "$4" >>"$STUB_LOG/deleted" ;;
"release download")
	shift 3
	want=() to=.
	while [ $# -gt 0 ]; do
		case "$1" in
		-p) want+=("$2") ;;
		-D) to="$2" ;;
		esac
		shift 2
	done
	for p in "${want[@]}"; do cp "$STUB_RELEASE/$p" "$to/"; done
	;;
"release upload")
	if [ -n "${STUB_RELEASE:-}" ]; then
		shift 4
		cp "$@" "$STUB_RELEASE/"
	fi
	;;
"release create" | "release edit" | "api -X") ;;
*) echo "gh stub: $*" >&2; exit 2 ;;
esac
`
)

// rollingTree makes the directory the steps run in, as the job's checkout
// holds it, with the stub programs on the PATH of the env returned: the
// build's files in dist, the app's certificate, and no APK yet. The check of
// the APKs' libraries, packaging/app-libs.sh, is the repository's own, on the
// APKs the stub Gradle makes: fixtures/app.apk, which holds no library, and
// fixtures/addon.apk, the core's library of arm64, unless the env says.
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
	put("bin/make", stubMake, 0o755)
	put("app/android/gradlew", stubGradlew, 0o755)
	libs, err := os.ReadFile("app-libs.sh")
	if err != nil {
		t.Fatal(err)
	}
	put("packaging/app-libs.sh", string(libs), 0o755)
	writeZip(t, filepath.Join(dir, "fixtures", "app.apk"), "classes.dex")
	writeZip(t, filepath.Join(dir, "fixtures", "addon.apk"), "classes.dex", "lib/arm64-v8a/libgojni.so")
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
		"STUB_APP=" + filepath.Join(dir, "fixtures", "app.apk"),
		"STUB_ADDON=" + filepath.Join(dir, "fixtures", "addon.apk"),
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
	outputs, log, err := tryRollingStep(t, dir, env, script, extra...)
	if err != nil {
		t.Fatalf("%v\n%s", err, log)
	}
	return outputs
}

// tryRollingStep is runRollingStep for a step that may fail: it returns the
// outputs, the log and the step's error.
func tryRollingStep(t *testing.T, dir string, env []string, script string, extra ...string) (map[string]string, string, error) {
	t.Helper()
	file := filepath.Join(dir, "steps", "step.sh")
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("set -e\n"+script), 0o644); err != nil {
		t.Fatal(err)
	}
	return runWithOutputs(t, dir, file, append(slices.Clone(env), extra...))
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
// named for its build, and the add-on at the same version, bound for arm64
// alone, in a step of its own; the signing steps sign each file under the
// build's name, with the rolling app key and its certificate, and put the
// signed file among the build's with its line in SHA256SUMS; the Publish step
// uploads the APKs with the others, keeps the release's rolling F-Droid
// index and the apt index where it deletes the files the build lacks,
// deletes those, and reports that it published.
func TestRollingBuildCarriesTheApp(t *testing.T) {
	build := stepScript(t, "build.yml", "Build the app, unsigned")
	buildAddon := stepScript(t, "build.yml", "Build the add-on, unsigned")
	sign := stepScript(t, "release.yml", "Sign the rolling app")
	signAddon := stepScript(t, "release.yml", "Sign the rolling add-on")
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

			runRollingStep(t, dir, env, buildAddon, "KIND="+flavour, "TAG=", "SHA=abcdef0", "JAVA_HOME_17_X64=/jdk17", "ANDROID_NDK_HOME=/ndk")
			if got, want := readLog(t, dir, "make"), []string{"APP_CORE_ANDROID_TARGETS=android/arm64 app-core-android"}; !slices.Equal(got, want) {
				t.Errorf("make was called as %q, want %q: the core of a release is bound for arm64 alone", got, want)
			}
			want = append(want, "--no-daemon --no-build-cache --console=plain :server:assembleNightlyRelease -Pmassimo.version=0.19.0-0.dev-5-gabcdef0 -Pmassimo.versionCode=19000005")
			if got := readLog(t, dir, "gradle"); !slices.Equal(got, want) {
				t.Errorf("Gradle was called as %q, want %q: the add-on has the app's version", got, want)
			}
			if !exists(dir, "addon-dist/massimo-server-android-"+flavour+"-unsigned.apk") {
				t.Errorf("the build made no addon-dist/massimo-server-android-%s-unsigned.apk", flavour)
			}
			outputs = runRollingStep(t, dir, env, signAddon, "FLAVOUR="+flavour, "APP_KEYSTORE=QUFBQQ==", "APP_KEYSTORE_PASSWORD=secret")
			addon := "massimo-server-android-" + flavour + ".apk"
			if outputs["signed"] != "true" || !exists(dir, "dist/"+addon) {
				t.Errorf("the add-on's signing step: outputs %v, dist/%s there %v", outputs, addon, exists(dir, "dist/"+addon))
			}
			sums, err = os.ReadFile(filepath.Join(dir, "dist", "SHA256SUMS"))
			if err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{apk, addon} {
				if n := strings.Count(string(sums), "  "+name+"\n"); n != 1 {
					t.Errorf("SHA256SUMS has %d lines for %s:\n%s", n, name, sums)
				}
			}

			assets := []string{
				"massimo-linux-amd64", "massimo-release.json", "massimo-release.json.sig", apk, addon, "massimo_1.0_amd64.deb",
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
			for _, name := range []string{apk, addon} {
				uploaded := false
				for _, call := range readLog(t, dir, "gh") {
					uploaded = uploaded || strings.HasPrefix(call, "release upload release/"+flavour+" --clobber ") && strings.Contains(call+" ", " dist/"+name+" ")
				}
				if !uploaded {
					t.Errorf("Publish uploaded no dist/%s: %q", name, readLog(t, dir, "gh"))
				}
				if got := readLog(t, dir, "release-assets"); len(got) != 1 || !strings.Contains(got[0]+" ", " dist/"+name+" ") {
					t.Errorf("release-assets.sh was asked to check %q, want dist/%s among them", got, name)
				}
			}
		})
	}
}

// TestAddonBuildOfARelease: a tag's add-on is the foss flavour at
// app/version.json's version, which the tag must name, as the app's is; its
// unsigned file is massimo-server-android-unsigned.apk, and the app's two
// files hold no library of the core.
func TestAddonBuildOfARelease(t *testing.T) {
	dir, env := rollingTree(t)
	const vars = "KIND=release"
	runRollingStep(t, dir, env, stepScript(t, "build.yml", "Build the app, unsigned"), vars, "TAG=v0.20.0-alpha.1", "SHA=abcdef0", "JAVA_HOME_17_X64=/jdk17")
	runRollingStep(t, dir, env, stepScript(t, "build.yml", "Build the add-on, unsigned"), vars, "TAG=v0.20.0-alpha.1", "SHA=abcdef0", "JAVA_HOME_17_X64=/jdk17", "ANDROID_NDK_HOME=/ndk")
	want := []string{
		"--no-daemon --no-build-cache --console=plain :app:assembleFossRelease :app:bundlePlayRelease",
		"--no-daemon --no-build-cache --console=plain :server:assembleFossRelease",
	}
	if got := readLog(t, dir, "gradle"); !slices.Equal(got, want) {
		t.Errorf("Gradle was called as %q, want %q", got, want)
	}
	if got, want := readLog(t, dir, "app-version"), []string{"check v0.20.0-alpha.1", "check v0.20.0-alpha.1"}; !slices.Equal(got, want) {
		t.Errorf("app-version.sh was called as %q, want %q", got, want)
	}
	for _, f := range []string{"app-dist/massimo-android-unsigned.apk", "app-dist/massimo-android-play-unsigned.aab", "addon-dist/massimo-server-android-unsigned.apk"} {
		if !exists(dir, f) {
			t.Errorf("the build made no %s", f)
		}
	}
}

// TestAPKLibrariesFailTheBuild: the build step of the app fails where an APK
// of its holds the core's library, and the add-on's where its APK holds
// another ABI than arm64, or none, so that no such file is handed on.
func TestAPKLibrariesFailTheBuild(t *testing.T) {
	const arm64 = "lib/arm64-v8a/libgojni.so"
	for _, tc := range []struct {
		name, step, env string
		libs            []string
		says            string
	}{
		{"an app with the core", "Build the app, unsigned", "STUB_APP", []string{arm64}, "holds the core's library"},
		{"an add-on of two ABIs", "Build the add-on, unsigned", "STUB_ADDON", []string{arm64, "lib/x86_64/libgojni.so"}, "arm64-v8a,x86_64, and not for arm64-v8a alone"},
		{"an add-on without the core", "Build the add-on, unsigned", "STUB_ADDON", nil, "for no ABI"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir, env := rollingTree(t)
			bad := filepath.Join(dir, "fixtures", "bad.apk")
			writeZip(t, bad, append([]string{"classes.dex"}, tc.libs...)...)
			for _, kind := range []string{"release", "nightly"} {
				_, log, err := tryRollingStep(t, dir, env, stepScript(t, "build.yml", tc.step),
					"KIND="+kind, "TAG=v0.20.0-alpha.1", "SHA=abcdef0", "JAVA_HOME_17_X64=/jdk17", "ANDROID_NDK_HOME=/ndk", tc.env+"="+bad)
				if err == nil || !strings.Contains(log, tc.says) {
					t.Errorf("%s: the step passed %v, want a failure with %q:\n%s", kind, err == nil, tc.says, log)
				}
				if exists(dir, "addon-dist/massimo-server-android-unsigned.apk") || exists(dir, "addon-dist/massimo-server-android-nightly-unsigned.apk") {
					t.Errorf("%s: the add-on that failed its check was handed on", kind)
				}
			}
		})
	}
}

// TestAddonSigningOfARelease: a release's add-on is signed with the app
// signing key, checked against the app's certificate, as
// massimo-server-android.apk, whether or not the app is there.
func TestAddonSigningOfARelease(t *testing.T) {
	dir, env := rollingTree(t)
	writeZip(t, filepath.Join(dir, "addon-dist", "massimo-server-android-unsigned.apk"), "classes.dex", "lib/arm64-v8a/libgojni.so")
	if err := os.WriteFile(filepath.Join(dir, "app/android/signing/app-cert.pem"), []byte("certificate\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	outputs := runRollingStep(t, dir, env, stepScript(t, "release.yml", "Sign the add-on"), "APP_KEYSTORE=QUFBQQ==", "APP_KEYSTORE_PASSWORD=secret", "STUB_ALIAS=massimo")
	if outputs["signed"] != "true" || !exists(dir, "app-signed/massimo-server-android.apk") {
		t.Errorf("the add-on's signing step: outputs %v, the signed file there %v", outputs, exists(dir, "app-signed/massimo-server-android.apk"))
	}
	if got := readLog(t, dir, "app-sign"); len(got) != 1 || !strings.HasPrefix(got[0], "addon-dist/massimo-server-android-unsigned.apk ") {
		t.Errorf("app-sign.sh was called as %q", got)
	}
}

// TestAppPublishKeepsEveryLine: Publish the Android app adds one line to
// SHA256SUMS for each file it uploads, the app's and the add-on's, signed
// again with the release key; a second run doubles no line, one with fewer
// files leaves the others' lines, whose assets stay on the release, and one
// with the add-on alone adds it beside the app's.
func TestAppPublishKeepsEveryLine(t *testing.T) {
	script := stepScript(t, "release.yml", "Add the app to SHA256SUMS, sign it, and publish")
	for _, tool := range []string{"openssl", "sha256sum", "base64"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip("no " + tool)
		}
	}
	dir, env := rollingTree(t)
	if err := os.Remove(filepath.Join(dir, "bin", "sha256sum")); err != nil {
		t.Fatal(err)
	}
	libs, err := os.ReadFile("release-assets.sh")
	if err != nil {
		t.Fatal(err)
	}
	release := filepath.Join(dir, "release")
	for name, content := range map[string][]byte{
		"packaging/release-assets.sh": libs,
		"release/massimo-linux-amd64": []byte("binary\n"),
	} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), content, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	key := releaseKey(t, dir)
	// The release as Sign and publish leaves it: the binaries' sum, signed.
	sum := "0000000000000000000000000000000000000000000000000000000000000000  massimo-linux-amd64\n"
	if err := os.WriteFile(filepath.Join(release, "SHA256SUMS"), []byte(sum), 0o644); err != nil {
		t.Fatal(err)
	}
	signSums(t, dir, release)

	run := func(files ...string) []string {
		t.Helper()
		if err := os.RemoveAll(filepath.Join(dir, "signed")); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Join(dir, "signed"), 0o755); err != nil {
			t.Fatal(err)
		}
		for _, f := range files {
			if err := os.WriteFile(filepath.Join(dir, "signed", f), []byte(f+" "+strconv.Itoa(len(files))+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		runRollingStep(t, dir, env, script, "TAG=v0.20.0-alpha.1", "GH_TOKEN=token", "MASSIMO_RELEASE_KEY="+key, "STUB_RELEASE="+release)
		b, err := os.ReadFile(filepath.Join(release, "SHA256SUMS"))
		if err != nil {
			t.Fatal(err)
		}
		var names []string
		for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
			names = append(names, line[strings.LastIndex(line, " ")+1:])
		}
		slices.Sort(names)
		return names
	}
	const app, aab, addon, bin = "massimo-android.apk", "massimo-android-play.aab", "massimo-server-android.apk", "massimo-linux-amd64"
	for _, tc := range []struct {
		what  string
		files []string
		want  []string
	}{
		{"the app and the add-on", []string{app, aab, addon}, []string{aab, app, bin, addon}},
		{"again", []string{app, aab, addon}, []string{aab, app, bin, addon}},
		{"the add-on alone", []string{addon}, []string{aab, app, bin, addon}},
		{"the app alone", []string{app}, []string{aab, app, bin, addon}},
	} {
		slices.Sort(tc.want)
		if got := run(tc.files...); !slices.Equal(got, tc.want) {
			t.Errorf("%s: SHA256SUMS names %q, want each once: %q", tc.what, got, tc.want)
		}
		// Each file uploaded has the sum of what was uploaded.
		for _, f := range tc.files {
			b, err := os.ReadFile(filepath.Join(release, f))
			if err != nil {
				t.Fatal(err)
			}
			sums, err := os.ReadFile(filepath.Join(release, "SHA256SUMS"))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(sums), fmt.Sprintf("%x  %s\n", sha256.Sum256(b), f)) {
				t.Errorf("%s: SHA256SUMS lacks the sum of the uploaded %s:\n%s", tc.what, f, sums)
			}
		}
	}

	// An add-on alone, where the release had no app: its line is added.
	if err := os.WriteFile(filepath.Join(release, "SHA256SUMS"), []byte(sum), 0o644); err != nil {
		t.Fatal(err)
	}
	signSums(t, dir, release)
	if got, want := run(addon), []string{bin, addon}; !slices.Equal(got, want) {
		t.Errorf("the add-on alone on a release without an app: SHA256SUMS names %q, want %q", got, want)
	}
}

// releaseKey makes a release key of the test's own, its public half the
// tree's internal/update/release-key.pem, and returns the private key as the
// secret holds it.
func releaseKey(t *testing.T, dir string) string {
	t.Helper()
	update := filepath.Join(dir, "internal", "update")
	if err := os.MkdirAll(update, 0o755); err != nil {
		t.Fatal(err)
	}
	private := filepath.Join(dir, "release.key")
	for _, args := range [][]string{
		{"genpkey", "-algorithm", "ed25519", "-out", private},
		{"pkey", "-in", private, "-pubout", "-out", filepath.Join(update, "release-key.pem")},
	} {
		if out, err := exec.Command("openssl", args...).CombinedOutput(); err != nil {
			t.Fatalf("openssl %v: %v\n%s", args, err, out)
		}
	}
	b, err := os.ReadFile(private)
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSuffix(string(b), "\n")
}

// signSums signs the release's SHA256SUMS as Sign and publish does.
func signSums(t *testing.T, dir, release string) {
	t.Helper()
	sig, err := exec.Command("openssl", "pkeyutl", "-sign", "-inkey", filepath.Join(dir, "release.key"), "-rawin",
		"-in", filepath.Join(release, "SHA256SUMS")).Output()
	if err != nil {
		t.Fatalf("openssl sign: %v", err)
	}
	if err := os.WriteFile(filepath.Join(release, "SHA256SUMS.sig"), []byte(base64.StdEncoding.EncodeToString(sig)+"\n"), 0o644); err != nil {
		t.Fatal(err)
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
