// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/serverbackup"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

// The restore's routes, the owner's: the plan, which changes nothing; a
// key that does not open the backup, none, or a scope that is none
// refused; the check with the key; then a restore of the users, a pinned
// backup taken first, a user added since gone, the server restarted, and
// the key in no audit row.
func TestServerRestoreAPI(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC)
	clock := testkit.NewClock(at)
	o := storeOptions(t, t.TempDir(), "secret")
	o.serverBackupClock, o.serverBackupZone = kitClock{clock}, time.UTC
	var restarts atomic.Int32
	o.Restart = RestartOptions{By: "systemd", Restart: func() error { restarts.Add(1); return nil }}
	st := o.Store
	k, err := serverbackup.GenerateKey(serverbackup.KindX25519)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddServerBackupKey(t.Context(), store.ServerBackupKey{Label: "laptop", Recipient: k.Recipient.Line, Fingerprint: k.Recipient.Fingerprint, Kind: string(k.Recipient.Kind)}, "", 0); err != nil {
		t.Fatal(err)
	}
	root, err := st.AddUser(t.Context(), store.User{Name: "root", Role: store.RoleOwner}, "a placeholder 1", store.FromBox)
	if err != nil {
		t.Fatal(err)
	}
	r := startServer(t, withOptions(o))
	ctx := t.Context()
	keyFile := string(k.File(at))

	code, text := callAPI(t, r.ts, "POST", "/api/v1/server-backups", "secret", "")
	if code != 201 {
		t.Fatalf("a backup: %d %s", code, text)
	}
	var made struct {
		Backup struct {
			UUID string `json:"uuid"`
		} `json:"backup"`
	}
	json.Unmarshal([]byte(text), &made)
	id := made.Backup.UUID
	// a password the restore changes back, over a route: it waits for the
	// mail settings (AP Mail v1.0, Block 11)
	if err := st.SetPassword(ctx, "root", "a placeholder 2", store.FromBox); err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddUser(ctx, store.User{Name: "late", Role: store.RoleViewer}, "x", 0); err != nil {
		t.Fatal(err)
	}
	body := func(v map[string]any) string {
		b, _ := json.Marshal(v)
		return string(b)
	}
	call := func(path, b string, want int) map[string]any {
		t.Helper()
		code, text := callAPI(t, r.ts, "POST", "/api/v1/server-backups/"+id+path, "secret", b)
		if code != want {
			t.Fatalf("POST …%s: %d %s, want %d", path, code, text, want)
		}
		var v map[string]any
		json.Unmarshal([]byte(text), &v)
		return v
	}

	call("/restore/plan", "", 400)
	call("/restore/plan", body(map[string]any{"key_file": "AGE-SECRET-KEY-1NOPE"}), 400)
	call("/restore/plan", body(map[string]any{"key_file": keyFile, "scopes": []string{"everything"}}), 400)
	other, _ := serverbackup.GenerateKey(serverbackup.KindX25519)
	call("/restore/plan", body(map[string]any{"key_file": string(other.File(at))}), 422)
	plan := call("/restore/plan", body(map[string]any{"key_file": keyFile}), 200)
	if id := plan["identity"].(map[string]any); id["this_box"] != true || plan["refused"] != "" || len(plan["scopes"].([]any)) != 7 {
		t.Fatalf("plan %v", plan)
	}
	if _, ok := plan["env_refused"]; !ok || plan["tls_refused"] == nil {
		t.Fatalf("the plan says nothing of the env file and the TLS files: %v", plan)
	}
	if _, ok, _ := st.User(ctx, "late"); !ok {
		t.Fatal("the plan changed the store")
	}
	if v := call("/check-key", body(map[string]any{"key_file": keyFile}), 200); v["ok"] != true || v["this_box"] != true {
		t.Fatalf("check-key %v", v)
	}

	v := call("/restore", body(map[string]any{"key_file": keyFile, "scopes": []string{"users"}}), 200)
	restart := v["restart"].(map[string]any)
	if restart["started"] != true || restart["by"] != "systemd" || v["before_backup"] == "" || restarts.Load() != 1 {
		t.Fatalf("restore %v", v)
	}
	if _, ok, _ := st.User(ctx, "late"); ok {
		t.Error("a user added since the backup stayed")
	}
	if from, err := st.PasswordMailFrom(ctx, root.ID); err != nil || time.Until(from) < 23*time.Hour {
		t.Errorf("a restore over the route: root's password counts from %v: %v", from, err)
	}
	if b, ok, _ := st.ServerBackup(ctx, v["before_backup"].(string)); !ok || b.Trigger != string(serverbackup.TriggerBeforeRestore) || b.PinnedUntil.IsZero() {
		t.Errorf("the backup first %+v", b)
	}
	secret := strings.TrimSpace(keyFile[strings.LastIndex(strings.TrimSpace(keyFile), "\n")+1:])
	rows, _ := st.AuditList(ctx, time.Time{}, 100, "")
	n := 0
	for _, a := range rows {
		if strings.Contains(string(a.Detail), secret) {
			t.Fatalf("an audit row holds the key: %s %s", a.Action, a.Detail)
		}
		if strings.HasPrefix(a.Action, "serverbackup.restore") || a.Action == "serverbackup.check_key" {
			n++
		}
	}
	if n < 3 {
		t.Errorf("%d audit rows of the restore's routes", n)
	}
	// A second restore while the first one's restart is under way.
	call("/restore", body(map[string]any{"key_file": keyFile, "scopes": []string{"users"}}), 409)
}

