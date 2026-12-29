// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/serverbackup"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// Without a running serve, store restore acts on the store: its plan
// changes nothing, the restore takes a backup first and removes a user
// added since; a file restores as an id does.
func TestStoreRestoreOnTheStore(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dir := t.TempDir()
	st := storekit.Open(t, dir)
	k, err := serverbackup.GenerateKey(serverbackup.KindX25519)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddServerBackupKey(ctx, store.ServerBackupKey{Label: "laptop", Recipient: k.Recipient.Line, Fingerprint: k.Recipient.Fingerprint, Kind: string(k.Recipient.Kind)}, "", 0); err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddUser(ctx, store.User{Name: "anna", Role: store.RoleOwner}, "x", 0); err != nil {
		t.Fatal(err)
	}
	if _, _, err := st.SetMail(ctx, func(m *store.Mail) error {
		m.On, m.Host, m.From = true, "smtp.example.org", "massimo@example.org"
		return nil
	}, nil, 0); err != nil {
		t.Fatal(err)
	}
	// an address that stands on an account at a provider
	if _, err := st.AddProvider(ctx, store.AuthProvider{Key: "idp", Issuer: "https://idp.example.org", ClientID: "massimo", ClientSecret: "s3cret"}, 0); err != nil {
		t.Fatal(err)
	}
	anna, _, err := st.User(ctx, "anna")
	if err != nil {
		t.Fatal(err)
	}
	identity, err := st.AddSubjectIdentity(ctx, anna.ID, "idp", "sub-anna", 0)
	if err != nil {
		t.Fatal(err)
	}
	if took, err := st.ProviderEmail(ctx, anna.ID, identity.ID, "anna@example.org", st.Now()); err != nil || !took {
		t.Fatal(took, err)
	}
	st.Close()
	// its account unlinked as an older binary does it, which knows no tie: the
	// restore of this state unties the address
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(store.Path(dir)))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE user_identities SET deleted_at = ? WHERE id = ?`, "2026-01-01T00:00:00Z", identity.ID); err != nil {
		t.Fatal(err)
	}
	db.Close()
	keyFile := filepath.Join(t.TempDir(), "key.txt")
	os.WriteFile(keyFile, k.File(time.Now()), 0o600)
	var out bytes.Buffer
	c := &backupCLI{dir: dir, out: &out, log: slog.New(slog.DiscardHandler)}
	if err := c.make(ctx, "", ""); err != nil {
		t.Fatal(err)
	}
	id := strings.Fields(out.String())[1]
	// The file too: the restore's own backup, made the same day, prunes
	// this one from the local target by its retention.
	made, _ := filepath.Glob(filepath.Join(dir, "backups", "*.zip"))
	if len(made) != 1 {
		t.Fatalf("backups %v", made)
	}
	file := filepath.Join(t.TempDir(), "backup.zip")
	if b, err := os.ReadFile(made[0]); err != nil || os.WriteFile(file, b, 0o600) != nil {
		t.Fatal(err)
	}
	reopen := func() *store.Store {
		s, err := store.Open(dir, store.Options{Version: "test", Logger: slog.New(slog.DiscardHandler)})
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	s := reopen()
	s.AddUser(ctx, store.User{Name: "late", Role: store.RoleViewer}, "x", 0)
	// a password the restore changes back: the command's on the store
	// starts no wait for the mail settings (AP Mail v1.0, Block 11)
	if err := s.SetPassword(ctx, "anna", "y", store.FromBox); err != nil {
		t.Fatal(err)
	}
	// a mail that waits
	now := s.Now()
	if _, err := s.NewMail(ctx, store.OutboxMail{MessageID: "<a@example.org>", Kind: store.NoticeKeyMade, Class: store.MailNotice, Recipient: "anna@example.org",
		UserID: anna.ID, GiveUp: now.Add(store.MailGiveUp), NextTry: now, Created: now}, "{}", now, func([]store.OutboxMail) error { return nil }); err != nil {
		t.Fatal(err)
	}
	s.Close()

	out.Reset()
	if err := c.restore(ctx, id, restoreArgs{scopes: []string{"users"}, keyFile: keyFile, plan: true}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "made by this box") || !strings.Contains(out.String(), "users") {
		t.Fatalf("plan:\n%s", out.String())
	}
	s = reopen()
	if _, ok, _ := s.User(ctx, "late"); !ok {
		t.Fatal("the plan changed the store")
	}
	s.Close()
	out.Reset()
	if err := c.restore(ctx, id, restoreArgs{scopes: []string{"users"}, keyFile: keyFile}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "restored users") || !strings.Contains(out.String(), "pinned for 30 days") || !strings.Contains(out.String(), "start it") {
		t.Fatalf("restore:\n%s", out.String())
	}
	for _, line := range []string{"mail is off until it is switched on again on the Mail settings card; 1 mails wait", "addresses of 1 users no longer stand"} {
		if !strings.Contains(out.String(), line) {
			t.Errorf("no %q in:\n%s", line, out.String())
		}
	}
	s = reopen()
	defer s.Close()
	if _, ok, _ := s.User(ctx, "late"); ok {
		t.Fatal("a user added since stayed")
	}
	if at, err := s.PasswordMailFrom(ctx, anna.ID); err != nil || !at.IsZero() {
		t.Errorf("a restore on the box: anna's password counts from %v: %v", at, err)
	}
	// the command's restore switches mail off too
	if off, err := s.MailRestore(ctx); err != nil || !off.Off || off.Logged {
		t.Errorf("mail after the restore: %+v %v", off, err)
	}
	if m, _, err := s.Mail(ctx); err != nil || m.On {
		t.Errorf("mail stayed on: %v %v", m.On, err)
	}
	if err := c.restore(ctx, id, restoreArgs{scopes: []string{"bogus"}, keyFile: keyFile}); err == nil || !strings.Contains(err.Error(), "no scope") {
		t.Fatalf("a bogus scope: %v", err)
	}
	if err := c.restore(ctx, id, restoreArgs{scopes: []string{"users"}, keyFile: filepath.Join(dir, "none")}); err == nil {
		t.Fatal("no key file")
	}
	// Beside a serve it did not find, which has the store open (s here),
	// the restore is refused, and so it is while another job runs.
	if err := c.restore(ctx, file, restoreArgs{scopes: []string{"users"}, keyFile: keyFile}); !errors.Is(err, store.ErrInUse) {
		t.Fatalf("beside an open store: %v", err)
	}
	unlock, err := serverbackup.LockJobs(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	c.lockWait = 100 * time.Millisecond
	if err := c.restore(ctx, file, restoreArgs{scopes: []string{"users"}, keyFile: keyFile}); err == nil || !strings.Contains(err.Error(), "another job") {
		t.Fatalf("beside another job: %v", err)
	}
}

// With a running serve, store restore goes through its API: a file
// uploaded first, then its plan and its restore, the key in the body;
// the server's restart is said.
func TestStoreRestoreThroughServe(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	const uuid = "01a21e07-8cd9-72f9-a4b2-54277e08f80e"
	var mu sync.Mutex
	var seen []string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		seen = append(seen, r.Method+" "+r.URL.Path+" "+strings.TrimSpace(string(body)))
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch r.Method + " " + r.URL.Path {
		case "GET /api/v1/server-backups":
			json.NewEncoder(w).Encode(map[string]any{"backups": []any{}})
		case "POST /api/v1/server-backups/upload":
			w.WriteHeader(201)
			json.NewEncoder(w).Encode(map[string]any{"backup": map[string]any{"uuid": uuid, "copies": []any{map[string]any{"target": "t-local"}}}})
		case "DELETE /api/v1/server-backups/" + uuid + "/copies/t-local":
			json.NewEncoder(w).Encode(map[string]any{"ok": true})
		case "POST /api/v1/server-backups/" + uuid + "/restore/plan":
			json.NewEncoder(w).Encode(map[string]any{"backup": map[string]any{"uuid": uuid, "schema": 100}, "identity": map[string]any{"this_box": false, "fingerprint": "SHA256:x", "answers": true},
				"scopes": []string{"users"}, "report": map[string]any{"tables": []any{map[string]any{"scope": "users", "table": "users", "restored": 2, "replaced": 1, "removed": 1}}}})
		case "POST /api/v1/server-backups/" + uuid + "/restore":
			if strings.Contains(string(body), `"cube:KEQ0000000"`) {
				w.WriteHeader(409)
				json.NewEncoder(w).Encode(map[string]any{"error": "store: the backup's rows name rows of other scopes", "code": "missing",
					"report": map[string]any{"missing": []any{map[string]any{"table": "users", "uuid": "u-1", "name": "bob", "by": "commands"}}}})
				return
			}
			json.NewEncoder(w).Encode(map[string]any{"restart": map[string]any{"started": true, "by": "systemd"}, "before_backup": uuid, "scopes": []string{"users"}})
		default:
			w.WriteHeader(404)
			json.NewEncoder(w).Encode(map[string]string{"error": "no such route"})
		}
	}))
	defer ts.Close()
	k, _ := serverbackup.GenerateKey(serverbackup.KindX25519)
	d := t.TempDir()
	keyFile, backup := filepath.Join(d, "key.txt"), filepath.Join(d, "backup.zip")
	os.WriteFile(keyFile, k.File(time.Now()), 0o600)
	os.WriteFile(backup, []byte("a backup"), 0o600)
	var out bytes.Buffer
	c := &backupCLI{dir: t.TempDir(), api: &serveAPI{base: ts.URL, token: "tok", client: ts.Client()}, out: &out}
	if err := c.restore(ctx, backup, restoreArgs{scopes: []string{"users"}, keyFile: keyFile, plan: true}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "uploaded") || !strings.Contains(out.String(), "another box (SHA256:x), which still answers") || !strings.Contains(out.String(), "2 from the backup, 1 replaced, 1 removed") ||
		!strings.Contains(out.String(), "the upload removed again") {
		t.Fatalf("plan:\n%s", out.String())
	}
	out.Reset()
	if err := c.restore(ctx, backup, restoreArgs{scopes: []string{"cube:KEQ0000000"}, keyFile: keyFile}); err == nil || !strings.Contains(out.String(), "users bob (u-1), named by commands") {
		t.Fatalf("a refusal %v:\n%s", err, out.String())
	}
	out.Reset()
	if err := c.restore(ctx, backup, restoreArgs{scopes: []string{"users"}, keyFile: keyFile, identity: true}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "the server restarts (systemd)") {
		t.Fatalf("restore:\n%s", out.String())
	}
	mu.Lock()
	got := strings.Join(seen, "\n")
	mu.Unlock()
	for _, want := range []string{"POST /api/v1/server-backups/upload a backup", `"take_identity":true`, `"scopes":["users"]`, `"key_file":"# created:`,
		"DELETE /api/v1/server-backups/" + uuid + "/copies/t-local"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %s in\n%s", want, got)
		}
	}
	if _, err := os.Stat(filepath.Join(c.dir, store.FileName)); err == nil {
		t.Fatal("a store made beside the serve")
	}
}

