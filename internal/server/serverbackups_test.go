// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
	_ "time/tzdata" // Europe/Zurich for the change of summer time, on every system

	"golang.org/x/crypto/ssh"

	"go.metaworx.ch/massimo/internal/notify"
	"go.metaworx.ch/massimo/internal/serverbackup"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// The schedule's runs in the box's time: the daily time, across both
// changes of summer time.
func TestServerBackupSlots(t *testing.T) {
	t.Parallel()
	zurich, err := time.LoadLocation("Europe/Zurich")
	if err != nil {
		t.Fatal(err)
	}
	at := func(s string) time.Time {
		v, err := time.ParseInLocation("2006-01-02 15:04", s, zurich)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	for _, c := range []struct {
		now, want string
		gap       time.Duration
	}{
		{"2026-11-27 01:00", "2026-11-27 03:30", 0},
		{"2026-11-27 03:30", "2026-11-28 03:30", 24 * time.Hour},
		{"2026-03-28 03:30", "2026-03-29 03:30", 23 * time.Hour}, // summer time: a night of 23 hours
		{"2026-10-24 03:30", "2026-10-25 03:30", 25 * time.Hour}, // and back: of 25
	} {
		got := slotAfter(at(c.now), 3, 30, zurich)
		if !got.Equal(at(c.want)) {
			t.Errorf("after %s: %s, want %s", c.now, got, c.want)
		}
		if c.gap != 0 && got.Sub(at(c.now)) != c.gap {
			t.Errorf("after %s: %s later, want %s", c.now, got.Sub(at(c.now)), c.gap)
		}
	}
	// 02:30 does not exist on the night summer time begins: it is 03:30.
	if got := slotAfter(at("2026-03-29 00:00"), 2, 30, zurich); got.Hour() != 3 || got.Minute() != 30 || got.Day() != 29 {
		t.Errorf("02:30 on the change: %s", got)
	}
	if got := slotBefore(at("2026-11-27 03:00"), 3, 30, zurich); !got.Equal(at("2026-11-26 03:30")) {
		t.Errorf("before 03:00: %s", got)
	}
	for _, bad := range []string{"3:30", "24:00", "03:60", "0330", "x"} {
		if _, _, err := parseClock(bad); err == nil {
			t.Errorf("%q taken", bad)
		}
	}
}

// sbRig is a server with a store, a key of the server's backups and the
// schedule's clock the test moves, in UTC.
type sbRig struct {
	*rig
	clock *testkit.Clock
	st    *store.Store
}

// startSB starts a server for the server's backups at at, with a
// classic key; the key's identity is returned.
func startSB(t *testing.T, at time.Time) (*sbRig, []byte) {
	t.Helper()
	return startSBWith(t, at, nil)
}

// startSBWith is startSB with its options changed by change, where given.
func startSBWith(t *testing.T, at time.Time, change func(*Options)) (*sbRig, []byte) {
	t.Helper()
	clock := testkit.NewClock(at)
	o := storeOptions(t, t.TempDir(), "secret")
	o.serverBackupClock, o.serverBackupZone = kitClock{clock}, time.UTC
	if change != nil {
		change(&o)
	}
	st := o.Store
	k, err := serverbackup.GenerateKey(serverbackup.KindX25519)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddServerBackupKey(t.Context(), store.ServerBackupKey{Label: "laptop", Recipient: k.Recipient.Line, Fingerprint: k.Recipient.Fingerprint, Kind: string(k.Recipient.Kind)}, "", 0); err != nil {
		t.Fatal(err)
	}
	return &sbRig{rig: startServer(t, withOptions(o)), clock: clock, st: st}, k.File(at)
}

// backups lists the catalogue.
func (r *sbRig) backups(t *testing.T) []store.ServerBackup {
	t.Helper()
	bs, err := r.st.ServerBackups(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return bs
}

// lines are the server's server_backup lines, newest first, those of a
// call that returned among them (storekit.Events).
func (r *sbRig) lines(t *testing.T) []store.Event {
	t.Helper()
	return storekit.Events(t, r.st, store.EventQuery{Server: true, Kind: "server_backup", Limit: 100})
}

// A backup taken just after a change holds the change's line of the log,
// which the store's writer had not yet written.
func TestServerBackupHoldsTheLastChange(t *testing.T) {
	t.Parallel()
	r, keyFile := startSB(t, time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC))
	if code, text := callAPI(t, r.ts, "PUT", "/api/v1/settings", "secret", `{"log.keep_days": 12}`); code != 200 {
		t.Fatalf("the change: %d %s", code, text)
	}
	if code, text := callAPI(t, r.ts, "POST", "/api/v1/server-backups", "secret", ""); code != 201 {
		t.Fatalf("a backup: %d %s", code, text)
	}
	f, size, _, err := r.s.catalogue().OpenCopy(t.Context(), r.backups(t)[0].UUID)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	ids, err := serverbackup.ParseIdentities(keyFile)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "opened")
	if _, err := serverbackup.Open(f, size, ids, dir); err != nil {
		t.Fatal(err)
	}
	held, err := store.OpenReadOnly(dir, store.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()
	if evs := storekit.Events(t, held, store.EventQuery{Server: true, Kind: "change", Limit: 10}); len(evs) != 1 || !strings.Contains(string(evs[0].Data), "log.keep_days") {
		t.Fatalf("the change's lines in the backup: %+v", evs)
	}
}

// Without the catch-up (serve -backup-catch-up=false, the UI tests'
// servers) a run the schedule missed is not made up: nothing five
// minutes after the start, the daily time's run as ever.
func TestServerBackupNoCatchUp(t *testing.T) {
	t.Parallel()
	r, _ := startSBWith(t, time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC), func(o *Options) { o.ServerBackupNoCatchUp = true })
	armed := func() int64 { return r.s.sb.armed.Load() }
	testkit.Eventually(t, "the loop's first timer", func() bool { return armed() > 0 }, jobWait)
	r.clock.Add(6 * time.Minute)
	r.wake(t)
	if bs := r.backups(t); len(bs) != 0 {
		t.Fatalf("a missed run made up: %+v", bs)
	}
	n := armed()
	r.clock.Add(time.Date(2026, 11, 28, 3, 30, 0, 0, time.UTC).Sub(r.clock.Now()))
	testkit.Eventually(t, "the 03:30 run", func() bool { return armed() > n }, jobWait)
	if bs := r.backups(t); len(bs) != 1 || bs[0].Trigger != "scheduled" {
		t.Fatalf("the 03:30 run: %+v", bs)
	}
}

