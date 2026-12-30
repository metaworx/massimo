// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/backup"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

const restoreSN = "KEQ0000000"

// restoreRig is a server that answers a restore's requests as the API
// does, the serve of a data directory of its own, and a fake Cube with a
// backup that differs from it in one setting.
type restoreRig struct {
	ts          *httptest.Server
	dir, listen string
	file        string
	cubeAddr    string
	lines       *testkit.Watch[cube.Message]
	from        testkit.Cursor

	mu       sync.Mutex
	cubes    []map[string]any
	key      string // the key the server asks for, "" on an open one
	refuse   map[string]restoreRefusal
	changes  int // starts answered restore_plan_changed
	plans    int
	starts   []string // the query of each start
	planned  []string // the query of each plan
	got      []byte   // the body of the last plan
	gets     int
	statuses []map[string]any // what GET …/restore answers, the last for ever
	onGet    func()
}

type restoreRefusal struct {
	status      int
	code, error string
}

func newRestoreRig(t *testing.T) *restoreRig {
	t.Helper()
	// The backup is taken from one fake Cube; the command's lines are
	// watched at another, which nothing else talks to.
	_, source := cubewatch.Start(t)
	fc, addr := cubewatch.Start(t)
	c, err := connectCube(t.Context(), source)
	if err != nil {
		t.Fatal(err)
	}
	f, err := backup.Take(c.Snapshot(), nil, "test", time.Now(), nil)
	if err != nil {
		t.Fatal(err)
	}
	f.Cube.Serial = c.Snapshot().Hello().Serial
	for i := range f.Devices {
		if th := f.Devices[i].Thermostat; th != nil {
			th.EcoTemp++
			break
		}
	}
	r := &restoreRig{dir: t.TempDir(), file: filepath.Join(t.TempDir(), "backup.yaml"), cubeAddr: addr, refuse: map[string]restoreRefusal{}}
	if err := f.Save(r.file); err != nil {
		t.Fatal(err)
	}
	st := storekit.Open(t, r.dir)
	node := st.NodeID()
	st.Close()
	r.lines = cubewatch.Lines(fc)
	r.from = r.lines.Mark()
	r.cubes = []map[string]any{{"serial": restoreSN, "configured": true, "address": "192.0.2.10", "proxy_address": ":62999", "firmware": "1.1.3"}}
	r.statuses = []map[string]any{{"id": "r1", "state": "done", "sent": 1, "steps": []any{
		map[string]any{"what": "the server's step", "state": "confirmed"}}}}
	r.ts = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		if q.URL.Path == "/healthz" {
			json.NewEncoder(w).Encode(map[string]any{"ok": true, "node_id": node})
			return
		}
		body, _ := io.ReadAll(q.Body)
		r.mu.Lock()
		defer r.mu.Unlock()
		answer := func(status int, v any) {
			w.WriteHeader(status)
			json.NewEncoder(w).Encode(v)
		}
		if r.key != "" && q.Header.Get("Authorization") != "Bearer "+r.key {
			answer(401, map[string]any{"error": "the server's words about the key", "code": "token_wrong"})
			return
		}
		route := q.Method + " " + strings.TrimPrefix(q.URL.Path, "/api/v1/cubes")
		if no, ok := r.refuse[route]; ok {
			answer(no.status, map[string]any{"error": no.error, "code": no.code})
			return
		}
		sn := r.cubes[0]["serial"].(string)
		switch route {
		case "GET ":
			answer(200, r.cubes)
		case "POST /" + sn + "/restore/plan":
			r.plans++
			r.planned, r.got = append(r.planned, q.URL.RawQuery), body
			answer(200, map[string]any{"plan": "hash" + strings.Repeat("x", r.plans), "steps": []any{map[string]any{"what": "the server's step"}},
				"notes": []string{}, "radio_commands": 1, "duty_cost_pct": 90, "ceiling_pct": 70, "waits": true,
				"budget": map[string]any{"duty_cycle_pct": 65, "free_memory_slots": 50}})
		case "POST /" + sn + "/restore":
			r.starts = append(r.starts, q.URL.RawQuery)
			if r.changes > 0 {
				r.changes--
				answer(409, map[string]any{"error": "the plan has changed", "code": "restore_plan_changed"})
				return
			}
			answer(202, map[string]any{"id": "r1", "steps": 1})
		case "GET /" + sn + "/restore":
			i := min(r.gets, len(r.statuses)-1)
			r.gets++
			if r.onGet != nil {
				r.onGet()
			}
			answer(200, r.statuses[i])
		default:
			answer(404, map[string]any{"error": "no such route: " + route})
		}
	}))
	t.Cleanup(r.ts.Close)
	r.listen = strings.TrimPrefix(r.ts.URL, "http://")
	return r
}

