// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package packaging

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// A step the network cut, run again (packaging/net-retry.sh; AP
// SteadyTests, D141-E): the helper against stand-in commands, and the one
// step of ci.yml that goes through it. The two real faults are the lines
// of testdata/net-retry, as the command wrote them (the log's timestamps
// and its ##[error] marks left off), with the line before.

// netRetryStandin is the command the script wraps: it counts its runs in
// $STANDIN_DIR/count, keeps the words it was given, one a line, in args,
// writes a line to standard error, and fails on its first $STANDIN_FAILS
// runs with the text of $STANDIN_DIR/text.<run>, or else text, and the
// status $STANDIN_EXIT (plus the run's number less one where
// $STANDIN_COUNT_UP is set); then it passes.
const netRetryStandin = `#!/bin/sh
n=$(cat "$STANDIN_DIR/count" 2>/dev/null || echo 0)
n=$((n + 1))
echo "$n" >"$STANDIN_DIR/count"
for a in "$@"; do printf '%s\n' "$a"; done >"$STANDIN_DIR/args"
echo "standin: run $n" >&2
if [ "$n" -le "$STANDIN_FAILS" ]; then
	if [ -e "$STANDIN_DIR/text.$n" ]; then cat "$STANDIN_DIR/text.$n"; else cat "$STANDIN_DIR/text"; fi
	code="$STANDIN_EXIT"
	[ -z "$STANDIN_COUNT_UP" ] || code=$((code + n - 1))
	exit "$code"
fi
echo built
`

// netRetryFixture is the text of a file of testdata/net-retry.
func netRetryFixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "net-retry", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// netRetryCase is one run of the script around the stand-in.
type netRetryCase struct {
	text    string            // what the stand-in prints where it fails
	texts   map[int]string    // the text of a run of its own
	fails   int               // how many of its first runs fail
	exit    int               // their status
	countUp bool              // the status grows with the run's number
	args    []string          // the script's options, before the --
	awk     string            // the awk on the PATH: gawk or mawk; "" the system's
	env     []string          // more of the environment
	noWait  bool              // no -w 0 is added: the script's own wait, which a fake sleep must catch
	command []string          // the command after the --, where it is not the stand-in
	fakes   map[string]string // scripts put on the PATH, by name
}

// netRetryResult is what a run of the script left.
type netRetryResult struct {
	out     string // its output, the command's among it
	summary string // what it wrote to GITHUB_STEP_SUMMARY
	runs    int    // how many times the stand-in ran
	exit    int    // the script's status
	args    string // the words of the stand-in's last run, one a line
	dir     string
}

