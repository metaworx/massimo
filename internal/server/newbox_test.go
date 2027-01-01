// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"bytes"
	"encoding/json"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/serverbackup"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// oldBoxPassword is the password of the old box's owner.
const oldBoxPassword = "violet harbour quietly turns"

// oldBoxBackup is a backup of another box: its owner olga with a
// password of version 2, which only that box's opaque.key opens, and the
// fake Cube's row; the backup's file and the key file that opens it.
func oldBoxBackup(t *testing.T) (file string, keyFile string) {
	t.Helper()
	return boxBackup(t, func(old *store.Store) {
		if _, err := old.AddUserOpaque(t.Context(), store.User{Name: "olga", Role: store.RoleOwner}, oldBoxPassword, 0); err != nil {
			t.Fatal(err)
		}
	})
}

// boxBackup is a backup of a box with the fake Cube's row, its users as
// users makes them; the backup's file and the key file that opens it.
func boxBackup(t *testing.T, users func(*store.Store)) (file string, keyFile string) {
	t.Helper()
	ctx := t.Context()
	old := storekit.Box(t, "")
	users(old)
	if _, err := old.AddCube(ctx, store.Cube{Serial: "KEQ0000100", Name: "Upstairs", Configured: true, Source: store.SourceEnv}, 0); err != nil {
		t.Fatal(err)
	}
	k, err := serverbackup.GenerateKey(serverbackup.KindX25519)
	if err != nil {
		t.Fatal(err)
	}
	file = filepath.Join(t.TempDir(), "old-box.zip")
	if _, err := serverbackup.Write(ctx, serverbackup.Inputs{Store: old, Trigger: serverbackup.TriggerManual, Version: "test", KeyInBackups: true}, []serverbackup.Recipient{k.Recipient}, file); err != nil {
		t.Fatal(err)
	}
	return file, string(k.File(time.Now()))
}

// openBoxOptions are a new box's server's options: storeOptions without
// the fake Cube's row, so that its store holds no Cube, room or
// integration and may start from a backup.
func openBoxOptions(t *testing.T, dir string) Options {
	t.Helper()
	return Options{Store: storekit.Open(t, dir), DiscoveryAddr: "127.0.0.1:0", DiscoveryTargets: []string{"127.0.0.1:9"}, DiscoveryWait: 20 * time.Millisecond}
}

// lanCall sends a request as a client of the local network that is not
// the box itself: through the loopback, which the options trust as a
// proxy, for the address 192.168.1.20. It sends through testkit.Request,
// with the token's header only where token is not "" and no content type.
func lanCall(t *testing.T, ts string, method, path, token string, body []byte) (int, string) {
	t.Helper()
	opts := []testkit.RequestOption{testkit.WithoutContentType(), testkit.WithHeaders(map[string]string{"X-Forwarded-For": "192.168.1.20"}), testkit.WithoutEmptyToken()}
	resp, text := testkit.Request(t, ts, method, path, token, string(body), opts...)
	return resp.StatusCode, text
}