// A run the schedule missed is made five minutes after the start; then
// the daily time, not before; a copy that fails is retried after 5 min,
// 30 min and 2 h, then a warning that is an alert until a retry by hand
// succeeds.
func TestServerBackupSchedule(t *testing.T) {
	t.Parallel()
	start := time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC)
	r, _ := startSB(t, start)
	// The clock moves only while the loop waits on its timer: after each
	// step that wakes it, the test waits for its next timer.
	armed := func() int64 { return r.s.sb.armed.Load() }
	rearmed := func(what string, n int64) {
		t.Helper()
		testkit.Eventually(t, what, func() bool { return armed() > n }, jobWait)
	}
	rearmed("the loop's first timer", 0)
	r.clock.Add(4 * time.Minute)
	r.wake(t)
	if bs := r.backups(t); len(bs) != 0 {
		t.Fatalf("made before the five minutes: %+v", bs)
	}
	n := armed()
	r.clock.Add(time.Minute)
	rearmed("the missed run", n)
	first := r.backups(t)
	if len(first) != 1 || first[0].Trigger != "scheduled" || len(first[0].Copies) != 1 || first[0].Copies[0].State != store.CopyThere {
		t.Fatalf("the missed run %+v", first)
	}

	// A target whose directory is a file: its copy fails.
	blocked := filepath.Join(r.st.Dir(), "blocked")
	os.WriteFile(blocked, []byte("x"), 0o600)
	n = armed()
	if code, text := callAPI(t, r.ts, "POST", "/api/v1/server-backup-targets", "secret", `{"name":"nas","kind":"local","config":{"path":"blocked"},"retention":{"last":5}}`); code != 201 {
		t.Fatalf("add a target: %d %s", code, text)
	}
	rearmed("the wake of a target added", n)
	// 03:30 the next day, not before.
	r.clock.Add(time.Date(2026, 11, 28, 3, 29, 0, 0, time.UTC).Sub(r.clock.Now()))
	r.wake(t)
	if bs := r.backups(t); len(bs) != 1 {
		t.Fatalf("made before 03:30: %d", len(bs))
	}
	n = armed()
	r.clock.Add(time.Minute)
	rearmed("the 03:30 run", n)
	if bs := r.backups(t); len(bs) != 2 || !bs[0].Time.Equal(time.Date(2026, 11, 28, 3, 30, 0, 0, time.UTC)) {
		t.Fatalf("the 03:30 run: %+v", bs)
	}
	failedCopy := func() store.ServerBackupCopy {
		for _, c := range r.backups(t)[0].Copies {
			if c.State != store.CopyThere {
				return c
			}
		}
		return store.ServerBackupCopy{}
	}
	if c := failedCopy(); c.Tries != 1 {
		t.Fatalf("the failed copy %+v", c)
	}
	for i, wait := range serverbackup.RetryDelays {
		n := armed()
		r.clock.Add(wait)
		rearmed("a retry", n)
		if c := failedCopy(); c.Tries != i+2 {
			t.Fatalf("retry %d: %+v", i+1, c)
		}
	}
	if c := failedCopy(); !c.NextTry.IsZero() {
		t.Fatalf("after the third retry, another: %+v", c)
	}
	testkit.Eventually(t, "the warning", func() bool {
		evs := r.lines(t)
		return len(evs) > 0 && evs[0].Level == 4
	})
	var alerts struct {
		Alerts []struct {
			Kind string `json:"kind"`
		} `json:"alerts"`
	}
	hasAlert := func() bool {
		getJSON(t, r.ts, "secret", "/api/v1/log/alerts", &alerts)
		for _, a := range alerts.Alerts {
			if a.Kind == "server_backup" {
				return true
			}
		}
		return false
	}
	testkit.Eventually(t, "the alert", hasAlert)

	// A retry by hand of a holder of backup.retry, the manager, once the
	// target is fixed: the copy is there, and the alert settles.
	os.Remove(blocked)
	manager := userToken(t, r.st, "anna", store.RoleManager)
	if code, text := callAPI(t, r.ts, "POST", "/api/v1/server-backups/"+r.backups(t)[0].UUID+"/retry", manager, ""); code != 200 {
		t.Fatalf("retry: %d %s", code, text)
	}
	if c := failedCopy(); c.TargetUUID != "" {
		t.Fatalf("still failed: %+v", c)
	}
	testkit.Eventually(t, "the alert settled", func() bool { return !hasAlert() })
	if code, _ := callAPI(t, r.ts, "POST", "/api/v1/server-backups/"+r.backups(t)[0].UUID+"/retry", manager, ""); code != 409 {
		t.Fatalf("a retry of nothing failed: %d", code)
	}
}