// runNetRetry runs packaging/net-retry.sh as the case says; with -w 0
// unless the case gives a -w, so that no test sleeps.
func runNetRetry(t *testing.T, c netRetryCase) netRetryResult {
	t.Helper()
	bash := scriptShell(t)
	script, err := filepath.Abs("net-retry.sh")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	if err := os.Mkdir(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(path, body string, mode os.FileMode) {
		t.Helper()
		if err := os.WriteFile(path, []byte(body), mode); err != nil {
			t.Fatal(err)
		}
	}
	standin := filepath.Join(bin, "standin")
	write(standin, netRetryStandin, 0o755)
	write(filepath.Join(dir, "text"), c.text, 0o644)
	for n, text := range c.texts {
		write(filepath.Join(dir, "text."+strconv.Itoa(n)), text, 0o644)
	}
	for name, body := range c.fakes {
		write(filepath.Join(bin, name), body, 0o755)
	}
	if c.awk != "" {
		path, err := exec.LookPath(c.awk)
		if err != nil {
			t.Skipf("no %s", c.awk)
		}
		if err := os.Symlink(path, filepath.Join(bin, "awk")); err != nil {
			t.Fatal(err)
		}
	}
	args := append([]string{script}, c.args...)
	if !c.noWait && !hasFlag(c.args, "-w") {
		args = append(args, "-w", "0")
	}
	command := c.command
	if command == nil {
		command = []string{standin, "one", "two words", "$HOME", "*", "it's", ""}
	}
	args = append(append(args, "--"), command...)
	summary := filepath.Join(dir, "summary")
	cmd := exec.Command(bash, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"),
		"GITHUB_STEP_SUMMARY="+summary, "STANDIN_DIR="+dir, "STANDIN_FAILS="+strconv.Itoa(c.fails),
		"STANDIN_EXIT="+strconv.Itoa(c.exit), "STANDIN_COUNT_UP=", "TMPDIR="+dir)
	if c.countUp {
		cmd.Env = append(cmd.Env, "STANDIN_COUNT_UP=1")
	}
	cmd.Env = append(cmd.Env, c.env...)
	out, runErr := cmd.CombinedOutput()
	res := netRetryResult{out: string(out), dir: dir}
	var exitErr *exec.ExitError
	switch {
	case runErr == nil:
	case errors.As(runErr, &exitErr):
		res.exit = exitErr.ExitCode()
	default:
		t.Fatalf("net-retry.sh: %v", runErr)
	}
	read := func(name string) string {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		return string(b)
	}
	res.summary = read("summary")
	res.args = read("args")
	if n := strings.TrimSpace(read("count")); n != "" {
		res.runs, _ = strconv.Atoi(n)
	}
	return res
}

// hasFlag reports whether the options hold the flag.
func hasFlag(args []string, flag string) bool {
	for _, a := range args {
		if a == flag {
			return true
		}
	}
	return false
}

// netAwks is the awks to try the classifying with: the system's, and
// gawk and mawk where they are, since the script's program must run in
// each (GitHub's runner and a developer's box differ).
func netAwks() []string { return []string{"", "gawk", "mawk"} }

func awkName(awk string) string {
	if awk == "" {
		return "awk"
	}
	return awk
}

// TestNetRetry: a command that the network cut passes the second or the
// third time, and each retry is said in the output and the summary; a
// failure with no network fault in it, or with one on the last try, ends
// with the command's own status, the last try's.
func TestNetRetry(t *testing.T) {
	sumdb := netRetryFixture(t, "sumdb-tile-2026-12-11.txt")
	proxy := netRetryFixture(t, "proxy-zip-2026-12-12.txt")
	sumdbLine := strings.Split(strings.TrimSuffix(sumdb, "\n"), "\n")[1]
	proxyLine := strings.Split(strings.TrimSuffix(proxy, "\n"), "\n")[1]
	compile := "internal/foo/foo.go:12:3: undefined: bar\nmake: *** [Makefile:497: linux] Error 1\n"
	for _, c := range []struct {
		name  string
		run   netRetryCase
		runs  int
		exit  int
		out   []string // the output holds
		sum   []string // the summary holds
		notIn []string // the output holds none
	}{
		{"the checksum database cut the stream, run again twice", netRetryCase{text: sumdb, fails: 2, exit: 2}, 3, 0,
			[]string{"::warning::net-retry: try 1 of 3 of ", "::warning::net-retry: try 2 of 3 of ", ", run again in 0 s: " + sumdbLine, "standin: run 3", "built"},
			[]string{"- retried 1× after a network fault: " + sumdbLine, "- retried 2× after a network fault: " + sumdbLine},
			[]string{"try 3 of"}},
		{"the proxy cut a zip, run again once", netRetryCase{text: proxy, fails: 1, exit: 2}, 2, 0,
			[]string{"::warning::net-retry: try 1 of 3 of ", ", run again in 0 s: " + proxyLine, "built"},
			[]string{"- retried 1× after a network fault: " + proxyLine},
			[]string{"try 2 of"}},
		{"a pass the first time is run once and says nothing", netRetryCase{fails: 0}, 1, 0,
			[]string{"built"}, nil, []string{"net-retry", "::warning::"}},
		{"a compile error is never run again", netRetryCase{text: compile, fails: 9, exit: 2}, 1, 2,
			[]string{"undefined: bar", "failed (exit 2) with no network fault in its output: not run again"}, nil, []string{"::warning::"}},
		{"each try's own output decides", netRetryCase{texts: map[int]string{1: proxy, 2: compile}, fails: 9, exit: 2, countUp: true}, 2, 3,
			[]string{"::warning::net-retry: try 1 of 3 of ", "not run again"}, []string{"- retried 1× after a network fault: " + proxyLine}, []string{"try 2 of"}},
		{"a fault on every try ends with the last try's status", netRetryCase{text: proxy, fails: 9, exit: 2, countUp: true}, 3, 4,
			[]string{"try 1 of 3", "try 2 of 3", "::error::net-retry: ", "failed on a network fault in each of 3 tries (exit 4): " + proxyLine},
			[]string{"- retried 1× after a network fault: ", "- retried 2× after a network fault: ", "- gave up after 3 tries on a network fault: " + proxyLine},
			[]string{"try 3 of"}},
		{"-n 2 stops at two tries", netRetryCase{text: proxy, fails: 9, exit: 2, countUp: true, args: []string{"-n", "2"}}, 2, 3,
			[]string{"try 1 of 2", "in each of 2 tries (exit 3)"}, []string{"- gave up after 2 tries"}, []string{"try 2 of"}},
		{"-n 1 never runs again", netRetryCase{text: proxy, fails: 9, exit: 7, args: []string{"-n", "1"}}, 1, 7,
			[]string{"in each of 1 tries (exit 7)"}, []string{"- gave up after 1 tries"}, []string{"::warning::"}},
		{"-n 5 goes on to the fifth", netRetryCase{text: proxy, fails: 4, exit: 2, args: []string{"-n", "5"}}, 5, 0,
			[]string{"try 4 of 5", "built"}, []string{"- retried 4× after a network fault: "}, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			res := runNetRetry(t, c.run)
			if res.runs != c.runs || res.exit != c.exit {
				t.Errorf("the command ran %d times and the script ended %d, want %d and %d:\n%s", res.runs, res.exit, c.runs, c.exit, res.out)
			}
			wants(t, "the output", res.out, c.out...)
			lacks(t, "the output", res.out, c.notIn...)
			if c.sum == nil && res.summary != "" {
				t.Errorf("the summary holds %q, want nothing", res.summary)
			}
			wants(t, "the summary", res.summary, c.sum...)
		})
	}

	t.Run("words and output", func(t *testing.T) {
		res := runNetRetry(t, netRetryCase{text: proxy, fails: 1, exit: 2})
		// The command's words as given, not split, joined or expanded.
		if want := "one\ntwo words\n$HOME\n*\nit's\n\n"; res.args != want {
			t.Errorf("the command got the words %q, want %q", res.args, want)
		}
		// Both of its streams, shown as they come and in both tries.
		if n := strings.Count(res.out, "standin: run "); n != 2 {
			t.Errorf("the output shows the command's standard error %d times, want 2:\n%s", n, res.out)
		}
		// The command quoted as a shell would take it back.
		wants(t, "the warning", res.out, `standin one two\ words \$HOME \* it\'s ''`)
	})

	t.Run("a command that is not there", func(t *testing.T) {
		res := runNetRetry(t, netRetryCase{command: []string{"/no/such/command", "x"}})
		if res.exit != 127 || res.runs != 0 {
			t.Errorf("ended %d after %d runs, want 127 and none:\n%s", res.exit, res.runs, res.out)
		}
		wants(t, "the output", res.out, "not run again")
	})

	t.Run("no summary file", func(t *testing.T) {
		res := runNetRetry(t, netRetryCase{text: proxy, fails: 1, exit: 2, env: []string{"GITHUB_STEP_SUMMARY="}})
		if res.exit != 0 || res.runs != 2 {
			t.Errorf("ended %d after %d runs without GITHUB_STEP_SUMMARY, want 0 and 2:\n%s", res.exit, res.runs, res.out)
		}
	})

	// The waits, between the tries only and 20 s where -w says nothing
	// (and then 3 tries); a fake sleep keeps the test from waiting.
	t.Run("the wait", func(t *testing.T) {
		fakes := map[string]string{"sleep": "#!/bin/sh\necho \"$@\" >>\"$STANDIN_DIR/sleeps\"\n"}
		for _, w := range []struct {
			args   []string
			noWait bool
			runs   int
			sleeps string
		}{
			{nil, true, 3, "20\n20\n"},
			{[]string{"-w", "20"}, false, 3, "20\n20\n"},
			{[]string{"-w", "7", "-n", "2"}, false, 2, "7\n"},
			{[]string{"-w", "0"}, false, 3, ""},
		} {
			res := runNetRetry(t, netRetryCase{text: proxy, fails: 9, exit: 2, args: w.args, noWait: w.noWait, fakes: fakes})
			b, _ := os.ReadFile(filepath.Join(res.dir, "sleeps"))
			if string(b) != w.sleeps || res.runs != w.runs {
				t.Errorf("%v: slept %q in %d runs, want %q in %d:\n%s", w.args, b, res.runs, w.sleeps, w.runs, res.out)
			}
			if w.sleeps != "" {
				wants(t, "the warning", res.out, "run again in "+strings.Fields(w.sleeps)[0]+" s: ")
			}
		}
	})

	t.Run("usage", func(t *testing.T) {
		for name, args := range map[string][]string{
			"no --":              {"-n", "2", "make"},
			"no command":         {"-n", "2", "--"},
			"-n without a value": {"-n"},
			"-n 0":               {"-n", "0", "--", "true"},
			"-n x":               {"-n", "x", "--", "true"},
			"-w -1":              {"-w", "-1", "--", "true"},
			"-w without a value": {"-w"},
			"another option":     {"-x", "--", "true"},
		} {
			bash := scriptShell(t)
			out, err := exec.Command(bash, append([]string{"net-retry.sh"}, args...)...).CombinedOutput()
			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) || exitErr.ExitCode() != 2 {
				t.Errorf("%s: ended %v, want 2:\n%s", name, err, out)
			}
			wants(t, name+": the output", string(out), "usage: net-retry.sh [-n tries] [-w seconds] -- <command> [argument...]")
		}
	})
}

