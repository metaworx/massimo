// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/backup"
	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

const backupsBase = "/api/v1/cubes/KEQ0000100/backups"

// historyOf reads GET …/backups.
func historyOf(t *testing.T, url string) (int, backupList) {
	t.Helper()
	resp, err := http.Get(url + backupsBase)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out backupList
	json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

// reasons lists the backups' reasons, newest first.
func reasons(l backupList) string {
	var out []string
	for _, b := range l.Backups {
		out = append(out, b.Reason)
	}
	return strings.Join(out, ",")
}

// backupLooked returns once the backup loop has looked at rt's Cube, a
// backup it took then included, in a look that began after the windows
// of a change seen by now have ended: backups.auto_max minutes of
// minute, and one more for the loop's tick. A backup due by then is
// taken by then. The loop looks one look after the other, each look
// clearing the touch the test sets: the third touch cleared shows that
// the look which cleared the second is over, and that one began after
// the look which cleared the first, which may have begun before.
func backupLooked(t *testing.T, rt *runtime, autoMax int, minute time.Duration) {
	t.Helper()
	at := time.Now().Add(time.Duration(autoMax+1) * minute)
	testkit.Eventually(t, "the end of the backup windows", func() bool { return !time.Now().Before(at) })
	for i := 0; i < 3; i++ {
		rt.bk.touch()
		testkit.Eventually(t, "a look of the backup loop", func() bool { return !rt.bk.touched.Load() })
	}
}

// The server takes a Cube's first backup at once, none while nothing
// changes, one after a change once it has been quiet for
// backups.auto_min, and one backups.auto_max after the first change
// however long the quiet window.
func TestBackupAutomatic(t *testing.T) {
	r := startServer(t, stored(), withOptions(Options{BackupMinute: 20 * time.Millisecond}))
	ts, st := r.ts, r.st
	ctx := context.Background()
	st.SetSetting(ctx, store.BackupsAutoMinKey, 3)
	st.SetSetting(ctx, store.BackupsAutoMaxKey, 10)
	var l backupList
	testkit.Eventually(t, "the first backup", func() bool {
		_, l = historyOf(t, ts.URL)
		return reasons(l) == "auto"
	})
	first := l.Backups[0]
	backupLooked(t, r.rt, 10, 20*time.Millisecond)
	if _, l = historyOf(t, ts.URL); len(l.Backups) != 1 || l.Changed != nil {
		t.Fatalf("a backup without a change: %s, changed %v", reasons(l), l.Changed)
	}
	if code, _ := do(t, ts, "PUT", "/api/v1/cubes/KEQ0000100/rooms/6", `{"name":"Renamed"}`); code != 200 {
		t.Fatalf("rename: %d", code)
	}
	testkit.Eventually(t, "the backup after the change", func() bool {
		_, l = historyOf(t, ts.URL)
		return reasons(l) == "auto,auto"
	})
	if l.Backups[0].SHA256 == first.SHA256 || l.Changed != nil {
		t.Fatalf("the backup after the change: %+v, changed %v", l.Backups[0], l.Changed)
	}
	// A quiet window of a thousand minutes: backups.auto_max decides.
	st.SetSetting(ctx, store.BackupsAutoMinKey, 1000)
	began := time.Now()
	if code, _ := do(t, ts, "PUT", "/api/v1/cubes/KEQ0000100/rooms/6", `{"name":"Again"}`); code != 200 {
		t.Fatalf("rename: %d", code)
	}
	testkit.Eventually(t, "the change seen", func() bool {
		_, l = historyOf(t, ts.URL)
		return l.Changed != nil && l.Due != nil || len(l.Backups) == 3
	})
	testkit.Eventually(t, "the backup at backups.auto_max", func() bool {
		_, l = historyOf(t, ts.URL)
		return len(l.Backups) == 3
	})
	if took := time.Since(began); took > testkit.Scale(5*time.Second) {
		t.Fatalf("the latest backup came after %v", took)
	}
}

// Deleting the newest backup makes the one before it the reference: the
// configuration differs from it, so changed and due appear.
func TestBackupDeleteNewest(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored(), withOptions(Options{BackupMinute: 20 * time.Millisecond}))
	ts, s, st := r.ts, r.s, r.st
	ctx := context.Background()
	st.SetSetting(ctx, store.BackupsAutoMinKey, 3)
	st.SetSetting(ctx, store.BackupsAutoMaxKey, 10)
	var l backupList
	testkit.Eventually(t, "the first backup", func() bool {
		_, l = historyOf(t, ts.URL)
		return reasons(l) == "auto"
	})
	if code, _ := do(t, ts, "PUT", "/api/v1/cubes/KEQ0000100/rooms/6", `{"name":"Renamed"}`); code != 200 {
		t.Fatalf("rename: %d", code)
	}
	testkit.Eventually(t, "the backup after the change", func() bool {
		_, l = historyOf(t, ts.URL)
		return reasons(l) == "auto,auto" && l.Changed == nil
	})
	// No automatic backup from here on but the one a Cube without any gets.
	st.SetSetting(ctx, store.BackupsAutoMinKey, 1000)
	st.SetSetting(ctx, store.BackupsAutoMaxKey, 1000)
	if code, _ := do(t, ts, "DELETE", backupsBase+"/"+strconv.FormatInt(l.Backups[0].ID, 10), ""); code != 204 {
		t.Fatalf("delete: %d", code)
	}
	// The configuration differs from the backup now newest.
	older, ok, err := st.NewestBackup(ctx, s.cubes["keq0000100"].storeID.Load())
	if err != nil || !ok || older.ID != l.Backups[1].ID {
		t.Fatalf("the newest after the delete: %+v %v %v", older, ok, err)
	}
	body, _, _ := st.BackupBody(ctx, older.CubeID, older.ID)
	f, err := backup.Unmarshal(body, false)
	if err != nil || backup.ConfigHash(f) == backup.ConfigHash(backupOf(t, ts)) {
		t.Fatalf("the configuration is the one of the backup now newest (%v)", err)
	}
	if !testkit.Within(time.Second, func() bool {
		_, l = historyOf(t, ts.URL)
		return l.Changed != nil && l.Due != nil
	}) {
		t.Fatalf("after deleting the newest backup: %s, changed %v, due %v", reasons(l), l.Changed, l.Due)
	}
	if reasons(l) != "auto" {
		t.Fatalf("a backup before backups.auto_min: %s", reasons(l))
	}
}