// run runs the command with a and the answers in, and returns what it
// printed.
func (r *restoreRig) run(t *testing.T, a cubeRestoreArgs, token, in string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	c := &cubeRestoreCLI{dir: r.dir, listen: r.listen, token: token, in: strings.NewReader(in), out: &out, errOut: &out,
		poll: time.Millisecond, interrupt: context.WithCancel}
	if a.from == "" {
		a.from = r.file
	}
	if a.gap == 0 {
		a.gap = time.Millisecond
	}
	err := c.run(t.Context(), a)
	return out.String(), err
}

// received are the lines that reached the Cube.
func (r *restoreRig) received(match func(cube.Message) bool) []cube.Message {
	return r.lines.Since(r.from, match)
}

// noLine fails where any line reached the Cube.
func (r *restoreRig) noLine(t *testing.T) {
	t.Helper()
	if got := r.received(func(cube.Message) bool { return true }); len(got) > 0 {
		t.Errorf("lines reached the Cube: %v", got)
	}
}

func (r *restoreRig) set(f func()) {
	r.mu.Lock()
	defer r.mu.Unlock()
	f()
}

func contains(t *testing.T, what string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(what, want) {
			t.Errorf("no %q in:\n%s", want, what)
		}
	}
}

// Where the server here manages the Cube, named by nothing, by its
// serial, by its address or its proxy's, the server plans, restores and
// is watched; no line of the command's reaches the Cube.
func TestRestoreThroughServe(t *testing.T) {
	t.Parallel()
	r := newRestoreRig(t)
	for name, a := range map[string]cubeRestoreArgs{
		"the only Cube":  {},
		"serial":         {sn: strings.ToLower(restoreSN)},
		"address":        {addr: "192.0.2.10"},
		"address, port":  {addr: "192.0.2.10:62910"},
		"proxy, any":     {addr: "127.0.0.1:62999"},
		"proxy, named":   {addr: "localhost:62999"},
		"address and sn": {addr: "192.0.2.10", sn: "KEQ0000009"},
	} {
		a.yes = true
		r.set(func() { r.gets = 0 })
		out, err := r.run(t, a, "", "")
		if err != nil {
			t.Fatalf("%s: %v\n%s", name, err, out)
		}
		contains(t, out, " 1. the server's step", "1 steps, 1 radio commands", "waits at 70%", " 1. the server's step: confirmed", "done: 1 steps sent")
		if strings.Contains(out, lateChangeNote) {
			t.Errorf("%s: the warning of the straight path:\n%s", name, out)
		}
	}
	r.noLine(t)
}

// The options go along, the file as it is; -dry-run ends after the plan,
// -gap and a key are said and sent.
func TestRestoreThroughServeOptions(t *testing.T) {
	t.Parallel()
	r := newRestoreRig(t)
	r.set(func() { r.key = "good" })
	a := cubeRestoreArgs{dry: true, skip: "names,clock", gapGiven: true, opts: backup.PlanOptions{Portal: true, State: true}}
	out, err := r.run(t, a, "good", "")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	contains(t, out, "-gap has no effect", "the server's step")
	r.set(func() {
		if len(r.starts) != 0 || len(r.planned) != 1 || r.planned[0] != "portal=true&skip=names%2Cclock&state=true" || !bytes.Contains(r.got, []byte("cube:")) {
			t.Errorf("plans %v, starts %v, body %.40s", r.planned, r.starts, r.got)
		}
	})
	if out, err := r.run(t, cubeRestoreArgs{}, "good", "n\n"); err == nil || !strings.Contains(err.Error(), "cancelled") {
		t.Errorf("no at the question: %v\n%s", err, out)
	}
	if out, err := r.run(t, cubeRestoreArgs{}, "good", "y\n"); err != nil {
		t.Errorf("yes at the question: %v\n%s", err, out)
	}
	r.noLine(t)
}