// jsonBody is v as a request's body.
func jsonBody(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

// A new box started from another box's backup, from a client of the
// local network: the backup handed as an upload, a file that is none
// refused, the held one kept; a key that does not parse or does not
// open it refused; the plan, which changes nothing and offers the
// restart although the server is open; then the restore of every scope,
// no backup taken first, the server restarted, the backup handed gone
// and the key written nowhere, the routes closed at once. After the
// restart the old box's owner signs in with the old password, and the
// route says to her that the window has closed.
func TestNewBoxFromBackup(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	file, keyFile := oldBoxBackup(t)
	backup, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	o := openBoxOptions(t, dir)
	o.TrustedProxies = []netip.Prefix{netip.MustParsePrefix("127.0.0.1/32")}
	var restarts atomic.Int32
	o.Restart = RestartOptions{By: "systemd", Restart: func() error { restarts.Add(1); return nil }}
	st := o.Store
	var gate testkit.Gate
	r := startServer(t, withOptions(o), beforeRun(func(s *Server) { s.beforeBackfill = gate.Pass }))
	post := func(path string, body []byte, want int) map[string]any {
		t.Helper()
		code, text := lanCall(t, r.ts.URL, "POST", path, "", body)
		if code != want {
			t.Fatalf("POST %s: %d %s, want %d", path, code, text, want)
		}
		var v map[string]any
		json.Unmarshal([]byte(text), &v)
		return v
	}
	post("/api/v1/setup/backup/plan", jsonBody(map[string]any{"backup": "01930000-0000-7000-8000-000000000001", "key_file": keyFile}), 404)
	up := post("/api/v1/setup/backup", backup, 200)["backup"].(map[string]any)
	if up["uuid"] == "" || up["newer"] != false || up["counts"].(map[string]any)["users"] != 1.0 || len(up["recipients"].([]any)) != 1 {
		t.Fatalf("the backup handed %v", up)
	}
	id := up["uuid"].(string)
	key := jsonBody(map[string]any{"backup": id, "key_file": keyFile})
	post("/api/v1/setup/backup", []byte("no backup"), 400)
	post("/api/v1/setup/backup/plan", nil, 400)
	post("/api/v1/setup/backup/plan", jsonBody(map[string]any{"key_file": keyFile}), 400)
	post("/api/v1/setup/backup/plan", jsonBody(map[string]any{"backup": id, "key_file": "AGE-SECRET-KEY-1NOPE"}), 400)
	post("/api/v1/setup/backup/plan", jsonBody(map[string]any{"backup": id, "key_file": keyFile, "scopes": []string{"users"}}), 400)
	other, _ := serverbackup.GenerateKey(serverbackup.KindX25519)
	post("/api/v1/setup/backup/plan", jsonBody(map[string]any{"backup": id, "key_file": string(other.File(time.Now()))}), 422)
	// The plan and the restore are of the backup handed: another uuid is 409.
	post("/api/v1/setup/backup/plan", jsonBody(map[string]any{"backup": "01930000-0000-7000-8000-000000000001", "key_file": keyFile}), 409)
	post("/api/v1/setup/backup/restore", jsonBody(map[string]any{"backup": "01930000-0000-7000-8000-000000000001", "key_file": keyFile}), 409)
	if restarts.Load() != 0 {
		t.Fatal("a refused restore restarted the server")
	}
	plan := post("/api/v1/setup/backup/plan", key, 200)
	restart := plan["restart"].(map[string]any)
	if plan["identity"].(map[string]any)["this_box"] != false || plan["refused"] != "" || len(plan["scopes"].([]any)) != 7 || restart["available"] != true {
		t.Fatalf("plan %v", plan)
	}
	keys, _ := plan["keys"].(map[string]any)
	if keys["taken"] != true || keys["source"] != "backup" || keys["changes"] != true || keys["shared"] != true || keys["before"] == nil || keys["after"] == nil {
		t.Fatalf("the plan's keys: %v", plan["keys"])
	}
	if _, ok, _ := st.User(ctx, "olga"); ok {
		t.Fatal("the plan changed the store")
	}

	// The units' streams of the open box end at the restore.
	units := openEventStream(t, r.ts, unitStreamPath, "", nil)
	release := restoreHeld(t, r, &gate)
	v := post("/api/v1/setup/backup/restore", key, 200)
	testkit.Eventually(t, "the end of the units' stream", units.Ended)
	if st.AlertsSettled() {
		t.Error("the alerts are settled with the backfill held")
	}
	release()
	testkit.Eventually(t, "the backfill of the restored log through", st.AlertsSettled)
	restart = v["restart"].(map[string]any)
	if restart["started"] != true || restart["by"] != "systemd" || restarts.Load() != 1 || v["before_backup"] != nil || len(v["scopes"].([]any)) != 7 {
		t.Fatalf("restore %v", v)
	}
	// a server that never had a way in: its restored owner waits for
	// nothing (AP Mail v1.0, Block 11)
	if u, ok, err := st.User(ctx, "olga"); err != nil || !ok {
		t.Error("olga:", ok, err)
	} else if from, err := st.PasswordMailFrom(ctx, u.ID); err != nil || !from.IsZero() {
		t.Errorf("olga's password counts from %v: %v", from, err)
	}
	if bs, _ := st.ServerBackups(ctx); len(bs) != 0 {
		t.Errorf("a backup was taken first: %+v", bs)
	}
	if left, _ := filepath.Glob(filepath.Join(dir, ".serverbackup-*")); len(left) > 0 {
		t.Errorf("left in the data directory: %v", left)
	}
	secret := strings.TrimSpace(keyFile[strings.LastIndex(strings.TrimSpace(keyFile), "\n")+1:])
	filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			if b, err := os.ReadFile(p); err == nil && bytes.Contains(b, []byte(secret)) {
				t.Errorf("%s holds the key", p)
			}
		}
		return nil
	})
	// The store has users now: the routes ask for a session.
	if code, text := lanCall(t, r.ts.URL, "POST", "/api/v1/setup/backup", "", backup); code != 401 {
		t.Errorf("an upload once the store has users: %d %s", code, text)
	}

	// The restart: the store opened again, with the backup's opaque.key.
	r.stop()
	st.Close()
	r2 := startServer(t, withOptions(storeOptions(t, dir, "")))
	_, code, body := opaqueSignIn(t, r2.ts, "olga", oldBoxPassword, "")
	if code != 200 {
		t.Fatalf("olga's sign-in with the old password: %d %s", code, body)
	}
	var session struct {
		Token string `json:"token"`
	}
	json.Unmarshal([]byte(body), &session)
	if code, text := callAPI(t, r2.ts, "POST", "/api/v1/setup/backup/plan", session.Token, string(key)); code != 409 || !strings.Contains(text, "has users") ||
		!refusalHas(t, text, "new_box_closed", "null") {
		t.Errorf("the owner's plan once the server has users: %d %s", code, text)
	}
}