// Deleting all of a Cube's backups leaves it without one, so it gets one
// at once.
func TestBackupDeleteAll(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored(), withOptions(Options{BackupMinute: 20 * time.Millisecond}))
	ts, st := r.ts, r.st
	ctx := context.Background()
	var l backupList
	testkit.Eventually(t, "the first backup", func() bool {
		_, l = historyOf(t, ts.URL)
		return reasons(l) == "auto"
	})
	first := l.Backups[0].ID
	st.SetSetting(ctx, store.BackupsAutoMinKey, 1000)
	st.SetSetting(ctx, store.BackupsAutoMaxKey, 1000)
	if code, _ := do(t, ts, "DELETE", backupsBase+"/"+strconv.FormatInt(first, 10), ""); code != 204 {
		t.Fatalf("delete: %d", code)
	}
	if !testkit.Within(time.Second, func() bool {
		_, l = historyOf(t, ts.URL)
		return reasons(l) == "auto" && l.Backups[0].ID != first
	}) {
		t.Fatalf("after deleting every backup: %q, changed %v", reasons(l), l.Changed)
	}
}

// With backups.keep_newest 0 a prune can remove a Cube's only backup,
// and the Cube then gets one at once, as after a delete.
func TestBackupPruneNewest(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored(), withOptions(Options{BackupMinute: 20 * time.Millisecond}))
	ts, s, st := r.ts, r.s, r.st
	ctx := context.Background()
	var l backupList
	testkit.Eventually(t, "the first backup", func() bool {
		_, l = historyOf(t, ts.URL)
		return reasons(l) == "auto"
	})
	first := l.Backups[0]
	st.SetSetting(ctx, store.BackupsAutoMinKey, 1000)
	st.SetSetting(ctx, store.BackupsAutoMaxKey, 1000)
	st.SetSetting(ctx, store.BackupsKeepNewestKey, 0)
	st.SetSetting(ctx, store.BackupsKeepDaysAutoKey, 1)
	s.pruneBackups(ctx, st, time.Now().Add(48*time.Hour))
	if _, ok, err := st.StoredBackup(ctx, s.cubes["keq0000100"].storeID.Load(), first.ID); ok || err != nil {
		t.Fatalf("the first backup is not pruned (%v)", err)
	}
	// The prune removes the row, and the next takes a new id all the same
	// (migration 0013), so that an id read before names no other backup.
	if !testkit.Within(time.Second, func() bool {
		_, l = historyOf(t, ts.URL)
		return reasons(l) == "auto" && l.Backups[0].ID > first.ID
	}) {
		t.Fatalf("after pruning the only backup: %q, changed %v", reasons(l), l.Changed)
	}
}