// TestNetRetryFaults: the lines that are a network fault, and the lines
// that are not whatever they say. Each case runs the script where the
// stand-in fails on its first run with the text, and the script runs it
// again exactly where the text holds a network fault; under each awk
// there is (the script's program must run in gawk and in mawk).
func TestNetRetryFaults(t *testing.T) {
	for _, c := range []struct {
		name  string
		text  string
		retry bool
	}{
		// The faults: a transport phrase with a remote address on its line.
		{"Go's proxy, a stream reset", `internal/announce/announce.go:27:2: golang.org/x/net@v0.64.0: read "https://proxy.golang.org/golang.org/x/net/@v/v0.64.0.zip": stream error: stream ID 1; INTERNAL_ERROR; received from peer`, true},
		{"go mod download, without a source position", `go: golang.org/x/net@v0.64.0: reading https://proxy.golang.org/golang.org/x/net/@v/v0.64.0.info: stream error: stream ID 3; INTERNAL_ERROR; received from peer`, true},
		{"the checksum database's tile", `go: x.example.net/y@v1.0.0: verifying module: using key sum.golang.org+c987407f: reading https://sum.golang.org/tile/8/1/950: stream error: stream ID 117; INTERNAL_ERROR; received from peer`, true},
		{"a TLS handshake that timed out", `Get "https://registry-1.docker.io/v2/": net/http: TLS handshake timeout`, true},
		{"a reset by peer", `go: github.com/x/y@v1.2.3: read "https://proxy.golang.org/github.com/x/y/@v/v1.2.3.zip": read tcp 10.1.0.4:5555->142.250.1.1:443: read: connection reset by peer`, true},
		{"an i/o timeout", `go: github.com/x/y@v1.2.3: Get "https://proxy.golang.org/github.com/x/y/@v/v1.2.3.mod": dial tcp 142.250.1.1:443: i/o timeout`, true},
		{"a body that ended early", `go: github.com/x/y@v1.2.3: read "https://proxy.golang.org/github.com/x/y/@v/v1.2.3.zip": unexpected EOF`, true},
		{"a resolver that did not answer", `go: github.com/x/y@v1.2.3: Get "https://proxy.golang.org/github.com/x/y/@v/list": dial tcp: lookup proxy.golang.org on 168.63.129.16:53: read udp 10.1.0.4:41234->168.63.129.16:53: i/o timeout`, true},
		{"a name that did not resolve (glibc's text)", `go: github.com/x/y@v1.2.3: Get "https://proxy.golang.org/github.com/x/y/@v/list": dial tcp: lookup proxy.golang.org: Temporary failure in name resolution`, true},
		{"git, host not resolved", `fatal: unable to access 'https://github.com/x/y.git/': Could not resolve host: github.com`, true},
		{"curl, host not resolved", `curl: (6) Could not resolve host: github.com`, true},
		{"curl, connection timed out", `curl: (28) Failed to connect to github.com port 443 after 130000 ms: Connection timed out`, true},
		{"apt, connection timed out", `E: Failed to fetch http://deb.debian.org/debian/pool/main/x/x.deb  Connection timed out [IP: 151.101.2.132 80]`, true},
		{"apt, no resolver", `W: Failed to fetch http://deb.debian.org/debian/dists/trixie/InRelease  Temporary failure resolving 'deb.debian.org'`, true},
		{"a 502 from the proxy", `go: github.com/x/y@v1.2.3: reading https://proxy.golang.org/github.com/x/y/@v/list: 502 Bad Gateway`, true},
		{"a 503", `go: github.com/x/y@v1.2.3: reading https://proxy.golang.org/github.com/x/y/@v/list: 503 Service Unavailable`, true},
		{"a 504, as Go writes net/http's status", `go: github.com/x/y@v1.2.3: reading https://proxy.golang.org/github.com/x/y/@v/list: 504 Gateway Timeout`, true},
		{"a 504, as nginx writes it", `go: github.com/x/y@v1.2.3: reading https://proxy.golang.org/github.com/x/y/@v/list: 504 Gateway Time-out`, true},
		{"curl, a reset by peer (capital C)", `curl: (56) Recv failure: Connection reset by peer`, true},
		{"the fault among other lines", "go: downloading github.com/x/y v1.2.3\n" + `github.com/z/w@v0.1.0: Get "https://proxy.golang.org/github.com/z/w/@v/v0.1.0.zip": net/http: TLS handshake timeout` + "\nmake: *** [Makefile:497: linux] Error 1\n", true},

		// Not faults: the same words where nothing was fetched.
		{"a test that prints a reset as data", "--- FAIL: TestProxy (0.01s)\n    proxy_test.go:44: read tcp 127.0.0.1:41234->127.0.0.1:8080: read: connection reset by peer\nFAIL\nFAIL\tgo.metaworx.ch/massimo/internal/proxy\t0.123s\n", false},
		{"a test's own server on loopback", `client_test.go:12: Get "http://127.0.0.1:34567/x": unexpected EOF`, false},
		{"a test's server on ::1", `Get "http://[::1]:34567/x": i/o timeout`, false},
		{"a test's log with a remote URL, indented", `    update_test.go:88: fetch "https://github.com/x/y": i/o timeout`, false},
		{"a private network", `Get "http://192.168.1.20:8080/x": dial tcp 192.168.1.20:8080: i/o timeout`, false},
		{"another private network", `Get "http://10.0.0.7/x": connection reset by peer`, false},
		{"a name of one label", `Get "http://massimo:62910/api": i/o timeout`, false},
		{"a local name", `Get "http://cube.local/x": i/o timeout`, false},
		{"no URL on the line", `dial tcp 142.250.1.1:443: i/o timeout`, false},
		{"a compile error that quotes a fault and a URL", `main.go:9:20: cannot use "https://example.com/x: i/o timeout" (untyped string constant) as error value in return statement`, false},
		{"a compile error that names a fault", `internal/cubeio/conn.go:41:9: undefined: ErrConnectionResetByPeer, connection reset by peer`, false},
		{"a checksum mismatch", "go: example.com/x@v1.0.0: verifying module: checksum mismatch\n\tdownloaded: h1:aaaa\n\tsum.golang.org: h1:bbbb\n\nSECURITY ERROR\nThis download does NOT match the one reported by the checksum database.\n", false},
		{"a module that is not there", `go: example.com/x@v1.0.0: reading https://proxy.golang.org/example.com/x/@v/v1.0.0.info: 404 Not Found`, false},
		{"a module that is gone", `go: example.com/x@v1.0.0: reading https://proxy.golang.org/example.com/x/@v/v1.0.0.info: 410 Gone`, false},
		{"a refusal", `go: example.com/x@v1.0.0: reading https://proxy.golang.org/example.com/x/@v/list: 403 Forbidden`, false},
		{"a gateway's name without its status", `Bad Gateway is what the proxy of https://proxy.golang.org/ would say`, false},
		{"nothing at all", "", false},
	} {
		for _, awk := range netAwks() {
			t.Run(awkName(awk)+"/"+c.name, func(t *testing.T) {
				res := runNetRetry(t, netRetryCase{text: c.text, fails: 1, exit: 2, awk: awk, args: []string{"-n", "2"}})
				wantRuns, wantExit := 1, 2
				if c.retry {
					wantRuns, wantExit = 2, 0
				}
				if res.runs != wantRuns || res.exit != wantExit {
					t.Errorf("the command ran %d times and the script ended %d, want %d and %d:\n%s", res.runs, res.exit, wantRuns, wantExit, res.out)
				}
			})
		}
	}
}

