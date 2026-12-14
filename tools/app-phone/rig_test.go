// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package appphone

import (
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/testkit"
)

// standIn is massimo as rig.sh starts it, a shell script that says what
// the real program says when it listens, on the address after -listen,
// and runs until it gets SIGTERM: it binds no port, so that the tests
// need no build, and the port they hold is the test's own.
const standIn = `#!/usr/bin/env bash
trap 'exit 0' TERM
listen=""
prev=""
for a in "$@"; do
	[ "$prev" = -listen ] && listen=$a
	prev=$a
done
case "$*" in
*fakecube*) echo "fake cube listening on $listen (1 lines)" ;;
*) echo "time=x level=INFO msg=\"api listening\" source=system addr=$listen tls=true" ;;
esac
# it ends by itself where a killed test left it running (go test's timeout
# or Ctrl-C skip the cleanup)
SECONDS=0
while [ "$SECONDS" -lt 300 ]; do sleep 0.2; done
`

// fakeADB is adb as the watcher calls it: devices lists the phone at
// 192.0.2.10:40123, reverse --list prints $FAKE_ADB/reverse, and reverse
// tcp:p tcp:p adds its line there. Where a killed test left the watcher
// running, the first call five minutes after $FAKE_ADB/born ends it through
// the pid file in $FAKE_RIG (go test's timeout and Ctrl-C skip the cleanup).
const fakeADB = `#!/usr/bin/env bash
if [ $(($(date +%s) - $(cat "$FAKE_ADB/born"))) -gt 300 ]; then
	kill "$(cat "$FAKE_RIG/adb.pid")" 2>/dev/null
fi
case "$1" in
devices) printf 'List of devices attached\n192.0.2.10:40123\tdevice\n' ;;
-s)
	shift 2
	case "$1" in
	reverse)
		if [ "$2" = --list ]; then cat "$FAKE_ADB/reverse" 2>/dev/null; else echo "$2 $3" >>"$FAKE_ADB/reverse"; fi
		;;
	esac
	;;
esac
exit 0
`

// rig is a rig directory with the stand-in as its massimo, and the port
// the test holds as server a's.
type rig struct {
	t    *testing.T
	dir  string
	env  []string
	port int
}

func newRig(t *testing.T) *rig {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the phone rig runs on Linux")
	}
	for _, tool := range []string{"bash", "setsid", "ps"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip("no " + tool)
		}
	}
	// one port, the test's to its end: server a's, where the rig's range of
	// four starts; nothing listens on the others
	var port int
	for range 20 {
		ln := testkit.Listen(t)
		port = ln.Addr().(*net.TCPAddr).Port
		if port <= 65000 {
			break
		}
	}
	r := &rig{t: t, dir: t.TempDir(), port: port}
	r.env = append(os.Environ(),
		"MASSIMO_PHONE_BASE_PORT="+strconv.Itoa(port),
		"MASSIMO_PHONE_CUBE_PORT="+strconv.Itoa(port+10),
		"MASSIMO_PHONE_DISC_PORT="+strconv.Itoa(port+20),
		"MASSIMO_PHONE_RIG=")
	if err := os.WriteFile(filepath.Join(r.dir, "massimo"), []byte(standIn), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cmd := exec.Command("bash", "rig.sh", "-dir", r.dir, "stop")
		cmd.Env = r.env
		_ = cmd.Run()
	})
	return r
}

// run runs rig.sh -dir <dir> args and returns its output and error.
func (r *rig) run(args ...string) (string, error) {
	r.t.Helper()
	cmd := exec.Command("bash", append([]string{"rig.sh", "-dir", r.dir}, args...)...)
	cmd.Env = r.env
	b, err := cmd.CombinedOutput()
	return string(b), err
}

