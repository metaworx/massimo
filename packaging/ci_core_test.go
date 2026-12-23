// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package packaging

import (
	"fmt"
	"maps"
	"strings"
	"testing"
)

// condition is a job's if: of ci.yml, in the part of GitHub's expression
// language those conditions use: !, &&, ||, parentheses, == and != between
// a value and a string, the function cancelled(), and the values of
// needs.<job>.outputs.<name> and needs.<job>.result, which a test gives.
type condition struct{ src string }

// conditionOf is the condition of the job id: what its if: line holds
// between ${{ and }}.
func conditionOf(t *testing.T, id string) condition {
	t.Helper()
	line := strings.TrimSpace(ciJobIf(t, id))
	expr, ok := strings.CutPrefix(line, "if: ${{ ")
	if !ok || !strings.HasSuffix(expr, " }}") {
		t.Fatalf("the if: of ci.yml's job %s is not one ${{ }} expression: %s", id, line)
	}
	return condition{strings.TrimSuffix(expr, " }}")}
}

// holds evaluates the condition with the values given by name
// (needs.changes.outputs.app: "true"), the workflow not cancelled; a name
// it needs and finds none for fails the test, so that a condition cannot
// start reading an answer a test does not give.
func (c condition) holds(t *testing.T, values map[string]string) bool {
	t.Helper()
	p := &conditionParser{t: t, src: c.src, values: values}
	got := p.or()
	p.space()
	if p.at < len(p.src) {
		t.Fatalf("the condition %q: unread from %q", c.src, p.src[p.at:])
	}
	return got
}

// conditionParser reads a condition by recursive descent, evaluating it
// as it reads.
type conditionParser struct {
	t      *testing.T
	src    string
	at     int
	values map[string]string
}

func (p *conditionParser) space() {
	for p.at < len(p.src) && p.src[p.at] == ' ' {
		p.at++
	}
}

// eat reads tok where the source has it next.
func (p *conditionParser) eat(tok string) bool {
	p.space()
	if strings.HasPrefix(p.src[p.at:], tok) {
		p.at += len(tok)
		return true
	}
	return false
}

func (p *conditionParser) or() bool {
	got := p.and()
	for p.eat("||") {
		right := p.and() // read in any case, so that the source is parsed to its end
		got = got || right
	}
	return got
}

func (p *conditionParser) and() bool {
	got := p.unary()
	for p.eat("&&") {
		right := p.unary()
		got = got && right
	}
	return got
}

func (p *conditionParser) unary() bool {
	if p.eat("!") {
		return !p.unary()
	}
	if p.eat("(") {
		got := p.or()
		if !p.eat(")") {
			p.t.Fatalf("the condition %q: no ) at %d", p.src, p.at)
		}
		return got
	}
	if p.eat("cancelled()") {
		return false
	}
	name := p.name()
	op := ""
	switch {
	case p.eat("=="):
		op = "=="
	case p.eat("!="):
		op = "!="
	default:
		p.t.Fatalf("the condition %q: no comparison after %s at %d", p.src, name, p.at)
	}
	p.space()
	if p.at >= len(p.src) || p.src[p.at] != '\'' {
		p.t.Fatalf("the condition %q: no string after %s %s at %d", p.src, name, op, p.at)
	}
	end := strings.IndexByte(p.src[p.at+1:], '\'')
	if end < 0 {
		p.t.Fatalf("the condition %q: a string not closed at %d", p.src, p.at)
	}
	want := p.src[p.at+1 : p.at+1+end]
	p.at += end + 2
	have, ok := p.values[name]
	if !ok {
		p.t.Fatalf("the condition %q reads %s, which the test gives no value", p.src, name)
	}
	return (have == want) == (op == "==")
}

// name reads a dotted name, needs.changes.outputs.app.
func (p *conditionParser) name() string {
	p.space()
	start := p.at
	for p.at < len(p.src) && (p.src[p.at] == '.' || p.src[p.at] == '_' || p.src[p.at] >= 'a' && p.src[p.at] <= 'z' || p.src[p.at] >= '0' && p.src[p.at] <= '9') {
		p.at++
	}
	if start == p.at {
		p.t.Fatalf("the condition %q: no name at %d", p.src, start)
	}
	return p.src[start:p.at]
}

