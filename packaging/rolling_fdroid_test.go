// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package packaging

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// The rolling F-Droid repository's jobs (AP MobileApp, Block 24, part 4):
// release.yml's fdroid-rolling-index and fdroid-rolling-sign follow
// `rolling` where it published a devel or a nightly build; the site waits
// for both and takes the newest rolling index; ci.yml's Debian package job
// runs the two tests of the rolling repository. The conditions are
// evaluated, the steps' scripts run here as GitHub runs them with the
// programs they call replaced by stubs, and the wiring is read from the
// files. What GitHub's own run would show (the environment's approval, the
// concurrency group's queue, the secrets, fdroidserver, the release) is not
// here.

// rawJob returns the job of the workflow file as a generic map, for the
// fields wfJob does not read.
func rawJob(t *testing.T, file, id string) map[string]any {
	t.Helper()
	var wf struct {
		Jobs map[string]map[string]any `yaml:"jobs"`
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

// jobNeeds returns a job's needs, which the file writes as a name or a list.
func jobNeeds(t *testing.T, job map[string]any) []string {
	t.Helper()
	switch v := job["needs"].(type) {
	case nil:
		return nil
	case string:
		return []string{v}
	case []any:
		var out []string
		for _, n := range v {
			out = append(out, n.(string))
		}
		return out
	}
	t.Fatalf("needs is %v", job["needs"])
	return nil
}

// stepEnv returns the env of the step of the job that has the name given.
func stepEnv(t *testing.T, file, job, name string) map[string]string {
	t.Helper()
	var wf struct {
		Jobs map[string]struct {
			Steps []struct {
				Name string            `yaml:"name"`
				Env  map[string]string `yaml:"env"`
			} `yaml:"steps"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal([]byte(readWorkflow(t, file)), &wf); err != nil {
		t.Fatalf("%s: %v", file, err)
	}
	for _, s := range wf.Jobs[job].Steps {
		if s.Name == name {
			return s.Env
		}
	}
	t.Fatalf("%s's job %s has no step %q", file, job, name)
	return nil
}

// holdsGH evaluates a condition that may open with !cancelled(): the
// context gives `cancelled` as the function's answer.
func holdsGH(t *testing.T, cond string, cancelled bool, ctx map[string]string) bool {
	t.Helper()
	ctx["cancelled"] = "false"
	if cancelled {
		ctx["cancelled"] = "true"
	}
	return holds(t, strings.ReplaceAll(cond, "cancelled()", "cancelled"), ctx)
}

// rollingFdroidJobs are the two jobs of release.yml, the ones a published
// devel or nightly build is followed by.
var rollingFdroidJobs = []string{"fdroid-rolling-index", "fdroid-rolling-sign"}

// TestRollingFdroidConditions: both jobs run for a devel and a nightly build
// that `rolling` published, and for no other run: not for a release, not
// where rolling was skipped, failed or published nothing (it found a newer
// build there), and not where the run is cancelled.
func TestRollingFdroidConditions(t *testing.T) {
	for _, id := range rollingFdroidJobs {
		job := parsedJob(t, "release.yml", id)
		for _, kind := range []string{"devel", "nightly", "release", "skip"} {
			for _, result := range []string{"success", "failure", "skipped", "cancelled"} {
				for _, published := range []string{"true", ""} {
					want := (kind == "devel" || kind == "nightly") && result == "success" && published == "true"
					ctx := map[string]string{
						"inputs.kind": kind, "needs.rolling.result": result, "needs.rolling.outputs.published": published,
					}
					if got := holdsGH(t, job.If, false, ctx); got != want {
						t.Errorf("%s for kind %q, rolling %s, published %q: runs %v, want %v", id, kind, result, published, got, want)
					}
				}
			}
		}
		ctx := map[string]string{"inputs.kind": "devel", "needs.rolling.result": "success", "needs.rolling.outputs.published": "true"}
		if holdsGH(t, job.If, true, ctx) {
			t.Errorf("%s runs in a cancelled run", id)
		}
	}
}

// TestRollingFdroidWiring: the index job has no key, no environment and no
// secret, reads the releases with a read-only token and holds back nothing
// (continue-on-error); the signing job is the one that has the rolling
// environment, the key's two secrets in its signing step alone, its own
// concurrency group, and the right to write to the release; the group is on
// it and on no other job (a group over `rolling` could cancel a nightly
// build's publishing); the jobs follow `rolling` by needs, the signing job
// the index job; the site waits for both, and its condition reads neither
// answer, so that no rolling fault stops a deploy; `rolling` keeps the
// index among the files Publish does not delete.
func TestRollingFdroidWiring(t *testing.T) {
	index := rawJob(t, "release.yml", "fdroid-rolling-index")
	sign := rawJob(t, "release.yml", "fdroid-rolling-sign")

	if got := jobNeeds(t, index); !slices.Equal(got, []string{"rolling"}) {
		t.Errorf("fdroid-rolling-index needs %v, want [rolling]", got)
	}
	if got := jobNeeds(t, sign); !slices.Equal(got, []string{"rolling", "fdroid-rolling-index"}) {
		t.Errorf("fdroid-rolling-sign needs %v, want [rolling fdroid-rolling-index]", got)
	}
	if _, ok := index["environment"]; ok {
		t.Error("fdroid-rolling-index has an environment: fdroidserver's Python packages would run beside a key's secrets")
	}
	if index["continue-on-error"] != true {
		t.Error("fdroid-rolling-index does not continue on error: its failure would fail a release run")
	}
	if _, ok := sign["continue-on-error"]; ok {
		t.Error("fdroid-rolling-sign continues on error: a tamper must fail the job")
	}
	if got := index["permissions"]; !slicesEqualMap(got, map[string]any{"contents": "read"}) {
		t.Errorf("fdroid-rolling-index permissions are %v, want contents: read alone", got)
	}
	if got := sign["permissions"]; !slicesEqualMap(got, map[string]any{"contents": "write"}) {
		t.Errorf("fdroid-rolling-sign permissions are %v, want contents: write alone (no wait for a job, no actions: read)", got)
	}
	if sign["environment"] != "signing-rolling" {
		t.Errorf("fdroid-rolling-sign's environment is %v, want signing-rolling", sign["environment"])
	}
	group, _ := sign["concurrency"].(map[string]any)
	if group["group"] != "fdroid-rolling" || group["cancel-in-progress"] != false {
		t.Errorf("fdroid-rolling-sign's concurrency is %v, want group fdroid-rolling, cancel-in-progress false", sign["concurrency"])
	}
	for _, id := range []string{"rolling", "fdroid-rolling-index", "sign", "fdroid-sign", "apt-build"} {
		if c, ok := rawJob(t, "release.yml", id)["concurrency"].(map[string]any); ok && c["group"] == "fdroid-rolling" {
			t.Errorf("%s is in the group fdroid-rolling: only the signing job is", id)
		}
	}

	// The key's secrets reach the signing step alone, and nothing of the
	// job's other environment's secrets.
	env := stepEnv(t, "release.yml", "fdroid-rolling-sign", "Check the rolling repository again and sign it")
	if env["FDROID_KEYSTORE"] != "${{ secrets.MASSIMO_FDROID_ROLLING_KEYSTORE }}" ||
		env["FDROID_KS_PASS"] != "${{ secrets.MASSIMO_FDROID_ROLLING_KEYSTORE_PASSWORD }}" {
		t.Errorf("the signing step's env is %v, want the rolling keystore and its password", env)
	}
	file := readWorkflow(t, "release.yml")
	start := strings.Index(file, "\n  fdroid-rolling-index:\n")
	end := strings.Index(file, "\n  # The site (site.yml)")
	if start < 0 || end < start {
		t.Fatal("release.yml: the two jobs are not found")
	}
	jobs := file[start:end]
	for _, secret := range []string{"MASSIMO_FDROID_ROLLING_KEYSTORE", "MASSIMO_FDROID_ROLLING_KEYSTORE_PASSWORD"} {
		if n := strings.Count(jobs, "secrets."+secret+" "); n != 2 { // the flag of the job and the signing step
			t.Errorf("secret %s is read %d times by the two jobs, want 2 (the job's flag and the signing step)", secret, n)
		}
	}
	if strings.Count(jobs, "secrets.") != 4 {
		t.Errorf("the two jobs read %d secrets, want the keystore and its password twice each", strings.Count(jobs, "secrets."))
	}
	if idx := strings.Index(jobs, "\n  fdroid-rolling-sign:\n"); strings.Contains(jobs[:idx], "secrets.") {
		t.Error("fdroid-rolling-index reads a secret")
	}

	// The two scripts are the rolling kind's.
	for _, tc := range []struct{ step, want string }{
		{"Make the repository from the rolling releases", "packaging/fdroid/publish.sh --kind rolling "},
		{"Check the rolling repository again and sign it", "packaging/fdroid/sign.sh --kind rolling "},
	} {
		if script := stepScript(t, "release.yml", tc.step); !strings.Contains(script, tc.want) {
			t.Errorf("step %q does not run %q:\n%s", tc.step, tc.want, script)
		}
	}

	// The artifact one job uploads is the one the other downloads, and
	// sign.sh reads it from where it is put.
	var up, down string
	for _, s := range parsedJob(t, "release.yml", "fdroid-rolling-index").Steps {
		if strings.HasPrefix(s.Uses, "actions/upload-artifact@") {
			up = s.With["name"].(string)
		}
	}
	signSteps := parsedJob(t, "release.yml", "fdroid-rolling-sign").Steps
	var dlPath string
	for _, s := range signSteps {
		if strings.HasPrefix(s.Uses, "actions/download-artifact@") {
			down, dlPath = s.With["name"].(string), s.With["path"].(string)
		}
	}
	if up == "" || up != down {
		t.Errorf("the index job uploads the artifact %q and the signing job downloads %q", up, down)
	}
	if script := stepScript(t, "release.yml", "Check the rolling repository again and sign it"); !strings.Contains(script, "--in "+dlPath+" ") {
		t.Errorf("sign.sh is not given the downloaded directory %s as --in:\n%s", dlPath, script)
	}

	// The site follows both jobs and reads neither's answer.
	site := rawJob(t, "release.yml", "site")
	needs := jobNeeds(t, site)
	for _, id := range rollingFdroidJobs {
		if !slices.Contains(needs, id) {
			t.Errorf("the site's needs %v lack %s: it would deploy before the rolling index is attached", needs, id)
		}
	}
	if cond, _ := site["if"].(string); strings.Contains(cond, "fdroid") {
		t.Errorf("the site's condition reads an F-Droid job: %s", cond)
	}

	// Publish keeps the index the signing job attached.
	if script := stepScript(t, "release.yml", "Publish"); !strings.Contains(script, "massimo-fdroid-rolling-index.tar.gz") {
		t.Error("rolling's Publish does not keep massimo-fdroid-rolling-index.tar.gz: the next build would delete it")
	}
}

// slicesEqualMap reports whether a decoded YAML mapping has exactly the
// pairs given.
func slicesEqualMap(got any, want map[string]any) bool {
	m, ok := got.(map[string]any)
	if !ok || len(m) != len(want) {
		return false
	}
	for k, v := range want {
		if m[k] != v {
			return false
		}
	}
	return true
}

// A stub sign.sh of the signing job's tree: it takes what the script gives
// it, checks it, and ends as STUB_SIGN says: signed (writes the index
// asset), drift (warns and writes nothing, exit status 0) or tamper (a
// refusal, exit status 1).
const stubRollingSign = `#!/usr/bin/env bash
set -eu
want=(--kind rolling --in fdroid-rolling-index --out fdroid-rolling-signed --keystore KS --cert app/android/signing/fdroid-rolling-cert.pem --repo owner/repo --index-asset ASSET)
got=("$@")
asset=""
ks=""
for i in "${!got[@]}"; do
	case "${got[$i]}" in
	--index-asset) asset=${got[$((i + 1))]}; got[$((i + 1))]=ASSET ;;
	--keystore) ks=${got[$((i + 1))]}; got[$((i + 1))]=KS ;;
	esac
done
[ "${got[*]}" = "${want[*]}" ] || { echo "sign stub: $*" >&2; exit 2; }
[ "$asset" = "$RUNNER_TEMP/massimo-fdroid-rolling-index.tar.gz" ] || { echo "sign stub: the asset is $asset" >&2; exit 2; }
[ "${FDROID_KS_PASS:-}" = secret ] || { echo "sign stub: no password" >&2; exit 2; }
[ -z "${FDROID_KEYSTORE+set}" ] || { echo "sign stub: the keystore's base64 form is in the environment" >&2; exit 2; }
printf '%s %s %s\n' "$ks" "$(stat -c %a "$ks")" "$(cat "$ks")" >>"$STUB_LOG/sign"
case "$STUB_SIGN" in
signed) echo signed >"$asset" ;;
drift) echo "::warning::sign.sh: the releases have moved on since the index was made" ;;
tamper) echo "sign.sh: the index is not the one of the releases" >&2; exit 1 ;;
*) exit 2 ;;
esac
`

// rollingFdroidTree makes the directory the signing job's steps run in:
// the checkout's certificate and the artifact's directory, the stub sign.sh
// and gh on the PATH of the env returned.
func rollingFdroidTree(t *testing.T) (dir string, env []string) {
	t.Helper()
	dir, env = rollingTree(t)
	for name, content := range map[string]string{
		"packaging/fdroid/sign.sh":                    stubRollingSign,
		"app/android/signing/fdroid-rolling-cert.pem": "certificate\n",
		"fdroid-rolling-index/apks.tsv":               "massimo.nightly_1.apk\n",
	} {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		mode := os.FileMode(0o644)
		if strings.HasSuffix(name, ".sh") {
			mode = 0o755
		}
		if err := os.WriteFile(path, []byte(content), mode); err != nil {
			t.Fatal(err)
		}
	}
	return dir, env
}

// TestRollingFdroidSigningSteps: the readiness step is ready only with both
// secrets and the committed certificate, and warns without either; the
// signing step gives sign.sh the decoded keystore (in a directory of its
// own, owner-only, removed afterwards), the password in its environment, the
// kind, the downloaded directory and the committed certificate; it reports
// signed only where sign.sh wrote the index (a drift writes none and ends
// well, a tamper fails the step); and the index goes up to the build's own
// release, replacing an older one, and to no other.
func TestRollingFdroidSigningSteps(t *testing.T) {
	ready := stepScript(t, "release.yml", "Check the rolling key and certificate")
	for _, tc := range []struct {
		key, cert bool
		want      string
		warns     string
	}{
		{true, true, "true", ""},
		{false, true, "", "MASSIMO_FDROID_ROLLING_KEYSTORE or its password is not set in signing-rolling"},
		{true, false, "", "app/android/signing/fdroid-rolling-cert.pem is not committed"},
	} {
		dir, env := rollingFdroidTree(t)
		if !tc.cert {
			if err := os.Remove(filepath.Join(dir, "app/android/signing/fdroid-rolling-cert.pem")); err != nil {
				t.Fatal(err)
			}
		}
		key := "false"
		if tc.key {
			key = "true"
		}
		outputs, log, err := runStep(t, dir, env, ready, "HAS_FDROID_ROLLING_KEY="+key)
		if err != nil {
			t.Fatalf("key %v, cert %v: %v\n%s", tc.key, tc.cert, err, log)
		}
		if outputs["ready"] != tc.want {
			t.Errorf("key %v, cert %v: ready is %q, want %q", tc.key, tc.cert, outputs["ready"], tc.want)
		}
		if tc.warns != "" && !(strings.Contains(log, "::warning::") && strings.Contains(log, tc.warns)) {
			t.Errorf("key %v, cert %v: no warning naming %q in\n%s", tc.key, tc.cert, tc.warns, log)
		}
	}

	sign := stepScript(t, "release.yml", "Check the rolling repository again and sign it")
	attach := stepScript(t, "release.yml", "Attach the signed rolling index to the release")
	for _, tc := range []struct {
		mode   string
		signed string
		fails  bool
	}{
		{"signed", "true", false},
		{"drift", "", false},
		{"tamper", "", true},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			dir, env := rollingFdroidTree(t)
			outputs, log, err := runStep(t, dir, env, sign, "STUB_SIGN="+tc.mode, "FDROID_KEYSTORE=QUFBQQ==", "FDROID_KS_PASS=secret",
				"GITHUB_REPOSITORY=owner/repo", "GH_TOKEN=token")
			if (err != nil) != tc.fails {
				t.Fatalf("the step's error is %v, want an error %v\n%s", err, tc.fails, log)
			}
			if outputs["signed"] != tc.signed {
				t.Errorf("signed is %q, want %q\n%s", outputs["signed"], tc.signed, log)
			}
			calls := readLog(t, dir, "sign")
			if len(calls) != 1 || !strings.HasSuffix(calls[0], " 600 AAAA") {
				t.Fatalf("sign.sh saw the keystore as %q, want one owner-only file holding the decoded secret", calls)
			}
			if ks := strings.Fields(calls[0])[0]; exists("/", strings.TrimPrefix(ks, "/")) {
				t.Errorf("the keystore %s is left behind", ks)
			}
			if tc.mode == "drift" && !strings.Contains(log, "::notice::nothing was signed") {
				t.Errorf("a drift says nothing in\n%s", log)
			}

			// The attaching step runs only where signed; run as such.
			if tc.signed != "true" {
				return
			}
			runRollingStep(t, dir, env, attach, "RELEASE=release/devel", "GITHUB_REPOSITORY=owner/repo", "GH_TOKEN=token")
			want := "release upload release/devel --repo owner/repo --clobber " + filepath.Join(dir, "tmp", "massimo-fdroid-rolling-index.tar.gz")
			if got := readLog(t, dir, "gh"); !slices.Equal(got, []string{want}) {
				t.Errorf("gh was called as %q, want %q", got, want)
			}
		})
	}

	// The conditions that make the steps follow one another.
	job := parsedJob(t, "release.yml", "fdroid-rolling-sign")
	for _, tc := range []struct {
		step string
		ctx  map[string]string
		want bool
	}{
		{"the download", map[string]string{"steps.ready.outputs.ready": "true"}, true},
		{"the download", map[string]string{"steps.ready.outputs.ready": ""}, false},
	} {
		for _, s := range job.Steps {
			if strings.HasPrefix(s.Uses, "actions/download-artifact@") {
				if got := holds(t, s.If, tc.ctx); got != tc.want {
					t.Errorf("%s with %v: %v, want %v", tc.step, tc.ctx, got, tc.want)
				}
			}
		}
	}
	noIndex := job.step(t, "name", "No rolling index")
	for _, tc := range []struct {
		ready, download string
		want            bool
	}{
		{"true", "failure", true}, {"true", "success", false}, {"", "", false},
	} {
		ctx := map[string]string{"steps.ready.outputs.ready": tc.ready, "steps.download.outcome": tc.download}
		if got := holds(t, noIndex.If, ctx); got != tc.want {
			t.Errorf("the warning for no index with ready %q, download %q: %v, want %v", tc.ready, tc.download, got, tc.want)
		}
	}
	for _, tc := range []struct {
		step string
		ctx  map[string]string
		want bool
	}{
		{"Check the rolling repository again and sign it", map[string]string{"steps.download.outcome": "success"}, true},
		{"Check the rolling repository again and sign it", map[string]string{"steps.download.outcome": "failure"}, false},
		{"Check the rolling repository again and sign it", map[string]string{"steps.download.outcome": "skipped"}, false},
		{"Attach the signed rolling index to the release", map[string]string{"steps.sign.outputs.signed": "true"}, true},
		{"Attach the signed rolling index to the release", map[string]string{"steps.sign.outputs.signed": ""}, false},
	} {
		if got := holds(t, job.step(t, "name", tc.step).If, tc.ctx); got != tc.want {
			t.Errorf("step %q with %v runs %v, want %v", tc.step, tc.ctx, got, tc.want)
		}
	}
}

// runStep runs the script of a step in dir as GitHub's default shell does
// (bash -e), with the env and the extra variables, and returns what it
// wrote to GITHUB_OUTPUT, its log and the error of the run, which the caller
// reads.
func runStep(t *testing.T, dir string, env []string, script string, extra ...string) (map[string]string, string, error) {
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

// TestRollingFdroidIndexStep: the index job makes nothing without the
// committed certificate (a warning, and no later step runs), and runs
// publish.sh with the rolling kind, the committed certificate and the
// repository otherwise.
func TestRollingFdroidIndexStep(t *testing.T) {
	cert := stepScript(t, "release.yml", "Check the rolling certificate")
	dir, env := rollingFdroidTree(t)
	outputs, log, err := runStep(t, dir, env, cert)
	if err != nil || outputs["present"] != "true" {
		t.Errorf("with the certificate: outputs %v, error %v\n%s", outputs, err, log)
	}
	if err := os.Remove(filepath.Join(dir, "app/android/signing/fdroid-rolling-cert.pem")); err != nil {
		t.Fatal(err)
	}
	outputs, log, err = runStep(t, dir, env, cert)
	if err != nil || outputs["present"] != "" || !strings.Contains(log, "::warning::app/android/signing/fdroid-rolling-cert.pem is not committed") {
		t.Errorf("without the certificate: outputs %v, error %v\n%s", outputs, err, log)
	}
	job := parsedJob(t, "release.yml", "fdroid-rolling-index")
	for _, s := range job.Steps {
		if s.Name == "Check the rolling certificate" || strings.HasPrefix(s.Uses, "actions/checkout@") {
			continue
		}
		if holds(t, s.If, map[string]string{"steps.cert.outputs.present": ""}) {
			t.Errorf("step %q runs without the certificate", s.Name+s.Uses)
		}
		if !holds(t, s.If, map[string]string{"steps.cert.outputs.present": "true"}) {
			t.Errorf("step %q does not run with the certificate", s.Name+s.Uses)
		}
	}
}