// restoreHeld has the backfill of a server's alerts wait, once it is
// through after the start, until release: a restore of the history, whose
// rows it goes over again, is then seen to start it.
func restoreHeld(t *testing.T, r *rig, gate *testkit.Gate) (release func()) {
	t.Helper()
	testkit.Eventually(t, "the backfill of the start through", r.st.AlertsSettled)
	release = gate.Hold()
	t.Cleanup(release)
	return release
}

// A restore of the history brings the log without its alerts' state: the
// route starts the backfill, with the alerts pending until it is through,
// whether or not the restart that follows comes.
func TestServerRestoreStartsTheBackfill(t *testing.T) {
	t.Parallel()
	o := storeOptions(t, t.TempDir(), "secret")
	o.Restart = RestartOptions{By: "systemd", Restart: func() error { return nil }}
	k, err := serverbackup.GenerateKey(serverbackup.KindX25519)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := o.Store.AddServerBackupKey(t.Context(), store.ServerBackupKey{Label: "laptop", Recipient: k.Recipient.Line, Fingerprint: k.Recipient.Fingerprint, Kind: string(k.Recipient.Kind)}, "", 0); err != nil {
		t.Fatal(err)
	}
	var gate testkit.Gate
	r := startServer(t, withOptions(o), beforeRun(func(s *Server) { s.beforeBackfill = gate.Pass }))
	code, text := callAPI(t, r.ts, "POST", "/api/v1/server-backups", "secret", "")
	var made struct {
		Backup struct {
			UUID string `json:"uuid"`
		} `json:"backup"`
	}
	if err := json.Unmarshal([]byte(text), &made); code != 201 || err != nil {
		t.Fatalf("a backup: %d %s (%v)", code, text, err)
	}
	release := restoreHeld(t, r, &gate)
	if code, text := callAPI(t, r.ts, "POST", "/api/v1/server-backups/"+made.Backup.UUID+"/restore", "secret",
		string(jsonBody(map[string]any{"key_file": string(k.File(time.Now())), "scopes": []string{store.ScopeHistory}}))); code != 200 {
		t.Fatalf("the restore: %d %s", code, text)
	}
	if r.st.AlertsSettled() {
		t.Error("the alerts are settled with the backfill held")
	}
	release()
	testkit.Eventually(t, "the backfill after the restore through", r.st.AlertsSettled)
}