// answers are what What to test gives the conditions below: the six
// outputs that decide the core job and the Android jobs, as the values
// they take (an empty one is a step that failed: only false skips a job),
// and the event, a pull request's unless a test says otherwise.
func answers(suite, code, core, app, tested, appDone string) map[string]string {
	return map[string]string{
		"github.event_name":              "pull_request",
		"needs.changes.outputs.suite":    suite,
		"needs.changes.outputs.code":     code,
		"needs.changes.outputs.core":     core,
		"needs.changes.outputs.app":      app,
		"needs.changes.outputs.tested":   tested,
		"needs.changes.outputs.app_done": appDone,
	}
}

// TestCIAppCoreRunsWhereTheAndroidJobsDo: the Android app job and each leg
// of the emulator take the .aar of the job App core (their needs), so that
// whenever a run asks for them it must have run it, or they would be
// skipped without a word, and All tests passed counts a skipped job as
// passed. Over every combination of What to test's answers (true, false
// and none, which a step that failed leaves) and of the events, the core job
// runs exactly where its own gate says (core, not for code that passed
// before) or an Android job's does (app, not app_done); and an Android job
// runs exactly where its own gate says, once the core job has passed: the
// emulator's, the app's alone; Android app's, the app's, or the core's
// sources changed (core, not for code that passed before) and no manual run,
// whose words alone decide: the add-on, which carries the core, is built
// there.
func TestCIAppCoreRunsWhereTheAndroidJobsDo(t *testing.T) {
	core := conditionOf(t, "appcore")
	android := []struct {
		id string
		c  condition
	}{{"android", conditionOf(t, "android")}, {"emulator", conditionOf(t, "emulator")}}
	states := []string{"true", "false", ""}
	runs := 0
	for _, suite := range states {
		for _, code := range states {
			for _, coreAnswer := range states {
				for _, app := range states {
					for _, tested := range states {
						for _, appDone := range states {
							for _, event := range []string{"pull_request", "push", "workflow_dispatch"} {
								a := answers(suite, code, coreAnswer, app, tested, appDone)
								a["github.event_name"] = event
								in := fmt.Sprintf("%s: suite=%q code=%q core=%q app=%q tested=%q app_done=%q", event, suite, code, coreAnswer, app, tested, appDone)
								own := suite != "false" && code != "false" && coreAnswer != "false" && tested != "true"
								wantApp := suite != "false" && code != "false" && app != "false" && appDone != "true"
								wantCore := own || wantApp
								if got := core.holds(t, a); got != wantCore {
									t.Errorf("%s: App core runs %v, want %v", in, got, wantCore)
								}
								for _, j := range android {
									want := wantApp
									if j.id == "android" {
										want = want || own && event != "workflow_dispatch"
									}
									// The core job's result, as the run has it.
									result := "skipped"
									if wantCore {
										result = "success"
									}
									with := func(r string) map[string]string {
										v := maps.Clone(a)
										v["needs.appcore.result"] = r
										return v
									}
									if got := j.c.holds(t, with(result)); got != want {
										t.Errorf("%s: %s runs %v, want %v", in, j.id, got, want)
									}
									if want && result != "success" {
										t.Errorf("%s: %s would run and App core would not", in, j.id)
									}
									for _, bad := range []string{"failure", "cancelled", "skipped"} {
										if j.c.holds(t, with(bad)) {
											t.Errorf("%s runs where App core's result is %s", j.id, bad)
										}
									}
									runs++
								}
							}
						}
					}
				}
			}
		}
	}
	if runs < 1000 {
		t.Fatalf("%d combinations", runs)
	}
}

