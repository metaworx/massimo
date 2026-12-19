// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/serverbackup"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// keyFileRig is a server whose store has a key of the backups already,
// started without the option that puts the key file into the backups.
func keyFileRig(t *testing.T, withKey bool) *rig {
	t.Helper()
	o := storeOptions(t, t.TempDir(), "secret")
	o.ServerBackupNoCatchUp = true
	if withKey {
		k, err := serverbackup.GenerateKey(serverbackup.KindX25519)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := o.Store.AddServerBackupKey(t.Context(), store.ServerBackupKey{Label: "laptop", Recipient: k.Recipient.Line, Fingerprint: k.Recipient.Fingerprint, Kind: string(k.Recipient.Kind)}, "", 0); err != nil {
			t.Fatal(err)
		}
	}
	return startServer(t, withOptions(o), withLog(nil), quiet())
}

// keyFileLines are how often the log said the warning and its settling.
func keyFileLines(r *rig) (warned, settled int) {
	return r.log.Count(0, testkit.MsgAt(slog.LevelWarn, keyFileMessage)), r.log.Count(0, testkit.Msg(keyFileOKMessage))
}

// keyFileAlert is the open alert of the warning, none where there is none.
func keyFileAlert(t *testing.T, r *rig) (logAlert, bool) {
	t.Helper()
	if err := r.st.FlushEvents(t.Context()); err != nil {
		t.Fatal(err)
	}
	var out logAlertsView
	if code := getJSON(t, r.ts, "secret", "/api/v1/log/alerts", &out); code != 200 {
		t.Fatalf("the alerts: %d", code)
	}
	i := slices.IndexFunc(out.Alerts, func(a logAlert) bool { return a.Kind == "key_file" })
	if i < 0 {
		return logAlert{}, false
	}
	return out.Alerts[i], true
}

// keyFileAudits counts the audit rows of the warning.
func keyFileAudits(t *testing.T, r *rig) int {
	t.Helper()
	rows, err := r.st.AuditList(t.Context(), time.Time{}, 1000, "")
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, a := range rows {
		if a.Action == actionKeyFileWarning {
			n++
		}
	}
	return n
}

// The first start without the option on a store that has a key of the
// backups raises the warning once, as the log's line at warn, an alert,
// an audit row and the backups' answer; the standard settle of a log
// alert does not settle it, a holder of backup.server does, once, and the
// settling is a line too.
func TestKeyFileWarningFirstStart(t *testing.T) {
	t.Parallel()
	r := keyFileRig(t, true)
	if w, s := keyFileLines(r); w != 1 || s != 0 {
		t.Fatalf("the log said %d warnings and %d settled: %v", w, s, r.log.Since(0, nil))
	}
	said := r.log.Since(0, testkit.MsgAt(slog.LevelWarn, keyFileMessage, "kind", "key_file", "occasion", store.OccasionFirstStart))
	if len(said) != 1 {
		t.Fatalf("serve's line: %v", r.log.Since(0, nil))
	}
	a, ok := keyFileAlert(t, r)
	if !ok || a.Level != "warn" {
		t.Fatalf("the alert: %+v %v", a, ok)
	}
	if n := keyFileAudits(t, r); n != 1 {
		t.Errorf("%d audit rows", n)
	}
	var list struct {
		KeyFile keyFileView `json:"key_file"`
	}
	if code := getJSON(t, r.ts, "secret", "/api/v1/server-backups", &list); code != 200 || !list.KeyFile.Warning || list.KeyFile.InBackups || list.KeyFile.Occasion != store.OccasionFirstStart {
		t.Errorf("the backups' answer: %d %+v", code, list.KeyFile)
	}
	// the warning says, everywhere, that the backups made before hold the key file
	for what, text := range map[string]string{"the log line": keyFileMessage, "the answer's note": list.KeyFile.Note} {
		if !strings.Contains(text, "any backup made before still holds the key file") || !strings.Contains(text, "the box's CA included") || !strings.Contains(text, "a new key") {
			t.Errorf("%s does not say that the backups made before hold the key file: %q", what, text)
		}
	}
	if rows, err := r.st.AuditList(t.Context(), time.Time{}, 1000, ""); err != nil {
		t.Fatal(err)
	} else {
		for _, a := range rows {
			if a.Action == actionKeyFileWarning && !strings.Contains(string(a.Detail), "any backup made before still holds the key file") {
				t.Errorf("the audit row does not say it: %s", a.Detail)
			}
		}
	}

	// the same start again, or a restart: raised no second time
	r.s.checkKeyFile(t.Context())
	if w, _ := keyFileLines(r); w != 1 || keyFileAudits(t, r) != 1 {
		t.Errorf("raised again: %d lines", w)
	}

	// a person's settle of the alert does not settle it
	if code, text := callAPI(t, r.ts, "POST", fmt.Sprintf("/api/v1/log/alerts/%d/settle", a.ID), "secret", ""); code != 409 || !strings.Contains(text, "alert_settled_otherwise") {
		t.Errorf("the log's settle: %d %s", code, text)
	}
	if w, err := r.st.KeyWarning(t.Context()); err != nil || !w.Open {
		t.Errorf("the log's settle settled it: %+v %v", w, err)
	}
	if _, ok := keyFileAlert(t, r); !ok {
		t.Error("the alert is gone")
	}

	// a holder of backup.server settles it, once
	code, text := callAPI(t, r.ts, "POST", "/api/v1/server-backups/key-file/settle", "secret", "")
	if code != 200 || !strings.Contains(text, `"settled": true`) {
		t.Fatalf("settle: %d %s", code, text)
	}
	if _, ok := keyFileAlert(t, r); ok {
		t.Error("the alert stays after the settle")
	}
	if _, s := keyFileLines(r); s != 1 {
		t.Errorf("%d settled lines", s)
	}
	var ok2 []map[string]any
	if code := getJSON(t, r.ts, "secret", "/api/v1/log?kind=key_file_ok", &ok2); code != 200 || len(ok2) != 1 {
		t.Fatalf("the log: %d %v", code, ok2)
	}
	if b, _ := json.Marshal(ok2[0]["summary"]); !strings.Contains(string(b), `"how":"hand"`) {
		t.Errorf("the settled line: %s", b)
	}
	if code, text := callAPI(t, r.ts, "POST", "/api/v1/server-backups/key-file/settle", "secret", ""); code != 200 || !strings.Contains(text, `"settled": false`) {
		t.Errorf("settle twice: %d %s", code, text)
	}
	// and a new start raises nothing: the occasion came once
	r.s.checkKeyFile(t.Context())
	if w, _ := keyFileLines(r); w != 1 {
		t.Errorf("raised again after the settle: %d", w)
	}
}

