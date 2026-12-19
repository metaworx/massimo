// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package packaging

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// cacheRoutes is gh as cache-prune.sh calls it (writeFakeGH): a GET of the
// caches answers $FAKE_GH/caches.json, whatever its key and ref filters
// ask, so that the script's own choice is what the test sees; a DELETE
// fails where $FAKE_GH/<kind>-<id> exists: gone with HTTP 404, fail with
// 500, rate with 429, limit with a 403 for the secondary rate limit, forbid
// with a 403 for the permission. A DELETE that succeeds, and no other call,
// is logged to $FAKE_GH/calls.
var cacheRoutes = fakeRoutes{
	paths: `
"GET "*"/actions/caches?"*) answer "$FAKE_GH/caches.json" ;;
"DELETE "*)
	id="${path##*/}"
	[ ! -e "$FAKE_GH/gone-$id" ] || not_found
	[ ! -e "$FAKE_GH/fail-$id" ] || fail "gh: Server Error (HTTP 500)"
	[ ! -e "$FAKE_GH/rate-$id" ] || fail "gh: Too Many Requests (HTTP 429)"
	[ ! -e "$FAKE_GH/limit-$id" ] || fail "gh: You have exceeded a secondary rate limit. (HTTP 403)"
	[ ! -e "$FAKE_GH/forbid-$id" ] || fail "gh: Resource not accessible by integration (HTTP 403)"
	logcall ;;
`,
}

// actionsCache is a cache entry as the API lists it.
type actionsCache struct {
	ID      int64  `json:"id"`
	Key     string `json:"key"`
	Ref     string `json:"ref"`
	Created string `json:"created_at"`
	Size    int64  `json:"size_in_bytes"`
}

// overlay is the entry of CodeQL's overlay database for the language at
// the commit numbered n, made at minute n, of run 100+n.
func overlay(id int64, lang string, n int) actionsCache {
	sha := strings.Repeat(fmt.Sprintf("%x", n%16), 40)
	return actionsCache{ID: id, Key: fmt.Sprintf("codeql-overlay-base-database-1-433570c23e836bda-%s-2.27.4-%s-%d-1", lang, sha, 100+n),
		Ref: "refs/heads/main", Created: fmt.Sprintf("2026-11-18T10:%02d:00Z", n), Size: 40_000_000}
}