// TestCIAppCoreOnAManualRun: the words of a manual run leave jobs out,
// and what the Android jobs need stays: only=android and skip=core run App
// core beside the Android jobs, which cannot do without its .aar, only=core
// runs it alone, skip=android leaves the Android jobs out and runs it for
// its own check, and only a word that leaves out both leaves out both.
// What to test's own script answers, as a manual run gets them.
func TestCIAppCoreOnAManualRun(t *testing.T) {
	core, android, emulator := conditionOf(t, "appcore"), conditionOf(t, "android"), conditionOf(t, "emulator")
	for _, tc := range []struct {
		only, skip                string
		wantCore, wantAndroidJobs bool
	}{
		{"", "", true, true},
		{"android", "", true, true},
		{"core", "", true, false},
		{"", "core", true, true},
		{"", "android", true, false},
		{"", "android core", false, false},
		{"go", "", false, false},
		{"android core", "", true, true},
	} {
		name := fmt.Sprintf("only=%q skip=%q", tc.only, tc.skip)
		t.Run(name, func(t *testing.T) {
			run := runWhatToTestManually(t, tc.only, tc.skip)
			if !run.ok {
				t.Fatalf("What to test failed:\n%s", run.log)
			}
			values := map[string]string{"github.event_name": "workflow_dispatch"}
			for _, k := range []string{"suite", "code", "core", "app", "tested", "app_done"} {
				values["needs.changes.outputs."+k] = run.outputs[k]
			}
			if got := core.holds(t, values); got != tc.wantCore {
				t.Errorf("App core runs %v, want %v (core=%s app=%s)", got, tc.wantCore, run.outputs["core"], run.outputs["app"])
			}
			values["needs.appcore.result"] = "success"
			if !tc.wantCore {
				values["needs.appcore.result"] = "skipped"
			}
			if got := android.holds(t, values); got != tc.wantAndroidJobs {
				t.Errorf("Android app runs %v, want %v", got, tc.wantAndroidJobs)
			}
			if got := emulator.holds(t, values); got != tc.wantAndroidJobs {
				t.Errorf("Android emulator runs %v, want %v", got, tc.wantAndroidJobs)
			}
		})
	}
}

// TestCIAppCoreHandsOverItsAar: the job App core uploads the .aar it
// compared, the artifact app-core, a file, with a short retention and
// the error of a missing file, once the comparison has passed and the files
// that a difference keeps are uploaded; Android app and each leg of
// Android emulator download it into app/android/core, before the first
// build of Gradle, which takes the core where the .aar is there; the
// copy of the tree that Android app builds the second APKs in gets the
// same file; the add-on's APKs hold the library of each of the four ABIs,
// and the app's none (packaging/app-libs.sh). The job waits for it (needs).
func TestCIAppCoreHandsOverItsAar(t *testing.T) {
	ci := readWorkflow(t, "ci.yml")
	core := workflowJob(t, ci, "appcore")
	wants(t, "App core", core, "          name: app-core\n          path: app/android/core/core.aar\n          if-no-files-found: error\n          retention-days: 3\n")
	if cmp, upload := strings.Index(core, "cmp -s"), strings.Index(core, "          name: app-core\n"); cmp < 0 || upload < cmp {
		t.Errorf("App core uploads the .aar before it has compared it")
	}
	download := "      - uses: actions/download-artifact@9000827ccba6bdab643e8b6fd33ac0654aef8333 # v8.0.2\n        with:\n          name: app-core\n          path: app/android/core\n"
	for id, build := range map[string]string{"android": "./gradlew", "emulator": "tools/app-emulator/run.sh"} {
		job := workflowJob(t, ci, id)
		wants(t, "ci.yml's job "+id, job, "\n    needs: [ changes, appcore ]\n", download)
		if got, first := strings.Index(job, download), strings.Index(job, build); got < 0 || first < got {
			t.Errorf("job %s runs %s before it takes the .aar into the tree", id, build)
		}
		lacks(t, "ci.yml's job "+id, job, "make app-core-android")
	}
	android := workflowJob(t, ci, "android")
	wants(t, "Android app", android,
		"          mkdir -p \"${other}/app/android/core\"\n          cp app/android/core/core.aar \"${other}/app/android/core/core.aar\"\n",
		// The debug APKs.
		"          packaging/app-libs.sh core armeabi-v7a,arm64-v8a,x86,x86_64 app/android/server/build/outputs/apk/foss/debug/server-foss-debug.apk\n",
		"            packaging/app-libs.sh none app/android/app/build/outputs/apk/foss/debug/app-foss-debug.apk\n",
		// The release APKs, built at two paths.
		"          addon=app/android/server/build/outputs/apk/foss/release/server-foss-release-unsigned.apk\n",
		":app:assembleFossRelease :server:assembleFossRelease)\n",
		"          packaging/app-libs.sh none \"$apk\"\n          packaging/app-libs.sh core armeabi-v7a,arm64-v8a,x86,x86_64 \"$addon\"\n",
		// The signing rehearsal.
		":server:assembleNightlyRelease)\n",
		"          packaging/app-libs.sh none \"$aab\" \"$nightly\"\n",
		"packaging/app-sign.sh apk \"$addon\" ", "packaging/app-sign.sh apk \"$addon_nightly\" ")
	lacks(t, "Android app", android, "lib/${abi}/libgojni.so")
	if cp, build := strings.Index(android, "cp app/android/core/core.aar"), strings.Index(android, "./gradlew --no-daemon --no-build-cache"); cp < 0 || build < cp {
		t.Errorf("Android app builds the release APKs at two paths before the copy has the .aar")
	}
}