// A new box, a store without a regular user, a key or data, restores
// on the store without a backup of itself first, says so on standard
// error, and takes the old box's users; a store with a key and still no
// user takes its backup first, as one with users does, and says nothing
// of a new box.
func TestStoreRestoreNewBox(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	old := storekit.Open(t, "")
	if _, err := old.AddUser(ctx, store.User{Name: "olga", Role: store.RoleOwner}, "x", 0); err != nil {
		t.Fatal(err)
	}
	k, err := serverbackup.GenerateKey(serverbackup.KindX25519)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "old-box.zip")
	if _, err := serverbackup.Write(ctx, serverbackup.Inputs{Store: old, Trigger: serverbackup.TriggerManual, Version: "test", KeyInBackups: true}, []serverbackup.Recipient{k.Recipient}, file); err != nil {
		t.Fatal(err)
	}
	keyFile := filepath.Join(t.TempDir(), "key.txt")
	os.WriteFile(keyFile, k.File(time.Now()), 0o600)
	restore := func(dir string) (string, string, error) {
		var out, notes bytes.Buffer
		c := &backupCLI{dir: dir, out: &out, notesTo: &notes, log: slog.New(slog.DiscardHandler)}
		err := c.restore(ctx, file, restoreArgs{scopes: []string{"all"}, keyFile: keyFile})
		return out.String(), notes.String(), err
	}
	look := func(dir string) (bool, int) {
		st, err := store.Open(dir, store.Options{Version: "test", Logger: slog.New(slog.DiscardHandler)})
		if err != nil {
			t.Fatal(err)
		}
		defer st.Close()
		_, ok, _ := st.User(ctx, "olga")
		bs, _ := st.ServerBackups(ctx)
		return ok, len(bs)
	}

	fresh := t.TempDir()
	storekit.Box(t, fresh).Close()
	out, notes, err := restore(fresh)
	if err != nil || !strings.Contains(notes, newBoxNote) || !strings.Contains(out, "restored settings, users") || strings.Contains(out, "pinned") {
		t.Fatalf("a new box: %v\n%s\nnotes: %s", err, out, notes)
	}
	if olga, backups := look(fresh); !olga || backups != 0 {
		t.Errorf("a new box: olga %v, %d backups of the store", olga, backups)
	}

	keyed := t.TempDir()
	storekit.Box(t, keyed).Close()
	st := storekit.Open(t, keyed)
	own, _ := serverbackup.GenerateKey(serverbackup.KindX25519)
	if _, err := st.AddServerBackupKey(ctx, store.ServerBackupKey{Label: "own", Recipient: own.Recipient.Line, Fingerprint: own.Recipient.Fingerprint, Kind: string(own.Recipient.Kind)}, "", 0); err != nil {
		t.Fatal(err)
	}
	st.Close()
	out, notes, err = restore(keyed)
	if err != nil || notes != "" || !strings.Contains(out, "pinned for 30 days") {
		t.Fatalf("a store with a key: %v\n%s\nnotes: %s", err, out, notes)
	}
	if olga, backups := look(keyed); !olga || backups != 1 {
		t.Errorf("a store with a key: olga %v, %d backups of the store", olga, backups)
	}

	// A store with a Cube and neither a user nor a key is no new box (the
	// security review of Block 11): it takes its backup first, which needs
	// a key, and so refuses, changing nothing.
	cubed := t.TempDir()
	storekit.Box(t, cubed).Close()
	st = storekit.Open(t, cubed)
	if _, err := st.AddCube(ctx, store.Cube{Serial: "KEQ0000001", Configured: true, Source: store.SourceUI}, 0); err != nil {
		t.Fatal(err)
	}
	st.Close()
	if _, notes, err := restore(cubed); !errors.Is(err, serverbackup.ErrNoKey) || notes != "" {
		t.Fatalf("a store with a Cube: %v, notes: %s", err, notes)
	}
	if olga, _ := look(cubed); olga {
		t.Error("a store with a Cube took the backup's users")
	}
}