// Only a holder of backup.retry, or of backup.server which includes it,
// is told of a failure, and only beside notifications, which every
// notification needs (AP IntegrationLeftovers, D9-A): a role with
// backup.retry and without notifications is told nothing.
func TestServerBackupNotifyNeeds(t *testing.T) {
	t.Parallel()
	r, _ := startSB(t, time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC))
	ctx := t.Context()
	r.st.AddRole(ctx, store.Role{Key: "backer", Capabilities: []string{"read", "notifications", "backup.server"}}, 0)
	r.st.AddRole(ctx, store.Role{Key: "retrier", Capabilities: []string{"read", "backup.retry"}}, 0)
	for name, c := range map[string]struct {
		role string
		want bool
	}{"o": {store.RoleOwner, true}, "m": {store.RoleManager, true}, "b": {"backer", true}, "p": {store.RoleOperator, false}, "r": {"retrier", false}} {
		u, err := r.st.AddUser(ctx, store.User{Name: name, Role: c.role}, "", 0)
		if err != nil {
			t.Fatal(err)
		}
		if got := r.s.notifiable(ctx, u.ID, notify.KindServerBackupFailed); got != c.want {
			t.Errorf("%s: %v", c.role, got)
		}
	}
}

// Each route of the server's backups: who passes and who is refused.
func TestServerBackupRoutesRights(t *testing.T) {
	t.Parallel()
	r, _ := startSB(t, time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC))
	ctx := t.Context()
	r.st.AddRole(ctx, store.Role{Key: "backer", Capabilities: []string{"read", "backup.server"}}, 0)
	r.st.AddRole(ctx, store.Role{Key: "retrier", Capabilities: []string{"read", "backup.retry"}}, 0)
	tokens := map[string]string{
		"owner": "secret", "backer": userToken(t, r.st, "b", "backer"), "retrier": userToken(t, r.st, "r", "retrier"),
		"manager": userToken(t, r.st, "m", store.RoleManager), "integration": userToken(t, r.st, "i", store.RoleIntegration),
	}
	passes := map[string]map[string]bool{
		"backup.retry":  {"owner": true, "backer": true, "retrier": true, "manager": true},
		"backup.server": {"owner": true, "backer": true},
		capOwner:        {"owner": true},
	}
	n := 0
	for _, rt := range registeredRoutes(t) {
		if !strings.Contains(rt.path, "/server-backup") {
			continue
		}
		n++
		for who, tok := range tokens {
			code, text := callAPI(t, r.ts, rt.method, strings.NewReplacer("{id}", "nope", "{uuid}", "nope", "{target}", "nope").Replace(rt.path), tok, "")
			refused := code == 403
			if want := passes[rt.capability][who]; want == refused {
				t.Errorf("%s %s (%s) for %s: %d %s", rt.method, rt.path, rt.capability, who, code, text)
			}
		}
	}
	if n != 26 {
		t.Fatalf("%d routes", n)
	}
}

// A key named anew (PUT …/server-backup-keys/{uuid}, AP ServerBackup,
// Block 14), by the owner alone, its label trimmed, then to none: each an
// audit row and a change line with the label from and to. An ssh-ed25519
// line pasted without a label is named by its comment, a fingerprint and
// an escape in it left out; one with a label keeps that; one whose
// comment is a fingerprint alone, or that has none, has no label. Emoji
// joined by the zero-width joiner are a label, a bidirectional override
// is refused, and a backup made afterwards takes every label kept.
func TestServerBackupKeyLabel(t *testing.T) {
	t.Parallel()
	r, _ := startSB(t, time.Date(2026, 11, 29, 10, 0, 0, 0, time.UTC))
	ctx := t.Context()
	keys, err := r.st.ServerBackupKeys(ctx)
	if err != nil || len(keys) != 1 || keys[0].Label != "laptop" {
		t.Fatalf("the key %+v %v", keys, err)
	}
	uuid := keys[0].UUID
	path := "/api/v1/server-backup-keys/" + uuid
	manager := userToken(t, r.st, "m", store.RoleManager)
	if code, text := callAPI(t, r.ts, "PUT", path, manager, `{"label":"desk"}`); code != 403 {
		t.Fatalf("a manager names a key: %d %s", code, text)
	}
	put := func(body, want string) {
		t.Helper()
		var got struct {
			Key keyView `json:"key"`
		}
		code, text := callAPI(t, r.ts, "PUT", path, "secret", body)
		if json.Unmarshal([]byte(text), &got); code != 200 || got.Key.Label != want || got.Key.UUID != uuid {
			t.Fatalf("PUT %s: %d %s, want the label %q", body, code, text, want)
		}
	}
	put(`{"label":"  desk  "}`, "desk")
	put(`{"label":""}`, "")
	if keys, _ := r.st.ServerBackupKeys(ctx); keys[0].Label != "" {
		t.Fatalf("stored %+v", keys[0])
	}
	rows, _ := r.st.AuditList(ctx, time.Time{}, 100, "")
	var results []string
	for _, a := range rows {
		if a.Action == "serverbackup.key_update" && a.Target == "serverbackup-key:"+uuid {
			results = append(results, a.Result)
		}
	}
	if slices.Sort(results); fmt.Sprint(results) != "[ok ok refused]" {
		t.Errorf("the audit rows: %v", results)
	}
	var changes []string
	for _, sum := range changeSummaries(t, r.rig, "serverbackup.key_update", "serverbackup-key:"+uuid) {
		c, _ := sum["changes"].(map[string]any)
		l, _ := c["label"].(map[string]any)
		changes = append(changes, fmt.Sprintf("%v→%v", l["from"], l["to"]))
	}
	if fmt.Sprint(changes) != "[laptop→desk desk→]" {
		t.Errorf("the change lines: %v", changes)
	}
	// built from their numbers, so that no line of the file holds an invisible character
	label := func(s string) string {
		b, _ := json.Marshal(map[string]string{"label": s})
		return string(b)
	}
	coder := string(rune(0x1f469)) + string(rune(0x200d)) + string(rune(0x1f4bb)) // a woman and a laptop, joined
	put(label(coder+" Laptop"), coder+" Laptop")
	long := `{"label":"` + strings.Repeat("ä", serverbackup.MaxLabel+1) + `"}`
	for _, c := range []sbRefusal{
		{"a label with a bidirectional override", "PUT", path, label("a" + string(rune(0x202e)) + "b"), 400, "server_backup_key_label_bad", `{"max":100}`},
		{"a label too long", "PUT", path, long, 400, "server_backup_key_label_bad", `{"max":100}`},
		{"a label with a control character", "PUT", path, `{"label":"a\u0007b"}`, 400, "server_backup_key_label_bad", `{"max":100}`},
		{"a change without a label", "PUT", path, `{}`, 400, "server_backup_key_label_bad", `{"max":100}`},
		{"a label of a key that is none", "PUT", "/api/v1/server-backup-keys/nope", `{"label":"x"}`, 404, "server_backup_key_not_found", "null"},
		{"a key added with a label too long", "POST", "/api/v1/server-backup-keys", long, 400, "server_backup_key_label_bad", `{"max":100}`},
	} {
		code, text := callAPI(t, r.ts, c.method, c.path, "secret", c.body)
		c.check(t, code, text)
	}

	// built here, so that no line of the file holds what reads as a MAC
	md5 := strings.TrimSuffix(strings.Repeat("d6:", 16), ":")
	for _, c := range []struct{ what, label, comment, want string }{
		{"a comment with an MD5 fingerprint", "", md5 + " anna@laptop", "anna@laptop"},
		{"a comment with an escape", "", "anna" + string(rune(0x1b)) + "[2J", "anna[2J"},
		{"a comment and a label", "mine", "anna@laptop", "mine"},
		{"a comment that is a fingerprint", "", "SHA256:", ""},
		{"no comment", "", "", ""},
	} {
		pub, _, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		spk, _ := ssh.NewPublicKey(pub)
		line := strings.TrimSpace(string(ssh.MarshalAuthorizedKey(spk)))
		if c.comment == "SHA256:" {
			c.comment = ssh.FingerprintSHA256(spk)
		}
		body, _ := json.Marshal(map[string]string{"label": c.label, "recipient": strings.TrimSpace(line + " " + c.comment)})
		var got struct {
			Key keyView `json:"key"`
		}
		code, text := callAPI(t, r.ts, "POST", "/api/v1/server-backup-keys", "secret", string(body))
		if json.Unmarshal([]byte(text), &got); code != 201 || got.Key.Label != c.want || got.Key.Recipient != line {
			t.Errorf("%s: %d %s, want the label %q", c.what, code, text, c.want)
		}
	}
	// every label kept goes into a backup's manifest: Write takes them all
	if code, text := callAPI(t, r.ts, "POST", "/api/v1/server-backups", "secret", ""); code != 201 {
		t.Fatalf("a backup for the keys so named: %d %s", code, text)
	}
}