// No key, a wrong one, one that may not restore, a Cube not connected, a
// running restore and a backup of another Cube end the command in the
// server's words, with -dry-run too; no line reaches the Cube.
func TestRestoreRefusedByServe(t *testing.T) {
	t.Parallel()
	plan, start := "POST /"+restoreSN+"/restore/plan", "POST /"+restoreSN+"/restore"
	for name, c := range map[string]struct {
		key, token, route string
		no                restoreRefusal
		want              []string
	}{
		"no key":            {key: "good", want: []string{"the server's words about the key", tokenVar, `"restore"`, "-direct"}},
		"a wrong key":       {key: "good", token: "bad", want: []string{"the server's words about the key", tokenVar, "-direct"}},
		"may not restore":   {route: plan, no: restoreRefusal{403, "capability_required", "capability \"restore\" required"}, want: []string{"capability \"restore\" required", tokenVar, "-direct"}},
		"not connected":     {route: plan, no: restoreRefusal{503, "cube_not_connected", "cube not connected"}, want: []string{"answered 503: cube not connected"}},
		"another's backup":  {route: plan, no: restoreRefusal{400, "restore_backup_other_cube", "the backup is of another"}, want: []string{"the backup is of another"}},
		"a restore runs":    {route: start, no: restoreRefusal{409, "restore_running", "a restore is already running"}, want: []string{"a restore is already running"}},
		"cubes not for you": {route: "GET ", no: restoreRefusal{403, "forbidden", "the integration may not do this"}, want: []string{"the integration may not do this"}},
	} {
		for _, dry := range []bool{false, true} {
			if dry && c.route == start {
				continue
			}
			r := newRestoreRig(t)
			r.set(func() {
				r.key = c.key
				if c.route != "" {
					r.refuse[c.route] = c.no
				}
			})
			out, err := r.run(t, cubeRestoreArgs{yes: true, dry: dry}, c.token, "")
			if err == nil {
				t.Fatalf("%s: no error\n%s", name, out)
			}
			contains(t, err.Error(), c.want...)
			r.noLine(t)
		}
	}
}

// A plan changed meanwhile is shown and asked again; with -yes once.
func TestRestoreThroughServePlanChanged(t *testing.T) {
	t.Parallel()
	r := newRestoreRig(t)
	r.set(func() { r.changes = 1 })
	out, err := r.run(t, cubeRestoreArgs{yes: true}, "", "")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	contains(t, out, "the plan has changed", "done: 1 steps sent")
	r.set(func() {
		if len(r.starts) != 2 || r.starts[0] == r.starts[1] {
			t.Errorf("starts %v", r.starts)
		}
		r.changes, r.starts, r.gets = 2, nil, 0
	})
	if out, err = r.run(t, cubeRestoreArgs{yes: true}, "", ""); err == nil || !strings.Contains(err.Error(), "changed again") {
		t.Fatalf("changed twice: %v\n%s", err, out)
	}
	r.set(func() {
		if len(r.starts) != 2 {
			t.Errorf("starts %v", r.starts)
		}
		r.changes, r.starts = 1, nil
	})
	// Asked again, and answered no the second time.
	if out, err = r.run(t, cubeRestoreArgs{}, "", "y\n"); err == nil || !strings.Contains(err.Error(), "cancelled") {
		t.Fatalf("asked again: %v\n%s", err, out)
	}
	r.noLine(t)
}