// Through a new box's serve, open and without a key, store restore goes
// by the first owner's window's routes: the file handed, its restore of
// every scope without scopes in the body, the note on standard error; a
// backup's id and fewer scopes are refused before anything is sent.
func TestStoreRestoreNewBoxThroughServe(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	var mu sync.Mutex
	var seen []string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		seen = append(seen, r.Method+" "+r.URL.Path+" "+strings.TrimSpace(string(body)))
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch r.Method + " " + r.URL.Path {
		case "GET /api/v1/me":
			json.NewEncoder(w).Encode(map[string]any{"mode": "open", "new_box": true})
		case "GET /api/v1/server-backups":
			json.NewEncoder(w).Encode(map[string]any{"backups": []any{}, "keys": 0})
		case "POST /api/v1/setup/backup":
			json.NewEncoder(w).Encode(map[string]any{"backup": map[string]any{"uuid": "01a21e07-8cd9-72f9-a4b2-54277e08f80e"}})
		case "POST /api/v1/setup/backup/restore":
			json.NewEncoder(w).Encode(map[string]any{"restart": map[string]any{"started": true, "by": "systemd"}, "scopes": serverbackup.Scopes})
		default:
			w.WriteHeader(404)
			json.NewEncoder(w).Encode(map[string]string{"error": "no such route"})
		}
	}))
	defer ts.Close()
	k, _ := serverbackup.GenerateKey(serverbackup.KindX25519)
	d := t.TempDir()
	keyFile, backup := filepath.Join(d, "key.txt"), filepath.Join(d, "backup.zip")
	os.WriteFile(keyFile, k.File(time.Now()), 0o600)
	os.WriteFile(backup, []byte("a backup"), 0o600)
	var out, notes bytes.Buffer
	c := &backupCLI{dir: t.TempDir(), api: &serveAPI{base: ts.URL, client: ts.Client()}, out: &out, notesTo: &notes}
	if err := c.restore(ctx, backup, restoreArgs{scopes: []string{"users"}, keyFile: keyFile}); err == nil || !strings.Contains(err.Error(), "-scope all") {
		t.Fatalf("fewer scopes: %v", err)
	}
	if err := c.restore(ctx, "01a21e07", restoreArgs{scopes: []string{"all"}, keyFile: keyFile}); err == nil || !strings.Contains(err.Error(), "give the file") {
		t.Fatalf("a backup's id: %v", err)
	}
	if err := c.restore(ctx, backup, restoreArgs{scopes: []string{"all"}, keyFile: keyFile}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "handed") || !strings.Contains(out.String(), "the server restarts (systemd)") || !strings.Contains(notes.String(), newBoxNote) {
		t.Fatalf("restore:\n%s\nnotes: %s", out.String(), notes.String())
	}
	mu.Lock()
	got := strings.Join(seen, "\n")
	mu.Unlock()
	if !strings.Contains(got, "POST /api/v1/setup/backup a backup") || !strings.Contains(got, `POST /api/v1/setup/backup/restore {"backup":"01a21e07-8cd9-72f9-a4b2-54277e08f80e","env":false,"key_file":"# created:`) ||
		strings.Contains(got, `"scopes"`) || strings.Contains(got, "/api/v1/server-backups/upload") || strings.Count(got, "POST /api/v1/setup/backup ") != 1 {
		t.Errorf("requests:\n%s", got)
	}
}

