// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/backup"
	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

const restoreBase = "/api/v1/cubes/KEQ0000100/restore"

// ecoLine is the 0x11 radiogram that sets 0a010d (room 6 of the fixture)
// to its fixture temperatures with eco 17.0 instead of 16.5.
const ecoLine = "s:AAARAAAACgENBisiPQkHGAM="

// backupOf downloads the Cube's backup through the API.
func backupOf(t *testing.T, ts *httptest.Server) *backup.File {
	t.Helper()
	code, text := callAPI(t, ts, "GET", "/api/v1/cubes/KEQ0000100/backup", "", "")
	if code != 200 {
		t.Fatalf("backup: %d", code)
	}
	f, err := backup.Unmarshal([]byte(text), false)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// backupWithEco sets the eco temperature of 0a010d in the backup.
func backupWithEco(f *backup.File, eco float64) *backup.File {
	for i := range f.Devices {
		if f.Devices[i].RFAddress == 0x0a010d {
			f.Devices[i].Thermostat.EcoTemp = eco
		}
	}
	return f
}

// withRoomName renames room 6 in the backup.
func withRoomName(f *backup.File, name string) *backup.File {
	for i := range f.Rooms {
		if f.Rooms[i].ID == 6 {
			f.Rooms[i].Name = name
		}
	}
	return f
}

// marshal encodes the backup as JSON.
func marshal(t *testing.T, f *backup.File) []byte {
	t.Helper()
	data, err := f.Marshal(false)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// postBackup sends body to path with the content type and decodes the
// JSON answer. It sends through testkit.Request in its raw mode: no
// token, and no content type where contentType is "", which the restore
// route reads (a YAML file is told by it).
func postBackup(t *testing.T, ts *httptest.Server, path, contentType string, body []byte) (int, map[string]any) {
	t.Helper()
	resp, text := testkit.Request(t, ts.URL, "POST", path, "", string(body), backupOptions(contentType)...)
	return resp.StatusCode, answerMap(text)
}

// backupOptions are the options of postBackup and tryPostBackup.
func backupOptions(contentType string) []testkit.RequestOption {
	opts := []testkit.RequestOption{testkit.Raw()}
	if contentType != "" {
		opts = append(opts, testkit.WithHeaders(map[string]string{"Content-Type": contentType}))
	}
	return opts
}

// tryPostBackup is postBackup for a goroutine other than the test's: it
// returns the error where postBackup fails the test.
func tryPostBackup(ts *httptest.Server, path, contentType string, body []byte) reply {
	resp, text, err := testkit.TryRequest(ts.URL, "POST", path, "", string(body), backupOptions(contentType)...)
	if err != nil {
		return reply{err: err}
	}
	return reply{code: resp.StatusCode, out: answerMap(text)}
}

// plan asks for the plan of f and returns it, failing unless it is 200.
func plan(t *testing.T, ts *httptest.Server, query string, f *backup.File) map[string]any {
	t.Helper()
	code, out := postBackup(t, ts, restoreBase+"/plan"+query, "application/json", marshal(t, f))
	if code != 200 {
		t.Fatalf("plan%s: %d %v", query, code, out)
	}
	return out
}

// noReads leaves out the lines that only read: the polls, and the NTP
// reads of the backups the tests take.
var noReads = cubewatch.Except('l', 'f')

func TestRestorePlan(t *testing.T) {
	t.Parallel()
	r := startServer(t)
	fc, ts := r.fc, r.ts
	received := cubewatch.Lines(fc)
	f := backupOf(t, ts)

	// An unchanged backup gives an empty plan with a stable hash.
	p := plan(t, ts, "", f)
	if len(p["steps"].([]any)) != 0 || p["radio_commands"] != 0.0 || p["duty_cost_pct"] != 0.0 || len(p["notes"].([]any)) != 0 || p["plan"] == "" {
		t.Fatalf("plan of an unchanged backup %v", p)
	}
	empty := p["plan"].(string)
	if again := plan(t, ts, "", f); again["plan"] != empty {
		t.Fatalf("hash changed between two plans: %v, %v", empty, again["plan"])
	}
	if b, ok := p["budget"].(map[string]any); !ok || b["free_memory_slots"] != 50.0 {
		t.Fatalf("budget %v", p["budget"])
	}

	// One changed eco temperature is one radio step to the device,
	// after a wakeup of its room.
	backupWithEco(f, 17)
	p = plan(t, ts, "", f)
	steps := p["steps"].([]any)
	if len(steps) != 1 || p["radio_commands"] != 1.0 || p["duty_cost_pct"] != 1.25 {
		t.Fatalf("plan with one change %v", p)
	}
	st := steps[0].(map[string]any)
	what, _ := st["what"].(string)
	if !strings.HasPrefix(what, `0a010d "`) || !strings.Contains(what, "temperatures") || !strings.Contains(what, "eco 17.0") ||
		st["radio"] != true || st["device"] != "0a010d" || st["room"] != 6.0 || st["result"] != nil {
		t.Fatalf("step %v", st)
	}
	changed := p["plan"].(string)
	if changed == empty {
		t.Fatal("hash did not change with the backup")
	}
	if plan(t, ts, "", f)["plan"] != changed {
		t.Fatal("hash of the changed backup not stable")
	}

	// YAML by Content-Type, and by the body alone.
	yml, err := f.Marshal(true)
	if err != nil {
		t.Fatal(err)
	}
	for _, ct := range []string{"application/yaml", "text/yaml; charset=utf-8", ""} {
		if code, out := postBackup(t, ts, restoreBase+"/plan", ct, yml); code != 200 || out["plan"] != changed {
			t.Fatalf("YAML plan with Content-Type %q: %d %v", ct, code, out)
		}
	}

	// Options as the command's flags.
	if p := plan(t, ts, "?skip=settings,clock", f); len(p["steps"].([]any)) != 0 {
		t.Fatalf("skip=settings still plans %v", p["steps"])
	}
	if p := plan(t, ts, "?state&portal=false", f); len(p["steps"].([]any)) != 1 {
		t.Fatalf("state and portal change the plan: %v", p["steps"])
	}
	for _, q := range []string{"?skip=bogus", "?portal=maybe", "?state=2"} {
		if code, _ := postBackup(t, ts, restoreBase+"/plan"+q, "application/json", marshal(t, f)); code != 400 {
			t.Fatalf("plan%s: %d, want 400", q, code)
		}
	}

	// A device that is not paired is a note.
	g := backupOf(t, ts)
	g.Devices = append(g.Devices, backup.Device{RFAddress: 0x123456, Type: cube.DeviceRadiatorThermostat, Serial: "MEQ0000000", Name: "Neu", RoomID: 1})
	if p := plan(t, ts, "", g); len(p["steps"].([]any)) != 0 || len(p["notes"].([]any)) != 1 || !strings.Contains(p["notes"].([]any)[0].(string), "123456") {
		t.Fatalf("plan with an unpaired device %v", p)
	}

	// Refusals: another Cube's backup, no serial, bad files, too large.
	g = backupOf(t, ts)
	g.Cube.Serial = "KEQ0000000"
	if code, out := postBackup(t, ts, restoreBase+"/plan", "application/json", marshal(t, g)); code != 400 || !strings.Contains(out["error"].(string), "KEQ0000000") ||
		!refusalHas(t, out, "restore_backup_other_cube", `{"cube":"KEQ0000100","from":"KEQ0000000"}`) {
		t.Fatalf("other cube's backup: %d %v", code, out)
	}
	g.Cube.Serial = ""
	if code, out := postBackup(t, ts, restoreBase+"/plan", "application/json", marshal(t, g)); code != 400 || !refusalHas(t, out, "restore_backup_no_cube", `{"cube":"KEQ0000100"}`) {
		t.Fatalf("backup without serial: %d %v", code, out)
	}
	// An empty file has its code; a file that does not parse is
	// restore_file_bad, the parser's words its English text and its
	// reason.
	if status, out := postBackup(t, ts, restoreBase+"/plan", "", nil); status != 400 || !refusalHas(t, out, "restore_file_empty", "null") {
		t.Fatalf("empty body: %d %v, want 400 restore_file_empty", status, out)
	}
	for _, body := range []string{`{"version": 99}`, `{"cube": [}`, "not: [a backup", "[1, 2]"} {
		status, out := postBackup(t, ts, restoreBase+"/plan", "", []byte(body))
		reason, _ := strings.CutPrefix(fmt.Sprint(out["error"]), "bad backup file: ")
		if want, _ := json.Marshal(map[string]string{"reason": reason}); status != 400 || reason == "" || !refusalHas(t, out, "restore_file_bad", string(want)) {
			t.Fatalf("body %q: %d %v, want 400 restore_file_bad", body, status, out)
		}
	}
	big := append(marshal(t, f), bytes.Repeat([]byte(" "), maxBackupBytes)...)
	if code, out := postBackup(t, ts, restoreBase+"/plan", "application/json", big); code != 413 || !refusalHas(t, out, "restore_file_too_large", `{"max":1048576}`) {
		t.Fatalf("body of %d bytes: %d %v, want 413", len(big), code, out)
	}
	// Planning writes nothing.
	if got := cubewatch.Strings(received.Since(0, noReads)); len(got) != 0 {
		t.Fatalf("planning sent %v", got)
	}
	if code, out := do(t, ts, "GET", restoreBase, ""); code != 200 || out["state"] != "none" {
		t.Fatalf("status before any restore: %d %v", code, out)
	}
}

func TestRestoreRunSendsThePlan(t *testing.T) {
	t.Parallel()
	r := startServer(t)
	fc, ts, s := r.fc, r.ts, r.s
	rt := s.cubes["keq0000100"]
	f := backupWithEco(backupOf(t, ts), 17)
	hash := plan(t, ts, "", f)["plan"].(string)

	ch := make(chan event, 64)
	rt.subsMu.Lock()
	rt.subs[ch] = &subscriber{gone: make(chan struct{})}
	rt.subsMu.Unlock()
	events := testkit.ChanWatch(t, ch, eventText)
	received := cubewatch.Lines(fc)
	before := received.Mark()
	code, out := postBackup(t, ts, restoreBase+"?plan="+hash, "application/json", marshal(t, f))
	if code != 202 || out["id"] == "" || out["steps"] != 1.0 {
		t.Fatalf("restore: %d %v", code, out)
	}
	id := out["id"].(string)
	var st map[string]any
	testkit.Eventually(t, "the restore", func() bool {
		_, st = do(t, ts, "GET", restoreBase, "")
		return st["state"] == "done"
	})
	// Exactly the wakeup of room 6 and the 0x11 radiogram.
	if got := cubewatch.Strings(received.Since(before, noReads)); len(got) != 2 || got[0] != "z:1e,G,06" || got[1] != ecoLine {
		t.Fatalf("restore sent %v", got)
	}
	// The state has the step with its result.
	steps, _ := st["steps"].([]any)
	if st["id"] != id || st["plan"] != hash || st["sent"] != 1.0 || st["radio_commands"] != 1.0 || st["finished"] == nil || len(steps) != 1 {
		t.Fatalf("state %v", st)
	}
	res, _ := steps[0].(map[string]any)["result"].(map[string]any)
	if res["ok"] != true || res["discarded"] != nil || res["error"] != nil || res["budget"] == nil {
		t.Fatalf("step result %v", res)
	}
	// The stream got the step and the end.
	// restore_started is the system's line, without the run's progress.
	isRun := func(ev event) bool { return ev.Kind == "restore_step" || ev.Kind == "restore_done" }
	var kinds []string
	for c := testkit.Cursor(0); len(kinds) < 2; {
		var ev event
		ev, c = events.Await(t, c, "the restore's step and end on the stream", isRun)
		kinds = append(kinds, ev.Kind)
		if ev.Restore == nil || ev.Restore.ID != id || ev.Restore.Steps != 1 || !ev.Restore.OK {
			t.Fatalf("event %+v", ev)
		}
		switch ev.Kind {
		case "restore_step":
			if ev.Restore.Step != 1 || ev.Device != "0a010d" || !strings.Contains(ev.Restore.What, "eco 17.0") {
				t.Fatalf("step event %+v %+v", ev, ev.Restore)
			}
		case "restore_done":
			if ev.Restore.State != "done" || ev.Restore.Sent != 1 {
				t.Fatalf("done event %+v", ev.Restore)
			}
		}
	}
	if strings.Join(kinds, ",") != "restore_step,restore_done" {
		t.Fatalf("events %v", kinds)
	}
	// And the log remembers them.
	var evs []event
	getJSON(t, ts, "", "/api/v1/cubes/KEQ0000100/log", &evs)
	logged := map[string]bool{}
	for _, e := range evs {
		logged[e.Kind] = true
	}
	if !logged["restore_step"] || !logged["restore_done"] {
		t.Fatalf("log kinds %v", logged)
	}
	rt.subsMu.Lock()
	delete(rt.subs, ch)
	rt.subsMu.Unlock()
}

// A restore the Cube discards fails at its first step: its run, the
// step's result and its restore_done line carry the error with its code.
func TestRestoreFailsWhenTheCubeDiscards(t *testing.T) {
	t.Parallel()
	ts := startServer(t, withFake(func(fc *fakecube.Server) { fc.Discard = true })).ts
	f := backupWithEco(backupOf(t, ts), 17)
	hash := plan(t, ts, "", f)["plan"].(string)
	m := logMark(t, ts)
	if code, out := postBackup(t, ts, restoreBase+"?plan="+hash, "application/json", marshal(t, f)); code != 202 {
		t.Fatalf("restore: %d %v", code, out)
	}
	var st map[string]any
	testkit.Eventually(t, "the restore", func() bool {
		_, st = do(t, ts, "GET", restoreBase, "")
		return st["state"] != "running"
	})
	res, _ := st["steps"].([]any)[0].(map[string]any)["result"].(map[string]any)
	if st["state"] != "failed" || st["sent"] != 0.0 || st["error"] == nil || res["ok"] != false || res["discarded"] != true ||
		st["code"] != "command_discarded" || res["code"] != "command_discarded" {
		t.Fatalf("state %v", st)
	}
	// The run reads failed before its restore_done line is written, by
	// the run and not by the pump: the line is waited for.
	done, _ := logAfter(t, m, "the restore's end", logLine("restore_done", ""))
	if done.Restore == nil || done.Restore.State != "failed" || done.Restore.OK || done.Error == "" || done.Code != "command_discarded" ||
		done.Restore.Code != "command_discarded" {
		t.Fatalf("done event %+v", done)
	}
}

func TestRestoreRefusals(t *testing.T) {
	t.Parallel()
	// The queue pauses half a second between commands, so a restore of
	// two steps runs long enough for a second one to be refused.
	r := startServer(t, withOptions(Options{Queue: engine.Options{Gap: 500 * time.Millisecond}}))
	fc, ts, s := r.fc, r.ts, r.s
	received := cubewatch.Lines(fc)
	rt := s.cubes["keq0000100"]
	f := backupWithEco(backupOf(t, ts), 17)
	hash := plan(t, ts, "", f)["plan"].(string)

	if code, _ := postBackup(t, ts, restoreBase, "application/json", marshal(t, f)); code != 400 {
		t.Fatalf("restore without plan: %d, want 400", code)
	}
	if code, out := postBackup(t, ts, restoreBase+"?plan=0123abcd", "application/json", marshal(t, f)); code != 409 || !refusalHas(t, out, "restore_plan_changed", "null") {
		t.Fatalf("restore with another hash: %d %v", code, out)
	}
	g := backupWithEco(backupOf(t, ts), 17)
	g.Cube.Serial = "KEQ0000000"
	if code, _ := postBackup(t, ts, restoreBase+"?plan="+hash, "application/json", marshal(t, g)); code != 400 {
		t.Fatalf("restore of another cube's backup: %d, want 400", code)
	}
	big := append(marshal(t, f), bytes.Repeat([]byte(" "), maxBackupBytes)...)
	if code, _ := postBackup(t, ts, restoreBase+"?plan="+hash, "application/json", big); code != 413 {
		t.Fatalf("restore with a body of %d bytes: %d, want 413", len(big), code)
	}
	if got := cubewatch.Strings(received.Since(0, noReads)); len(got) != 0 {
		t.Fatalf("refused restores sent %v", got)
	}

	// A second restore while one runs.
	withRoomName(f, "Renamed")
	hash = plan(t, ts, "", f)["plan"].(string)
	before := received.Mark()
	code, out := postBackup(t, ts, restoreBase+"?plan="+hash, "application/json", marshal(t, f))
	if code != 202 || out["steps"] != 2.0 {
		t.Fatalf("restore: %d %v", code, out)
	}
	if code, out := postBackup(t, ts, restoreBase+"?plan="+hash, "application/json", marshal(t, f)); code != 409 || !strings.Contains(out["error"].(string), "running") ||
		!refusalHas(t, out, "restore_running", "null") {
		t.Fatalf("second restore: %d %v", code, out)
	}
	if code, st := do(t, ts, "GET", restoreBase, ""); code != 200 || st["state"] != "running" || st["id"] != out["id"] {
		t.Fatalf("state while running: %d %v", code, st)
	}
	testkit.Eventually(t, "the restore", func() bool {
		_, st := do(t, ts, "GET", restoreBase, "")
		return st["state"] == "done"
	})
	got := cubewatch.Strings(received.Since(before, noReads))
	if len(got) != 3 || !strings.HasPrefix(got[0], "m:00,") || got[1] != "z:1e,G,06" || got[2] != ecoLine {
		t.Fatalf("restore sent %v", got)
	}
	// The names are mirrored into the snapshot, so a plan from the same
	// backup lists only the radio step again: the Cube changes the
	// device's configuration once the device acknowledged.
	if p := plan(t, ts, "", f); len(p["steps"].([]any)) != 1 {
		t.Fatalf("plan after the restore %v", p["steps"])
	}

	// A Cube that is gone.
	fc.Close()
	testkit.Eventually(t, "the disconnect", func() bool { return !rt.client.Connected() }, awayWait)
	if code, out := postBackup(t, ts, restoreBase+"/plan", "application/json", marshal(t, f)); code != 503 || !refusalHas(t, out, "cube_not_connected", "null") {
		t.Fatalf("plan without the cube: %d %v, want 503", code, out)
	}
}

func TestRestoreRefusesHighDutyCycle(t *testing.T) {
	t.Parallel()
	// The greeting's H line reports a duty cycle of 85 %.
	greeting := recorded(t)
	greeting[0].Data = strings.Replace(greeting[0].Data, ",00,32,", ",55,32,", 1)
	r := startServer(t, withGreeting(greeting))
	ts, received := r.ts, r.lines
	f := backupWithEco(backupOf(t, ts), 17)
	p := plan(t, ts, "", f)
	if b := p["budget"].(map[string]any); b["duty_cycle_pct"] != 85.0 {
		t.Fatalf("budget %v", b)
	}
	hash := p["plan"].(string)
	code, out := postBackup(t, ts, restoreBase+"?plan="+hash, "application/json", marshal(t, f))
	if code != 409 || !strings.Contains(out["error"].(string), "85 %") || !refusalHas(t, out, "restore_duty_cycle", `{"duty":85,"max":80}`) {
		t.Fatalf("restore at 85 %%: %d %v", code, out)
	}
	// Without radio commands the budget does not matter.
	g := withRoomName(backupOf(t, ts), "Renamed")
	hash = plan(t, ts, "", g)["plan"].(string)
	if code, out := postBackup(t, ts, restoreBase+"?plan="+hash, "application/json", marshal(t, g)); code != 202 {
		t.Fatalf("names-only restore at 85 %%: %d %v", code, out)
	}
	testkit.Eventually(t, "the restore", func() bool {
		_, st := do(t, ts, "GET", restoreBase, "")
		return st["state"] == "done"
	})
	if got := cubewatch.Strings(received.Since(0, noReads)); len(got) != 1 || !strings.HasPrefix(got[0], "m:00,") {
		t.Fatalf("restore sent %v", got)
	}
}

// A restore writes the Cube's whole structure, so it holds the structure
// lock as a rename, move or removal does, from its plan to its end: a
// structure change while it runs waits for it, and is refused once its
// wait is over.
func TestRestoreHoldsTheStructureLockWhileItRuns(t *testing.T) {
	t.Parallel()
	// The greeting reports few free memory slots, so that the restore's
	// radio step begins a hold of the queue, which the test holds.
	r := startServer(t, withFake(func(fc *fakecube.Server) { fc.SetFreeSlots(2) }),
		withOptions(Options{Queue: engine.Options{SlotWait: time.Millisecond}}))
	ts, rt := r.ts, r.rt
	f := backupWithEco(backupOf(t, ts), 17)
	hash := plan(t, ts, "", f)["plan"].(string)

	release := r.holdQueue()
	defer release()
	if code, out := postBackup(t, ts, restoreBase+"?plan="+hash, "application/json", marshal(t, f)); code != 202 {
		t.Fatalf("restore: %d %v", code, out)
	}
	r.queueHeld()
	if _, st := do(t, ts, "GET", restoreBase, ""); st["state"] != "running" {
		t.Fatalf("state while held: %v", st)
	}
	// A change's wait ends with the restore still running: refused.
	ctx, cancel := context.WithTimeout(context.Background(), testkit.Scale(100*time.Millisecond))
	_, err := rt.lockStructure(ctx)
	cancel()
	var he *httpError
	if !errors.As(err, &he) || he.status != http.StatusServiceUnavailable || he.code != codeStructureBusy {
		t.Fatalf("structure lock while the restore runs: %v", err)
	}
	// A rename asked for meanwhile waits for the restore's end.
	renamed := make(chan reply, 1)
	go func() {
		renamed <- tryDo(ts, "PUT", "/api/v1/cubes/KEQ0000100/rooms/6", `{"name":"Renamed"}`)
	}()
	release()
	testkit.Eventually(t, "the rename's answer", func() bool { return len(renamed) == 1 }, testkit.For(30*time.Second))
	if a := <-renamed; a.err != nil {
		t.Fatal(a.err)
	} else if a.code != 200 {
		t.Fatalf("rename after the restore: %d %v", a.code, a.out)
	}
	// The rename could only write once the run gave the lock back.
	if _, st := do(t, ts, "GET", restoreBase, ""); st["state"] != "done" {
		t.Fatalf("state when the rename passed: %v", st)
	}
	unlock, err := rt.lockStructure(context.Background())
	if err != nil {
		t.Fatalf("structure lock after the restore: %v", err)
	}
	unlock()
}

// A restore started while another change holds the structure lock waits
// for it and, its wait over, is refused as the other structure changes
// are (503 structure_change_running); one that another restore started
// while it waited is refused as running (409 restore_running).
func TestRestoreWaitsForTheStructureLock(t *testing.T) {
	t.Parallel()
	r := startServer(t, withLog(nil))
	ts, rt := r.ts, r.rt
	f := backupWithEco(backupOf(t, ts), 17)
	hash := plan(t, ts, "", f)["plan"].(string)

	unlock, err := rt.lockStructure(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // the wait is over at once
	req := httptest.NewRequest("POST", restoreBase+"?plan="+hash, bytes.NewReader(marshal(t, f))).WithContext(ctx)
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = "127.0.0.1:1234" // a local client, as the test server's
	rec := httptest.NewRecorder()
	ts.Config.Handler.ServeHTTP(rec, req)
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("restore under a held lock: %v %s", err, rec.Body)
	}
	if rec.Code != http.StatusServiceUnavailable || !refusalHas(t, body, "structure_change_running", "null") {
		t.Fatalf("restore under a held lock: %d %s", rec.Code, rec.Body)
	}
	if _, ok := rt.restoreStatus(); ok {
		t.Fatal("a restore ran under a held structure lock")
	}

	// The lock is held as by a restore in its plan; a second restore
	// waits, and that one's start makes the second a running restore's.
	from := r.log.Mark()
	answered := make(chan reply, 1)
	sentBody := marshal(t, f)
	go func() {
		answered <- tryPostBackup(ts, restoreBase+"?plan="+hash, "application/json", sentBody)
	}()
	r.log.Await(t, from, "the restore's wait for the lock", testkit.Msg("restore waits for the structure lock"))
	first := &restoreRun{ID: "0123456789abcdef", State: "running"}
	if !rt.startRestore(first) {
		t.Fatal("a restore runs")
	}
	testkit.Eventually(t, "the second restore's answer", func() bool { return len(answered) == 1 }, testkit.For(30*time.Second))
	if a := <-answered; a.err != nil {
		t.Fatal(a.err)
	} else if a.code != http.StatusConflict || !refusalHas(t, a.out, "restore_running", "null") {
		t.Fatalf("restore while another started: %d %v", a.code, a.out)
	}
	rt.restoreMu.Lock()
	first.State = "done"
	rt.restoreMu.Unlock()
	unlock()

	// With the lock free, the restore runs, and gives the lock back.
	if code, out := postBackup(t, ts, restoreBase+"?plan="+hash, "application/json", marshal(t, f)); code != 202 {
		t.Fatalf("restore: %d %v", code, out)
	}
	testkit.Eventually(t, "the restore", func() bool {
		_, st := do(t, ts, "GET", restoreBase, "")
		return st["state"] == "done"
	})
	testkit.Eventually(t, "the structure lock free after the restore", func() bool {
		ctx, cancel := context.WithTimeout(context.Background(), testkit.Scale(100*time.Millisecond))
		defer cancel()
		unlock, err := rt.lockStructure(ctx)
		if err != nil {
			return false
		}
		unlock()
		return true
	})
}

// A restore reads its body before it takes the structure lock, so that a
// slow upload does not hold up the Cube's other structure changes.
func TestRestoreReadsItsBodyBeforeTheLock(t *testing.T) {
	t.Parallel()
	r := startServer(t)
	ts, rt := r.ts, r.rt
	f := backupWithEco(backupOf(t, ts), 17)
	hash := plan(t, ts, "", f)["plan"].(string)
	data := marshal(t, f)

	pr, pw := io.Pipe()
	req := httptest.NewRequest("POST", restoreBase+"?plan="+hash, pr)
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = "127.0.0.1:1234" // a local client, as the test server's
	rec := httptest.NewRecorder()
	served := make(chan struct{})
	go func() {
		defer close(served)
		ts.Config.Handler.ServeHTTP(rec, req)
	}()
	// The handler has read the first byte: the upload is under way.
	if _, err := pw.Write(data[:1]); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), testkit.LiveReplyTimeout())
	unlock, err := rt.lockStructure(ctx)
	cancel()
	if err != nil {
		pw.CloseWithError(err)
		<-served
		t.Fatalf("structure lock during the restore's upload: %v", err)
	}
	unlock()
	if _, err := pw.Write(data[1:]); err != nil {
		t.Fatal(err)
	}
	pw.Close()
	<-served
	if rec.Code != http.StatusAccepted {
		t.Fatalf("restore: %d %s", rec.Code, rec.Body)
	}
	testkit.Eventually(t, "the restore", func() bool {
		_, st := do(t, ts, "GET", restoreBase, "")
		return st["state"] == "done"
	})
}