// A line for each step's result and for each wait; a restore that failed,
// was aborted or interrupted, or is gone, ends with an error.
func TestRestoreThroughServeWatches(t *testing.T) {
	t.Parallel()
	r := newRestoreRig(t)
	step := func(what, state string) map[string]any { return map[string]any{"what": what, "state": state} }
	running := func(waiting string, steps ...any) map[string]any {
		return map[string]any{"id": "r1", "state": "running", "waiting": waiting, "ceiling_pct": 70,
			"budget": map[string]any{"duty_cycle_pct": 71, "free_memory_slots": 40}, "steps": steps}
	}
	r.set(func() {
		r.statuses = []map[string]any{
			running("", step("one", "sending"), step("two", "waiting")),
			running("budget", step("one", "sent"), step("two", "waiting")),
			running("budget", step("one", "sent"), step("two", "waiting")),
			running("restart", step("one", "confirmed"), step("two", "waiting")),
			running("cube", step("one", "confirmed"), step("two", "waiting")),
			{"id": "r1", "state": "done", "sent": 1, "steps": []any{step("one", "confirmed"),
				map[string]any{"what": "two", "state": "failed", "result": map[string]any{"ok": false, "error": "the Cube discarded it"}}}},
		}
	})
	out, err := r.run(t, cubeRestoreArgs{yes: true}, "", "")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	contains(t, out, " 1. one: sent\n", "waiting: for the radio budget: duty cycle 71% (ceiling 70%), 40 free slots",
		"waiting: after the server's restart", "waiting: for the Cube", " 1. one: confirmed\n", " 2. two: failed: the Cube discarded it\n")
	if n := strings.Count(out, "for the radio budget"); n != 1 {
		t.Errorf("the wait said %d times:\n%s", n, out)
	}
	for code, c := range map[string][2]string{
		"":                    {"the Cube discarded it", "cube restore: the restore failed after 2 steps sent: the Cube discarded it"},
		"restore_aborted":     {"the restore was aborted", "cube restore: the restore was aborted after 2 steps sent"},
		"restore_interrupted": {"the restore was interrupted", "cube restore: the restore was interrupted after 2 steps sent"},
	} {
		r.set(func() {
			r.gets, r.statuses = 0, []map[string]any{{"id": "r1", "state": "failed", "code": code, "error": c[0], "sent": 2,
				"steps": []any{map[string]any{"what": "one", "state": "skipped", "why": "gone"}, step("two", "unsent")}}}
		})
		out, err := r.run(t, cubeRestoreArgs{yes: true}, "", "")
		if err == nil || err.Error() != c[1] {
			t.Errorf("%q: %v", code, err)
		}
		contains(t, out, " 1. one: skipped: the device is no longer on the Cube or in its room\n", " 2. two: not sent\n")
	}
	r.set(func() { r.gets, r.statuses = 0, []map[string]any{{"state": "none"}} })
	if _, err := r.run(t, cubeRestoreArgs{yes: true}, "", ""); err == nil || !strings.Contains(err.Error(), "no longer shows") {
		t.Errorf("gone: %v", err)
	}
	r.set(func() {
		r.refuse["GET /"+restoreSN+"/restore"] = restoreRefusal{500, "", "the server's trouble"}
	})
	if _, err := r.run(t, cubeRestoreArgs{yes: true}, "", ""); err == nil || !strings.Contains(err.Error(), "the server's trouble") || !strings.Contains(err.Error(), "may go on") {
		t.Errorf("a lost server: %v", err)
	}
	r.noLine(t)
}