// The routes answer while the server is open alone: on a server with
// users a request without a session is 401, one of a role that is not
// the owner 403, and the owner's 409, the window closed. A backup handed
// waits for at most newBoxHeld; then the plan says to hand it again.
func TestNewBoxOnlyWhileOpen(t *testing.T) {
	t.Parallel()
	file, keyFile := oldBoxBackup(t)
	backup, _ := os.ReadFile(file)
	key := string(jsonBody(map[string]any{"backup": "01930000-0000-7000-8000-000000000001", "key_file": keyFile}))

	users := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	viewer := userToken(t, users.st, "vera", store.RoleViewer)
	for _, path := range []string{"/api/v1/setup/backup", "/api/v1/setup/backup/list", "/api/v1/setup/backup/fetch", "/api/v1/setup/backup/plan", "/api/v1/setup/backup/restore"} {
		if code, text := callAPI(t, users.ts, "POST", path, "", key); code != 401 {
			t.Errorf("%s without a session: %d %s", path, code, text)
		}
		if code, text := callAPI(t, users.ts, "POST", path, viewer, key); code != 403 {
			t.Errorf("%s of a viewer: %d %s", path, code, text)
		}
		if code, text := callAPI(t, users.ts, "POST", path, "secret", key); code != 409 || !strings.Contains(text, "has users") || !refusalHas(t, text, "new_box_closed", "null") {
			t.Errorf("%s of the owner: %d %s", path, code, text)
		}
	}

	clock := testkit.NewClock(time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC))
	o := openBoxOptions(t, t.TempDir())
	o.serverBackupClock = kitClock{clock}
	open := startServer(t, withOptions(o))
	code, text := callAPI(t, open.ts, "POST", "/api/v1/setup/backup", "", string(backup))
	if code != 200 {
		t.Fatalf("hand the backup: %d %s", code, text)
	}
	var handed struct {
		Backup struct {
			UUID string `json:"uuid"`
		} `json:"backup"`
	}
	json.Unmarshal([]byte(text), &handed)
	key = string(jsonBody(map[string]any{"backup": handed.Backup.UUID, "key_file": keyFile}))
	clock.Add(newBoxHeld + time.Minute)
	if code, text := callAPI(t, open.ts, "POST", "/api/v1/setup/backup/plan", "", key); code != 404 || !strings.Contains(text, "hand it again") {
		t.Errorf("a plan past the backup's time: %d %s", code, text)
	}
	if left, _ := filepath.Glob(filepath.Join(o.Store.Dir(), ".serverbackup-*")); len(left) > 0 {
		t.Errorf("left in the data directory: %v", left)
	}
}