// A backup from before the box's key gives users and sign-in only with
// -force and only once the list of what comes back is confirmed by its
// own words; without them nothing of the store changes (the owner's
// decision of 2026-12-16, D47-B).
func TestStoreRestoreAfterNewKey(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dir := t.TempDir()
	st := storekit.Open(t, dir)
	k, err := serverbackup.GenerateKey(serverbackup.KindX25519)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddServerBackupKey(ctx, store.ServerBackupKey{Label: "laptop", Recipient: k.Recipient.Line, Fingerprint: k.Recipient.Fingerprint, Kind: string(k.Recipient.Kind)}, "", 0); err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddUser(ctx, store.User{Name: "anna", Role: store.RoleOwner}, "anna's secret", 0); err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddUser(ctx, store.User{Name: "bob", Role: store.RoleViewer}, "bob's secret", 0); err != nil {
		t.Fatal(err)
	}
	st.Close()
	keyFile := filepath.Join(t.TempDir(), "key.txt")
	os.WriteFile(keyFile, k.File(time.Now()), 0o600)
	var out bytes.Buffer
	c := &backupCLI{dir: dir, out: &out, log: slog.New(slog.DiscardHandler), notesTo: io.Discard}
	if err := c.make(ctx, "", ""); err != nil {
		t.Fatal(err)
	}
	made, _ := filepath.Glob(filepath.Join(dir, "backups", "*.zip"))
	if len(made) != 1 {
		t.Fatalf("backups %v", made)
	}
	file := filepath.Join(t.TempDir(), "backup.zip")
	if b, err := os.ReadFile(made[0]); err != nil || os.WriteFile(file, b, 0o600) != nil {
		t.Fatal(err)
	}
	alone, err := store.OpenAlone(dir, store.Options{Version: "test", Logger: slog.New(slog.DiscardHandler)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := alone.NewKey(ctx); err != nil {
		t.Fatal(err)
	}
	if err := alone.DeleteUser(ctx, "bob", 0); err != nil {
		t.Fatal(err)
	}
	alone.Close()

	restore := func(input string, force bool) (string, error) {
		out.Reset()
		c.in = strings.NewReader(input)
		err := c.restore(ctx, file, restoreArgs{scopes: []string{"users"}, keyFile: keyFile, force: force})
		return out.String(), err
	}
	bob := func() bool {
		t.Helper()
		s := storekit.Open(t, dir)
		defer s.Close()
		_, ok, err := s.User(ctx, "bob")
		if err != nil {
			t.Fatal(err)
		}
		return ok
	}
	if _, err := restore("restore accounts\n", false); err == nil || !strings.Contains(err.Error(), "-force") || bob() {
		t.Fatalf("without -force: %v", err)
	}
	// the confirmation is typed at a terminal: a pipe or a file gives none
	if _, err := restore("restore accounts\n", true); err == nil || !strings.Contains(err.Error(), "terminal") || bob() {
		t.Fatalf("piped: %v", err)
	}
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer pr.Close()
	pw.WriteString("restore accounts\n")
	pw.Close()
	c.in = pr
	if err := c.restore(ctx, file, restoreArgs{scopes: []string{"users"}, keyFile: keyFile, force: true}); err == nil || !strings.Contains(err.Error(), "terminal") || bob() {
		t.Fatalf("a pipe: %v", err)
	}
	c.isTerminal = func(io.Reader) bool { return true }
	for _, no := range []string{"", "y\n", "yes\n"} {
		got, err := restore(no, true)
		if err == nil || !strings.Contains(err.Error(), "nothing is changed") || bob() {
			t.Fatalf("answered %q: %v", no, err)
		}
		if !strings.Contains(got, "bob") || !strings.Contains(got, "role viewer") || strings.Contains(got, "anna") {
			t.Fatalf("it does not list what comes back:\n%s", got)
		}
	}
	got, err := restore("restore accounts\n", true)
	if err != nil || !bob() {
		t.Fatalf("confirmed: %v\n%s", err, got)
	}
	// the units, asked for, are not taken and not named as restored
	out.Reset()
	c.in = pipe(t, "restore accounts\n")
	if err := c.restore(ctx, file, restoreArgs{scopes: []string{"users", "units"}, keyFile: keyFile, force: true}); err != nil {
		t.Fatalf("users and units: %v\n%s", err, out.String())
	}
	if !strings.Contains(out.String(), "restored users (") || !strings.Contains(out.String(), "heating units are not restored") {
		t.Errorf("users and units:\n%s", out.String())
	}
	// the units alone are refused, with no backup taken first
	taken, _ := filepath.Glob(filepath.Join(dir, "backups", "*.zip"))
	out.Reset()
	err = c.restore(ctx, file, restoreArgs{scopes: []string{"units"}, keyFile: keyFile})
	if !errors.Is(err, serverbackup.ErrRestrictedUnitsOnly) || strings.Contains(out.String(), "restored") {
		t.Fatalf("units alone: %v\n%s", err, out.String())
	}
	if after, _ := filepath.Glob(filepath.Join(dir, "backups", "*.zip")); len(after) != len(taken) {
		t.Errorf("units alone took a backup: %v", after)
	}
	out.Reset()
	if err := c.restore(ctx, file, restoreArgs{scopes: []string{"units"}, keyFile: keyFile, plan: true}); err != nil ||
		!strings.Contains(out.String(), "refused: "+serverbackup.ErrRestrictedUnitsOnly.Error()) {
		t.Errorf("the plan of units alone: %v\n%s", err, out.String())
	}
	out.Reset()
	if err := c.restore(ctx, file, restoreArgs{keyFile: keyFile, plan: true}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "from before this box's key") {
		t.Errorf("the plan does not say so:\n%s", out.String())
	}
}

// pipe is a reader that gives input once.
func pipe(t *testing.T, input string) io.Reader {
	t.Helper()
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pr.Close() })
	pw.WriteString(input)
	pw.Close()
	return pr
}