// runCachePrune runs packaging/cache-prune.sh against cacheRoutes with the
// entries, the deletes that fail by kind (cacheRoutes), no pause between
// deletes and the environment's additions; it returns the script's
// output, the summary, the ids it deleted, and its exit error.
func runCachePrune(t *testing.T, caches []actionsCache, failing map[string][]int64, env ...string) (out, summary string, deleted []int64, err error) {
	t.Helper()
	bash := scriptShell(t)
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	if err := os.Mkdir(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFakeGH(t, bin, cacheRoutes)
	writeJSON(t, filepath.Join(dir, "caches.json"), map[string]any{"total_count": len(caches), "actions_caches": caches})
	for kind, ids := range failing {
		for _, id := range ids {
			if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("%s-%d", kind, id)), nil, 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	cmd := exec.Command(bash, "cache-prune.sh")
	cmd.Env = append(append(os.Environ(),
		"PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"),
		"FAKE_GH="+dir,
		"GITHUB_REPOSITORY=owner/repo",
		"GITHUB_STEP_SUMMARY="+filepath.Join(dir, "summary.md"),
		"KEEP=", "DRY_RUN=", "PRUNE_PAUSE=0"), env...)
	got, runErr := cmd.CombinedOutput()
	s, _ := os.ReadFile(filepath.Join(dir, "summary.md"))
	calls, _ := os.ReadFile(filepath.Join(dir, "calls"))
	for _, line := range strings.Fields(string(calls)) {
		var id int64
		if _, err := fmt.Sscanf(line, "repos/owner/repo/actions/caches/%d", &id); err == nil {
			deleted = append(deleted, id)
		}
	}
	slices.Sort(deleted)
	return string(got), string(s), deleted, runErr
}

// TestCachePrune: CodeQL's overlay databases of all but the newest commits
// go, per language and CLI version; the Go jobs' caches, setup-go's,
// CodeQL's other caches, an entry of another ref and a key of another
// form stay, though the API lists them.
func TestCachePrune(t *testing.T) {
	var caches []actionsCache
	id := int64(1)
	for n := 1; n <= 5; n++ {
		for _, lang := range []string{"go", "javascript", "python"} {
			caches = append(caches, overlay(id, lang, n))
			id++
		}
	}
	// A re-run of commit 4's Go analysis, and an older CLI's two commits.
	rerun := overlay(40, "go", 4)
	rerun.Key = strings.Replace(rerun.Key, "-104-1", "-104-2", 1)
	oldCLI := []actionsCache{overlay(50, "go", 1), overlay(51, "go", 2)}
	for i := range oldCLI {
		oldCLI[i].Key = strings.Replace(oldCLI[i].Key, "2.27.4", "2.27.3", 1)
	}
	pr := overlay(60, "go", 1)
	pr.Ref = "refs/pull/7/merge"
	odd := overlay(61, "go", 1)
	odd.Key = "codeql-overlay-base-database-1-433570c23e836bda-go-2.27.4-not-a-commit"
	others := []actionsCache{
		{ID: 70, Key: "go-vet-Linux-X64-go1.26.11-abc-" + strings.Repeat("1", 40), Ref: "refs/heads/main", Created: "2026-11-18T09:00:00Z", Size: 900_000_000},
		{ID: 71, Key: "setup-go-Linux-x64-ubuntu26-go-1.26.11-abc", Ref: "refs/heads/main", Created: "2026-11-18T09:00:00Z", Size: 13_000_000},
		{ID: 72, Key: "codeql-dependencies-1-Linux-go-abc", Ref: "refs/heads/main", Created: "2026-11-18T09:00:00Z", Size: 225_000_000},
		{ID: 73, Key: "codeql-overlay-status-java-2.27.4-runner-140GB", Ref: "refs/heads/main", Created: "2026-11-18T09:00:00Z", Size: 327},
	}
	caches = append(append(append(caches, rerun, pr, odd), oldCLI...), others...)
	// Commits 1 and 2 of each language go; 3 to 5 stay, the re-run of 4
	// with them; the older CLI's two are its stem's newest.
	want := []int64{1, 2, 3, 4, 5, 6}

	out, summary, deleted, err := runCachePrune(t, caches, nil)
	if err != nil {
		t.Fatalf("cache-prune.sh: %v\n%s", err, out)
	}
	if !slices.Equal(deleted, want) {
		t.Errorf("deleted %v, want %v\n%s", deleted, want, out)
	}
	wants(t, "the summary", summary, "6 overlay database(s) of older commits deleted, 240 MB", "the 3 newest commits' kept",
		"- 1 with a key of another form, left alone")
	// The odd key is counted, as a sign that CodeQL changed its keys.
	wants(t, "the output", out, "::warning::1 of main's caches under codeql-overlay-base-database- have a key of another form")

	t.Run("keep", func(t *testing.T) {
		out, _, deleted, err := runCachePrune(t, caches, nil, "KEEP=4")
		if err != nil || !slices.Equal(deleted, []int64{1, 2, 3}) {
			t.Errorf("KEEP=4 deleted %v (%v), want commit 1's\n%s", deleted, err, out)
		}
		if out, _, _, err := runCachePrune(t, caches, nil, "KEEP=0"); err == nil {
			t.Errorf("KEEP=0 passed:\n%s", out)
		}
	})

	t.Run("dry run", func(t *testing.T) {
		out, summary, deleted, err := runCachePrune(t, caches, nil, "DRY_RUN=1")
		if err != nil || len(deleted) > 0 {
			t.Errorf("a dry run deleted %v (%v)\n%s", deleted, err, out)
		}
		wants(t, "the dry run's output", out, "would delete "+caches[0].Key)
		wants(t, "the dry run's summary", summary, "6 overlay database(s) of older commits to delete (dry run)")
	})

	// An entry already gone counts as done; one that cannot be deleted
	// fails the script once the rest are deleted.
	t.Run("failures", func(t *testing.T) {
		out, summary, deleted, err := runCachePrune(t, caches, map[string][]int64{"gone": {2}})
		if err != nil || !slices.Equal(deleted, []int64{1, 3, 4, 5, 6}) {
			t.Errorf("with 2 gone: deleted %v (%v)\n%s", deleted, err, out)
		}
		wants(t, "the summary", summary, "1 already gone")
		out, summary, deleted, err = runCachePrune(t, caches, map[string][]int64{"fail": {2}})
		if err == nil || !slices.Equal(deleted, []int64{1, 3, 4, 5, 6}) {
			t.Errorf("with 2 failing: deleted %v (%v)\n%s", deleted, err, out)
		}
		wants(t, "the output", out, "::warning::could not delete "+caches[1].Key)
		wants(t, "the summary", summary, "1 could not be deleted")
	})

	// A refusal for the rate stops the run, which passes, and the next
	// run deletes the rest; another 403 stops it too, and fails it. The
	// oldest go first: commit 1's three, then commit 2's.
	t.Run("refusals", func(t *testing.T) {
		for kind, failed := range map[string]bool{"rate": false, "limit": false, "forbid": true} {
			out, summary, deleted, err := runCachePrune(t, caches, map[string][]int64{kind: {5}})
			if (err != nil) != failed || !slices.Equal(deleted, []int64{1, 2, 3, 4}) {
				t.Errorf("%s at 5: deleted %v (%v), want 1 to 4, failed %v\n%s", kind, deleted, err, failed, out)
			}
			if failed {
				wants(t, "the summary of "+kind, summary, "stopped at a refusal (403)")
			} else {
				wants(t, "the output of "+kind, out, "::notice::GitHub's rate limit refused a delete")
				wants(t, "the summary of "+kind, summary, "stopped by GitHub's rate limit")
			}
		}
	})
}

// TestCachePruneWorkflow: the workflow that runs cache-prune.sh holds
// actions: write, its only write, and reads nothing but the script.
func TestCachePruneWorkflow(t *testing.T) {
	wf := readWorkflow(t, "caches.yml")
	for _, s := range []string{"permissions: {}\n", "      actions: write\n", "      contents: read\n",
		"          sparse-checkout: packaging/cache-prune.sh\n", "          persist-credentials: false\n",
		"        run: packaging/cache-prune.sh\n"} {
		if !strings.Contains(wf, s) {
			t.Errorf("caches.yml lacks %q", s)
		}
	}
	writes := 0
	for _, line := range strings.Split(wf, "\n") {
		if !strings.HasPrefix(strings.TrimSpace(line), "#") && strings.HasSuffix(line, ": write") {
			writes++
		}
	}
	if writes != 1 {
		t.Errorf("caches.yml grants %d writes, want actions: write alone", writes)
	}
}

// runGoCache runs packaging/go-cache.sh with the arguments in the
// repository's top directory, as CI's step does, with GitHub's
// environment for the event and ref given, and returns its outputs.
func runGoCache(t *testing.T, event, ref string, env []string, args ...string) map[string]string {
	t.Helper()
	return runCacheScript(t, "..", "packaging/go-cache.sh", event, ref, env, args...)
}

// runCacheScript runs the cache script with the arguments in dir, as
// CI's step does in the checkout, with GitHub's environment for the
// event and ref given, and returns its outputs.
func runCacheScript(t *testing.T, dir, script, event, ref string, env []string, args ...string) map[string]string {
	t.Helper()
	outputs, log, err := runWithOutputs(t, dir, script, append([]string{"RUNNER_OS=Linux", "RUNNER_ARCH=X64",
		"GITHUB_EVENT_NAME=" + event, "GITHUB_REF=" + ref}, env...), args...)
	if err != nil {
		t.Fatalf("%s %v: %v\n%s", filepath.Base(script), args, err, log)
	}
	return outputs
}

// runWithOutputs runs a script of CI's with the arguments in dir, as its
// step does in the checkout, with env over this process's environment,
// and returns what it wrote to GITHUB_OUTPUT, its log and how it ended.
// No GIT_ variable of the caller's reaches it: a hook's GIT_DIR would
// point its git elsewhere.
func runWithOutputs(t *testing.T, dir, script string, env []string, args ...string) (map[string]string, string, error) {
	t.Helper()
	bash := scriptShell(t)
	out := filepath.Join(t.TempDir(), "outputs")
	cmd := exec.Command(bash, append([]string{script}, args...)...)
	cmd.Dir = dir
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "GIT_") {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	cmd.Env = append(append(cmd.Env, "GITHUB_OUTPUT="+out), env...)
	log, runErr := cmd.CombinedOutput()
	b, err := os.ReadFile(out)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	// GitHub's output file: name=value, or name<<DELIM, lines, DELIM.
	outputs := map[string]string{}
	lines := strings.Split(string(b), "\n")
	for i := 0; i < len(lines); i++ {
		if name, delim, ok := strings.Cut(lines[i], "<<"); ok {
			var v []string
			for i++; i < len(lines) && lines[i] != delim; i++ {
				v = append(v, lines[i])
			}
			outputs[name] = strings.Join(v, "\n")
		} else if name, v, ok := strings.Cut(lines[i], "="); ok {
			outputs[name] = v
		}
	}
	return outputs, string(log), runErr
}

// TestGoCache: a heavy Go job's cache key is its own, the Go version's,
// go.sum's and the week's; a run restores the same Go's newest, and only a
// push to main saves. A run that saves nothing holds Go's trim off.
func TestGoCache(t *testing.T) {
	goenv := func(name string) string {
		t.Helper()
		b, err := exec.Command("go", "env", name).Output()
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(string(b))
	}
	version := goenv("GOVERSION")
	pr := runGoCache(t, "pull_request", "refs/pull/7/merge", nil, "key", "vet")
	same := "go-vet-Linux-X64-" + version + "-"
	sums, week, ok := strings.Cut(strings.TrimPrefix(pr["key"], same), "-")
	if !strings.HasPrefix(pr["key"], same) || !ok || len(sums) != 16 || !strings.HasPrefix(week, "20") || !strings.Contains(week, "-W") {
		t.Errorf("key %q, want %s<sums>-<year>-W<week>", pr["key"], same)
	}
	if want := same + sums + "-\n" + same; pr["restore-keys"] != want {
		t.Errorf("restore-keys %q, want %q", pr["restore-keys"], want)
	}
	if want := goenv("GOCACHE") + "\n" + goenv("GOMODCACHE"); pr["path"] != want {
		t.Errorf("path %q, want %q", pr["path"], want)
	}
	for _, c := range []struct{ event, ref, save string }{
		{"pull_request", "refs/pull/7/merge", "false"},
		{"push", "refs/heads/main", "true"},
		{"push", "refs/tags/v1.2.3", "false"},
	} {
		if got := runGoCache(t, c.event, c.ref, nil, "key", "race"); got["save"] != c.save ||
			!strings.HasPrefix(got["key"], "go-race-Linux-X64-") {
			t.Errorf("%s of %s: key %q, save %q, want go-race-…, %s", c.event, c.ref, got["key"], got["save"], c.save)
		}
	}

	gocache := filepath.Join(t.TempDir(), "go-build")
	before := time.Now().Unix()
	runGoCache(t, "pull_request", "refs/pull/7/merge", []string{"GOCACHE=" + gocache}, "hold")
	after := time.Now().Unix()
	b, err := os.ReadFile(filepath.Join(gocache, "trim.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if n, err := strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64); err != nil || n < before || n > after {
		t.Errorf("trim.txt %q, want the time now", b)
	}
}

// workflowJob returns the lines of ci.yml's job with the id given, up to
// the next job's id.
func workflowJob(t *testing.T, wf, id string) string {
	t.Helper()
	_, rest, ok := strings.Cut(wf, "\n  "+id+":\n")
	if !ok {
		t.Fatalf("no job %s", id)
	}
	for _, line := range strings.SplitAfter(rest, "\n") {
		if strings.HasPrefix(line, "  ") && !strings.HasPrefix(line, "   ") && !strings.HasPrefix(line, "  #") && strings.HasSuffix(line, ":\n") {
			job, _, _ := strings.Cut(rest, line)
			return job
		}
	}
	return rest
}

// TestGoCacheJobs: each heavy Go job keeps a cache of its own through
// go-cache.sh, with setup-go's off, holds the trim where it saves
// nothing (a push to main that found its key among them), and saves on a
// push to main alone, under the key it restored with, where that key was
// not found, as its last step. The Debian jobs (AP SteadyTests, D141-D)
// are the fourth: their two matrix entries share a key, and the trixie
// entry alone saves it, as it alone uploads the packages.
func TestGoCacheJobs(t *testing.T) {
	wf := readWorkflow(t, "ci.yml")
	// Each job's id, its key's name and what its save step asks besides.
	type cached struct{ name, saveAlso string }
	jobs := map[string]cached{
		"test":  {"vet", ""},
		"race":  {"race", ""},
		"armv6": {"armv6", ""},
		"deb":   {"deb", " && matrix.image == 'debian:trixie-slim'"},
	}
	for id, c := range jobs {
		job := workflowJob(t, wf, id)
		for otherID, other := range jobs {
			if otherID != id {
				lacks(t, "ci.yml's job "+id, job, "packaging/go-cache.sh key "+other.name+"\n")
			}
		}
		wants(t, "ci.yml's job "+id, job,
			"          cache: false\n",
			"        run: packaging/go-cache.sh key "+c.name+"\n",
			"      - uses: actions/cache/restore@",
			"          restore-keys: ${{ steps.gocache.outputs.restore-keys }}\n",
			"        if: steps.gocache.outputs.save != 'true' || steps.gocache-restore.outputs.cache-hit == 'true'\n        run: packaging/go-cache.sh hold\n",
			"      - uses: actions/cache/save@",
			"        if: steps.gocache.outputs.save == 'true' && steps.gocache-restore.outputs.cache-hit != 'true'"+c.saveAlso+"\n")
		if n := strings.Count(job, "          key: ${{ steps.gocache.outputs.key }}\n"); n != 2 {
			t.Errorf("job %s uses the key %d times, want 2: restored and saved", id, n)
		}
		if n := strings.Count(job, "actions/cache/save@"); n != 1 {
			t.Errorf("job %s saves its cache in %d steps, want 1", id, n)
		}
		if save := strings.LastIndex(job, "      - uses: actions/cache/save@"); save < 0 || strings.Contains(job[save+1:], "\n      - ") {
			t.Errorf("job %s does not save the cache as its last step: a run that stopped early would save what it got to", id)
		}
		if restore, ui := strings.Index(job, "packaging/go-cache.sh hold"), strings.Index(job, "./.github/actions/ui-bundle"); restore < 0 || ui < restore {
			t.Errorf("job %s builds the UI's bundle before it holds the trim", id)
		}
	}
}

// sumsOf is the hash a job's cache key carries for the files given, as
// go-cache.sh makes it: the first 16 hex digits of the SHA-256 of their
// bytes, in order.
func sumsOf(files ...[]byte) string {
	h := sha256.New()
	for _, f := range files {
		h.Write(f)
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}

// TestGoCacheDebKey: the Debian jobs' key (AP SteadyTests, D141-D) is
// their own, and carries the nfpm version the Makefile pins besides the
// hash of go.sum's, since nfpm's modules, which go run fetches at that
// version, are in no go.sum: a new nfpm makes a new cache. The other jobs'
// keys are the hash of the two go.sum files alone, as before the Debian
// jobs had one, so that the caches main saved still hit; and no job's
// restore key is a prefix of another's key.
func TestGoCacheDebKey(t *testing.T) {
	script, err := filepath.Abs("go-cache.sh")
	if err != nil {
		t.Fatal(err)
	}
	read := func(name string) []byte {
		t.Helper()
		b, err := os.ReadFile(filepath.Join("..", filepath.FromSlash(name)))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	// The project's own tree: its Makefile's one line, read here as the
	// script reads it, and every job's key by the hashes the files give.
	m := regexp.MustCompile(`(?m)^NFPM_VERSION[ \t]*[:?]?=[ \t]*(\S+)[ \t]*$`).FindAllSubmatch(read("Makefile"), -1)
	if len(m) != 1 {
		t.Fatalf("the Makefile has %d lines NFPM_VERSION = <version>, want 1", len(m))
	}
	gosums := [][]byte{read("go.sum"), read("tools/uibundle/go.sum")}
	plain := sumsOf(gosums...)
	withNfpm := sumsOf(append(slices.Clone(gosums), []byte("nfpm "+string(m[0][1])+"\n"))...)
	if plain == withNfpm {
		t.Fatal("the nfpm version leaves the hash as it was")
	}
	keys := map[string]map[string]string{}
	for job, sums := range map[string]string{"vet": plain, "race": plain, "armv6": plain, "deb": withNfpm} {
		got := runGoCache(t, "pull_request", "refs/pull/7/merge", nil, "key", job)
		keys[job] = got
		same := "go-" + job + "-Linux-X64-"
		if !strings.HasPrefix(got["key"], same) || !strings.Contains(got["key"], "-"+sums+"-20") {
			t.Errorf("%s: key %q, want %s<go>-%s-<year>-W<week>", job, got["key"], same, sums)
		}
	}
	for job, got := range keys {
		for other, o := range keys {
			if job == other {
				continue
			}
			for _, restore := range strings.Split(got["restore-keys"], "\n") {
				if strings.HasPrefix(o["key"], restore) {
					t.Errorf("%s's restore key %q would restore %s's cache %q", job, restore, other, o["key"])
				}
			}
		}
	}

	// A checkout of its own: only the Debian jobs' key follows the nfpm
	// version, and a Makefile that does not give one version fails it.
	checkout := func(makefile string) string {
		t.Helper()
		dir := t.TempDir()
		for name, body := range map[string]string{"go.sum": "a\n", "tools/uibundle/go.sum": "b\n", "Makefile": makefile} {
			p := filepath.Join(dir, filepath.FromSlash(name))
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		return dir
	}
	key := func(dir, job string) string {
		t.Helper()
		return runCacheScript(t, dir, script, "pull_request", "refs/pull/7/merge", nil, "key", job)["key"]
	}
	v1, v2 := checkout("NFPM_VERSION = v1.0.0\nNFPM ?= go run nfpm@$(NFPM_VERSION)\n"), checkout("NFPM_VERSION = v2.0.0\n")
	if key(v1, "deb") == key(v2, "deb") {
		t.Errorf("a new nfpm version left the Debian key as it was: %s", key(v1, "deb"))
	}
	if want := sumsOf([]byte("a\n"), []byte("b\n"), []byte("nfpm v1.0.0\n")); !strings.Contains(key(v1, "deb"), "-"+want+"-20") {
		t.Errorf("the Debian key %q lacks the hash %s of the files and the version", key(v1, "deb"), want)
	}
	for _, job := range []string{"vet", "race", "armv6"} {
		if key(v1, job) != key(v2, job) || !strings.Contains(key(v1, job), "-"+sumsOf([]byte("a\n"), []byte("b\n"))+"-20") {
			t.Errorf("%s's key follows the nfpm version, or is not the hash of the two go.sum files alone: %q", job, key(v1, job))
		}
	}
	for name, makefile := range map[string]string{
		"none":      "all:\n",
		"two":       "NFPM_VERSION = v1.0.0\nNFPM_VERSION = v2.0.0\n",
		"a comment": "NFPM_VERSION = v1.0.0 # pinned\n",
		"empty":     "NFPM_VERSION =\n",
		// One word, but no pinned version: a key made from it would never
		// change while nfpm does.
		"latest":       "NFPM_VERSION = latest\n",
		"a variable":   "NFPM_VERSION = $(NFPM_PIN)\n",
		"two numbers":  "NFPM_VERSION = v1.2\n",
		"no v":         "NFPM_VERSION = 2.48.0\n",
		"a suffix gap": "NFPM_VERSION = v2.48.0-\n",
	} {
		dir := checkout(makefile)
		if _, log, err := runWithOutputs(t, dir, script, []string{"RUNNER_OS=Linux", "RUNNER_ARCH=X64"}, "key", "deb"); err == nil {
			t.Errorf("%s: the Debian key was made from a Makefile that gives no one version:\n%s", name, log)
		} else {
			wants(t, name+": the message", log, "NFPM_VERSION")
		}
		if key(dir, "vet") == "" {
			t.Errorf("%s: Vet and test's key needs no nfpm version, and was not made", name)
		}
	}
	// A pinned version may carry a pre-release or build suffix.
	for _, version := range []string{"v2.48.0", "v2.48.0-rc.1", "v2.48.0+build.5", "v10.0.12"} {
		dir := checkout("NFPM_VERSION := " + version + "\n")
		if want := sumsOf([]byte("a\n"), []byte("b\n"), []byte("nfpm "+version+"\n")); !strings.Contains(key(dir, "deb"), "-"+want+"-20") {
			t.Errorf("%s: the Debian key %q lacks the hash %s of the files and the version", version, key(dir, "deb"), want)
		}
	}
}

// TestArmv6JobRunsBoth: the armv6 job tries a 32-bit ARM program on the
// machine it got, before it installs QEMU, whose emulator must not run it
// for the machine. Where the machine runs it, every package's tests run on
// it without QEMU, and then the short run under QEMU as the Raspberry Pi
// 1's core, whatever the first did (AP SteadyTests, Block 23), so that
// neither the whole nor the Pi 1's check is lost; where it does not, every
// package's tests run under QEMU as that core (Block 27).
func TestArmv6JobRunsBoth(t *testing.T) {
	job := workflowJob(t, readWorkflow(t, "ci.yml"), "armv6")
	wants(t, "ci.yml's job armv6", job, "    runs-on: ubuntu-24.04-arm\n")
	// The steps, in their order, each with its condition.
	last := 0
	for _, step := range []string{
		"        id: arm32\n        run: packaging/arm32-probe.sh\n",
		"        if: steps.arm32.outputs.run == 'native'\n        run: |\n          set -o pipefail\n          make test-armv6 QEMU_ARM= TESTFLAGS=-json | packaging/go-test-report.sh ",
		"        if: ${{ !cancelled() }}\n        run: |\n          sudo apt-get update -qq\n          sudo apt-get install -y -qq --no-install-recommends qemu-user\n",
		"        if: steps.arm32.outputs.run == 'qemu'\n        run: |\n          set -o pipefail\n          make test-armv6 TESTFLAGS=-json | packaging/go-test-report.sh ",
		"        if: ${{ !cancelled() && steps.arm32.outputs.run == 'native' }}\n        run: |\n          set -o pipefail\n          make test-armv6-qemu TESTFLAGS=-json | packaging/go-test-report.sh ",
	} {
		i := strings.Index(job[last:], step)
		if i < 0 {
			t.Fatalf("ci.yml's job armv6 lacks this step, or has it before the one it follows:\n%s", step)
		}
		last += i + len(step)
	}
	mk, err := os.ReadFile("../Makefile")
	if err != nil {
		t.Fatal(err)
	}
	wants(t, "the Makefile", string(mk),
		"QEMU_ARM ?= qemu-arm -cpu arm1176\n",
		"\t$(if $(QEMU_ARM),MASSIMO_TEST_SCALE=4) $(ARMV6_TEST) $(if $(QEMU_ARM),-exec '$(QEMU_ARM)') ./...\n",
		"\tMASSIMO_TEST_SCALE=4 $(ARMV6_TEST) -exec '$(or $(QEMU_ARM),qemu-arm -cpu arm1176)' $(ARMV6_QEMU_PKGS)\n")
}

// fakeProbeGo is go as arm32-probe.sh calls it, a build for 32-bit ARM:
// it writes the file FAKE_PROBE names as the program built, and fails
// where it names none, as a build that fails does.
const fakeProbeGo = `#!/usr/bin/env bash
set -euo pipefail
[ "$1 $2 $GOOS/$GOARCH/$GOARM/$CGO_ENABLED" = "build -o linux/arm/6/0" ] || { echo "not the build for 32-bit ARM: go $*" >&2; exit 2; }
[ -n "$FAKE_PROBE" ] || { echo "main.go:3:1: syntax error" >&2; exit 1; }
install -m 0755 "$FAKE_PROBE" "$3"
`

// TestArm32Probe: arm32-probe.sh answers native where the program it built
// for 32-bit ARM runs, and qemu where the machine cannot run it ("exec
// format error"), and says so in the log and in the summary. A program
// that fails otherwise and a build that fails end the step, with no
// answer (AP SteadyTests, Block 27).
func TestArm32Probe(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("the probe is for CI's Linux runner")
	}
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "go"), []byte(fakeProbeGo), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name    string
		program string // what the build writes; "" where it fails
		run     string // the output run; "" where the step fails
		says    string
	}{
		{"it runs", "#!/bin/sh\nexit 0\n", "native", "This machine runs 32-bit ARM programs"},
		// An ELF file for no machine, which the kernel refuses as a
		// machine without 32-bit refuses a program for 32-bit ARM.
		{"exec format error", "\x7fELF" + strings.Repeat("\x00", 60), "qemu", "This machine runs no 32-bit ARM programs"},
		{"it fails otherwise", "#!/bin/sh\necho Illegal instruction >&2\nexit 132\n", "", "(exit 132): Illegal instruction"},
		{"the build fails", "", "", "syntax error"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			program, summary := "", filepath.Join(dir, "summary")
			if c.program != "" {
				program = filepath.Join(dir, "program")
				if err := os.WriteFile(program, []byte(c.program), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			outputs, log, err := runWithOutputs(t, "..", "packaging/arm32-probe.sh", []string{
				"PATH=" + bin + string(os.PathListSeparator) + os.Getenv("PATH"),
				"FAKE_PROBE=" + program, "GITHUB_STEP_SUMMARY=" + summary})
			if (err == nil) != (c.run != "") || outputs["run"] != c.run {
				t.Errorf("run=%q, ended %v, want run=%q\n%s", outputs["run"], err, c.run, log)
			}
			wants(t, "the log", log, c.says)
			if c.run == "" {
				return
			}
			b, err := os.ReadFile(summary)
			if err != nil {
				t.Fatal(err)
			}
			wants(t, "the summary", string(b), c.says)
		})
	}
}

// TestAppGradleCache: an Android job's Gradle cache key is its own, the
// build's Gradle files' and the week's, a build script of a new module
// among the files and gradle.properties not; a run restores the newest
// with the same files, or else the job's newest, and only a push to main
// saves.
func TestAppGradleCache(t *testing.T) {
	scriptShell(t)
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	script, err := filepath.Abs("app-gradle-cache.sh")
	if err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	repo := filepath.Join(home, "repo")
	env := []string{"HOME=" + home, "GRADLE_USER_HOME=", "GIT_CONFIG_GLOBAL=" + os.DevNull, "GIT_CONFIG_NOSYSTEM=1"}
	write := func(name, body string) {
		t.Helper()
		p := filepath.Join(repo, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		for _, kv := range os.Environ() {
			if !strings.HasPrefix(kv, "GIT_") {
				cmd.Env = append(cmd.Env, kv)
			}
		}
		cmd.Env = append(cmd.Env, env...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %s: %v: %s", strings.Join(args, " "), err, out)
		}
	}
	for name, body := range map[string]string{
		"app/android/gradle/wrapper/gradle-wrapper.properties": "distributionUrl=gradle-9.8.2-bin.zip\n",
		"app/android/gradle/libs.versions.toml":                "[versions]\nagp = \"9.5.1\"\n",
		"app/android/settings.gradle.kts":                      "include(\":app\")\n",
		"app/android/build.gradle.kts":                         "plugins {}\n",
		"app/android/app/build.gradle.kts":                     "android {}\n",
		"app/android/gradle.properties":                        "org.gradle.jvmargs=-Xmx2g\n",
	} {
		write(name, body)
	}
	git("init", "-q")
	git("add", ".")
	run := func(event, ref string, more ...string) map[string]string {
		t.Helper()
		return runCacheScript(t, repo, script, event, ref, append(slices.Clone(env), more...), "emulator")
	}

	pr := run("pull_request", "refs/pull/7/merge")
	same := "gradle-emulator-Linux-X64-"
	files, week, ok := strings.Cut(strings.TrimPrefix(pr["key"], same), "-")
	if !strings.HasPrefix(pr["key"], same) || !ok || len(files) != 16 || !strings.HasPrefix(week, "20") || !strings.Contains(week, "-W") {
		t.Errorf("key %q, want %s<files>-<year>-W<week>", pr["key"], same)
	}
	if want := same + files + "-\n" + same; pr["restore-keys"] != want {
		t.Errorf("restore-keys %q, want %q", pr["restore-keys"], want)
	}
	gradle := filepath.Join(home, ".gradle")
	if want := gradle + "/caches/modules-2\n" + gradle + "/caches/journal-1\n" + gradle + "/wrapper/dists"; pr["path"] != want {
		t.Errorf("path %q, want %q", pr["path"], want)
	}
	if got := run("pull_request", "refs/pull/7/merge", "GRADLE_USER_HOME=/gradle")["path"]; !strings.HasPrefix(got, "/gradle/caches/modules-2\n") {
		t.Errorf("with GRADLE_USER_HOME=/gradle: path %q", got)
	}
	for _, c := range []struct{ event, ref, save string }{
		{"pull_request", "refs/pull/7/merge", "false"},
		{"push", "refs/heads/main", "true"},
		{"push", "refs/tags/v1.2.3", "false"},
	} {
		if got := run(c.event, c.ref); got["save"] != c.save || got["restore-keys"] != pr["restore-keys"] {
			t.Errorf("%s of %s: restore-keys %q, save %q, want %q, %s", c.event, c.ref, got["restore-keys"], got["save"], pr["restore-keys"], c.save)
		}
	}

	// The files' prefix of the restore keys, which the week leaves out.
	filesOf := func() string {
		t.Helper()
		first, _, _ := strings.Cut(run("pull_request", "refs/pull/7/merge")["restore-keys"], "\n")
		return first
	}
	write("app/android/gradle.properties", "org.gradle.jvmargs=-Xmx4g\n")
	if got := filesOf(); got != same+files+"-" {
		t.Errorf("gradle.properties changed the key: %q, was %q", got, same+files+"-")
	}
	write("app/android/gradle/libs.versions.toml", "[versions]\nagp = \"9.6.0\"\n")
	changed := filesOf()
	if changed == same+files+"-" {
		t.Errorf("the version catalogue left the key as it was: %q", changed)
	}
	write("app/android/core/build.gradle.kts", "android {}\n")
	git("add", ".")
	if got := filesOf(); got == changed {
		t.Errorf("a new module's build script left the key as it was: %q", got)
	}
}

// TestAppGradleCacheJobs: both Android jobs restore Gradle's downloads
// under a key of their own before their first Gradle build, and save
// them as their last step, on a push to main alone, under the key they
// restored with, where that key was not found.
func TestAppGradleCacheJobs(t *testing.T) {
	wf := readWorkflow(t, "ci.yml")
	for id, gradle := range map[string]string{"android": "./gradlew", "emulator": "tools/app-emulator/run.sh"} {
		job := workflowJob(t, wf, id)
		wants(t, "ci.yml's job "+id, job,
			"        run: packaging/app-gradle-cache.sh "+id+"\n",
			"          path: ${{ steps.gradlecache.outputs.path }}\n",
			"          restore-keys: ${{ steps.gradlecache.outputs.restore-keys }}\n",
			"        if: steps.gradlecache.outputs.save == 'true' && steps.gradlecache-restore.outputs.cache-hit != 'true'\n")
		if n := strings.Count(job, "          key: ${{ steps.gradlecache.outputs.key }}\n"); n != 2 {
			t.Errorf("job %s uses the Gradle key %d times, want 2: restored and saved", id, n)
		}
		if restore, build := strings.Index(job, "      - uses: actions/cache/restore@"), strings.Index(job, gradle); restore < 0 || build < restore {
			t.Errorf("job %s runs Gradle before it restores the cache", id)
		}
		if save := strings.LastIndex(job, "      - uses: actions/cache/save@"); save < 0 || strings.Contains(job[save+1:], "\n      - ") {
			t.Errorf("job %s does not save the cache as its last step", id)
		}
	}
}