// A move that left its device in no room is said once, with how to retry;
// an abort or an interruption that names a parted move says both; a wait
// for the budget says the figure the restore counts with.
func TestRestoreThroughServePartedMove(t *testing.T) {
	t.Parallel()
	r := newRestoreRig(t)
	parted := map[string]any{"what": "move one", "state": "unknown", "kind": "move", "device": "0a010a", "no_room": true}
	const words = "the Cube did not take the move"
	for why, want := range map[string]string{
		"aborted": "cube restore: the restore was aborted after 0 steps sent: " + words,
		"away":    "cube restore: the restore was interrupted (the server was off for more than a day) after 0 steps sent: " + words,
	} {
		ended := map[string]any{"id": "r1", "state": "failed", "why": why, "code": "restore_move_failed", "error": words, "steps": []any{parted}}
		r.set(func() {
			r.gets = 0
			r.statuses = []map[string]any{
				{"id": "r1", "state": "running", "waiting": "budget", "counted_pct": 68, "ceiling_pct": 70,
					"budget": map[string]any{"duty_cycle_pct": 0, "free_memory_slots": 40}, "steps": []any{parted}},
				ended,
			}
		})
		out, err := r.run(t, cubeRestoreArgs{yes: true}, "", "")
		if err == nil || err.Error() != want {
			t.Errorf("%s: %v", why, err)
		}
		contains(t, out, "waiting: for the radio budget: counted at 68%, the Cube last reported 0%: what was sent since counts too (ceiling 70%), 40 free slots",
			"the device 0a010a may be in no room. Retry puts it right", "Backup and restore", "?retry=r1")
		if n := strings.Count(out, "may be in no room"); n != 1 {
			t.Errorf("said %d times:\n%s", n, out)
		}
	}
	r.noLine(t)
}

// Ctrl-C ends the watching alone, and the command says so and where to
// abort the restore.
func TestRestoreThroughServeInterrupted(t *testing.T) {
	t.Parallel()
	r := newRestoreRig(t)
	ctx, ctrlC := context.WithCancel(t.Context())
	defer ctrlC()
	r.set(func() {
		r.statuses = []map[string]any{{"id": "r1", "state": "running"}}
		r.onGet = ctrlC
	})
	var out bytes.Buffer
	c := &cubeRestoreCLI{dir: r.dir, listen: r.listen, in: strings.NewReader(""), out: &out, errOut: &out, poll: time.Hour,
		interrupt: func(context.Context) (context.Context, context.CancelFunc) { return ctx, ctrlC }}
	err := c.run(t.Context(), cubeRestoreArgs{from: r.file, yes: true})
	if err == nil {
		t.Fatalf("no error\n%s", out.String())
	}
	contains(t, err.Error(), "the restore goes on", "Backup and restore", "DELETE "+r.ts.URL+"/api/v1/cubes/"+restoreSN+"/restore")
	r.set(func() {
		if len(r.starts) != 1 {
			t.Errorf("starts %v", r.starts)
		}
	})
	r.noLine(t)
}

// writes are the lines that change the Cube: not the reads ('l', 'f',
// 'c') nor the goodbye.
func (r *restoreRig) writes() []cube.Message {
	return r.received(cubewatch.Except('l', 'f', 'c', 'q'))
}