// TestNetRetryJob: the one step that goes through the helper is the
// Debian job's make packages, and nothing else in any workflow does: the
// job's tests in their containers, govulncheck, LAN and the others would
// be run again by a fault of their own, which is no network fault. The
// steps of the Debian job that reach the network and are not covered
// (docker pull, apt, gh release download) stay as they are.
func TestNetRetryJob(t *testing.T) {
	wf := readWorkflow(t, "ci.yml")
	job := workflowJob(t, wf, "deb")
	wants(t, "ci.yml's job deb", job,
		"      - name: Build the packages\n        run: packaging/net-retry.sh -- make packages\n",
		"        run: make deb-test DEB_IMAGE=${{ matrix.image }}\n",
		"        run: make deb-systemd-test DEB_IMAGE=${{ matrix.image }}\n",
		"          make apt-test DEB_IMAGE=${{ matrix.image }}\n")
	lacks(t, "ci.yml's job deb", job, "run: make packages\n", "net-retry.sh -- make deb", "net-retry.sh -- make apt")
	files, err := filepath.Glob(filepath.Join("..", ".github", "workflows", "*.yml"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no workflows: %v", err)
	}
	actions, err := filepath.Glob(filepath.Join("..", ".github", "actions", "*", "action.yml"))
	if err != nil {
		t.Fatal(err)
	}
	uses := 0
	for _, f := range append(files, actions...) {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "#") || !strings.Contains(line, "net-retry.sh") {
				continue
			}
			uses++
			if filepath.Base(f) != "ci.yml" || line != "        run: packaging/net-retry.sh -- make packages" {
				t.Errorf("%s runs the helper in %q: only the Debian job's make packages goes through it", filepath.Base(f), line)
			}
		}
	}
	if uses != 1 {
		t.Errorf("the workflows run net-retry.sh in %d lines, want 1", uses)
	}
}