// A start with the option settles an open warning, and says so; with it a
// store that has a key raises none; and the option gone, by a start
// without it after one that had it, raises it again, once.
func TestKeyFileWarningOptionComesAndGoes(t *testing.T) {
	t.Parallel()
	r := keyFileRig(t, true)
	if _, ok := keyFileAlert(t, r); !ok {
		t.Fatal("no warning at the first start")
	}
	r.s.opts.KeyInBackups = true
	r.s.checkKeyFile(t.Context())
	if _, s := keyFileLines(r); s != 1 {
		t.Fatalf("%d settled lines: %v", s, r.log.Since(0, nil))
	}
	if _, ok := keyFileAlert(t, r); ok {
		t.Error("the option left the alert open")
	}
	if on, _ := r.st.KeyInBackups(t.Context()); !on {
		t.Error("the record does not say the option is on")
	}
	var list struct {
		KeyFile keyFileView `json:"key_file"`
	}
	if getJSON(t, r.ts, "secret", "/api/v1/server-backups", &list); !list.KeyFile.InBackups || list.KeyFile.Warning {
		t.Errorf("the answer with the option: %+v", list.KeyFile)
	}
	// with the option nothing is raised, however often it starts
	r.s.checkKeyFile(t.Context())
	if w, _ := keyFileLines(r); w != 1 {
		t.Errorf("%d warnings with the option", w)
	}
	// the option gone
	r.s.opts.KeyInBackups = false
	r.s.checkKeyFile(t.Context())
	if w, _ := keyFileLines(r); w != 2 {
		t.Fatalf("the option gone raised %d warnings in all: %v", w, r.log.Since(0, nil))
	}
	if said := r.log.Since(0, testkit.MsgAt(slog.LevelWarn, keyFileMessage, "occasion", store.OccasionOptionGone)); len(said) != 1 {
		t.Errorf("the occasion: %v", r.log.Since(0, nil))
	}
	r.s.checkKeyFile(t.Context())
	if w, _ := keyFileLines(r); w != 2 {
		t.Errorf("raised again by the next start: %d", w)
	}
	if n := keyFileAudits(t, r); n != 2 {
		t.Errorf("%d audit rows", n)
	}
}