// Without a server here, and for a Cube the server does not manage, the
// command is refused with no line to the Cube; -dry-run reads the Cube
// and prints the plan; -direct restores straight to it.
func TestRestoreNotThroughServe(t *testing.T) {
	// Reading the Cube sets the selected Cube.
	t.Cleanup(func() { selectedSN = "" })
	for name, c := range map[string]struct {
		set  func(r *restoreRig)
		a    cubeRestoreArgs
		want string
	}{
		"no server":            {set: func(r *restoreRig) { r.ts.Close() }, want: "no server of this computer answers"},
		"another's server":     {set: func(r *restoreRig) { r.dir = t.TempDir() }, want: "no server of this computer answers"},
		"an unmanaged serial":  {a: cubeRestoreArgs{sn: "KEQ0000009"}, want: "does not manage the Cube KEQ0000009"},
		"an unmanaged address": {set: func(*restoreRig) {}, want: "manages no Cube at"},
		"no Cube managed":      {set: func(r *restoreRig) { r.cubes[0]["configured"] = false }, want: "manages no Cube"},
	} {
		r := newRestoreRig(t)
		if c.set != nil {
			c.set(r)
		}
		a := c.a
		a.addr = r.cubeAddr
		if name == "an unmanaged serial" || name == "no Cube managed" {
			// by -sn or none: the address is the settings', for the plan
			a.addr = ""
		}
		refused := a
		refused.yes = true
		out, err := r.run(t, refused, "", "")
		if err == nil || !strings.Contains(err.Error(), c.want) || !strings.Contains(err.Error(), "-direct") {
			t.Fatalf("%s: %v\n%s", name, err, out)
		}
		r.noLine(t)
		a.addr = r.cubeAddr
		if c.a.sn == "" && name != "no Cube managed" {
			a.dry = true
			out, err = r.run(t, a, "", "")
			if err != nil {
				t.Fatalf("%s, dry run: %v\n%s", name, err, out)
			}
			contains(t, out, lateChangeNote, "1 steps, ", "the restore itself needs -direct")
			if w := r.writes(); len(w) > 0 {
				t.Errorf("%s: a dry run wrote %v", name, w)
			}
		}
		a.dry, a.direct, a.yes, a.opts.SkipClock = false, true, true, true
		out, err = r.run(t, a, "", "")
		if err != nil {
			t.Fatalf("%s, -direct: %v\n%s", name, err, out)
		}
		contains(t, out, lateChangeNote, "done: 1 steps sent")
		if len(r.writes()) == 0 {
			t.Errorf("%s: -direct wrote nothing", name)
		}
		r.set(func() {
			if r.plans != 0 || len(r.starts) != 0 {
				t.Errorf("%s: the server was asked to restore", name)
			}
		})
	}
}

// With several Cubes and none named, the command asks for one.
func TestRestoreThroughServeSeveralCubes(t *testing.T) {
	t.Parallel()
	r := newRestoreRig(t)
	r.set(func() {
		r.cubes = append(r.cubes, map[string]any{"serial": "KEQ0000001", "configured": true, "address": "192.0.2.11"})
	})
	if _, err := r.run(t, cubeRestoreArgs{dry: true}, "", ""); err == nil || !strings.Contains(err.Error(), "name one with -sn") {
		t.Errorf("none named: %v", err)
	}
	if out, err := r.run(t, cubeRestoreArgs{dry: true, sn: restoreSN}, "", ""); err != nil {
		t.Errorf("named: %v\n%s", err, out)
	}
	r.noLine(t)
}

// Where this user cannot tell whether a server runs, the command asks for
// the server's user before it names -direct, and sends nothing.
func TestRestoreBesideAServerNotSeen(t *testing.T) {
	t.Parallel()
	r := newRestoreRig(t)
	unreadable := t.TempDir()
	if err := os.WriteFile(store.Path(unreadable), nil, 0); err != nil {
		t.Fatal(err)
	}
	service := t.TempDir()
	cases := map[string]struct{ dir, serviceDir, want string }{
		"the service's": {t.TempDir(), service, "the service's data directory is " + service},
	}
	// Root reads it all the same, and Windows knows no such mode.
	if f, err := os.Open(store.Path(unreadable)); err != nil {
		cases["unreadable"] = struct{ dir, serviceDir, want string }{unreadable, "", "cannot read the data directory " + unreadable}
	} else {
		f.Close()
	}
	for name, c := range cases {
		var out bytes.Buffer
		cli := &cubeRestoreCLI{dir: c.dir, serviceDir: c.serviceDir, listen: "127.0.0.1:1", out: &out, errOut: &out,
			again: []string{"-from", r.file}, interrupt: context.WithCancel}
		err := cli.run(t.Context(), cubeRestoreArgs{from: r.file, addr: r.cubeAddr, yes: true})
		if err == nil {
			t.Fatalf("%s: no error\n%s", name, out.String())
		}
		contains(t, err.Error(), c.want, "run the command as the user the server runs as", "cube restore -from "+r.file, "only where none runs")
		if strings.Index(err.Error(), "-direct") < strings.Index(err.Error(), "run the command as") {
			t.Errorf("%s: -direct before the server's user:\n%v", name, err)
		}
	}
	r.noLine(t)
}