// The keys: one made and confirmed by its last six characters, a mix of
// kinds refused with why, a secret key refused, the identity in no audit
// row; then backups made, copied, pinned, checked, downloaded, uploaded
// and found by a target's scan.
func TestServerBackupAPI(t *testing.T) {
	t.Parallel()
	r, _ := startSB(t, time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC))
	ctx := t.Context()
	keys, _ := r.st.ServerBackupKeys(ctx)
	r.st.DeleteServerBackupKey(ctx, keys[0].UUID)
	post := func(path, body string, want int) map[string]any {
		t.Helper()
		code, text := callAPI(t, r.ts, "POST", path, "secret", body)
		if code != want {
			t.Fatalf("POST %s %s: %d %s, want %d", path, body, code, text, want)
		}
		var v map[string]any
		json.Unmarshal([]byte(text), &v)
		return v
	}
	post("/api/v1/server-backups", "", 409) // no key
	made := post("/api/v1/server-backup-keys", `{"label":"safe","make":"classic"}`, 201)
	identity, _ := made["identity"].(string)
	key, _ := made["key"].(map[string]any)
	if !strings.HasPrefix(identity, "AGE-SECRET-KEY-1") || !strings.Contains(made["key_file"].(string), identity) || key["pending"] != true {
		t.Fatalf("made %v", made)
	}
	uuid := key["uuid"].(string)
	post("/api/v1/server-backups", "", 409) // pending: no key yet
	post("/api/v1/server-backup-keys/"+uuid+"/confirm", `{"last_six":"AAAAAA"}`, 422)
	post("/api/v1/server-backup-keys/"+uuid+"/confirm", `{"last_six":"`+strings.ToLower(identity[len(identity)-6:])+`"}`, 200)
	pq, _ := serverbackup.GenerateKey(serverbackup.KindPostQuantum)
	if v := post("/api/v1/server-backup-keys", `{"label":"pq","recipient":"`+pq.Recipient.Line+`"}`, 409); v["code"] != "server_backup_key_mixed_kinds" {
		t.Fatalf("a mix: %v", v)
	}
	post("/api/v1/server-backup-keys", `{"recipient":"`+identity+`"}`, 400)
	rows, _ := r.st.AuditList(ctx, time.Time{}, 100, "")
	for _, a := range rows {
		if strings.Contains(string(a.Detail), identity) || strings.Contains(string(a.Detail), identity[len(identity)-6:]) {
			t.Fatalf("an audit row holds the key: %s %s", a.Action, a.Detail)
		}
	}

	// A backup now, to the local target made for it, labelled.
	b1 := post("/api/v1/server-backups", `{"label":"before the move"}`, 201)["backup"].(map[string]any)
	if b1["label"] != "before the move" || b1["trigger"] != "manual" || b1["by"] != store.BootstrapUser || b1["this_box"] != true {
		t.Fatalf("made %v", b1)
	}
	id1 := b1["uuid"].(string)
	var kinds []kindView
	if getJSON(t, r.ts, "secret", "/api/v1/server-backup-targets/kinds", &kinds); len(kinds) == 0 || kinds[0].Name != "local" || kinds[0].Fields[0].Type != "path" {
		t.Fatalf("kinds %+v", kinds)
	}

	// A second target; the next backup goes there alone.
	second := post("/api/v1/server-backup-targets", `{"name":"Second","kind":"local","config":{"path":"second"},"takes":"daily","retention":{"last":2}}`, 201)
	sid := second["target"].(map[string]any)["uuid"].(string)
	post("/api/v1/server-backup-targets", `{"name":"second","kind":"local"}`, 409)
	post("/api/v1/server-backup-targets", `{"name":"x","kind":"tape"}`, 400)
	post("/api/v1/server-backup-targets", `{"name":"x","kind":"local","secret":"no"}`, 400)
	if v := post("/api/v1/server-backup-targets/"+sid+"/test", "", 200); v["ok"] != true {
		t.Fatalf("test %v", v)
	}
	b2 := post("/api/v1/server-backups", `{"target":"second"}`, 201)["backup"].(map[string]any)
	if cs := b2["copies"].([]any); len(cs) != 1 || cs[0].(map[string]any)["target"] != sid {
		t.Fatalf("to second alone: %v", cs)
	}
	if code, text := callAPI(t, r.ts, "PUT", "/api/v1/server-backup-targets/"+sid, "secret", `{"takes":"weekly"}`); code != 200 || !strings.Contains(text, `"takes": "weekly"`) {
		t.Fatalf("put %d %s", code, text)
	}

	// Pinned and unpinned; checked; pushed to second and deleted there.
	if code, text := callAPI(t, r.ts, "PUT", "/api/v1/server-backups/"+id1+"/pin", "secret", `{"pinned":true}`); code != 200 || !strings.Contains(text, `"pinned_until": "9999-`) {
		t.Fatalf("pin %d %s", code, text)
	}
	callAPI(t, r.ts, "PUT", "/api/v1/server-backups/"+id1+"/pin", "secret", `{"pinned":false}`)
	if v := post("/api/v1/server-backups/"+id1+"/check", "", 200); v["steps"].([]any)[0].(map[string]any)["ok"] != true {
		t.Fatalf("check %v", v)
	}
	if code, text := callAPI(t, r.ts, "PUT", "/api/v1/server-backups/"+id1+"/copies/second", "secret", ""); code != 200 || strings.Count(text, `"state": "there"`) != 2 {
		t.Fatalf("push %d %s", code, text)
	}
	if code, text := callAPI(t, r.ts, "DELETE", "/api/v1/server-backups/"+id1+"/copies/"+sid, "secret", ""); code != 200 {
		t.Fatalf("delete a copy %d %s", code, text)
	}
	// Pulled from local, it goes to the other local target, Second, and
	// stays there; deleted again.
	if v := post("/api/v1/server-backups/"+id1+"/copies/local/pull", "", 200); !strings.Contains(fmt.Sprint(v), "pulled:true") {
		t.Fatalf("pull %v", v)
	}
	callAPI(t, r.ts, "DELETE", "/api/v1/server-backups/"+id1+"/copies/"+sid, "secret", "")

	// The file, whole and by a range.
	b, _, _ := r.st.ServerBackup(ctx, id1)
	resp, text := callWith(t, r.ts, "GET", "/api/v1/server-backups/"+id1+"/file", "secret", "", nil)
	file := []byte(text)
	if resp.StatusCode != 200 || int64(len(file)) != b.Size || !strings.Contains(resp.Header.Get("Content-Disposition"), "massimo-") {
		t.Fatalf("file %d %d %v", resp.StatusCode, len(file), resp.Header)
	}
	resp, text = callWith(t, r.ts, "GET", "/api/v1/server-backups/"+id1+"/file", "secret", "", map[string]string{"Range": "bytes=0-3"})
	part := []byte(text)
	if resp.StatusCode != 206 || !bytes.Equal(part, file[:4]) {
		t.Fatalf("range %d %q", resp.StatusCode, part)
	}

	// Uploaded: junk refused, a backup of its own taken again; deleted
	// from local and uploaded, it is back, kept there.
	if code, _ := callAPI(t, r.ts, "POST", "/api/v1/server-backups/upload", "secret", "no zip"); code != 400 {
		t.Fatalf("junk uploaded: %d", code)
	}
	callAPI(t, r.ts, "DELETE", "/api/v1/server-backups/"+id1+"/copies/local", "secret", "")
	if _, ok, _ := r.st.ServerBackup(ctx, id1); ok {
		t.Fatal("b1 stayed without a copy")
	}
	resp, upText := callWith(t, r.ts, "POST", "/api/v1/server-backups/upload", "secret", string(file), map[string]string{"Content-Type": "application/zip"})
	if resp.StatusCode != 201 || !strings.Contains(upText, `"trigger": "uploaded"`) || !strings.Contains(upText, `"pulled": true`) {
		t.Fatalf("upload %d %s", resp.StatusCode, upText)
	}

	// A target added over a directory that holds a backup finds it.
	other := filepath.Join(r.st.Dir(), "other")
	os.MkdirAll(other, 0o700)
	os.WriteFile(filepath.Join(other, "massimo-copy.zip"), file, 0o600)
	callAPI(t, r.ts, "DELETE", "/api/v1/server-backups/"+id1+"/copies/local", "secret", "")
	if v := post("/api/v1/server-backup-targets", `{"name":"other","kind":"local","config":{"path":"other"}}`, 201); v["found"] != float64(1) {
		t.Fatalf("scan %v", v)
	}
	if b, ok, _ := r.st.ServerBackup(ctx, id1); !ok || len(b.Copies) != 1 || b.Copies[0].Path != "massimo-copy.zip" {
		t.Fatalf("found %+v %v", b, ok)
	}

	// The list: each target's state, the time, the next run.
	var list struct {
		Backups []serverBackupView `json:"backups"`
		Targets []targetState      `json:"targets"`
		Keys    int                `json:"keys"`
		Time    string             `json:"time"`
	}
	if getJSON(t, r.ts, "secret", "/api/v1/server-backups", &list); list.Keys != 1 || list.Time != "03:30" || len(list.Targets) != 3 || len(list.Backups) != 2 {
		t.Fatalf("list %+v", list)
	}
	if code, text := callAPI(t, r.ts, "PUT", "/api/v1/settings", "secret", `{"serverbackup.time":"04:15"}`); code != 200 || !strings.Contains(text, `"04:15"`) {
		t.Fatalf("the time %d %s", code, text)
	}
	if code, _ := callAPI(t, r.ts, "PUT", "/api/v1/settings", "secret", `{"serverbackup.time":"25:00"}`); code != 400 {
		t.Fatalf("25:00: %d", code)
	}
	if code, _ := callAPI(t, r.ts, "DELETE", "/api/v1/server-backup-keys/"+uuid, "secret", ""); code != 200 {
		t.Fatalf("delete the key: %d", code)
	}
	if code, _ := callAPI(t, r.ts, "DELETE", "/api/v1/server-backup-targets/"+sid, "secret", ""); code != 200 {
		t.Fatalf("delete a target: %d", code)
	}

}