// A server that cannot restart itself refuses a restore of users and
// sign-in, which takes the backup's opaque.key, and the plan says so; a
// restore of the settings goes, and its answer says the restart is the
// owner's.
func TestServerRestoreNeedsARestart(t *testing.T) {
	t.Parallel()
	r, keyFile := startSB(t, time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC))
	code, text := callAPI(t, r.ts, "POST", "/api/v1/server-backups", "secret", "")
	if code != 201 {
		t.Fatalf("a backup: %d %s", code, text)
	}
	var made struct {
		Backup struct {
			UUID string `json:"uuid"`
		} `json:"backup"`
	}
	json.Unmarshal([]byte(text), &made)
	body := func(scopes ...string) string {
		b, _ := json.Marshal(map[string]any{"key_file": string(keyFile), "scopes": scopes})
		return string(b)
	}
	base := "/api/v1/server-backups/" + made.Backup.UUID
	code, text = callAPI(t, r.ts, "POST", base+"/restore/plan", "secret", body("users"))
	if code != 200 || !strings.Contains(text, "cannot restart itself") || !strings.Contains(text, `"available": false`) {
		t.Fatalf("plan %d %s", code, text)
	}
	if code, text = callAPI(t, r.ts, "POST", base+"/restore", "secret", body("users")); code != 409 || !strings.Contains(text, "cannot restart itself") {
		t.Fatalf("users without a restart: %d %s", code, text)
	}
	if bs := r.backups(t); len(bs) != 1 {
		t.Fatalf("the refused restore took a backup: %d", len(bs))
	}
	code, text = callAPI(t, r.ts, "POST", base+"/restore", "secret", body("settings"))
	if code != 200 || !strings.Contains(text, `"started": false`) || !strings.Contains(text, "no service manager") || !strings.Contains(text, `"restored_at"`) {
		t.Fatalf("settings without a restart: %d %s", code, text)
	}
}