// TestCIAndroidAppForTheCoresSources: a pull request that changes a source
// of the core and nothing of the app runs Android app, which says why in
// What to test's summary, and builds, tests and lints the add-on, which
// carries the core, and runs none of the app's steps: its env APP is the
// app's gate, and each step that builds the app, or compares or signs its
// APKs, asks it; the add-on's build asks nothing.
func TestCIAndroidAppForTheCoresSources(t *testing.T) {
	android := conditionOf(t, "android")
	for _, tc := range []struct {
		name, changed string
		app, core     string
		runs, said    bool
	}{
		{"a source of the server", "internal/server/rooms.go", "false", "true", true, true},
		{"the app's own", "app/android/server/build.gradle.kts", "true", "false", true, false},
		{"the core's API, in app/", "app/core/core.go", "true", "true", true, false},
		{"the server's tests alone", "internal/server/rooms_test.go", "false", "false", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			run, _ := runWhatToTestOnPullRequest(t, "", tc.changed)
			wantOutputs(t, run, map[string]string{"code": "true", "tested": "false", "app": tc.app, "core": tc.core})
			values := map[string]string{"github.event_name": "pull_request", "needs.appcore.result": "success"}
			for _, k := range []string{"suite", "code", "core", "app", "tested", "app_done"} {
				values["needs.changes.outputs."+k] = run.outputs[k]
			}
			if got := android.holds(t, values); got != tc.runs {
				t.Errorf("Android app runs %v, want %v", got, tc.runs)
			}
			if got := strings.Contains(run.summary, "Android app builds and tests the add-on Massimo Server"); got != tc.said {
				t.Errorf("the summary says that Android app tests the add-on alone: %v, want %v\n%s", got, tc.said, run.summary)
			}
		})
	}

	job := parsedJob(t, "ci.yml", "android")
	if got, want := job.Env["APP"], "${{ needs.changes.outputs.app != 'false' && needs.changes.outputs.app_done != 'true' }}"; got != want {
		t.Errorf("Android app's APP is %q, want %q, the app's gate", got, want)
	}
	ctx := func(app string) map[string]string { return map[string]string{"env.APP": app} }
	apps, addons := 0, 0
	for _, s := range job.Steps {
		if s.Run == "" {
			continue
		}
		if strings.Contains(s.Run, ":app:") {
			apps++
			if holds(t, s.If, ctx("false")) || !holds(t, s.If, ctx("true")) {
				t.Errorf("the step %q builds the app and is not run where APP is true and only there: if: %q", s.Name, s.If)
			}
		} else if strings.Contains(s.Run, ":server:") {
			addons++
			if s.If != "" {
				t.Errorf("the step %q, the add-on's own, has the condition %q", s.Name, s.If)
			}
			wants(t, "the add-on's step", s.Run, ":server:assembleFossDebug", ":server:testFossDebugUnitTest", ":server:lintFossDebug")
		}
	}
	// The debug build, the release APKs' two paths and the signing rehearsal.
	if apps != 3 || addons != 1 {
		t.Errorf("Android app has %d steps that build the app and %d that build the add-on alone, want 3 and 1", apps, addons)
	}
}