// A backup taken by hand with a note, downloaded as stored and in the
// other format, deleted; a bad request, an unknown id and a Cube without
// a row in the store are refused.
func TestBackupsAPI(t *testing.T) {
	t.Parallel()
	ts := startServer(t, stored()).ts
	if code, l := historyOf(t, ts.URL); code != 200 || l.Backups == nil || len(l.Backups) != 0 {
		t.Fatalf("empty: %d %+v", code, l)
	}
	code, out := do(t, ts, "POST", backupsBase, `{"note":"before the holidays"}`)
	if code != 201 || out["reason"] != "manual" || out["note"] != "before the holidays" || out["format"] != "json" || out["size"].(float64) < 1000 {
		t.Fatalf("take: %d %v", code, out)
	}
	id := strconv.FormatInt(int64(out["id"].(float64)), 10)
	if code, _ := do(t, ts, "POST", backupsBase, ""); code != 201 {
		t.Fatalf("take without a body: %d", code)
	}
	for _, bad := range []string{`{"name":"x"}`, `{"note":"` + strings.Repeat("x", maxBackupNote+1) + `"}`, `[`} {
		if code, _ := do(t, ts, "POST", backupsBase, bad); code != 400 {
			t.Fatalf("take %s: %d", bad, code)
		}
	}
	get := func(path string) (int, string, []byte) {
		t.Helper()
		resp, err := http.Get(ts.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		data, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, resp.Header.Get("Content-Type"), data
	}
	code, ctype, data := get(backupsBase + "/" + id)
	f, err := backup.Unmarshal(data, false)
	if code != 200 || ctype != "application/json" || err != nil || f.Cube.Serial != "KEQ0000100" {
		t.Fatalf("download: %d %s %v", code, ctype, err)
	}
	code, ctype, data = get(backupsBase + "/" + id + "?format=yaml")
	if y, err := backup.Unmarshal(data, true); code != 200 || ctype != "application/yaml" || err != nil || backup.ConfigHash(y) != backup.ConfigHash(f) {
		t.Fatalf("as YAML: %d %s %v", code, ctype, err)
	}
	for path, want := range map[string]int{"/" + id + "?format=xml": 400, "/999": 404, "/abc": 404} {
		if code, _, _ := get(backupsBase + path); code != want {
			t.Fatalf("%s: %d, want %d", path, code, want)
		}
	}
	if code, _ := do(t, ts, "DELETE", backupsBase+"/"+id, ""); code != 204 {
		t.Fatalf("delete: %d", code)
	}
	if code, _ := do(t, ts, "DELETE", backupsBase+"/"+id, ""); code != 404 {
		t.Fatalf("delete again: %d", code)
	}
	if _, l := historyOf(t, ts.URL); reasons(l) != "manual" {
		t.Fatalf("after the delete: %s", reasons(l))
	}

	plain := startServer(t).ts
	if code, _ := historyOf(t, plain.URL); code != http.StatusServiceUnavailable {
		t.Fatalf("a Cube without a row: %d", code)
	}
}

// A restore keeps the Cube's configuration before it and the file it was
// sent; a stored backup is restored by its id, without an upload; after
// a restore the Cube is as the file says, so no automatic backup follows.
func TestRestoreKeepsBackups(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored(), withOptions(Options{BackupMinute: 20 * time.Millisecond}))
	ts, st := r.ts, r.st
	ctx := context.Background()
	st.SetSetting(ctx, store.BackupsAutoMinKey, 2)
	st.SetSetting(ctx, store.BackupsAutoMaxKey, 4)
	var l backupList
	testkit.Eventually(t, "the first backup", func() bool {
		_, l = historyOf(t, ts.URL)
		return reasons(l) == "auto"
	})
	f := withRoomName(backupOf(t, ts), "Restored")
	hash := plan(t, ts, "", f)["plan"].(string)
	if code, out := postBackup(t, ts, restoreBase+"?plan="+hash, "application/json", marshal(t, f)); code != 202 {
		t.Fatalf("restore: %d %v", code, out)
	}
	testkit.Eventually(t, "the restore", func() bool {
		_, run := do(t, ts, "GET", restoreBase, "")
		return run["state"] == "done"
	})
	_, l = historyOf(t, ts.URL)
	if reasons(l) != "upload,before_restore,auto" {
		t.Fatalf("after a restore from a file: %s", reasons(l))
	}
	before := l.Backups[1].ID
	backupLooked(t, r.rt, 4, 20*time.Millisecond)
	if _, l = historyOf(t, ts.URL); len(l.Backups) != 3 {
		t.Fatalf("a backup after a full restore: %s", reasons(l))
	}

	// The stored backup from before the restore, by its id.
	q := "?backup=" + strconv.FormatInt(before, 10)
	code, p := postBackup(t, ts, restoreBase+"/plan"+q, "", nil)
	if code != 200 || p["steps"] == nil {
		t.Fatalf("plan by id: %d %v", code, p)
	}
	if code, out := postBackup(t, ts, restoreBase+q+"&plan="+p["plan"].(string), "", nil); code != 202 {
		t.Fatalf("restore by id: %d %v", code, out)
	}
	testkit.Eventually(t, "the restore by id", func() bool {
		_, run := do(t, ts, "GET", restoreBase, "")
		return run["state"] == "done" && run["plan"] == p["plan"]
	})
	backupLooked(t, r.rt, 4, 20*time.Millisecond)
	if _, l = historyOf(t, ts.URL); reasons(l) != "before_restore,upload,before_restore,auto" {
		t.Fatalf("after a restore by id: %s", reasons(l))
	}
	for _, bad := range []string{"?backup=999", "?backup=x"} {
		if code, _ := postBackup(t, ts, restoreBase+"/plan"+bad, "", nil); code != 404 && code != 400 {
			t.Fatalf("plan%s: %d", bad, code)
		}
	}
}