// An upload of another file under a catalogued backup's uuid is refused
// with 422 and backup_copy_changed, its file and target named, not as a
// job that failed (M6).
func TestServerBackupUploadOtherFile(t *testing.T) {
	t.Parallel()
	r, _ := startSB(t, time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC))
	ctx := t.Context()
	code, text := callAPI(t, r.ts, "POST", "/api/v1/server-backups", "secret", "")
	var made struct {
		Backup struct {
			UUID string `json:"uuid"`
		} `json:"backup"`
	}
	if json.Unmarshal([]byte(text), &made); code != 201 || made.Backup.UUID == "" {
		t.Fatalf("make: %d %s", code, text)
	}
	if b, _, _ := r.st.ServerBackup(ctx, made.Backup.UUID); b.SHA256 == "" {
		t.Fatalf("made without its hash: %+v", b)
	}
	k, err := serverbackup.GenerateKey(serverbackup.KindX25519)
	if err != nil {
		t.Fatal(err)
	}
	twin := filepath.Join(t.TempDir(), "twin.zip")
	m, err := serverbackup.Write(ctx, serverbackup.Inputs{Store: r.st, Trigger: serverbackup.TriggerManual, UUID: made.Backup.UUID, Label: "other"},
		[]serverbackup.Recipient{k.Recipient}, twin)
	if err != nil {
		t.Fatal(err)
	}
	file, _ := os.ReadFile(twin)
	resp, body := callWith(t, r.ts, "POST", "/api/v1/server-backups/upload", "secret", string(file), map[string]string{"Content-Type": "application/zip"})
	var v struct {
		Code   string         `json:"code"`
		Params map[string]any `json:"params"`
	}
	json.Unmarshal([]byte(body), &v)
	if resp.StatusCode != 422 || v.Code != "backup_copy_changed" || v.Params["path"] != serverbackup.FileName(m) || v.Params["target"] == nil {
		t.Fatalf("upload of another file: %d %s", resp.StatusCode, body)
	}
	// the update's backup error names them too
	_, _, err = r.s.catalogue().Upload(ctx, twin, 0)
	if f := updateBackupError(err); f.Code != "backup_copy_changed" || f.Params["path"] != serverbackup.FileName(m) || f.Params["target"] == nil {
		t.Fatalf("the update's backup error: %+v", f)
	}

	// The local copy's file replaced: a download from its start is
	// refused, a later range, a download resumed, is not checked again.
	b, _, _ := r.st.ServerBackup(ctx, made.Backup.UUID)
	local := filepath.Join(r.st.Dir(), serverbackup.DefaultLocalDir, b.Copies[0].Path)
	if _, err := os.Stat(local); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(local, file, 0o600); err != nil {
		t.Fatal(err)
	}
	get := func(rng string) (int, string) {
		t.Helper()
		var headers map[string]string
		if rng != "" {
			headers = map[string]string{"Range": rng}
		}
		resp, body := callWith(t, r.ts, "GET", "/api/v1/server-backups/"+made.Backup.UUID+"/file", "secret", "", headers)
		var v struct {
			Code string `json:"code"`
		}
		json.Unmarshal([]byte(body), &v)
		return resp.StatusCode, v.Code
	}
	for _, rng := range []string{"", "bytes=0-3", "bytes=-500", "bytes=1-,1-"} {
		if code, c := get(rng); code != 422 || !strings.HasPrefix(c, "backup_copy_") {
			t.Fatalf("download %q of a replaced copy: %d %s", rng, code, c)
		}
	}
	if code, _ := get("bytes=10-20"); code != 206 {
		t.Fatalf("a resumed range: %d", code)
	}

	// A copy of the backup's size that is no zip, damage on the target's
	// side, is changed: 422, not a client's 400, for a download, a push
	// and a pull alike.
	if err := os.WriteFile(local, make([]byte, b.Size), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, c := get(""); code != 422 || c != "backup_copy_changed" {
		t.Fatalf("download of a damaged copy: %d %s", code, c)
	}
	if code, text := callAPI(t, r.ts, "POST", "/api/v1/server-backup-targets", "secret", `{"name":"second","kind":"local","config":{"path":"second"}}`); code != 201 {
		t.Fatalf("a second target: %d %s", code, text)
	}
	for _, c := range []struct{ method, path string }{{"PUT", "/copies/second"}, {"POST", "/copies/local/pull"}} {
		code, text := callAPI(t, r.ts, c.method, "/api/v1/server-backups/"+made.Backup.UUID+c.path, "secret", "")
		if code != 422 || !strings.Contains(text, `"code": "backup_copy_changed"`) {
			t.Fatalf("%s %s of a damaged copy: %d %s", c.method, c.path, code, text)
		}
	}
}