// From a target described in the request and stored nowhere: its
// backups listed by their manifests, a file that is none counted apart;
// the one picked fetched and held, then planned; a name the target does
// not list refused, and a kind that makes its own key (SFTP) too.
func TestNewBoxFromTarget(t *testing.T) {
	t.Parallel()
	file, keyFile := oldBoxBackup(t)
	src := t.TempDir()
	b, _ := os.ReadFile(file)
	if err := os.WriteFile(filepath.Join(src, "massimo-old.zip"), b, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "notes.zip"), []byte("no backup"), 0o600); err != nil {
		t.Fatal(err)
	}
	o := openBoxOptions(t, t.TempDir())
	o.Restart = RestartOptions{By: "systemd", Restart: func() error { return nil }}
	r := startServer(t, withOptions(o))
	target := map[string]any{"kind": "local", "config": map[string]string{"path": src}}
	code, text := callAPI(t, r.ts, "POST", "/api/v1/setup/backup/list", "", string(jsonBody(target)))
	var list struct {
		Backups []struct {
			Name string `json:"name"`
			UUID string `json:"uuid"`
		} `json:"backups"`
		Skipped int `json:"skipped"`
	}
	json.Unmarshal([]byte(text), &list)
	if code != 200 || len(list.Backups) != 1 || list.Backups[0].Name != "massimo-old.zip" || list.Skipped != 1 {
		t.Fatalf("list: %d %s", code, text)
	}
	ts, _ := o.Store.ServerBackupTargets(t.Context())
	for _, tg := range ts {
		if tg.Config["path"] == src {
			t.Errorf("the target was stored: %+v", tg)
		}
	}
	fetch := func(name string) (int, string) {
		return callAPI(t, r.ts, "POST", "/api/v1/setup/backup/fetch", "", string(jsonBody(map[string]any{"kind": "local", "config": map[string]string{"path": src}, "name": name})))
	}
	if code, text := fetch("../old-box.zip"); code != 404 {
		t.Errorf("a name the target does not list: %d %s", code, text)
	}
	if code, text := fetch("massimo-old.zip"); code != 200 || !strings.Contains(text, list.Backups[0].UUID) {
		t.Fatalf("fetch: %d %s", code, text)
	}
	if code, text := callAPI(t, r.ts, "POST", "/api/v1/setup/backup/plan", "", string(jsonBody(map[string]any{"backup": list.Backups[0].UUID, "key_file": keyFile}))); code != 200 || !strings.Contains(text, `"refused": ""`) {
		t.Errorf("plan of the backup fetched: %d %s", code, text)
	}
	// The kinds say which a new box cannot read from, for the card.
	var kinds []kindView
	if code := getJSON(t, r.ts, "", "/api/v1/server-backup-targets/kinds", &kinds); code != 200 {
		t.Fatalf("kinds: %d", code)
	}
	for _, k := range kinds {
		if k.MakesSecret != (k.Name == serverbackup.KindSFTP) {
			t.Errorf("kind %s: makes_secret %v", k.Name, k.MakesSecret)
		}
	}
	sftp := map[string]any{"kind": "sftp", "config": map[string]string{"host": "nas.example.com", "user": "massimo"}}
	if code, text := callAPI(t, r.ts, "POST", "/api/v1/setup/backup/list", "", string(jsonBody(sftp))); code != 400 || !strings.Contains(text, "start from the file") {
		t.Errorf("an SFTP target: %d %s", code, text)
	}
}

// handBackup hands a new box's server a backup file and answers its uuid.
func handBackup(t *testing.T, r *rig, file string) string {
	t.Helper()
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	code, text := callAPI(t, r.ts, "POST", "/api/v1/setup/backup", "", string(b))
	if code != 200 {
		t.Fatalf("hand the backup: %d %s", code, text)
	}
	var v struct {
		Backup struct {
			UUID string `json:"uuid"`
		} `json:"backup"`
	}
	json.Unmarshal([]byte(text), &v)
	return v.Backup.UUID
}

// A backup without an enabled regular owner starts no new box (the
// security review of Block 11): one without users, whose restore left the
// server open and restarted it again at each try, one whose owner is
// disabled and one with a viewer alone, which left nobody to sign in as
// the owner. Each plan says why, each restore is 409, the store stays as
// it was and the server never restarts, however often it is tried.
func TestNewBoxNeedsAnEnabledOwner(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	cases := map[string]func(*store.Store){
		"no users": func(*store.Store) {},
		"a disabled owner": func(st *store.Store) {
			if _, err := st.AddUser(ctx, store.User{Name: "olga", Role: store.RoleOwner, Disabled: true}, "", 0); err != nil {
				t.Fatal(err)
			}
		},
		"a viewer alone": func(st *store.Store) {
			if _, err := st.AddUser(ctx, store.User{Name: "vera", Role: store.RoleViewer}, "", 0); err != nil {
				t.Fatal(err)
			}
		},
	}
	o := openBoxOptions(t, t.TempDir())
	var restarts atomic.Int32
	o.Restart = RestartOptions{By: "systemd", Restart: func() error { restarts.Add(1); return nil }}
	r := startServer(t, withOptions(o))
	for name, users := range cases {
		file, keyFile := boxBackup(t, users)
		for try := range 3 {
			id := handBackup(t, r, file)
			body := string(jsonBody(map[string]any{"backup": id, "key_file": keyFile}))
			code, text := callAPI(t, r.ts, "POST", "/api/v1/setup/backup/plan", "", body)
			if code != 200 || !strings.Contains(text, "enabled owner") || !strings.Contains(text, `"refused_code": "server_restore_no_owner"`) {
				t.Fatalf("%s, try %d: plan %d %s", name, try, code, text)
			}
			if code, text := callAPI(t, r.ts, "POST", "/api/v1/setup/backup/restore", "", body); code != 409 || !strings.Contains(text, `"report"`) ||
				!refusalHas(t, text, "server_restore_no_owner", "null") {
				t.Fatalf("%s, try %d: restore %d %s", name, try, code, text)
			}
		}
		if n, _ := o.Store.CountUsers(ctx); n != 0 {
			t.Fatalf("%s: the store took %d users", name, n)
		}
		if h, _ := o.Store.NewBoxHolds(ctx); !h.Empty() {
			t.Fatalf("%s: the store took %s", name, h)
		}
	}
	if restarts.Load() != 0 {
		t.Fatalf("the server restarted %d times", restarts.Load())
	}
}