// A restore reads done only once the file it restored is the backup
// reference: a backup check right after it compares the Cube with the
// file, not with the before_restore backup of the state before it, which
// took an automatic backup of the state just restored (AP RestoreRace).
func TestRestoreDoneAfterItsReference(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored())
	ts, s := r.ts, r.s
	rt := s.cubes["keq0000100"]
	f := withRoomName(backupOf(t, ts), "Restored")
	want := backup.ConfigHash(f)
	hash := plan(t, ts, "", f)["plan"].(string)
	if code, out := postBackup(t, ts, restoreBase+"?plan="+hash, "application/json", marshal(t, f)); code != 202 {
		t.Fatalf("restore: %d %v", code, out)
	}
	// Without HTTP in between, so that a window after done is not missed.
	// Within, not Eventually, so that the failure shows the run: where it
	// failed the wait ends at once, and where it never ended it is shown.
	var run restoreRun
	if !testkit.Within(5*time.Second, func() bool {
		run, _ = rt.restoreStatus()
		return run.State == "done" || run.State == "failed"
	}, testkit.Every(50*time.Microsecond)) || run.State != "done" {
		t.Fatalf("the restore: %+v", run)
	}
	rt.bk.mu.Lock()
	ref := rt.bk.ref
	rt.bk.mu.Unlock()
	if ref != want {
		t.Fatalf("at done, the reference is %q, not the file's %q", ref, want)
	}
}