func TestFromStart(t *testing.T) {
	t.Parallel()
	for rng, want := range map[string]bool{"": true, "bytes=0-": true, "bytes=0-3": true, "bytes=00-3,9-": true, " bytes=0-3": true,
		"bytes=10-20": false, "bytes=10-": false, "bytes=10-20, 30-": true, "bytes=1-,1-": true, "bytes=-500": true, "bytes=5-,0-3": true, "bytes=5-,-3": true, "bytes=x-3": true, "items=0-1": true} {
		if got := fromStart(rng, ""); got != want {
			t.Errorf("fromStart(%q) = %v, want %v", rng, got, want)
		}
	}
	// a mismatching If-Range sends the whole file
	if !fromStart("bytes=10-20", `"etag"`) {
		t.Error("a range with If-Range is not checked")
	}
}

// lockedTarget is a target whose files are locked, as an S3 bucket's
// object lock keeps them: it takes every copy and deletes none.
type lockedTarget struct{ stubTarget }

// Delete refuses, as an S3 bucket does for a locked version.
func (lockedTarget) Delete(_ context.Context, name string) error {
	return fmt.Errorf("lockedtest: delete %s: %w", name, serverbackup.ErrRetained)
}

func init() {
	serverbackup.Register(serverbackup.Kind{Name: "lockedtest", Fields: []serverbackup.Field{
		{Key: "bucket", Type: serverbackup.FieldText},
	}, New: func(map[string]string, []byte) (serverbackup.Target, error) { return lockedTarget{}, nil }})
}