// Only a server that holds no configured Cube, room or integration starts
// from a backup, since no backup of it is taken first (the security
// review of Block 11): one kept open on purpose with a Cube is refused,
// saying what it holds, and who is in says new_box only where it may.
func TestNewBoxOnlyOnAnEmptyServer(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	file, keyFile := oldBoxBackup(t)
	backup, _ := os.ReadFile(file)
	var me struct {
		Mode   string `json:"mode"`
		NewBox bool   `json:"new_box"`
	}

	empty := startServer(t, withOptions(openBoxOptions(t, t.TempDir())))
	if code := getJSON(t, empty.ts, "", "/api/v1/me", &me); code != 200 || me.Mode != "open" || !me.NewBox {
		t.Fatalf("an empty open server: %d %+v", code, me)
	}

	o := openBoxOptions(t, t.TempDir()) // with stored(), the fake Cube served as the store's row: a Cube
	if err := o.Store.SetKeepOpen(ctx, true, 0); err != nil {
		t.Fatal(err)
	}
	held := startServer(t, withOptions(o), stored())
	me.NewBox, me.Mode = false, ""
	if code := getJSON(t, held.ts, "", "/api/v1/me", &me); code != 200 || me.Mode != "open" || me.NewBox {
		t.Fatalf("an open server with a Cube: %d %+v", code, me)
	}
	body := string(jsonBody(map[string]any{"backup": "01930000-0000-7000-8000-000000000001", "key_file": keyFile}))
	for path, b := range map[string]string{"/api/v1/setup/backup": string(backup), "/api/v1/setup/backup/plan": body, "/api/v1/setup/backup/restore": body,
		"/api/v1/setup/backup/list": `{"kind":"local"}`} {
		if code, text := callAPI(t, held.ts, "POST", path, "", b); code != 409 || !strings.Contains(text, "holds 1 Cube") || !refusalHas(t, text, "new_box_holds", "null") {
			t.Errorf("%s on a server with a Cube: %d %s", path, code, text)
		}
	}
	if left, _ := filepath.Glob(filepath.Join(o.Store.Dir(), ".serverbackup-*")); len(left) > 0 {
		t.Errorf("left in the data directory: %v", left)
	}
}

// A backup handed goes when the first owner is made, and one a server
// before left goes at the start (the security review of Block 11).
func TestNewBoxBackupGoesWithTheWindow(t *testing.T) {
	t.Parallel()
	file, _ := oldBoxBackup(t)
	dir := t.TempDir()
	o := openBoxOptions(t, dir)
	stale := filepath.Join(dir, ".serverbackup-newbox-left")
	if err := os.MkdirAll(stale, 0o700); err != nil {
		t.Fatal(err)
	}
	r := startServer(t, withOptions(o))
	if _, err := os.Stat(stale); err == nil {
		t.Error("the backup a server before left stayed")
	}
	handBackup(t, r, file)
	if left, _ := filepath.Glob(filepath.Join(dir, ".serverbackup-newbox-*")); len(left) != 1 {
		t.Fatalf("the backup held: %v", left)
	}
	if code, text := callAPI(t, r.ts, "POST", "/api/v1/users", "", `{"name":"first","role":"owner","password":"violet harbour quietly turns"}`); code != 201 {
		t.Fatalf("the first owner: %d %s", code, text)
	}
	testkit.Eventually(t, "the backup held gone", func() bool {
		left, _ := filepath.Glob(filepath.Join(dir, ".serverbackup-newbox-*"))
		return len(left) == 0
	})
}