// The five settings in the API, auto_min never above auto_max.
func TestBackupSettingsAPI(t *testing.T) {
	t.Parallel()
	ts := startServer(t, stored()).ts
	var all map[string]settingView
	getJSON(t, ts, "", "/api/v1/settings", &all)
	for key, def := range map[string]string{store.BackupsAutoMinKey: "60", store.BackupsAutoMaxKey: "120", store.BackupsKeepDaysAutoKey: "90",
		store.BackupsKeepDaysManualKey: "365", store.BackupsKeepNewestKey: "10"} {
		if all[key].Value != def || all[key].Default != def || all[key].Set {
			t.Fatalf("%s: %+v", key, all[key])
		}
	}
	steps := []struct {
		body string
		want int
	}{
		{`{"backups.auto_min": 200}`, 400},
		{`{"backups.auto_min": 30, "backups.auto_max": 40}`, 200},
		{`{"backups.auto_max": 20}`, 400},
		{`{"backups.auto_min": null, "backups.auto_max": null}`, 200},
		{`{"backups.keep_newest": -1}`, 400},
		{`{"backups.keep_days_auto": 0, "backups.keep_newest": 3}`, 200},
	}
	for _, s := range steps {
		if code, out := do(t, ts, "PUT", "/api/v1/settings", s.body); code != s.want {
			t.Fatalf("%s: %d %v", s.body, code, out)
		}
	}
	getJSON(t, ts, "", "/api/v1/settings", &all)
	if all[store.BackupsAutoMinKey].Set || all[store.BackupsKeepNewestKey].Value != "3" || all[store.BackupsKeepDaysAutoKey].Value != "0" {
		t.Fatalf("after the changes: %+v %+v", all[store.BackupsAutoMinKey], all[store.BackupsKeepNewestKey])
	}
}

// The diff of two stored backups is what a restore of the one would send
// to a Cube as the other found it: nothing against itself; a name, a
// setting and a programme against an edited copy; an unknown id or a
// missing against are refused.
func TestBackupDiff(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored())
	ts, s, st := r.ts, r.s, r.st
	code, out := do(t, ts, "POST", backupsBase, "")
	if code != 201 {
		t.Fatalf("take: %d %v", code, out)
	}
	a := int64(out["id"].(float64))
	f := withRoomName(backupWithEco(backupOf(t, ts), 17.5), "Edited")
	for i := range f.Devices {
		if f.Devices[i].RFAddress == 0x0a010d {
			f.Devices[i].Thermostat.WeekProgram[0][0].Temp += 1
		}
	}
	b, err := st.AddBackup(context.Background(), store.Backup{CubeID: s.cubes["keq0000100"].storeID.Load(), Reason: store.ReasonManual, Format: "json"}, marshal(t, f))
	if err != nil {
		t.Fatal(err)
	}
	diff := func(id, against int64) (int, backupDiff) {
		t.Helper()
		var d backupDiff
		code := getJSON(t, ts, "", backupsBase+"/"+strconv.FormatInt(id, 10)+"/diff?against="+strconv.FormatInt(against, 10), &d)
		return code, d
	}
	if code, d := diff(a, a); code != 200 || len(d.Steps) != 0 || d.Steps == nil {
		t.Fatalf("against itself: %d %+v", code, d)
	}
	code, d := diff(b.ID, a)
	if code != 200 {
		t.Fatalf("against the edited copy: %d", code)
	}
	var whats []string
	for _, st := range d.Steps {
		whats = append(whats, st.What)
	}
	joined := strings.Join(whats, "; ")
	// The names in one step without radio; the device's settings and its
	// programme in one with two radio commands.
	if len(d.Steps) != 2 || d.RadioCommands != 2 || !strings.Contains(joined, `"Edited"`) || !strings.Contains(joined, "eco 17.5") || !strings.Contains(joined, "program saturday") {
		t.Fatalf("against the edited copy: %d radio, %s", d.RadioCommands, joined)
	}
	if code, _ := diff(a, b.ID); code != 200 {
		t.Fatalf("the other way: %d", code)
	}
	if code, _ := diff(999, a); code != 404 {
		t.Fatalf("an unknown id: %d", code)
	}
	if code := getJSON(t, ts, "", backupsBase+"/"+strconv.FormatInt(a, 10)+"/diff", &d); code != 400 {
		t.Fatalf("without against: %d", code)
	}
}