// A copy the target keeps, by an S3 bucket's object lock, is refused
// with 409, not 502 as a target that failed, and stays in the catalogue.
func TestServerBackupCopyRetained(t *testing.T) {
	t.Parallel()
	r, _ := startSB(t, time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC))
	var added struct {
		Target struct {
			UUID string `json:"uuid"`
		} `json:"target"`
	}
	code, text := callAPI(t, r.ts, "POST", "/api/v1/server-backup-targets", "secret", `{"name":"locked","kind":"lockedtest","config":{}}`)
	if json.Unmarshal([]byte(text), &added); code != 201 || added.Target.UUID == "" {
		t.Fatalf("add the target: %d %s", code, text)
	}
	var made struct {
		Backup struct {
			UUID string `json:"uuid"`
		} `json:"backup"`
	}
	code, text = callAPI(t, r.ts, "POST", "/api/v1/server-backups", "secret", `{"target":"locked"}`)
	if json.Unmarshal([]byte(text), &made); code != 201 || made.Backup.UUID == "" {
		t.Fatalf("a backup to the locked target: %d %s", code, text)
	}
	code, text = callAPI(t, r.ts, "DELETE", "/api/v1/server-backups/"+made.Backup.UUID+"/copies/locked", "secret", "")
	if code != 409 || !strings.Contains(text, "keeps the file") {
		t.Fatalf("a retained copy deleted: %d %s", code, text)
	}
	if b, ok, _ := r.st.ServerBackup(t.Context(), made.Backup.UUID); !ok {
		t.Fatal("the backup went from the catalogue")
	} else if cp, has := b.Copy(added.Target.UUID); !has || cp.State != store.CopyThere {
		t.Fatalf("the retained copy went: %+v", b.Copies)
	}
}