// The first backup configuration of a box that starts without the option
// raises the warning, on a target as on a key, once; a box with no
// configuration raises none at its start; a new key (a mark in the store
// by a command with the server stopped) is written at the next start.
func TestKeyFileWarningFirstConfigAndNewKey(t *testing.T) {
	t.Parallel()
	r := keyFileRig(t, false)
	if w, _ := keyFileLines(r); w != 0 {
		t.Fatalf("a box without a backup configuration warned: %v", r.log.Since(0, nil))
	}
	if code, text := callAPI(t, r.ts, "POST", "/api/v1/server-backup-targets", "secret", `{"name":"nas","kind":"local","config":{"path":"nas"},"retention":{"last":5}}`); code != 201 {
		t.Fatalf("the target: %d %s", code, text)
	}
	if said := r.log.Since(0, testkit.MsgAt(slog.LevelWarn, keyFileMessage, "occasion", store.OccasionFirstConfig)); len(said) != 1 {
		t.Fatalf("the first configuration: %v", r.log.Since(0, nil))
	}
	if _, ok := keyFileAlert(t, r); !ok {
		t.Error("no alert")
	}
	// settled by hand, a key added then raises nothing: it came once
	callAPI(t, r.ts, "POST", "/api/v1/server-backups/key-file/settle", "secret", "")
	if code, text := callAPI(t, r.ts, "POST", "/api/v1/server-backup-keys", "secret", `{"label":"laptop","make":"classic"}`); code != 201 {
		t.Fatalf("the key: %d %s", code, text)
	}
	if w, _ := keyFileLines(r); w != 1 {
		t.Errorf("%d warnings", w)
	}
	// a new key file, marked in the store, is written at the next start,
	// raising an open warning again
	if raised, err := r.st.RaiseKeyWarning(t.Context(), store.OccasionNewKey); err != nil || !raised {
		t.Fatalf("mark: %v %v", raised, err)
	}
	r.s.checkKeyFile(t.Context())
	r.s.checkKeyFile(t.Context())
	if said := r.log.Since(0, testkit.MsgAt(slog.LevelWarn, keyFileNewKeyMessage, "occasion", store.OccasionNewKey)); len(said) != 1 {
		t.Errorf("the new key: %v", r.log.Since(0, nil))
	}
	if w, err := r.st.KeyWarning(t.Context()); err != nil || !w.Open || w.Pending {
		t.Errorf("the state: %+v %v", w, err)
	}
}

// The standard routes see the warning's kinds: both are kinds of the log,
// the line that settles is not an alert, and a person without
// backup.server may not settle the warning.
func TestKeyFileSettleNeedsBackupServer(t *testing.T) {
	t.Parallel()
	r := keyFileRig(t, true)
	user := userToken(t, r.st, "guest", store.RoleGuest)
	// a guest is scoped: the route is no route of its own (404, as a path none
	// serves), and a viewer, unscoped, lacks backup.server (403)
	if code, _ := callAPI(t, r.ts, "POST", "/api/v1/server-backups/key-file/settle", user, ""); code != 404 {
		t.Errorf("a guest settled it: %d, want the mux's 404 of a scoped principal", code)
	}
	viewer := userToken(t, r.st, "viewer", store.RoleViewer)
	if code, _ := callAPI(t, r.ts, "POST", "/api/v1/server-backups/key-file/settle", viewer, ""); code != 403 {
		t.Errorf("a viewer settled it: %d", code)
	}
	if w, _ := r.st.KeyWarning(t.Context()); !w.Open {
		t.Error("the warning was settled by a guest")
	}
	for _, k := range []string{"key_file", "key_file_ok"} {
		if !slices.Contains(eventKinds, k) {
			t.Errorf("%s is not a kind", k)
		}
	}
}

// The first start after a new key (store.NewKey) logs the new keys'
// fingerprints, once, and writes the warning's line for a new key file.
func TestKeyFileAfterANewKey(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	st := storekit.Open(t, dir)
	st.Close()
	alone, err := store.OpenAlone(dir, store.Options{Version: "test", Logger: slog.New(slog.DiscardHandler)})
	if err != nil {
		t.Fatal(err)
	}
	rep, err := alone.NewKey(t.Context())
	alone.Close()
	if err != nil {
		t.Fatal(err)
	}
	o := storeOptions(t, dir, "secret")
	o.ServerBackupNoCatchUp = true
	r := startServer(t, withOptions(o), withLog(nil), quiet())
	said := testkit.Msg("store: the box has a new key file", "ca", rep.After.CA, "signing", rep.After.Signing, "opaque", rep.After.Opaque)
	if n := r.log.Count(0, said); n != 1 {
		t.Errorf("%d lines of the new keys: %v", n, r.log.Since(0, nil))
	}
	if n := r.log.Count(0, testkit.MsgAt(slog.LevelWarn, keyFileNewKeyMessage, "occasion", store.OccasionNewKey)); n != 1 {
		t.Errorf("%d warnings of a new key file: %v", n, r.log.Since(0, nil))
	}
	r.s.checkKeyFile(t.Context())
	if n := r.log.Count(0, said); n != 1 {
		t.Errorf("logged %d times", n)
	}
}