// Through serve the confirmation is asked on the plan's list and goes to
// the server with the restore.
func TestStoreRestoreAfterNewKeyThroughServe(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	const uuid = "01a21e07-8cd9-72f9-a4b2-54277e08f80e"
	var mu sync.Mutex
	var restored []string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		switch r.Method + " " + r.URL.Path {
		case "GET /api/v1/server-backups":
			json.NewEncoder(w).Encode(map[string]any{"backups": []any{map[string]any{"uuid": uuid}}})
		case "POST /api/v1/server-backups/" + uuid + "/restore/plan":
			json.NewEncoder(w).Encode(map[string]any{"backup": map[string]any{"uuid": uuid}, "scopes": []string{"users"}, "restricted": true,
				"report": map[string]any{"accounts_only": map[string]any{"hash": "abc123",
					"accounts":     []any{map[string]any{"name": "bob", "display_name": "B\r\x1b[2Kob", "role": "viewer", "role_name": "Seer", "new_role": true}},
					"integrations": []any{map[string]any{"name": "Home\n  nothing else", "kind": "home_assistant", "url": "https://ha.example.invalid", "users": []string{"Home"}}},
					"providers":    []any{map[string]any{"key": "idp", "name": "Example", "issuer": "https://id.example.invalid", "client_id": "massimo"}}}}})
		case "POST /api/v1/server-backups/" + uuid + "/restore":
			if !strings.Contains(string(body), "accounts_confirm") {
				w.WriteHeader(409)
				json.NewEncoder(w).Encode(map[string]any{"error": "store: confirm the list", "code": "server_restore_accounts_unconfirmed"})
				return
			}
			mu.Lock()
			restored = append(restored, string(body))
			mu.Unlock()
			json.NewEncoder(w).Encode(map[string]any{"restart": map[string]any{"started": true, "by": "systemd"}, "scopes": []string{"users"}})
		default:
			w.WriteHeader(404)
			json.NewEncoder(w).Encode(map[string]string{"error": "no such route"})
		}
	}))
	defer ts.Close()
	k, _ := serverbackup.GenerateKey(serverbackup.KindX25519)
	keyFile := filepath.Join(t.TempDir(), "key.txt")
	os.WriteFile(keyFile, k.File(time.Now()), 0o600)
	var out bytes.Buffer
	c := &backupCLI{dir: t.TempDir(), api: &serveAPI{base: ts.URL, client: ts.Client()}, out: &out, log: slog.New(slog.DiscardHandler), notesTo: io.Discard}
	c.in = strings.NewReader("")
	if err := c.restore(ctx, uuid, restoreArgs{scopes: []string{"users"}, keyFile: keyFile}); err == nil || !strings.Contains(err.Error(), "-force") {
		t.Fatalf("without -force: %v", err)
	}
	c.isTerminal = func(io.Reader) bool { return true }
	c.in = strings.NewReader("restore accounts\n")
	if err := c.restore(ctx, uuid, restoreArgs{scopes: []string{"users"}, keyFile: keyFile, force: true}); err != nil {
		t.Fatalf("confirmed: %v\n%s", err, out.String())
	}
	mu.Lock()
	defer mu.Unlock()
	if len(restored) != 1 || !strings.Contains(restored[0], `"accounts_confirm":"abc123"`) {
		t.Errorf("sent %v", restored)
	}
	if got := out.String(); strings.ContainsAny(got, "\r\x1b") || strings.Contains(got, "\n  nothing else") || !strings.Contains(got, "Seer") ||
		!strings.Contains(got, "without any right") || !strings.Contains(got, "https://ha.example.invalid") {
		t.Errorf("the list:\n%q", got)
	}
	if !strings.Contains(out.String(), "https://id.example.invalid") || !strings.Contains(out.String(), "massimo") {
		t.Errorf("the provider is not listed:\n%s", out.String())
	}
}