// A copy on a local target shows its full path on this box, its
// directory relative to the data directory or absolute, to a holder of
// backup.server, in the list and in a job's answer; a copy on another
// kind of target shows none, and a holder of backup.retry alone sees
// none (AP ServerBackup, Block 13).
func TestServerBackupCopyFullPath(t *testing.T) {
	t.Parallel()
	r, _ := startSB(t, time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC))
	ctx := t.Context()
	r.st.AddRole(ctx, store.Role{Key: "retrier", Capabilities: []string{"read", "backup.retry"}}, 0)
	retrier := userToken(t, r.st, "r", "retrier")
	abs := filepath.Join(t.TempDir(), "abs")
	for _, body := range []string{`{"name":"abs","kind":"local","config":{"path":` + quotedJSON(abs) + `}}`, `{"name":"here","kind":"local","config":{"path":"here"}}`,
		`{"name":"locked","kind":"lockedtest","config":{}}`} {
		if code, text := callAPI(t, r.ts, "POST", "/api/v1/server-backup-targets", "secret", body); code != 201 {
			t.Fatalf("add %s: %d %s", body, code, text)
		}
	}
	type copyAt struct {
		TargetName string  `json:"target_name"`
		Path       string  `json:"path"`
		FullPath   *string `json:"full_path"`
	}
	type backup struct {
		UUID   string   `json:"uuid"`
		Copies []copyAt `json:"copies"`
	}
	var made struct {
		Backup backup `json:"backup"`
	}
	code, text := callAPI(t, r.ts, "POST", "/api/v1/server-backups", "secret", `{"target":"abs"}`)
	if json.Unmarshal([]byte(text), &made); code != 201 || len(made.Backup.Copies) != 1 {
		t.Fatalf("a backup to abs: %d %s", code, text)
	}
	if c := made.Backup.Copies[0]; c.FullPath == nil || *c.FullPath != filepath.Join(abs, c.Path) {
		t.Fatalf("the job's answer: %+v", c)
	}
	for _, to := range []string{"here", "locked"} {
		if code, text := callAPI(t, r.ts, "PUT", "/api/v1/server-backups/"+made.Backup.UUID+"/copies/"+to, "secret", ""); code != 200 {
			t.Fatalf("push to %s: %d %s", to, code, text)
		}
	}
	dir, err := filepath.Abs(r.st.Dir())
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"abs": abs, "here": filepath.Join(dir, "here"), "locked": ""}
	for who, tok := range map[string]string{"owner": "secret", "retrier": retrier} {
		var list struct {
			Backups []backup `json:"backups"`
		}
		if code := getJSON(t, r.ts, tok, "/api/v1/server-backups", &list); code != 200 || len(list.Backups) != 1 || len(list.Backups[0].Copies) != 3 {
			t.Fatalf("%s: the list %d %+v", who, code, list)
		}
		for _, c := range list.Backups[0].Copies {
			switch {
			case c.Path == "":
				t.Errorf("%s: %s without its file's name", who, c.TargetName)
			case who == "owner" && want[c.TargetName] != "":
				if c.FullPath == nil || *c.FullPath != filepath.Join(want[c.TargetName], c.Path) {
					t.Errorf("%s: %s's full path %v, want it in %s", who, c.TargetName, c.FullPath, want[c.TargetName])
				}
			case c.FullPath != nil:
				t.Errorf("%s: %s shows a full path %q", who, c.TargetName, *c.FullPath)
			}
		}
	}

	// The copy on abs gone, a check of it finds it missing, in words that
	// name no path; a target that holds no copy is refused with its code.
	id := made.Backup.UUID
	os.Remove(filepath.Join(abs, made.Backup.Copies[0].Path))
	code, text = callAPI(t, r.ts, "POST", "/api/v1/server-backups/"+id+"/check", "secret", `{"target":"abs"}`)
	if code != 200 || !strings.Contains(text, `"state": "missing"`) || !strings.Contains(text, `"error": "not on the target at its check"`) {
		t.Fatalf("abs's copy checked: %d %s", code, text)
	}
	if code, text := callAPI(t, r.ts, "POST", "/api/v1/server-backup-targets", "secret", `{"name":"empty","kind":"local","config":{"path":"empty"}}`); code != 201 {
		t.Fatalf("add empty: %d %s", code, text)
	}
	if code, text := callAPI(t, r.ts, "POST", "/api/v1/server-backups/"+id+"/check", "secret", `{"target":"empty"}`); code != 404 || !strings.Contains(text, `"code": "backup_target_no_copy"`) {
		t.Fatalf("a check on a target without a copy: %d %s", code, text)
	}

	// A local copy that failed, its directory under a file: its error names
	// the directories to the owner alone; to a holder of backup.retry
	// neither the list nor a retry's steps name any of the box's.
	blocker := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, text := callAPI(t, r.ts, "POST", "/api/v1/server-backup-targets", "secret", `{"name":"broken","kind":"local","config":{"path":`+quotedJSON(filepath.Join(blocker, "sb"))+`}}`); code != 201 {
		t.Fatalf("add broken: %d %s", code, text)
	}
	callAPI(t, r.ts, "PUT", "/api/v1/server-backups/"+id+"/copies/broken", "secret", "")
	if code, text := callAPI(t, r.ts, "GET", "/api/v1/server-backups", "secret", ""); code != 200 || !strings.Contains(text, quotedJSON(blocker)[1:len(quotedJSON(blocker))-1]) {
		t.Fatalf("the owner reads the failed copy's words whole: %d %s", code, text)
	}
	dirs := []string{dir, abs, filepath.Dir(blocker)}
	for _, call := range []struct{ method, path string }{{"GET", "/api/v1/server-backups"}, {"POST", "/api/v1/server-backups/" + id + "/retry"}} {
		code, text := callAPI(t, r.ts, call.method, call.path, retrier, "")
		if code != 200 || !strings.Contains(text, "not a directory") && !strings.Contains(text, "…/file") {
			t.Fatalf("the retrier's %s %s: %d %s", call.method, call.path, code, text)
		}
		for _, d := range dirs {
			if strings.Contains(text, quotedJSON(d)[1:len(quotedJSON(d))-1]) {
				t.Errorf("the retrier's %s %s names %s: %s", call.method, call.path, d, text)
			}
		}
	}
}

// withoutDirs cuts each absolute path in a text to its last element, on
// Unix and on Windows, and leaves a URL, a relative path and a root's
// name as they are.
func TestWithoutDirs(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"serverbackup: local target: mkdir /var/lib/massimo/backups: not a directory": "serverbackup: local target: mkdir …/backups: not a directory",
		"open /data/sb/massimo-x.zip: no such file or directory":                      "open …/massimo-x.zip: no such file or directory",
		`serverbackup: local target: mkdir C:\ProgramData\Massimo\backups: denied`:    `serverbackup: local target: mkdir …/backups: denied`,
		`the directory "/srv/a/b" is not absolute`:                                    `the directory "…/b" is not absolute`,
		"PUT https://cloud.example.com/remote.php/dav/files/u/x.zip: 507":             "PUT https://cloud.example.com/remote.php/dav/files/u/x.zip: 507",
		"rel/dir/x.zip and /x": "rel/dir/x.zip and /x",
		"":                     "",
	} {
		if got := withoutDirs(in); got != want {
			t.Errorf("withoutDirs(%q) = %q, want %q", in, got, want)
		}
	}
}

// quotedJSON is s as a JSON string, quoted.
func quotedJSON(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}