// A Cube the store keeps a row of and no runtime serves, here one only
// found, keeps its backups within reach (AP BackupWatch v1.0, D4-B):
// listed without changed or due, downloaded as stored and in the other
// format, compared and deleted, the delete in its row's log; a backup by
// hand and a restore, of a stored backup or of a file, answer 409, and
// the live Cube's download stays 404. A serial without a row is 404.
// GET /api/v1/cubes counts the backups of the served Cube and of the
// found one (D5-A).
func TestBackupsOfACubeNotServed(t *testing.T) {
	t.Parallel()
	// No discovery run leaves this machine, and none runs to take the
	// found Cube out of the list; no automatic backup changes the count.
	opts := Options{BackupMinute: time.Hour, DiscoveryAddr: "127.0.0.1:0", DiscoveryTargets: []string{testkit.ListenPacket(t).LocalAddr().String()}}
	r := startServer(t, stored(), withOptions(opts))
	ts, s, st := r.ts, r.s, r.st
	ctx := context.Background()
	const other = "KEQ0000200"
	base := "/api/v1/cubes/" + other + "/backups"
	s.note(ctx, cubelan.Discovered{Serial: other, IP: net.ParseIP("192.0.2.20"), RFAddress: 0x0a0b0d, Firmware: "1.1.3", Kind: cubelan.KindCube}, time.Now())
	row, ok, err := st.Cube(ctx, other)
	if err != nil || !ok || row.Configured {
		t.Fatalf("the found Cube's row: %+v %v %v", row, ok, err)
	}
	f := backupOf(t, ts)
	f.Cube.Serial = other
	older, err := st.AddBackup(ctx, store.Backup{CubeID: row.ID, Reason: store.ReasonAuto, Format: "json"}, marshal(t, f))
	if err != nil {
		t.Fatal(err)
	}
	yaml, err := withRoomName(f, "Edited").Marshal(true)
	if err != nil {
		t.Fatal(err)
	}
	newer, err := st.AddBackup(ctx, store.Backup{CubeID: row.ID, Reason: store.ReasonManual, Format: "yaml", Note: "the old Cube"}, yaml)
	if err != nil {
		t.Fatal(err)
	}
	if code, out := do(t, ts, "POST", backupsBase, ""); code != 201 {
		t.Fatalf("the served Cube's backup: %d %v", code, out)
	}
	counts := func() map[string]any {
		t.Helper()
		var cubes []map[string]any
		if code := getJSON(t, ts, "", "/api/v1/cubes", &cubes); code != 200 {
			t.Fatalf("GET /api/v1/cubes: %d", code)
		}
		out := map[string]any{}
		for _, c := range cubes {
			out[c["serial"].(string)+" "+strconv.FormatBool(c["configured"].(bool))] = c["backups"]
		}
		return out
	}
	if got := counts(); got["KEQ0000100 true"] != 1.0 || got[other+" false"] != 2.0 {
		t.Fatalf("the counts: %v", got)
	}

	var l backupList
	if code := getJSON(t, ts, "", base, &l); code != 200 || reasons(l) != "manual,auto" || l.Changed != nil || l.Due != nil || l.Backups[0].Note != "the old Cube" {
		t.Fatalf("the list: %d %+v", code, l)
	}
	get := func(path string) (int, string, string, []byte) {
		t.Helper()
		resp, err := http.Get(ts.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		data, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, resp.Header.Get("Content-Type"), resp.Header.Get("Content-Disposition"), data
	}
	id := func(b store.Backup) string { return strconv.FormatInt(b.ID, 10) }
	code, ctype, disp, data := get(base + "/" + id(newer))
	y, err := backup.Unmarshal(data, true)
	if code != 200 || ctype != "application/yaml" || err != nil || y.Cube.Serial != other || !strings.Contains(disp, "massimo-backup-"+other+"-") {
		t.Fatalf("as stored: %d %s %s %v", code, ctype, disp, err)
	}
	code, ctype, _, data = get(base + "/" + id(newer) + "?format=json")
	if j, err := backup.Unmarshal(data, false); code != 200 || ctype != "application/json" || err != nil || backup.ConfigHash(j) != backup.ConfigHash(y) {
		t.Fatalf("as JSON: %d %s %v", code, ctype, err)
	}
	var d backupDiff
	if code := getJSON(t, ts, "", base+"/"+id(newer)+"/diff?against="+id(older), &d); code != 200 || len(d.Steps) != 1 || !strings.Contains(d.Steps[0].What, `"Edited"`) {
		t.Fatalf("the diff: %d %+v", code, d)
	}

	// What needs the Cube served.
	body := marshal(t, f)
	for _, c := range []struct {
		path string
		body []byte
	}{
		{base, nil},
		{"/api/v1/cubes/" + other + "/restore/plan?backup=" + id(older), nil},
		{"/api/v1/cubes/" + other + "/restore/plan", body},
		{"/api/v1/cubes/" + other + "/restore?plan=x&backup=" + id(older), nil},
		{"/api/v1/cubes/" + other + "/restore?plan=x", body},
	} {
		if code, out := postBackup(t, ts, c.path, "application/json", c.body); code != http.StatusConflict || !strings.Contains(out["error"].(string), "not served") ||
			!refusalHas(t, out, "cube_not_served", `{"cube":"`+other+`"}`) {
			t.Errorf("POST %s: %d %v", c.path, code, out)
		}
	}
	if code, _, _, _ := get("/api/v1/cubes/" + other + "/backup"); code != 404 {
		t.Errorf("the live Cube's download: %d", code)
	}
	if code := getJSON(t, ts, "", base+"/999", nil); code != 404 {
		t.Errorf("an unknown id: %d", code)
	}

	if code, _ := do(t, ts, "DELETE", base+"/"+id(newer), ""); code != 204 {
		t.Fatalf("delete: %d", code)
	}
	if code, out := do(t, ts, "DELETE", base+"/"+id(newer), ""); code != 404 || !refusalHas(t, out, "backup_unknown", `{"backup":`+id(newer)+`,"cube":"`+other+`"}`) {
		t.Fatalf("delete again: %d %v", code, out)
	}
	if code := getJSON(t, ts, "", base, &l); code != 200 || reasons(l) != "auto" {
		t.Fatalf("after the delete: %d %s", code, reasons(l))
	}
	if got := counts(); got[other+" false"] != 1.0 {
		t.Fatalf("the count after the delete: %v", got)
	}
	if evs := storekit.Events(t, st, store.EventQuery{CubeID: row.ID, Kind: "backup_deleted", Limit: 10}); len(evs) != 1 {
		t.Fatalf("the delete in the row's log: %d", len(evs))
	}

	// A serial with neither a runtime nor a row.
	for _, c := range [][2]string{{"GET", "/api/v1/cubes/KEQ0000999/backups"}, {"POST", "/api/v1/cubes/KEQ0000999/backups"},
		{"GET", "/api/v1/cubes/KEQ0000999/backups/" + id(older)}, {"DELETE", "/api/v1/cubes/KEQ0000999/backups/" + id(older)},
		{"POST", "/api/v1/cubes/KEQ0000999/restore/plan?backup=" + id(older)}} {
		if code, _ := do(t, ts, c[0], c[1], ""); code != 404 {
			t.Errorf("%s %s: %d", c[0], c[1], code)
		}
	}
}

// GET /api/v1/backups/unserved lists the Cube rows no runtime serves that
// keep a backup, by serial, with the count kept and the newest backup's
// time, from the store alone (AP BackupWatch v1.0, D6-A): a row that
// discovery has not heard in this run, which GET /api/v1/cubes does not
// list, and one with a name; not the served Cube, a row without a
// backup, one whose only backup is a tombstone, nor a removed row. It
// needs the capability backup, and a server without a store lists none.
func TestUnservedBackupsListed(t *testing.T) {
	t.Parallel()
	opts := storeOptions(t, t.TempDir(), "secret")
	opts.BackupMinute = time.Hour // no automatic backup of the served Cube meanwhile
	ts, st := startServer(t, withOptions(opts)).ts, opts.Store
	ctx := context.Background()
	t0 := time.Now().UTC().Truncate(time.Millisecond)
	row := func(c store.Cube) store.Cube {
		t.Helper()
		got, err := st.AddCube(ctx, c)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	add := func(c store.Cube, at time.Time) store.Backup {
		t.Helper()
		b, err := st.AddBackup(ctx, store.Backup{CubeID: c.ID, Reason: store.ReasonManual, Format: "json", TakenAt: at}, []byte(`{"version": 1}`))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	served, _, _ := st.Cube(ctx, "KEQ0000100")
	add(served, t0)
	gone, _, err := st.NoteDiscovered(ctx, store.Discovered{Serial: "KEQ0000200", Address: "192.0.2.20", At: t0.Add(-48 * time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	add(gone, t0.Add(-2*time.Hour))
	add(gone, t0.Add(-time.Hour))
	add(row(store.Cube{Serial: "KEQ0000201", Name: "Old hall"}), t0.Add(-3*time.Hour))
	tomb := row(store.Cube{Serial: "KEQ0000202"})
	if ok, err := st.DeleteBackup(ctx, tomb.ID, add(tomb, t0).ID); !ok || err != nil {
		t.Fatalf("delete: %v %v", ok, err)
	}
	row(store.Cube{Serial: "KEQ0000203"})
	add(row(store.Cube{Serial: "KEQ0000204"}), t0)
	if _, err := st.RemoveCube(ctx, "KEQ0000204", 0); err != nil {
		t.Fatal(err)
	}

	get := func(path, token string, v any) int {
		t.Helper()
		code, body := callAPI(t, ts, "GET", path, token, "")
		if v != nil && code == 200 {
			if err := json.Unmarshal([]byte(body), v); err != nil {
				t.Fatalf("%s: %v %s", path, err, body)
			}
		}
		return code
	}
	var list []unservedView
	if code := get("/api/v1/backups/unserved", "secret", &list); code != 200 || len(list) != 2 {
		t.Fatalf("the list: %d %+v", code, list)
	}
	if c := list[0]; c.Serial != "KEQ0000200" || c.Name != "" || c.Backups != 2 || !c.Newest.Equal(t0.Add(-time.Hour)) {
		t.Errorf("the row not heard: %+v", c)
	}
	if c := list[1]; c.Serial != "KEQ0000201" || c.Name != "Old hall" || c.Backups != 1 || !c.Newest.Equal(t0.Add(-3*time.Hour)) {
		t.Errorf("the row with a name: %+v", c)
	}
	var cubes []map[string]any
	get("/api/v1/cubes", "secret", &cubes)
	for _, c := range cubes {
		if c["serial"] == "KEQ0000200" {
			t.Fatalf("the row not heard in the Cubes' list: %v", c)
		}
	}
	var l backupList
	if code := get("/api/v1/cubes/KEQ0000200/backups", "secret", &l); code != 200 || len(l.Backups) != 2 {
		t.Fatalf("its backups: %d %+v", code, l)
	}

	if code := get("/api/v1/backups/unserved", userToken(t, st, "v", store.RoleViewer), nil); code != 403 {
		t.Errorf("without backup: %d", code)
	}
	if code := get("/api/v1/backups/unserved", userToken(t, st, "o", store.RoleOperator), nil); code != 200 {
		t.Errorf("with backup: %d", code)
	}
	plain := startServer(t).ts
	if code, body := callAPI(t, plain, "GET", "/api/v1/backups/unserved", "", ""); code != 200 || strings.TrimSpace(body) != "[]" {
		t.Errorf("without a store: %d %s", code, body)
	}
}