func (r *rig) mustRun(args ...string) string {
	r.t.Helper()
	out, err := r.run(args...)
	if err != nil {
		r.t.Fatalf("rig.sh %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return out
}

// needSqlite skips a test where sqlite3 is not installed: the rig reads
// the stores with it.
func needSqlite(t *testing.T) string {
	t.Helper()
	p, err := exec.LookPath("sqlite3")
	if err != nil {
		t.Skip("no sqlite3")
	}
	return p
}

// TestScriptParses: bash accepts the script, and shellcheck, where it is
// installed, has nothing to say.
func TestScriptParses(t *testing.T) {
	sh, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("no bash")
	}
	if out, err := exec.Command(sh, "-n", "rig.sh").CombinedOutput(); err != nil {
		t.Fatalf("bash -n rig.sh: %v\n%s", err, out)
	}
	sc, err := exec.LookPath("shellcheck")
	if err != nil {
		t.Skip("no shellcheck")
	}
	if out, err := exec.Command(sc, "-x", "-P", "SCRIPTDIR", "rig.sh").CombinedOutput(); err != nil {
		t.Fatalf("shellcheck -x rig.sh: %v\n%s", err, out)
	}
}

// TestNeedsADirectory: with no -dir and no MASSIMO_PHONE_RIG the script
// stops and says so; it makes nothing.
func TestNeedsADirectory(t *testing.T) {
	r := newRig(t)
	cmd := exec.Command("bash", "rig.sh", "status")
	cmd.Env = r.env
	out, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(out), "MASSIMO_PHONE_RIG") {
		t.Fatalf("rig.sh status without a directory: err %v, output %q", err, out)
	}
}

// TestServersLifecycle: start a and d (a brings the fake Cube), status
// names their ports, a frozen server is shown frozen and a thawed one is
// not, a second start changes nothing, and stop ends every program it
// started, a frozen one too, and removes their pid files.
func TestServersLifecycle(t *testing.T) {
	needSqlite(t)
	r := newRig(t)
	r.mustRun("start", "a", "d")
	status := r.mustRun("status")
	for _, want := range []string{
		"a running, pid ", "port " + strconv.Itoa(r.port),
		"d running, pid ", "port " + strconv.Itoa(r.port+3),
		"cube running, pid ", "b not running", "c not running",
	} {
		if !strings.Contains(status, want) {
			t.Errorf("status lacks %q:\n%s", want, status)
		}
	}
	if out := r.mustRun("start", "a"); !strings.Contains(out, "a already runs") {
		t.Errorf("a second start of a: %q", out)
	}
	r.mustRun("freeze", "a")
	if st := r.mustRun("status"); !strings.Contains(st, "port "+strconv.Itoa(r.port)+" (frozen)") {
		t.Errorf("a is not shown frozen:\n%s", st)
	}
	r.mustRun("thaw", "a")
	if st := r.mustRun("status"); strings.Contains(st, "(frozen)") {
		t.Errorf("a is shown frozen after thaw:\n%s", st)
	}
	// the ports are the rig's: a later call without the variables finds the
	// ones of the first start, and one with other ones is refused
	bare := exec.Command("bash", "rig.sh", "-dir", r.dir, "status")
	bare.Env = append(os.Environ(), "MASSIMO_PHONE_BASE_PORT=", "MASSIMO_PHONE_CUBE_PORT=", "MASSIMO_PHONE_DISC_PORT=")
	if out, err := bare.CombinedOutput(); err != nil || !strings.Contains(string(out), "port "+strconv.Itoa(r.port)+"\n") {
		t.Errorf("status without the port variables: %v\n%s", err, out)
	}
	other := exec.Command("bash", "rig.sh", "-dir", r.dir, "status")
	other.Env = append(r.env, "MASSIMO_PHONE_BASE_PORT="+strconv.Itoa(r.port+100))
	if out, err := other.CombinedOutput(); err == nil || !strings.Contains(string(out), "stop the rig and remove the file") {
		t.Errorf("status with another base port: %v\n%s", err, out)
	}
	r.mustRun("freeze", "d")
	r.mustRun("stop")
	if st := r.mustRun("status"); strings.Contains(st, "running, pid") {
		t.Errorf("a program runs after stop:\n%s", st)
	}
	for _, n := range []string{"a", "d", "cube"} {
		if _, err := os.Stat(filepath.Join(r.dir, n+".pid")); err == nil {
			t.Errorf("%s.pid is left", n)
		}
	}
}