// On the store, a restore of a backup from before every password was
// removed says so, in its plan and its outcome, and brings none back.
func TestStoreRestoreAfterInvalidation(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dir := t.TempDir()
	st := storekit.Open(t, dir)
	k, err := serverbackup.GenerateKey(serverbackup.KindX25519)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddServerBackupKey(ctx, store.ServerBackupKey{Label: "laptop", Recipient: k.Recipient.Line, Fingerprint: k.Recipient.Fingerprint, Kind: string(k.Recipient.Kind)}, "", 0); err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddUser(ctx, store.User{Name: "anna", Role: store.RoleOwner}, "anna's secret", 0); err != nil {
		t.Fatal(err)
	}
	st.Close()
	keyFile := filepath.Join(t.TempDir(), "key.txt")
	os.WriteFile(keyFile, k.File(time.Now()), 0o600)
	var out bytes.Buffer
	c := &backupCLI{dir: dir, out: &out, log: slog.New(slog.DiscardHandler)}
	if err := c.make(ctx, "", ""); err != nil {
		t.Fatal(err)
	}
	id := strings.Fields(out.String())[1]
	st = storekit.Open(t, dir)
	if _, err := st.RemoveAllPasswords(ctx); err != nil {
		t.Fatal(err)
	}
	st.Close()
	for _, plan := range []bool{true, false} {
		out.Reset()
		if err := c.restore(ctx, id, restoreArgs{scopes: []string{"users"}, keyFile: keyFile, plan: plan}); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out.String(), "passwords from this backup are not restored") || strings.Contains(out.String(), "API keys from this backup") {
			t.Fatalf("plan %v:\n%s", plan, out.String())
		}
	}
	st = storekit.Open(t, dir)
	if err := st.CheckPassword(ctx, "anna", "anna's secret"); err == nil {
		t.Error("the password from before came back")
	}
}