// After a new key the plan of a backup from before says that it is
// restricted and lists what comes back; users and sign-in are restored
// only with that list's hash, and the env file, the TLS files and the
// identity not at all (the owner's decisions of 2026-12-16).
func TestServerRestoreAfterNewKey(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	at := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	dir := t.TempDir()
	k, err := serverbackup.GenerateKey(serverbackup.KindX25519)
	if err != nil {
		t.Fatal(err)
	}
	keyFile := string(k.File(at))
	// served returns a server on the box of dir
	served := func() (*rig, Options) {
		o := storeOptions(t, dir, "secret")
		o.serverBackupClock, o.serverBackupZone = kitClock{testkit.NewClock(at)}, time.UTC
		o.Restart = RestartOptions{By: "systemd", Restart: func() error { return nil }}
		return startServer(t, withOptions(o)), o
	}
	r, o := served()
	if _, err := o.Store.AddServerBackupKey(ctx, store.ServerBackupKey{Label: "laptop", Recipient: k.Recipient.Line, Fingerprint: k.Recipient.Fingerprint, Kind: string(k.Recipient.Kind)}, "", 0); err != nil {
		t.Fatal(err)
	}
	if _, err := o.Store.AddUser(ctx, store.User{Name: "anna", Role: store.RoleViewer}, "anna's secret", 0); err != nil {
		t.Fatal(err)
	}
	code, text := callAPI(t, r.ts, "POST", "/api/v1/server-backups", "secret", "")
	if code != 201 {
		t.Fatalf("a backup: %d %s", code, text)
	}
	var made struct {
		Backup struct {
			UUID string `json:"uuid"`
		} `json:"backup"`
	}
	json.Unmarshal([]byte(text), &made)
	r.stop()
	o.Store.Close()
	alone, err := store.OpenAlone(dir, store.Options{Version: "test", Logger: slog.New(slog.DiscardHandler)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := alone.NewKey(ctx); err != nil {
		t.Fatal(err)
	}
	if err := alone.DeleteUser(ctx, "anna", 0); err != nil {
		t.Fatal(err)
	}
	alone.Close()

	r, o = served()
	call := func(path string, v map[string]any, want int) map[string]any {
		t.Helper()
		b, _ := json.Marshal(v)
		code, text := callAPI(t, r.ts, "POST", "/api/v1/server-backups/"+made.Backup.UUID+path, "secret", string(b))
		if code != want {
			t.Fatalf("POST …%s: %d %s, want %d", path, code, text, want)
		}
		var ans map[string]any
		json.Unmarshal([]byte(text), &ans)
		return ans
	}
	body := map[string]any{"key_file": keyFile, "scopes": []string{"users"}}
	plan := call("/restore/plan", body, 200)
	list, _ := plan["report"].(map[string]any)["accounts_only"].(map[string]any)
	if plan["restricted"] != true || plan["refused"] != "" || list == nil || len(list["accounts"].([]any)) != 1 || plan["identity_refused_code"] != "server_restore_restricted" {
		t.Fatalf("plan %v", plan)
	}
	if v := call("/restore", body, 409); v["code"] != "server_restore_accounts_unconfirmed" {
		t.Errorf("unconfirmed: %v", v)
	}
	body["accounts_confirm"] = "0000"
	if v := call("/restore", body, 409); v["code"] != "server_restore_accounts_changed" {
		t.Errorf("another list: %v", v)
	}
	body["accounts_confirm"], body["env"] = list["hash"], true
	if v := call("/restore", body, 409); v["code"] != "server_restore_restricted" {
		t.Errorf("with the env file: %v", v)
	}
	delete(body, "env")
	// the units are never restored from such a backup: alone they are refused
	units := map[string]any{"key_file": keyFile, "scopes": []string{"units"}}
	if v := call("/restore", units, 409); v["code"] != "server_restore_units_only" {
		t.Errorf("units alone: %v", v)
	}
	if v := call("/restore/plan", units, 200); v["refused_code"] != "server_restore_units_only" {
		t.Errorf("the plan of units alone: %v", v)
	}
	units["scopes"] = []string{"users", "units"}
	if v := call("/restore/plan", units, 200); fmt.Sprint(v["scopes"]) != "[users]" || fmt.Sprint(v["report"].(map[string]any)["left_out"]) != "[units]" {
		t.Errorf("the plan of users and units: %v", v)
	}
	if _, ok, _ := o.Store.User(ctx, "anna"); ok {
		t.Fatal("a refused restore added the account")
	}
	call("/restore", body, 200)
	if _, ok, err := o.Store.User(ctx, "anna"); err != nil || !ok {
		t.Errorf("the account: %v %v", ok, err)
	}
	if err := o.Store.CheckPassword(ctx, "anna", "anna's secret"); err == nil {
		t.Error("the old password signs in")
	}
}

// A restore of TLS files that no restart follows has the server check its
// own certificate before it answers, also where a restart was to come and
// did not start; not where one started, where the restore took no TLS
// files, or where it took the backup's keys, whose certificate the server
// cannot sign until it has restarted (found in the review of AP AppPages
// v2.2, Block 31).
func TestServerRestoreChecksTheCertificate(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		name    string
		restart func() error // nil: the server cannot restart itself
		scopes  []string
		tls     bool
		checks  int32
	}{
		{"no restart", nil, []string{}, true, 1},
		{"settings and TLS", nil, []string{"settings"}, true, 1},
		{"no TLS files", nil, []string{"settings"}, false, 0},
		{"a restart started", func() error { return nil }, []string{}, true, 0},
		{"a restart that failed", func() error { return errors.New("no") }, []string{}, true, 1},
		{"users, a restart that failed", func() error { return errors.New("no") }, []string{"users"}, true, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			cert, key := filepath.Join(dir, "cert.pem"), filepath.Join(dir, "key.pem")
			for _, p := range []string{cert, key} {
				if err := os.WriteFile(p, []byte("as backed up"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			clock := testkit.NewClock(at)
			o := storeOptions(t, t.TempDir(), "secret")
			o.serverBackupClock, o.serverBackupZone = kitClock{clock}, time.UTC
			if c.restart != nil {
				o.Restart = RestartOptions{By: "systemd", Restart: c.restart}
			}
			o.BackupTLSFiles = func() []serverbackup.TLSFile {
				return []serverbackup.TLSFile{{Role: serverbackup.RoleTLSCert, Path: cert}, {Role: serverbackup.RoleTLSKey, Path: key}}
			}
			o.RestoreTLSPlace = func() serverbackup.TLSPlace { return serverbackup.TLSPlace{Cert: cert, Key: key} }
			var checks atomic.Int32
			o.CheckBoxCert = func() { checks.Add(1) }
			k, err := serverbackup.GenerateKey(serverbackup.KindX25519)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := o.Store.AddServerBackupKey(t.Context(), store.ServerBackupKey{Label: "laptop", Recipient: k.Recipient.Line,
				Fingerprint: k.Recipient.Fingerprint, Kind: string(k.Recipient.Kind)}, "", 0); err != nil {
				t.Fatal(err)
			}
			r := startServer(t, withOptions(o))
			code, text := callAPI(t, r.ts, "POST", "/api/v1/server-backups", "secret", "")
			if code != 201 {
				t.Fatalf("a backup: %d %s", code, text)
			}
			var made struct {
				Backup struct {
					UUID string `json:"uuid"`
				} `json:"backup"`
			}
			if err := json.Unmarshal([]byte(text), &made); err != nil {
				t.Fatal(err)
			}
			body, err := json.Marshal(map[string]any{"key_file": string(k.File(at)), "scopes": c.scopes, "tls": c.tls})
			if err != nil {
				t.Fatal(err)
			}
			code, text = callAPI(t, r.ts, "POST", "/api/v1/server-backups/"+made.Backup.UUID+"/restore", "secret", string(body))
			if code != 200 {
				t.Fatalf("the restore: %d %s", code, text)
			}
			if got := checks.Load(); got != c.checks {
				t.Errorf("%d checks of the certificate, want %d: %s", got, c.checks, text)
			}
		})
	}
}

// A backup from before every password and key was removed: the plan and
// the restore's answer say that they stay out, and no password comes
// back.
func TestServerRestoreAfterInvalidation(t *testing.T) {
	t.Parallel()
	r, keyFile := startSBWith(t, time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC), func(o *Options) {
		o.Restart = RestartOptions{By: "systemd", Restart: func() error { return nil }}
	})
	ctx := t.Context()
	st := r.st
	if _, err := st.AddUser(ctx, store.User{Name: "vera", Role: store.RoleViewer}, "vera's secret", 0); err != nil {
		t.Fatal(err)
	}
	code, text := callAPI(t, r.ts, "POST", "/api/v1/server-backups", "secret", "")
	if code != 201 {
		t.Fatalf("a backup: %d %s", code, text)
	}
	var made struct {
		Backup struct {
			UUID string `json:"uuid"`
		} `json:"backup"`
	}
	json.Unmarshal([]byte(text), &made)
	if _, err := st.EndAllKeys(ctx, "secret"); err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(map[string]any{"key_file": string(keyFile), "scopes": []string{"users"}})
	for _, path := range []string{"/restore/plan", "/restore"} {
		code, text := callAPI(t, r.ts, "POST", "/api/v1/server-backups/"+made.Backup.UUID+path, "secret", string(body))
		var v struct {
			Report store.RestoreReport `json:"report"`
		}
		json.Unmarshal([]byte(text), &v)
		if inv := v.Report.Invalidated; code != 200 || inv == nil || inv.Passwords == nil || inv.Keys == nil {
			t.Fatalf("POST …%s: %d %s", path, code, text)
		}
	}
	if err := st.CheckPassword(ctx, "vera", "vera's secret"); err == nil {
		t.Error("the password from before came back")
	}
}