// TestOnFreezesAtTheRow: on waits for the action's row with result ok
// after the id it was armed at, never for an older row, a refused one or
// another action's, and then freezes the server; start clears the address
// lockout; audit prints the rows after an id.
func TestOnFreezesAtTheRow(t *testing.T) {
	sqlite := needSqlite(t)
	r := newRig(t)
	store := filepath.Join(r.dir, "a", "massimo.db")
	if err := os.MkdirAll(filepath.Dir(store), 0o755); err != nil {
		t.Fatal(err)
	}
	// The store is in WAL mode, as a server's is, so that on's polls, which
	// read it while the rows below go in, do not refuse the write; the
	// busy timeout waits out what is left, as a server waits it out.
	sql := func(q string) string {
		t.Helper()
		out, err := exec.Command(sqlite, "-cmd", ".timeout 10000", store, q).CombinedOutput()
		if err != nil {
			t.Fatalf("sqlite3 %q: %v\n%s", q, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	sql(`pragma journal_mode=wal;
create table audit (id integer primary key, time text, remote text, action text, target text, detail text, result text);
create table auth_failures (id integer primary key);
insert into auth_failures values (1);
insert into audit (time, remote, action, target, detail, result) values ('t0', 'x', 'login', '', '{}', 'ok');`)
	r.mustRun("start", "a")
	if n := sql("select count(*) from auth_failures"); n != "0" {
		t.Errorf("the start left the address lockout: %q", n)
	}
	cmd := exec.Command("bash", "rig.sh", "-dir", r.dir, "on", "a", "login", "0", "freeze")
	cmd.Env = r.env
	outFile := filepath.Join(t.TempDir(), "on.out")
	f, err := os.Create(outFile)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	cmd.Stdout, cmd.Stderr = f, f
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	t.Cleanup(func() { _ = cmd.Process.Kill() })
	read := func() string { b, _ := os.ReadFile(outFile); return string(b) }
	testkit.Eventually(t, "on to arm itself", func() bool { return strings.Contains(read(), "armed") },
		testkit.For(20*time.Second))
	// the three rows come at once: a refused login and another action's ok
	// row, and the ok login last. A wrong match fires on the first, so on's
	// own line names the row it fired at, which must be the last (t3's).
	sql(`insert into audit (time, remote, action, target, detail, result) values ('t1', 'x', 'login', '', '{}', 'refused'), ('t2', 'x', 'token.add', '', '{}', 'ok'), ('t3', 'x', 'login', '', '{}', 'ok');`)
	id := sql("select id from audit where time = 't3'")
	testkit.Eventually(t, "the server to be frozen", func() bool { return strings.Contains(r.mustRun("status"), "(frozen)") },
		testkit.For(20*time.Second))
	if err := <-done; err != nil {
		t.Errorf("on: %v\n%s", err, read())
	}
	if want := "login seen on a, audit id " + id + "\n"; !strings.Contains(read(), want) {
		t.Errorf("on printed %q, want a line with %q", read(), want)
	}
	out := r.mustRun("audit", "a", "1")
	if !strings.Contains(out, "token.add") || !strings.Contains(out, "t3") || strings.Contains(out, "t0") {
		t.Errorf("audit a 1:\n%s", out)
	}
}

// TestAdbWatcherReversesRunningPorts: the watcher finds the phone at the
// given address whatever its port, reverses the port of each server that
// runs and no other, logs it, and stops with stop; an address with a port
// is refused.
func TestAdbWatcherReversesRunningPorts(t *testing.T) {
	needSqlite(t)
	r := newRig(t)
	if _, err := exec.LookPath("timeout"); err != nil {
		t.Skip("no timeout")
	}
	fake := t.TempDir()
	sdk := filepath.Join(fake, "sdk", "platform-tools")
	if err := os.MkdirAll(sdk, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sdk, "adb"), []byte(fakeADB), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(fake, "born"), []byte(strconv.FormatInt(time.Now().Unix(), 10)), 0o644); err != nil {
		t.Fatal(err)
	}
	r.env = append(r.env, "ANDROID_HOME="+filepath.Join(fake, "sdk"), "FAKE_ADB="+fake, "FAKE_RIG="+r.dir)
	r.mustRun("start", "d")
	if out, err := r.run("adb", "192.0.2.10:40000"); err == nil {
		t.Errorf("an address with a port was taken: %q", out)
	}
	r.mustRun("adb", "192.0.2.10")
	want := "tcp:" + strconv.Itoa(r.port+3) + " tcp:" + strconv.Itoa(r.port+3)
	testkit.Eventually(t, "the watcher to reverse the running server's port, and no other", func() bool {
		b, _ := os.ReadFile(filepath.Join(fake, "reverse"))
		return strings.TrimSpace(string(b)) == want
	}, testkit.For(20*time.Second))
	log, _ := os.ReadFile(filepath.Join(r.dir, "adb.log"))
	if !strings.Contains(string(log), "phone at 192.0.2.10:40123") {
		t.Errorf("adb.log: %q", log)
	}
	if st := r.mustRun("status"); !strings.Contains(st, "adb running") {
		t.Errorf("status:\n%s", st)
	}
	r.mustRun("stop", "adb")
	if st := r.mustRun("status"); strings.Contains(st, "adb running") {
		t.Errorf("the watcher runs after stop:\n%s", st)
	}
}
