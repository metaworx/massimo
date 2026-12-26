// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package packaging

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

// versionRepo is a repository of its own for packaging/version.sh: its
// history, its tags and its line file are the test's.
type versionRepo struct {
	t      *testing.T
	dir    string
	bash   string
	script string
	env    []string
}

// newVersionRepo makes an empty repository on main, or skips where the
// platform has no bash or git. Its git has none of the machine's
// configuration: a commit of the test may not be signed by a key it
// cannot reach.
func newVersionRepo(t *testing.T) *versionRepo {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the version of a build is named on Linux or macOS")
	}
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("no bash")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	script, err := filepath.Abs("version.sh")
	if err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	env := []string{"HOME=" + home, "GIT_CONFIG_GLOBAL=" + os.DevNull, "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.invalid",
		"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.invalid"}
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "GIT_") && !strings.HasPrefix(kv, "HOME=") {
			env = append(env, kv)
		}
	}
	r := &versionRepo{t: t, dir: filepath.Join(home, "repo"), bash: bash, script: script, env: env}
	if err := os.MkdirAll(filepath.Join(r.dir, "packaging"), 0o755); err != nil {
		t.Fatal(err)
	}
	r.git("init", "-q", "-b", "main")
	return r
}

// run runs a command in dir (the repository's where empty) and returns
// its output, trimmed, and its error.
func (r *versionRepo) run(dir, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir, cmd.Env = dir, r.env
	if dir == "" {
		cmd.Dir = r.dir
	}
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

// stdout is run's, but for the output of a tool's own header, which stays
// on its stderr.
func (r *versionRepo) stdout(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir, cmd.Env = r.dir, r.env
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err
}

func (r *versionRepo) git(args ...string) string {
	r.t.Helper()
	out, err := r.run("", "git", args...)
	if err != nil {
		r.t.Fatalf("git %s: %v: %s", strings.Join(args, " "), err, out)
	}
	return out
}

// commit makes n empty commits.
func (r *versionRepo) commit(n int) {
	r.t.Helper()
	for range n {
		r.git("commit", "-q", "--allow-empty", "-m", "a change")
	}
}

func (r *versionRepo) tag(name string) { r.t.Helper(); r.git("tag", "-a", "-m", name, name) }

// setLine writes the line file as it is, and commits it.
func (r *versionRepo) setLine(content string) {
	r.t.Helper()
	r.writeLine(content)
	r.git("add", "packaging/line")
	r.git("commit", "-q", "-m", "the line")
}

// writeLine writes the line file without committing it.
func (r *versionRepo) writeLine(content string) {
	r.t.Helper()
	if err := os.WriteFile(filepath.Join(r.dir, "packaging", "line"), []byte(content), 0o644); err != nil {
		r.t.Fatal(err)
	}
}

// version runs the script with args and returns its output.
func (r *versionRepo) version(args ...string) (string, error) {
	return r.run("", r.bash, append([]string{r.script}, args...)...)
}

// want fails the test unless the script prints exactly want.
func (r *versionRepo) want(want string, args ...string) {
	r.t.Helper()
	got, err := r.version(args...)
	if err != nil || got != want {
		r.t.Errorf("version.sh %s = %q, %v; want %q", strings.Join(args, " "), got, err, want)
	}
}

// count is the number of commits the commit's history holds.
func (r *versionRepo) count(rev string) string { return r.git("rev-list", "--count", rev) }

// short is the abbreviated commit, as describe prints it.
func (r *versionRepo) short(rev string) string { return r.git("rev-parse", "--short", rev) }

// TestVersionScript: packaging/version.sh names a build by the nearest
// version tag, and by the release line of its line file, 0.dev, where main
// has moved on to a line that has no tag yet (../docs/releasing.md,
// "The release line").
func TestVersionScript(t *testing.T) {
	t.Parallel()

	t.Run("without a line file the name is describe's", func(t *testing.T) {
		t.Parallel()
		r := newVersionRepo(t)
		r.commit(1)
		r.tag("v0.18.0-alpha.2")
		r.want("v0.18.0-alpha.2")
		r.commit(3)
		plain := r.git("describe", "--tags", "--match", "v[0-9]*.[0-9]*.[0-9]*", "--always", "--dirty")
		r.want(plain)
		r.want("v0.18.0-alpha.2-3-g" + r.short("HEAD"))
		r.want("v0.18.0-alpha.2", "v0.18.0-alpha.2")
	})

	t.Run("a line equal to the tag's or below it keeps describe's name", func(t *testing.T) {
		t.Parallel()
		r := newVersionRepo(t)
		r.commit(1)
		r.tag("v0.18.0-alpha.2")
		r.commit(3)
		plain := "v0.18.0-alpha.2-4-g"
		r.setLine("0.18\n")
		r.want(plain + r.short("HEAD"))
		r.setLine("0.17\n")
		r.want("v0.18.0-alpha.2-5-g" + r.short("HEAD"))
		r.setLine("0.2\n") // numbers, not text: 0.2 is below 0.18
		r.want("v0.18.0-alpha.2-6-g" + r.short("HEAD"))
	})

	t.Run("a line above the tag's names the build for the line", func(t *testing.T) {
		t.Parallel()
		r := newVersionRepo(t)
		r.commit(1)
		r.tag("v0.18.0-alpha.2")
		r.commit(2)
		r.setLine("0.19\n")
		r.want("v0.19.0-0.dev-" + r.count("HEAD") + "-g" + r.short("HEAD"))
		// A count, not describe's: 4 commits are in, 3 since the tag.
		r.want("v0.19.0-0.dev-4-g" + r.short("HEAD"))
		// Numbers, not text: 0.20 is above 0.9, and 1.0 above 0.18.
		r.setLine("1.0\n")
		r.want("v1.0.0-0.dev-5-g" + r.short("HEAD"))
		// The commit asked for: the line it holds, the count of its history.
		r.want("v0.19.0-0.dev-4-g"+r.short("HEAD~1"), "HEAD~1")
		r.want("v0.18.0-alpha.2-2-g"+r.short("HEAD~2"), "HEAD~2")
	})

	t.Run("a commit that is a tag keeps its name", func(t *testing.T) {
		t.Parallel()
		r := newVersionRepo(t)
		r.setLine("0.19\n")
		r.tag("v0.18.0-alpha.2")
		r.want("v0.18.0-alpha.2")
		r.want("v0.18.0-alpha.2", "v0.18.0-alpha.2")
		// -dirty is describe's then, as it is without a line.
		if err := os.WriteFile(filepath.Join(r.dir, "changed"), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		r.git("add", "changed")
		r.want("v0.18.0-alpha.2-dirty")
	})

	t.Run("a tree with changes is marked", func(t *testing.T) {
		t.Parallel()
		r := newVersionRepo(t)
		r.commit(1)
		r.tag("v0.18.0-alpha.2")
		r.setLine("0.19\n")
		if err := os.WriteFile(filepath.Join(r.dir, "changed"), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		r.git("add", "changed")
		r.want("v0.19.0-0.dev-2-g" + r.short("HEAD") + "-dirty")
		// A commit given is no tree: describe takes no -dirty of it.
		r.want("v0.19.0-0.dev-2-g"+r.short("HEAD"), "HEAD")
	})

	t.Run("without any tag the base is 0.0", func(t *testing.T) {
		t.Parallel()
		r := newVersionRepo(t)
		r.commit(2)
		r.want(r.short("HEAD"))
		r.setLine("0.1\n")
		r.want("v0.1.0-0.dev-3-g" + r.short("HEAD"))
		r.setLine("0.0\n") // 0.0 is not above 0.0
		r.want(r.short("HEAD"))
	})

	t.Run("tags that are no version are no base", func(t *testing.T) {
		t.Parallel()
		r := newVersionRepo(t)
		r.commit(1)
		r.tag("v0.18.0-alpha.2")
		r.commit(1)
		r.tag("v1.2")
		r.tag("release/devel")
		r.setLine("0.19\n")
		r.want("v0.19.0-0.dev-3-g" + r.short("HEAD"))
	})

	t.Run("the line file is read as the guidelines' rule reads it", func(t *testing.T) {
		t.Parallel()
		r := newVersionRepo(t)
		r.commit(1)
		r.tag("v0.18.0-alpha.2")
		for name, tc := range map[string]struct {
			content string
			dev     bool // the build is named for the line, 0.19
		}{
			"plain":                   {"0.19\n", true},
			"no newline at the end":   {"0.19", true},
			"carriage returns":        {"0.19\r\n", true},
			"a byte order mark":       {"\xef\xbb\xbf0.19\n", true},
			"a mark and carriage":     {"\xef\xbb\xbf0.19\r\n", true},
			"comments and blanks":     {"# the line\n\n   \n\t# more\n0.19\n", true},
			"spaces and tabs around":  {"  \t0.19 \t\r\n", true},
			"a mark, then a comment":  {"\xef\xbb\xbf# c\r\n0.19\r\n", true},
			"later lines unread":      {"0.19\nnot a line\n0.30\n", true},
			"an invalid line first":   {"v0.19\n0.19\n", false},
			"a comment is not a line": {"# 0.19\n", false},
			"a leading zero":          {"0.019\n", false},
			"a leading zero, major":   {"00.19\n", false},
			"a patch":                 {"0.19.0\n", false},
			"a single number":         {"19\n", false},
			"a word after the line":   {"0.19 final\n", false},
			"an empty file":           {"", false},
			"blanks alone":            {"\n \n\t\n", false},
			"a mark after a line":     {"\n\xef\xbb\xbf0.19\n", false},
		} {
			r.setLine(tc.content)
			got, err := r.version()
			if err != nil {
				t.Errorf("%s: version.sh: %v: %s", name, err, got)
				continue
			}
			isDev := strings.HasPrefix(got, "v0.19.0-0.dev-")
			if isDev != tc.dev {
				t.Errorf("%s: %q, the build named for the line: %v, want %v", name, got, isDev, tc.dev)
			}
			if !tc.dev && !strings.HasPrefix(got, "v0.18.0-alpha.2-") {
				t.Errorf("%s: %q is not describe's name", name, got)
			}
		}
	})

	t.Run("the count only grows, where a merge brings a tag in", func(t *testing.T) {
		t.Parallel()
		// main has tag alpha.2 and three commits after it; the line is cut
		// off there; main goes on, and the line is released as alpha.3;
		// the release is merged upward. Describe then names the newer tag,
		// and counts the commits main has since, which are fewer than it
		// counted before.
		r := newVersionRepo(t)
		r.commit(1)
		r.tag("v0.18.0-alpha.2")
		r.commit(3)
		r.git("branch", "maint")
		r.setLine("0.19\n")
		r.commit(1)
		beforeCount, _ := strconv.Atoi(r.count("HEAD"))
		before, err := r.version()
		if err != nil || before != "v0.19.0-0.dev-"+strconv.Itoa(beforeCount)+"-g"+r.short("HEAD") {
			t.Fatalf("before: %q, %v", before, err)
		}
		describeBefore := r.git("describe", "--tags", "--match", "v[0-9]*.[0-9]*.[0-9]*")
		r.git("checkout", "-q", "maint")
		r.commit(1)
		r.tag("v0.18.0-alpha.3")
		r.git("checkout", "-q", "main")
		r.git("merge", "-q", "--no-ff", "-m", "merge maint", "maint")
		describeAfter := r.git("describe", "--tags", "--match", "v[0-9]*.[0-9]*.[0-9]*")
		num := func(d string) int {
			m := regexp.MustCompile(`-(\d+)-g[0-9a-f]+$`).FindStringSubmatch(d)
			if m == nil {
				t.Fatalf("%q has no count", d)
			}
			n, _ := strconv.Atoi(m[1])
			return n
		}
		if !strings.HasPrefix(describeAfter, "v0.18.0-alpha.3-") || num(describeAfter) >= num(describeBefore) {
			t.Fatalf("describe went from %s to %s: the test no longer shows a count that drops", describeBefore, describeAfter)
		}
		after, err := r.version()
		if err != nil {
			t.Fatal(err)
		}
		n := r.count("HEAD") // both parents of the merge
		if want := "v0.19.0-0.dev-" + n + "-g" + r.short("HEAD"); after != want {
			t.Errorf("after the merge: %q, want %q", after, want)
		}
		if got, _ := strconv.Atoi(n); got <= beforeCount {
			t.Errorf("the count went from %d to %d", beforeCount, got)
		}
	})

	t.Run("the line is the commit's, not the tree's", func(t *testing.T) {
		t.Parallel()
		r := newVersionRepo(t)
		r.commit(1)
		r.tag("v0.18.0-alpha.2")
		r.commit(1)
		old := r.short("HEAD")
		r.setLine("0.19\n")
		dev := "v0.19.0-0.dev-3-g" + r.short("HEAD")
		r.want(dev)
		// The tree changes its mind, the commit does not.
		r.writeLine("0.18\n")
		r.want(dev + "-dirty")
		r.writeLine("0.30\n")
		r.want(dev + "-dirty")
		if err := os.Remove(filepath.Join(r.dir, "packaging", "line")); err != nil {
			t.Fatal(err)
		}
		r.want(dev + "-dirty")
		// A commit from before the file has none.
		r.want("v0.18.0-alpha.2-1-g"+old, old)
	})

	t.Run("a shallow clone keeps describe's name", func(t *testing.T) {
		t.Parallel()
		r := newVersionRepo(t)
		r.commit(1)
		r.tag("v0.18.0-alpha.2")
		r.commit(2)
		r.setLine("0.19\n")
		clone := filepath.Join(filepath.Dir(r.dir), "shallow")
		r.git("clone", "-q", "--depth", "2", "file://"+r.dir, clone)
		out, err := r.run(clone, r.bash, r.script)
		if err != nil {
			t.Fatalf("version.sh: %v: %s", err, out)
		}
		plain, _ := r.run(clone, "git", "describe", "--tags", "--match", "v[0-9]*.[0-9]*.[0-9]*", "--always", "--dirty")
		if out != plain || strings.Contains(out, "0.dev") {
			t.Errorf("a shallow clone's count is not the history's, so the name stays describe's %q: %q", plain, out)
		}
	})

	t.Run("outside a repository it fails, as describe does", func(t *testing.T) {
		t.Parallel()
		r := newVersionRepo(t)
		out, err := r.run(t.TempDir(), r.bash, r.script)
		if err == nil {
			t.Errorf("version.sh outside a repository = %q", out)
		}
	})

	t.Run("an argument that is no commit or verb", func(t *testing.T) {
		t.Parallel()
		r := newVersionRepo(t)
		r.commit(1)
		for _, args := range [][]string{{"-x"}, {"a", "b"}, {"check", "a", "b"}} {
			if out, err := r.version(args...); err == nil || !strings.Contains(out, "usage") {
				t.Errorf("version.sh %v = %q, %v; want its usage", args, out, err)
			}
		}
	})
}

// appVersion runs packaging/app-version.sh in the repository.
func (r *versionRepo) appVersion(args ...string) string {
	r.t.Helper()
	script, err := filepath.Abs("app-version.sh")
	if err != nil {
		r.t.Fatal(err)
	}
	out, err := r.stdout(r.bash, append([]string{script}, args...)...)
	if err != nil {
		r.t.Fatalf("app-version.sh %s: %v: %s", strings.Join(args, " "), err, out)
	}
	return out
}

// debver is what make debver says: of the repository's build, or, given
// one, of that version.
func (r *versionRepo) debver(version ...string) string {
	r.t.Helper()
	makeCmd, err := exec.LookPath("make")
	if err != nil {
		r.t.Skip("no make")
	}
	makefile, err := filepath.Abs(filepath.Join("..", "Makefile"))
	if err != nil {
		r.t.Fatal(err)
	}
	args := []string{"-s", "--no-print-directory", "-C", r.dir, "-f", makefile, "debver"}
	for _, v := range version {
		args = append(args, "VERSION="+v)
	}
	out, err := r.stdout(makeCmd, args...)
	if err != nil {
		r.t.Fatalf("make debver: %v: %s", err, out)
	}
	return out
}

// dpkgBefore fails the test unless dpkg sorts a before b; where the machine
// has no dpkg it says so and checks nothing.
func dpkgBefore(t *testing.T, a, b string) {
	t.Helper()
	dpkg, err := exec.LookPath("dpkg")
	if err != nil {
		t.Logf("no dpkg: %s before %s is not checked", a, b)
		return
	}
	if err := exec.Command(dpkg, "--compare-versions", a, "lt", b).Run(); err != nil {
		t.Errorf("dpkg does not sort %s before %s", a, b)
	}
}

// TestVersionBaseIsTheLinesOwnTag: where the branch's release line has a
// tag of its own, the build counts from that tag, though a merge upward
// brought in a tag of an older line that is nearer. Describe's nearest tag
// would name the build for the line again (0.19.0-0.dev-15), below the
// alpha the branch had before the merge, and would take its versionCode
// from the older line (18000013 after 19000006): a box and apt would stay
// where they were until the next alpha, and Android would refuse the
// lower code.
func TestVersionBaseIsTheLinesOwnTag(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name         string
		older, line  string // the lines: the older line's release is merged into the line's branch
		olderTag     string // the older line's tag, nearer after the merge
		ownTag       string // the line's own, one commit after the line file
		ownDeb       string // its Debian name
		firstCode    int    // the versionCode of the tag itself
		devAfterName string // what describe's nearest tag would make of the merged build
	}{
		{"main, a 0.18 release merged up into 0.19", "0.18", "0.19", "v0.18.0", "v0.19.0-alpha.1", "0.19.0~alpha.1", 19000000, "v0.19.0-0.dev-"},
		{"a maintenance line, a 0.17 release merged up into 0.18", "0.17", "0.18", "v0.17.0", "v0.18.0-alpha.1", "0.18.0~alpha.1", 18000000, "v0.18.0-0.dev-"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r := newVersionRepo(t)
			r.setLine(tc.older + "\n")
			r.tag(tc.olderTag + "-alpha.2")
			r.git("branch", "older")
			r.setLine(tc.line + "\n")
			r.tag(tc.ownTag)
			r.commit(6)

			// Before the merge: the line's own tag, 6 commits behind.
			beforeName := tc.ownTag + "-6-g" + r.short("HEAD")
			r.want(beforeName)
			beforeDeb := tc.ownDeb + "+6.g" + r.short("HEAD")
			if got := r.debver(); got != beforeDeb {
				t.Fatalf("before the merge: make debver = %q, want %q", got, beforeDeb)
			}
			if got, want := r.appVersion("describe"), strings.TrimPrefix(beforeName, "v")+" "+strconv.Itoa(tc.firstCode+6); got != want {
				t.Fatalf("before the merge: app-version.sh describe = %q, want %q", got, want)
			}

			// The older line is released and merged upward: its tag is
			// nearer than the line's own, which describe goes by.
			r.git("checkout", "-q", "older")
			r.commit(3)
			r.tag(tc.olderTag)
			r.git("checkout", "-q", "main")
			r.git("merge", "-q", "--no-ff", "-m", "merge the older line", "older")
			plain := r.git("describe", "--tags", "--match", "v[0-9]*.[0-9]*.[0-9]*")
			if !strings.HasPrefix(plain, tc.olderTag+"-") {
				t.Fatalf("describe names %q: the test no longer shows an older tag nearer than the line's own", plain)
			}

			// After it: still the line's own tag, further behind.
			// The name is describe's of the line's tags alone, and its
			// count is describe's (which may differ from the commits since
			// the tag where the commits share a second); the versionCode
			// counts the commits.
			afterName := r.git("describe", "--tags", "--match", "v"+tc.line+".[0-9]*")
			m := regexp.MustCompile(`^` + regexp.QuoteMeta(tc.ownTag) + `-(\d+)-g` + r.short("HEAD") + `$`).FindStringSubmatch(afterName)
			if m == nil {
				t.Fatalf("describe of the line's tags names %q, not %s-<n>-g%s", afterName, tc.ownTag, r.short("HEAD"))
			}
			n := m[1]
			since := r.git("rev-list", "--count", tc.ownTag+"..HEAD")
			r.want(afterName)
			r.want(afterName, "HEAD") // a commit given is no tree: no -dirty
			if err := os.WriteFile(filepath.Join(r.dir, "changed"), []byte("x"), 0o644); err != nil {
				t.Fatal(err)
			}
			r.git("add", "changed")
			r.want(afterName + "-dirty")
			r.git("reset", "-q", "changed")
			r.want(tc.ownTag, "base-tag")

			// Debian: above the name before the merge, and the name the
			// nearest tag would give, a 0.dev of the line, below it.
			afterDeb := r.debver()
			if want := tc.ownDeb + "+" + n + ".g" + r.short("HEAD"); afterDeb != want {
				t.Errorf("after the merge: make debver = %q, want %q", afterDeb, want)
			}
			dpkgBefore(t, beforeDeb, afterDeb)
			dev := r.debver(tc.devAfterName + r.count("HEAD") + "-g" + r.short("HEAD"))
			dpkgBefore(t, dev, beforeDeb)

			// The Android versionCode counts on from the line's own tag.
			nn, _ := strconv.Atoi(since)
			want := strings.TrimPrefix(afterName, "v") + " " + strconv.Itoa(tc.firstCode+nn)
			if got := r.appVersion("describe"); got != want {
				t.Errorf("after the merge: app-version.sh describe = %q, want %q", got, want)
			}
			if nn <= 6 {
				t.Errorf("the versionCode's count went from 6 to %d", nn)
			}

			// A commit that is a tag is the tag, the base its own.
			r.tag("v" + tc.line + ".0")
			r.want("v"+tc.line+".0", "HEAD")
			r.want("v" + tc.line + ".0")
			r.want("v"+tc.line+".0", "base-tag")
		})
	}
}

// TestVersionBaseTag: the tag a build counts from, version.sh base-tag:
// the commit's own, else its line's nearest, else the nearest there is.
func TestVersionBaseTag(t *testing.T) {
	t.Parallel()

	t.Run("a line with no tag yet counts from the nearest tag there is", func(t *testing.T) {
		t.Parallel()
		r := newVersionRepo(t)
		r.commit(1)
		r.tag("v0.18.0-alpha.2")
		r.setLine("0.19\n")
		r.commit(2)
		r.tag("v0.18.0")
		r.commit(1)
		r.want("v0.18.0", "base-tag")
		r.want("v0.18.0-alpha.2", "base-tag", "v0.18.0-alpha.2")
		// The name is the line's own, as before.
		r.want("v0.19.0-0.dev-" + r.count("HEAD") + "-g" + r.short("HEAD"))
	})

	t.Run("without a line file it is the nearest tag", func(t *testing.T) {
		t.Parallel()
		r := newVersionRepo(t)
		r.commit(1)
		r.tag("v0.19.0-alpha.1")
		r.commit(1)
		r.tag("v0.18.0")
		r.commit(1)
		r.want("v0.18.0", "base-tag")
		r.want("v0.18.0-1-g" + r.short("HEAD"))
	})

	t.Run("the line's own tag is the base where it is the nearest there is, too", func(t *testing.T) {
		t.Parallel()
		r := newVersionRepo(t)
		r.setLine("0.19\n")
		r.tag("v0.19.0-alpha.1")
		r.commit(1)
		r.tag("v0.19.0-alpha.2")
		r.commit(1)
		r.want("v0.19.0-alpha.2", "base-tag")
		r.want("v0.19.0-alpha.2-1-g" + r.short("HEAD"))
	})

	t.Run("a tag of a line that only starts alike is no tag of the line", func(t *testing.T) {
		t.Parallel()
		// v0.190.0 is no tag of the line 0.19: the nearest tag there is,
		// v0.18.0, is the base, and the build is named for the line.
		r := newVersionRepo(t)
		r.setLine("0.19\n")
		r.tag("v0.190.0")
		r.commit(1)
		r.tag("v0.18.0")
		r.commit(2)
		r.want("v0.18.0", "base-tag")
		r.want("v0.19.0-0.dev-" + r.count("HEAD") + "-g" + r.short("HEAD"))
	})

	t.Run("no tag, and no repository", func(t *testing.T) {
		t.Parallel()
		r := newVersionRepo(t)
		r.commit(1)
		r.setLine("0.19\n")
		if out, err := r.version("base-tag"); err == nil || !strings.Contains(out, "no version tag") {
			t.Errorf("base-tag without a tag = %q, %v", out, err)
		}
		if out, err := r.run(t.TempDir(), r.bash, r.script, "base-tag"); err == nil {
			t.Errorf("base-tag outside a repository = %q", out)
		}
		for _, args := range [][]string{{"base-tag", "a", "b"}} {
			if out, err := r.version(args...); err == nil || !strings.Contains(out, "usage") {
				t.Errorf("version.sh %v = %q, %v; want its usage", args, out, err)
			}
		}
	})
}

// TestVersionScriptReadsAsTheGuidelinesDo: packaging/version.sh and the
// guidelines' changelog.sh release-line read the same line from the same
// file, the build's name and the changelog's fragments agreeing on the line
// of a branch. Skipped where the guidelines' tool is not in the checkout.
func TestVersionScriptReadsAsTheGuidelinesDo(t *testing.T) {
	t.Parallel()
	tool, err := filepath.Abs(filepath.Join("..", "GUIDELINES", "shared", "tools", "changelog.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(tool); err != nil {
		t.Skip("GUIDELINES/shared has no tools/changelog.sh here: fill the submodule to run this")
	}
	r := newVersionRepo(t)
	config := "[guidelines]\n\troot = GUIDELINES\n\tshared = GUIDELINES/shared\n[project]\n\tname = X\n\tshipped = cmd/**\n\tchangelog = CHANGELOG.md\n" +
		"[changelog \"CHANGELOG.md\"]\n\tfragments = required\n\trelease-line-file = packaging/line\n"
	if err := os.MkdirAll(filepath.Join(r.dir, "GUIDELINES"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(r.dir, "GUIDELINES", "config.ini"), []byte(config), 0o644); err != nil {
		t.Fatal(err)
	}
	r.commit(1) // no tag: the base is 0.0, and any line above it names the build
	for name, content := range map[string]string{
		"plain":               "0.19\n",
		"no newline":          "0.19",
		"carriage returns":    "0.19\r\n",
		"mark":                "\xef\xbb\xbf0.19\n",
		"mark, comment, crlf": "\xef\xbb\xbf# line\r\n\r\n 7.12 \t\r\n",
		"comments, blanks":    "# a\n  # b\n\n\t\n10.2\n",
		"later lines":         "3.4\nx\n9.9\n",
		"zero major":          "0.1\n",
		"invalid":             "0.019\n",
		"patch":               "1.2.3\n",
		"prefix":              "v1.2\n",
		"comment only":        "# 1.2\n",
		"empty":               "",
		"blank":               "\n \n",
		"invalid first":       "x\n1.2\n",
		"mark after blank":    "\n\xef\xbb\xbf1.2\n",
	} {
		r.setLine(content)
		line, toolErr := r.stdout(tool, "-q", "release-line")
		built, err := r.version()
		if err != nil {
			t.Fatalf("%s: version.sh: %v: %s", name, err, built)
		}
		m := regexp.MustCompile(`^v(\d+\.\d+)\.0-0\.dev-\d+-g[0-9a-f]+$`).FindStringSubmatch(built)
		switch {
		case toolErr != nil && m != nil:
			t.Errorf("%s: release-line refuses it (%s), and version.sh names %q", name, line, built)
		case toolErr == nil && m == nil:
			t.Errorf("%s: release-line reads %q, and version.sh does not name the build for it: %q", name, line, built)
		case toolErr == nil && m != nil && m[1] != line:
			t.Errorf("%s: release-line reads %q, version.sh %q", name, line, m[1])
		}
	}
}

// TestVersionScriptCheck: the guard of CI's Guidelines job. The line file
// fits the branch: maint/X.Y says X.Y, main is above every line frozen on
// origin, any other branch needs a valid file alone; and it is silent where
// it does.
func TestVersionScriptCheck(t *testing.T) {
	t.Parallel()
	// repo makes a repository whose origin has the maint branches given.
	repo := func(t *testing.T, maint ...string) *versionRepo {
		t.Helper()
		r := newVersionRepo(t)
		r.commit(1)
		bare := filepath.Join(filepath.Dir(r.dir), "origin.git")
		r.git("init", "-q", "--bare", "-b", "main", bare)
		r.git("remote", "add", "origin", bare)
		for _, m := range maint {
			r.git("push", "-q", "origin", "HEAD:refs/heads/maint/"+m)
		}
		r.git("push", "-q", "origin", "HEAD:refs/heads/other/9.9")
		r.git("push", "-q", "origin", "HEAD:refs/heads/maint/next")
		return r
	}
	type check struct {
		line   string // the line file's content
		branch string
		ok     bool
		says   string // what a refusal names
	}
	run := func(t *testing.T, r *versionRepo, c check) {
		t.Helper()
		r.writeLine(c.line)
		out, err := r.version("check", c.branch)
		switch {
		case c.ok && (err != nil || out != ""):
			t.Errorf("check %q with %q = %q, %v; want it silent", c.branch, c.line, out, err)
		case !c.ok && (err == nil || !strings.Contains(out, c.says)):
			t.Errorf("check %q with %q = %q, %v; want a refusal naming %q", c.branch, c.line, out, err, c.says)
		}
	}

	t.Run("a maintenance branch", func(t *testing.T) {
		t.Parallel()
		r := repo(t)
		for _, c := range []check{
			{"0.17\n", "maint/0.17", true, ""},
			{"# the line\r\n\xef\xbb\xbf0.17\r\n", "maint/0.17", false, "does not say a release line"}, // a mark is the file's start alone
			{"\xef\xbb\xbf# the line\r\n0.17\r\n", "maint/0.17", true, ""},
			{"0.18\n", "maint/0.17", false, "0.17"},
			{"0.16\n", "maint/0.17", false, "0.17"},
			{"0.17\n", "maint/0.170", false, "0.170"},
			{"0.9\n", "maint/0.10", false, "0.10"},
			{"0.17.0\n", "maint/0.17", false, "does not say a release line"},
		} {
			run(t, r, c)
		}
	})

	t.Run("main", func(t *testing.T) {
		t.Parallel()
		r := repo(t, "0.17", "0.9", "0.18")
		for _, c := range []check{
			{"0.19\n", "main", true, ""},
			{"1.0\n", "main", true, ""},
			{"0.18\n", "main", false, "maint/0.18"},
			{"0.17\n", "main", false, "maint/0.18"},
			{"0.10\n", "main", false, "maint/0.18"},
			{"0.9\n", "main", false, "maint/0.18"},
			{"0.19.1\n", "main", false, "does not say a release line"},
		} {
			run(t, r, c)
		}
		// By number: 0.9 is below 0.10 and 0.18, which text order gets wrong.
		r = repo(t, "0.9")
		run(t, r, check{"0.10\n", "main", true, ""})
		// Before any line is frozen, every valid line fits.
		r = repo(t)
		run(t, r, check{"0.17\n", "main", true, ""})
	})

	t.Run("any other branch needs a valid file", func(t *testing.T) {
		t.Parallel()
		r := repo(t, "0.17")
		for _, branch := range []string{"claude/a-change", "release/alpha", "v0.17.0-alpha.1", "maint/next", "main2"} {
			run(t, r, check{"0.5\n", branch, true, ""})
			run(t, r, check{"main\n", branch, false, "does not say a release line"})
		}
		// No branch given: the one checked out, which is main here.
		r.writeLine("0.17\n")
		if out, err := r.version("check"); err == nil || !strings.Contains(out, "maint/0.17") {
			t.Errorf("check on main = %q, %v; want a refusal naming maint/0.17", out, err)
		}
		r.git("checkout", "-q", "--detach")
		if out, err := r.version("check"); err != nil || out != "" {
			t.Errorf("check on a detached HEAD = %q, %v; want it silent", out, err)
		}
	})

	t.Run("a missing file and an unreadable origin", func(t *testing.T) {
		t.Parallel()
		r := repo(t, "0.17")
		for _, branch := range []string{"main", "maint/0.17", "claude/x"} {
			if out, err := r.version("check", branch); err == nil || !strings.Contains(out, "packaging/line is missing") {
				t.Errorf("check %s without the file = %q, %v", branch, out, err)
			}
		}
		r.writeLine("0.19\n")
		r.git("remote", "set-url", "origin", filepath.Join(filepath.Dir(r.dir), "gone.git"))
		if out, err := r.version("check", "main"); err == nil || !strings.Contains(out, "origin cannot be read") {
			t.Errorf("check main without origin = %q, %v", out, err)
		}
		// A maintenance branch needs no origin.
		r.writeLine("0.17\n")
		if out, err := r.version("check", "maint/0.17"); err != nil || out != "" {
			t.Errorf("check maint/0.17 without origin = %q, %v", out, err)
		}
	})
}
