// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/testkit"
)

// restoreBox is a store with two Cubes, each with rooms, a Cube backup
// and a command; an owner who signs in by OPAQUE and an operator by
// password with a key; a role of its own; a provider and the push key
// sealed; a target with a secret; an integration with its user; and the
// audit and the log.
type restoreBox struct {
	s         *Store
	bobKey    string
	cubes     []Cube
	targetUID string
}

func newRestoreBox(t *testing.T) restoreBox {
	t.Helper()
	ctx := context.Background()
	s := open(t, t.TempDir())
	b := restoreBox{s: s}
	if _, err := s.AddUserOpaque(ctx, User{Name: "anna", Role: RoleOwner}, "anna's secret", 0); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddRole(ctx, Role{Key: "heater", Capabilities: []string{"read", "control"}}, 0); err != nil {
		t.Fatal(err)
	}
	bob, err := s.AddUser(ctx, User{Name: "bob", Role: "heater"}, "bob's secret", 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, b.bobKey, err = s.AddToken(ctx, bob.ID, "api", "bob's key", time.Time{}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetFactor(ctx, bob.ID, testSecret, 0); err != nil {
		t.Fatal(err)
	}
	session, _, err := s.AddToken(ctx, bob.ID, "session", "bob's browser", time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddProvider(ctx, AuthProvider{Key: "cloud", Issuer: "https://cloud.example.com", ClientID: "massimo", ClientSecret: "provider secret", Enabled: true}, 0); err != nil {
		t.Fatal(err)
	}
	if err := s.SetSecretSetting(ctx, VAPIDKey, "push key"); err != nil {
		t.Fatal(err)
	}
	if err := s.SetSetting(ctx, "poll_interval", "30s"); err != nil {
		t.Fatal(err)
	}
	tg, err := s.AddServerBackupTarget(ctx, ServerBackupTarget{Name: "nas", Kind: "local", Config: map[string]string{"path": "nas"}, Secret: "target secret",
		Takes: "every", Retention: []byte(`{}`), Enabled: true}, 0)
	if err != nil {
		t.Fatal(err)
	}
	b.targetUID = tg.UUID
	integrationOnly(t, s)
	for i, sn := range []string{"KEQ0000000", "KEQ0000001"} {
		c, err := s.AddCube(ctx, Cube{Serial: sn, Configured: true, Name: "cube " + sn}, 0)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.SyncRooms(ctx, c.ID, []uint8{1, uint8(2 + i)}); err != nil {
			t.Fatal(err)
		}
		if _, err := s.AddBackup(ctx, Backup{CubeID: c.ID, Reason: "manual", Format: "json", UserID: bob.ID}, []byte(`{"cube":"`+sn+`"}`)); err != nil {
			t.Fatal(err)
		}
		if _, err := s.AddCommand(ctx, Command{CubeID: c.ID, UserID: bob.ID, TokenID: session.ID, Action: "setpoint", State: StateAcknowledged}); err != nil {
			t.Fatal(err)
		}
		b.cubes = append(b.cubes, c)
	}
	if _, err := s.Audit(ctx, AuditEntry{EffectiveUserID: bob.ID, TokenID: session.ID, Action: "setpoint", CubeID: b.cubes[0].ID}); err != nil {
		t.Fatal(err)
	}
	return b
}

// backupDir copies a store and its key files into a new directory, as a
// backup's payload holds them once opened.
func backupDir(t *testing.T, s *Store) string {
	t.Helper()
	dir := t.TempDir()
	if err := s.Backup(context.Background(), Path(dir)); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{IdentityKeyFileName, OpaqueKeyFileName} {
		b, err := os.ReadFile(filepath.Join(s.Dir(), name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// reopen closes s and opens its directory again, as the restart after a
// restore does, with the backup's opaque.key where from is given.
func reopen(t *testing.T, s *Store, from string) *Store {
	t.Helper()
	s.Close()
	if from != "" {
		for _, name := range []string{IdentityKeyFileName, OpaqueKeyFileName} {
			b, err := os.ReadFile(filepath.Join(from, name))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(s.Dir(), name), b, 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	return openFresh(t, s.Dir())
}

// rows counts a table's rows.
func rows(t *testing.T, s *Store, table string) int {
	t.Helper()
	var n int
	if err := s.db.QueryRow(`SELECT count(*) FROM ` + table).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// Every table of the store is placed in a scope, or among the rows never
// restored, and the places of a table's rows do not overlap and leave
// none out: a table added later fails here until it is placed.
func TestEveryTableInAScope(t *testing.T) {
	t.Parallel()
	b := newRestoreBox(t)
	ctx := context.Background()
	// a unit of the box's integration, so that units is placed by its row
	if _, err := b.s.db.ExecContext(ctx, `INSERT INTO units (uuid, integration_id, source_key, kind, description, created_at, updated_at)
		SELECT 'unit-uuid', id, 'boiler', 'heat_source', '{}', ?, ? FROM integrations`, formatTime(b.s.Now()), formatTime(b.s.Now())); err != nil {
		t.Fatal(err)
	}
	for _, tb := range []string{"users", "user_factors", "recovery_codes", "tokens", "cubes", "rooms", "backups", "commands", "audit", "integrations", "auth_providers", "server_backup_targets", "units"} {
		if rows(t, b.s, tb) == 0 {
			t.Errorf("the box has no %s, so their places are not checked", tb)
		}
	}
	// a copy of a maker's scope, so that user_bounds is placed by its rows
	if _, err := b.s.db.ExecContext(ctx, `INSERT INTO user_bounds (user_id, room_uuid, created_at) SELECT id, 'room-uuid', ? FROM users WHERE name = 'bob'`, formatTime(b.s.Now())); err != nil {
		t.Fatal(err)
	}
	if rows(t, b.s, "user_bounds") == 0 {
		t.Error("the box has no user_bounds, so their places are not checked")
	}
	// The store's one connection, held: nothing else may query meanwhile.
	conn, err := b.s.db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	defer conn.ExecContext(context.Background(), `DROP TABLE IF EXISTS temp.restore_serials`)
	tables, err := tableNames(ctx, conn, "main")
	if err != nil {
		t.Fatal(err)
	}
	placed := map[string]bool{}
	for _, e := range scopeTables {
		if !slices.Contains(tables, e.table) {
			t.Errorf("scopeTables places %s, which the store does not have", e.table)
		}
		if e.scope != "" && !slices.Contains(RestoreScopes, e.scope) {
			t.Errorf("%s: no scope %q", e.table, e.scope)
		}
		placed[e.table] = true
	}
	for _, tb := range tables {
		if !placed[tb] {
			t.Errorf("the table %s is in no scope: place it in scopeTables (restore.go), or a restore leaves it out", tb)
		}
	}
	if _, err := conn.ExecContext(ctx, `CREATE TEMP TABLE restore_serials (serial TEXT PRIMARY KEY)`); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.ExecContext(ctx, `INSERT OR IGNORE INTO temp.restore_serials SELECT serial FROM cubes`); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.ExecContext(ctx, `CREATE TEMP TABLE restore_live_keys AS SELECT fingerprint FROM main.server_backup_keys`); err != nil {
		t.Fatal(err)
	}
	for _, tb := range tables {
		var parts []string
		for _, e := range scopeTables {
			if e.table == tb {
				parts = append(parts, "("+where(e, "main")+")")
			}
		}
		if len(parts) == 0 {
			continue // said above
		}
		var total, sum, over int
		conn.QueryRowContext(ctx, `SELECT count(*) FROM `+q(tb)).Scan(&total)
		if err := conn.QueryRowContext(ctx, `SELECT coalesce(sum(`+strings.Join(parts, " + ")+`), 0), coalesce(sum((`+strings.Join(parts, " + ")+`) > 1), 0) FROM `+q(tb)).Scan(&sum, &over); err != nil {
			t.Fatalf("%s: %v", tb, err)
		}
		if sum != total || over != 0 {
			t.Errorf("%s: %d rows, %d placed, %d placed twice", tb, total, sum, over)
		}
	}
}

// Every scope from another box into a new one: the users sign in with
// their passwords once the store has the backup's opaque.key, the sealed
// secrets open, the Cubes come with their rooms, Cube backups and
// commands, the integration with its user, and a session never comes
// back, the references to it cleared.
func TestRestoreEveryScope(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a := newRestoreBox(t)
	from := backupDir(t, a.s)
	s := open(t, t.TempDir())
	plan, err := s.Restore(ctx, RestoreSelection{Scopes: RestoreScopes, Source: from, TakeKey: true, DryRun: true})
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	if rows(t, s, "cubes") != 0 || rows(t, s, "users") != 0 {
		t.Fatal("the plan changed the store")
	}
	rep, err := s.Restore(ctx, RestoreSelection{Scopes: RestoreScopes, Source: from, TakeKey: true})
	if err != nil {
		t.Fatalf("restore: %v %+v", err, rep)
	}
	if len(rep.Tables) != len(plan.Tables) || len(rep.Missing) != 0 || rep.Lost != 0 {
		t.Fatalf("report %+v, plan %+v", rep, plan)
	}
	if len(rep.Cubes) != 2 || rep.Cubes[0].Serial != "KEQ0000000" || rep.Cubes[0].Live || rep.Cubes[0].Backup == "" {
		t.Fatalf("cubes %+v", rep.Cubes)
	}
	cleared := map[string]int{}
	for _, c := range rep.Cleared {
		cleared[c.Table+"."+c.Column] = c.Rows
	}
	if cleared["commands.token_id"] != 2 || cleared["audit.token_id"] != 1 {
		t.Errorf("the session's references: %+v", rep.Cleared)
	}
	s = reopen(t, s, from)
	if start, ke3 := newTestClient(t).login(s, "anna", "anna's secret"); ke3 == nil || s.FinishOpaque(start, ke3) != nil {
		t.Error("anna does not sign in with her password")
	}
	if err := s.CheckPassword(ctx, "bob", "bob's secret"); err != nil {
		t.Errorf("bob: %v", err)
	}
	if tok, ok, err := s.TokenByHash(ctx, HashToken(a.bobKey)); err != nil || !ok || tok.Kind != "api" {
		t.Errorf("bob's key: %+v %v %v", tok, ok, err)
	}
	if n := rows(t, s, "tokens WHERE kind = 'session'"); n != 0 {
		t.Errorf("%d sessions came back", n)
	}
	p, ok, err := s.Provider(ctx, "cloud")
	if err != nil || !ok || p.SecretLost || p.ClientSecret != "provider secret" {
		t.Errorf("provider %+v %v %v", p, ok, err)
	}
	if v, ok, err := s.SecretSetting(ctx, VAPIDKey); err != nil || !ok || string(v) != `"push key"` {
		t.Errorf("push key %s %v %v", v, ok, err)
	}
	tg, ok, err := s.ServerBackupTarget(ctx, a.targetUID)
	if err != nil || !ok || tg.Secret != "target secret" {
		t.Errorf("target %+v %v %v", tg, ok, err)
	}
	cubes, _ := s.Cubes(ctx)
	if len(cubes) != 2 {
		t.Fatalf("cubes %+v", cubes)
	}
	for _, c := range cubes {
		rs, _ := s.Rooms(ctx, c.ID)
		bs, _ := s.Backups(ctx, c.ID)
		if len(rs) != 2 || len(bs) != 1 || bs[0].UserName != "bob" {
			t.Errorf("%s: rooms %+v, backups %+v", c.Serial, rs, bs)
		}
	}
	for tb, want := range map[string]int{"integrations": 1, "users WHERE integration_id IS NOT NULL": rows(t, a.s, "users WHERE integration_id IS NOT NULL"), "commands": 2, "audit": 1, "backup_data": 2} {
		if got := rows(t, s, tb); got != want {
			t.Errorf("%s: %d, want %d", tb, got, want)
		}
	}
	var fk int
	if err := s.db.QueryRow(`SELECT count(*) FROM pragma_foreign_key_check`).Scan(&fk); err != nil || fk != 0 {
		t.Errorf("%d references to missing rows %v", fk, err)
	}
}

// A Cube alone into a box without its users is refused with the list of
// what is missing, and changes nothing; with the users it goes.
func TestRestoreMissingRefused(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a := newRestoreBox(t)
	from := backupDir(t, a.s)
	s := open(t, t.TempDir())
	rep, err := s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeCubes}, Serials: []string{"keq0000000"}, Source: from})
	if !errors.Is(err, ErrRestoreMissing) {
		t.Fatalf("a Cube without its users: %v", err)
	}
	var names []string
	for _, m := range rep.Missing {
		names = append(names, m.Table+":"+m.Name)
	}
	if !slices.Contains(names, "users:bob") || len(rep.Tables) != 8 {
		t.Fatalf("missing %+v, tables %+v", rep.Missing, rep.Tables)
	}
	if rows(t, s, "cubes") != 0 {
		t.Fatal("a refused restore changed the store")
	}
	if _, err := s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeCubes}, Serials: []string{"KEQ0000009"}, Source: from}); err == nil || !strings.Contains(err.Error(), "KEQ0000009") {
		t.Fatalf("a Cube the backup lacks: %v", err)
	}
	rep, err = s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers, ScopeCubes}, Serials: []string{"KEQ0000000"}, Source: from, TakeKey: true})
	if err != nil {
		t.Fatalf("with the users: %v %+v", err, rep.Missing)
	}
	if cubes, _ := s.Cubes(ctx); len(cubes) != 1 || cubes[0].Serial != "KEQ0000000" {
		t.Fatalf("cubes %+v", cubes)
	}
}

// The system settings alone, this box keeping its opaque.key: the
// backup's sealed secrets are sealed again with this box's key, and the
// box's identifiers stay.
func TestRestoreSettingsKeepsTheKey(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a := newRestoreBox(t)
	from := backupDir(t, a.s)
	s := open(t, t.TempDir())
	s.SetSetting(ctx, "poll_interval", "5s")
	s.SetSetting(ctx, "stale_after", "1h")
	node := s.NodeID()
	if _, err := s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeSettings}, Source: from}); err != nil {
		t.Fatal(err)
	}
	if v, ok, err := s.SecretSetting(ctx, VAPIDKey); err != nil || !ok || string(v) != `"push key"` {
		t.Errorf("push key %s %v %v", v, ok, err)
	}
	if tg, ok, _ := s.ServerBackupTarget(ctx, a.targetUID); !ok || tg.Secret != "target secret" || tg.SecretLost {
		t.Errorf("target %+v", tg)
	}
	if v, _ := s.SettingString(ctx, "poll_interval"); v != "30s" {
		t.Errorf("poll_interval %q", v)
	}
	if _, ok, _ := s.Setting(ctx, "stale_after"); ok {
		t.Error("a setting the backup lacks stayed")
	}
	if v, _ := s.SettingString(ctx, NodeIDKey); v != node {
		t.Error("the node id changed without the identity")
	}
}

// On the same box: a user added since goes, kept removed where the audit
// names him; a Cube added since stays; the Cube restored has its name
// back; the owner's own session stays.
func TestRestoreSameBox(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a := newRestoreBox(t)
	s := a.s
	from := backupDir(t, s)
	dave, err := s.AddUser(ctx, User{Name: "dave", Role: RoleViewer}, "x", 0)
	if err != nil {
		t.Fatal(err)
	}
	eve, _ := s.AddUser(ctx, User{Name: "eve", Role: RoleViewer}, "x", 0)
	s.Audit(ctx, AuditEntry{EffectiveUserID: dave.ID, Action: "login"})
	anna, _, _ := s.User(ctx, "anna")
	annaSession, annaSecret, _ := s.AddToken(ctx, anna.ID, "session", "anna's browser", time.Now().Add(time.Hour))
	extra, _ := s.AddCube(ctx, Cube{Serial: "KEQ0000002", Configured: true}, 0)
	if _, err := s.UpdateCube(ctx, "KEQ0000000", func(c *Cube) error { c.Name = "renamed"; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	rep, err := s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers, ScopeCubes}, Serials: []string{"KEQ0000000"}, Source: from, TakeKey: true})
	if err != nil {
		t.Fatalf("%v %+v", err, rep)
	}
	var users RestoreTable
	for _, tb := range rep.Tables {
		if tb.Table == "users" {
			users = tb
		}
	}
	if users.Removed != 2 || users.KeptRemoved != 1 || users.Replaced != 2 {
		t.Errorf("users %+v", users)
	}
	if _, ok, _ := s.User(ctx, "dave"); ok {
		t.Error("dave stayed")
	}
	if n := rows(t, s, "users WHERE name = 'dave' AND deleted_at IS NOT NULL"); n != 1 {
		t.Errorf("dave, whom the audit names, not kept removed: %d", n)
	}
	if n := rows(t, s, "users WHERE id = "+strconv.FormatInt(eve.ID, 10)); n != 0 {
		t.Error("eve, whom nothing names, stayed")
	}
	if c, ok, _ := s.Cube(ctx, "KEQ0000000"); !ok || c.Name != "cube KEQ0000000" || c.ID != a.cubes[0].ID {
		t.Errorf("the Cube restored %+v", c)
	}
	if _, ok, _ := s.Cube(ctx, extra.Serial); !ok {
		t.Error("a Cube added since went")
	}
	if tok, ok, _ := s.TokenByHash(ctx, HashToken(annaSecret)); !ok || tok.ID != annaSession.ID {
		t.Error("the owner's own session went")
	}
}

// A backup without an owner does not take users and sign-in from a box
// with one.
func TestRestoreKeepsAnOwner(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	empty := open(t, t.TempDir())
	from := backupDir(t, empty)
	a := newRestoreBox(t)
	if _, err := a.s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers}, Source: from, TakeKey: true}); !errors.Is(err, ErrRestoreNoOwner) {
		t.Fatalf("no owner: %v", err)
	}
	if _, ok, _ := a.s.User(ctx, "anna"); !ok {
		t.Fatal("the refused restore removed the owner")
	}
}

// maxID is a table's largest id.
func maxID(t *testing.T, s *Store, table string) int64 {
	t.Helper()
	var n int64
	if err := s.db.QueryRow(`SELECT coalesce(max(id), 0) FROM ` + table).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// The history restored goes above the ids this store gave, the log's
// and the audit's, so that the newest id a user saw (log.seen) hides
// nothing that comes after; a new row follows it.
func TestRestoreHistoryAbove(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a := newRestoreBox(t)
	s := a.s
	line := Event{Kind: "server_started", Source: "system", Data: []byte(`{}`)}
	if err := s.InsertEvent(ctx, line); err != nil {
		t.Fatal(err)
	}
	from := backupDir(t, s)
	for range 5 {
		s.InsertEvent(ctx, line)
		s.Audit(ctx, AuditEntry{Action: "login"})
	}
	logSeen, auditSeen := maxID(t, s, "log"), maxID(t, s, "audit")
	if _, err := s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeHistory}, Source: from}); err != nil {
		t.Fatal(err)
	}
	for tb, seen := range map[string]int64{"log": logSeen, "audit": auditSeen} {
		var low int64
		var n int
		s.db.QueryRow(`SELECT coalesce(min(id), 0), count(*) FROM `+tb).Scan(&low, &n)
		if n == 0 || low <= seen {
			t.Errorf("%s: %d rows from id %d, at or below %d, the newest before", tb, n, low, seen)
		}
	}
	if err := s.InsertEvent(ctx, line); err != nil {
		t.Fatal(err)
	}
	if id := maxID(t, s, "log"); id <= logSeen {
		t.Errorf("a new line has the id %d, at or below %d", id, logSeen)
	}
}

// A restored count of a proxy's repeated lines, and of its clients'
// failed commands, names the line it counts more of by that line's new
// id.
func TestRestoreHistoryMovesTheCountsLike(t *testing.T) {
	t.Parallel()
	for kind, source := range map[string]string{"proxy_connected": "proxy", "command": "queue"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			a := newRestoreBox(t)
			s := a.s
			first := &LogRef{}
			line := Event{Kind: kind, Source: source, Data: []byte(`{"summary":{}}`), Ref: first}
			if err := s.InsertEvent(ctx, line); err != nil {
				t.Fatal(err)
			}
			if err := s.InsertEvent(ctx, Event{Kind: kind, Source: source, Data: []byte(`{"summary":{"more":3}}`), Like: first}); err != nil {
				t.Fatal(err)
			}
			from := backupDir(t, s)
			if _, err := s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeHistory}, Source: from}); err != nil {
				t.Fatal(err)
			}
			var low, like int64
			if err := s.db.QueryRow(`SELECT min(id), max(json_extract(data, '$.summary.like')) FROM log WHERE source = ?`, source).Scan(&low, &like); err != nil {
				t.Fatal(err)
			}
			if low <= first.ID() || like != low {
				t.Errorf("the first line's id is %d, once %d; its count names %d", low, first.ID(), like)
			}
		})
	}
}

// A cubes restore alone of an older backup: the device moved since is
// back in its old room, a newer device is removed and its log row's
// device_id cleared, and every reference still resolves.
func TestRestoreCubesAlone(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a := newRestoreBox(t)
	cube := a.cubes[0]
	in := []DeviceInput{{Serial: "JEQ0000502", RFAddress: "0a0102", Type: "radiator_thermostat", Name: "Bad", RoomID: 1}}
	rows, err := a.s.SyncDevices(ctx, cube.ID, "KEQ0000000", in)
	if err != nil {
		t.Fatal(err)
	}
	dev := rows[0]
	if err := a.s.InsertEvent(ctx, Event{CubeID: cube.ID, Kind: "state", Source: "device", Level: LevelInfo, Device: "0a0102",
		Serial: "JEQ0000502", Data: []byte(`{}`), RoomID: dev.RoomID, DeviceID: dev.ID}); err != nil {
		t.Fatal(err)
	}
	from := backupDir(t, a.s)
	// After the backup: the device moves to room 2, and a second device
	// appears, each with a log row naming it.
	in[0].RoomID = 2
	if _, err := a.s.SyncDevices(ctx, cube.ID, "KEQ0000000", in); err != nil {
		t.Fatal(err)
	}
	in = append(in, DeviceInput{Serial: "JEQ0000503", RFAddress: "0a0103", Type: "radiator_thermostat", Name: "New", RoomID: 1})
	rows, err = a.s.SyncDevices(ctx, cube.ID, "KEQ0000000", in)
	if err != nil {
		t.Fatal(err)
	}
	var newer Device
	for _, d := range rows {
		if d.RFAddress == "0a0103" {
			newer = d
		}
	}
	if err := a.s.InsertEvent(ctx, Event{CubeID: cube.ID, Kind: "state", Source: "device", Level: LevelInfo, Device: "0a0103",
		Serial: "JEQ0000503", Data: []byte(`{}`), RoomID: newer.RoomID, DeviceID: newer.ID}); err != nil {
		t.Fatal(err)
	}
	rep, err := a.s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeCubes}, Serials: []string{"KEQ0000000"}, Source: from})
	if err != nil {
		t.Fatalf("%v %+v", err, rep)
	}
	// The moved device is back in room 1.
	devs, err := a.s.Devices(ctx, cube.ID)
	if err != nil {
		t.Fatal(err)
	}
	byRF := map[string]Device{}
	for _, d := range devs {
		byRF[d.RFAddress] = d
	}
	moved, ok := byRF["0a0102"]
	if !ok {
		t.Fatal("the moved device gone")
	}
	rooms, err := a.s.Rooms(ctx, cube.ID)
	if err != nil {
		t.Fatal(err)
	}
	var room1 int64
	for _, r := range rooms {
		if r.RoomID == 1 {
			room1 = r.ID
		}
	}
	if moved.RoomID != room1 {
		t.Errorf("the moved device's room: %d, want %d", moved.RoomID, room1)
	}
	if _, ok := byRF["0a0103"]; ok {
		t.Error("the newer device stayed")
	}
	var fk int
	if err := a.s.db.QueryRow(`SELECT count(*) FROM pragma_foreign_key_check`).Scan(&fk); err != nil || fk != 0 {
		t.Errorf("%d references to missing rows %v", fk, err)
	}
	// The newer device's log row lost its device_id; the moved one's kept.
	var cleared, kept int64
	if err := a.s.db.QueryRow(`SELECT coalesce(device_id, 0) FROM log WHERE device = '0a0103'`).Scan(&cleared); err != nil || cleared != 0 {
		t.Errorf("the newer device's row: %d %v", cleared, err)
	}
	if err := a.s.db.QueryRow(`SELECT coalesce(device_id, 0) FROM log WHERE device = '0a0102'`).Scan(&kept); err != nil || kept == 0 {
		t.Errorf("the moved device's row: %d %v", kept, err)
	}
}

// A history restore alone keeps the log rows with their room and device
// references intact, and no reference is left missing.
func TestRestoreHistoryAlone(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a := newRestoreBox(t)
	cube := a.cubes[0]
	rows, err := a.s.SyncDevices(ctx, cube.ID, "KEQ0000000", []DeviceInput{
		{Serial: "JEQ0000502", RFAddress: "0a0102", Type: "radiator_thermostat", Name: "Bad", RoomID: 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	dev := rows[0]
	if err := a.s.InsertEvent(ctx, Event{CubeID: cube.ID, Kind: "state", Source: "device", Level: LevelInfo, Device: "0a0102",
		Serial: "JEQ0000502", Data: []byte(`{}`), RoomID: dev.RoomID, DeviceID: dev.ID}); err != nil {
		t.Fatal(err)
	}
	from := backupDir(t, a.s)
	rep, err := a.s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeHistory}, Source: from})
	if err != nil {
		t.Fatalf("%v %+v", err, rep)
	}
	var fk int
	if err := a.s.db.QueryRow(`SELECT count(*) FROM pragma_foreign_key_check`).Scan(&fk); err != nil || fk != 0 {
		t.Errorf("%d references to missing rows %v", fk, err)
	}
	var n int
	if err := a.s.db.QueryRow(`SELECT count(*) FROM log WHERE room_id IS NOT NULL AND device_id IS NOT NULL`).Scan(&n); err != nil || n == 0 {
		t.Errorf("the log's references: %d %v", n, err)
	}
}

// refs are the references of a row of the log, 0 for none.
type refs struct{ cube, effective, byReal, command, room, device int64 }

// A line that waited for the writer while a restore removed the command,
// the user, the room or the device it names is kept without that
// reference, the others as they were; a lost user takes the other one with
// it and marks the line user_lost. A line of a Cube that is gone, or one
// another constraint refuses, is dropped alone, counted and warned of, and
// InsertEvent answers its error (AP Apartments v1.5, D68-B).
func TestRestoreKeepsTheLineItOrphans(t *testing.T) {
	t.Parallel()
	addUser := func(t *testing.T, s *Store) int64 {
		u, err := s.AddUser(t.Context(), User{Name: "late", Role: RoleViewer}, "", 0)
		if err != nil {
			t.Fatal(err)
		}
		return u.ID
	}
	for _, c := range []struct {
		name, scope string
		// names has e name a row made since the backup, and gives the
		// references the written row keeps of e's.
		names    func(t *testing.T, s *Store, e *Event, anna int64) (want refs)
		userLost bool
	}{
		{"a command, the history restored", ScopeHistory, func(t *testing.T, s *Store, e *Event, anna int64) refs {
			cmd, err := s.AddCommand(t.Context(), Command{Action: "settings.update", State: StateAcknowledged})
			if err != nil {
				t.Fatal(err)
			}
			e.CommandID = cmd.ID
			return refs{e.CubeID, anna, anna, 0, e.RoomID, e.DeviceID}
		}, false},
		{"a user, the users restored", ScopeUsers, func(t *testing.T, s *Store, e *Event, _ int64) refs {
			e.EffectiveUserID = addUser(t, s)
			return refs{e.CubeID, 0, 0, e.CommandID, e.RoomID, e.DeviceID}
		}, true},
		{"the real user beside an effective one that stays", ScopeUsers, func(t *testing.T, s *Store, e *Event, _ int64) refs {
			e.RealUserID = addUser(t, s)
			return refs{e.CubeID, 0, 0, e.CommandID, e.RoomID, e.DeviceID}
		}, true},
		{"the effective user beside a real one that stays", ScopeUsers, func(t *testing.T, s *Store, e *Event, anna int64) refs {
			e.EffectiveUserID, e.RealUserID = addUser(t, s), anna
			return refs{e.CubeID, 0, 0, e.CommandID, e.RoomID, e.DeviceID}
		}, true},
		{"a room, the Cubes restored", ScopeCubes, func(t *testing.T, s *Store, e *Event, anna int64) refs {
			rooms, err := s.SyncRooms(t.Context(), e.CubeID, []uint8{1, 2, 3})
			if err != nil {
				t.Fatal(err)
			}
			e.RoomID = rooms[2].ID
			return refs{e.CubeID, anna, anna, e.CommandID, 0, e.DeviceID}
		}, false},
		{"a device, the Cubes restored", ScopeCubes, func(t *testing.T, s *Store, e *Event, anna int64) refs {
			rows, err := s.SyncDevices(t.Context(), e.CubeID, "KEQ0000000", []DeviceInput{
				{Serial: "KEQ0000100", RFAddress: "0a0100", Type: "radiator_thermostat", Name: "Old", RoomID: 1},
				{Serial: "KEQ0000101", RFAddress: "0a0101", Type: "radiator_thermostat", Name: "New", RoomID: 1},
			})
			if err != nil {
				t.Fatal(err)
			}
			for _, d := range rows {
				if d.RFAddress == "0a0101" {
					e.DeviceID = d.ID
				}
			}
			return refs{e.CubeID, anna, anna, e.CommandID, e.RoomID, 0}
		}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			box := newRestoreBox(t)
			s := box.s
			log, logged := testkit.LogWatch(nil)
			s.log = log
			// What every line names and the backup holds.
			orphan := ev(box.cubes[0].ID, time.Now(), "change", "", 2)
			anna, ok, err := s.UserIDByName(ctx, "anna")
			if err != nil || !ok {
				t.Fatalf("anna: %v %v", ok, err)
			}
			cmd, err := s.AddCommand(ctx, Command{CubeID: orphan.CubeID, Action: "setpoint", State: StateAcknowledged})
			if err != nil {
				t.Fatal(err)
			}
			devs, err := s.SyncDevices(ctx, orphan.CubeID, "KEQ0000000", []DeviceInput{
				{Serial: "KEQ0000100", RFAddress: "0a0100", Type: "radiator_thermostat", Name: "Old", RoomID: 1},
			})
			if err != nil {
				t.Fatal(err)
			}
			orphan.EffectiveUserID, orphan.CommandID, orphan.RoomID, orphan.DeviceID = anna, cmd.ID, devs[0].RoomID, devs[0].ID
			first, last := orphan, orphan
			first.Data, last.Data = ev(0, time.Now(), "change", "", 1).Data, ev(0, time.Now(), "change", "", 3).Data
			from := backupDir(t, s)
			want := c.names(t, s, &orphan, anna)
			// The writer starts after the restore, so that the three wait
			// through it whatever the host's pace.
			for _, e := range []Event{first, orphan, last} {
				s.AddEvent(e)
			}
			if _, err := s.Restore(ctx, RestoreSelection{Scopes: []string{c.scope}, Source: from}); err != nil {
				t.Fatal(err)
			}
			startWriter(t, s)
			flush(t, s)
			page, err := s.Events(ctx, EventQuery{CubeID: orphan.CubeID, Kind: "change", Limit: 10})
			if err != nil || len(page) != 3 || numberOf(t, page[0]) != 3 || numberOf(t, page[1]) != 2 || numberOf(t, page[2]) != 1 {
				t.Fatalf("the lines kept: %+v %v, want 3, 2 and 1", page, err)
			}
			var got refs
			var data string
			if err := s.db.QueryRow(`SELECT coalesce(cube_id, 0), coalesce(effective_user_id, 0), coalesce(real_user_id, 0),
				coalesce(command_id, 0), coalesce(room_id, 0), coalesce(device_id, 0), data FROM log WHERE id = ?`, page[1].ID).
				Scan(&got.cube, &got.effective, &got.byReal, &got.command, &got.room, &got.device, &data); err != nil {
				t.Fatal(err)
			}
			if got != want {
				t.Errorf("the orphaned line's references: %+v, want %+v", got, want)
			}
			wantData := `{"kind":"change","n":2}`
			if c.userLost {
				wantData = `{"kind":"change","n":2,"user_lost":true}`
			}
			if data != wantData {
				t.Errorf("the orphaned line's data: %s, want %s", data, wantData)
			}
			if written, dropped, _ := s.EventStats(); written != 3 || dropped != 0 {
				t.Errorf("%d written, %d dropped, want 3 and 0", written, dropped)
			}
			var fk int
			if err := s.db.QueryRow(`SELECT count(*) FROM pragma_foreign_key_check`).Scan(&fk); err != nil || fk != 0 {
				t.Errorf("%d references to missing rows %v", fk, err)
			}
			logged.Has(t, 0, "the line of the rows kept", testkit.MsgAt(slog.LevelInfo, "store: events kept without a reference to a removed row", "events", "1"))
			logged.HasNot(t, 0, "a warning of a line dropped", testkit.MsgAt(slog.LevelWarn, "store: events dropped, the store refused their rows"))
			if err := s.InsertEvent(ctx, orphan); err != nil {
				t.Errorf("InsertEvent of a line kept without a reference: %v", err)
			}
		})
	}
	// Dropped, the line beside it written.
	for _, c := range []struct {
		name  string
		spoil func(e *Event)
	}{
		{"a Cube that is gone", func(e *Event) { e.CubeID = 9999 }},
		{"a Cube that is gone, and a user", func(e *Event) { e.CubeID, e.EffectiveUserID = 9999, 9999 }},
		{"another constraint", func(e *Event) { e.Visibility = "nobody" }},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			s := newRestoreBox(t).s
			log, logged := testkit.LogWatch(nil)
			s.log = log
			bad := ev(0, time.Now(), "change", "", 2)
			c.spoil(&bad)
			startWriter(t, s)
			for _, e := range []Event{ev(0, time.Now(), "change", "", 1), bad, ev(0, time.Now(), "change", "", 3)} {
				s.AddEvent(e)
			}
			flush(t, s)
			page, err := s.Events(t.Context(), EventQuery{Server: true, Kind: "change", Limit: 10})
			if err != nil || len(page) != 2 || numberOf(t, page[0]) != 3 || numberOf(t, page[1]) != 1 {
				t.Errorf("the lines kept: %+v %v, want 3 and 1", page, err)
			}
			if written, dropped, _ := s.EventStats(); written != 2 || dropped != 1 {
				t.Errorf("%d written, %d dropped, want 2 and 1", written, dropped)
			}
			logged.Has(t, 0, "the warning of the line dropped", testkit.MsgAt(slog.LevelWarn, "store: events dropped, the store refused their rows", "events", "1", "kind", "change"))
			if err := s.InsertEvent(t.Context(), bad); err == nil {
				t.Error("InsertEvent of a line the store refuses answers no error")
			}
		})
	}
}

// endsAtLook is a context that ends at its at-th look: its Done, which
// database/sql and the SQLite driver call before and while they run a
// statement. A walk over at ends what takes the context at one point of
// its run after another, with no clock.
type endsAtLook struct {
	context.Context
	end       context.CancelFunc
	at, looks atomic.Int64
}

// endingAtLook is an endsAtLook; at 0 it never ends.
func endingAtLook(t *testing.T, at int64) *endsAtLook {
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	c := &endsAtLook{Context: ctx, end: cancel}
	c.at.Store(at)
	return c
}

func (c *endsAtLook) Done() <-chan struct{} {
	if c.looks.Add(1) == c.at.Load() {
		c.end()
	}
	return c.Context.Done()
}

// A restore whose context ends while it runs, as a plan's does once its
// client gives up, leaves the store's one connection as it found it: no
// backup attached, the foreign keys on, and nothing changed where it
// answered with an error. Else every restore after it failed ("database
// bk is already in use") and no reference was enforced, until the next
// start (AP SteadyTests v1.9, Block 49). Of one in seven ends and more
// that was so, so the walk ends a restore at many points; the history
// alone is the shortest restore that rewrites tables.
func TestRestoreEndedKeepsTheConnection(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newRestoreBox(t).s
	if err := s.InsertEvent(ctx, Event{Kind: "server_started", Source: "system", Data: []byte(`{}`)}); err != nil {
		t.Fatal(err)
	}
	sel := RestoreSelection{Scopes: []string{ScopeHistory}, Source: backupDir(t, s), DryRun: true}
	// the looks of a restore that runs to its end
	whole := endingAtLook(t, 0)
	if _, err := s.Restore(whole, sel); err != nil {
		t.Fatal(err)
	}
	looks := whole.looks.Load()
	const points = 30
	for _, dry := range []bool{true, false} {
		sel.DryRun = dry
		for i := range int64(points) {
			at := 1 + i*looks/points
			// a restore of the history moves its ids up
			newest := maxID(t, s, "log")
			_, ended := s.Restore(endingAtLook(t, at), sel)
			var keys, attached int
			if err := s.db.QueryRow(`SELECT (SELECT foreign_keys FROM pragma_foreign_keys),
				(SELECT count(*) FROM pragma_database_list WHERE name = 'bk')`).Scan(&keys, &attached); err != nil {
				t.Fatal(err)
			}
			if keys != 1 || attached != 0 {
				t.Fatalf("dry run %v, ended at look %d of %d (%v): foreign_keys %d, backups attached %d", dry, at, looks, ended, keys, attached)
			}
			if (dry || ended != nil) && maxID(t, s, "log") != newest {
				t.Fatalf("dry run %v, ended at look %d of %d (%v): the history changed", dry, at, looks, ended)
			}
		}
	}
	sel.DryRun = false
	if _, err := s.Restore(ctx, sel); err != nil {
		t.Fatalf("the restore after them: %v", err)
	}
}

// No statement of a restore searches an index by a column and by rowid at
// once. With a list for each, as two IN lists give them, SQLite probes
// every pair of their values: the plan of a restore over a few thousand
// lines of history ran for tens of seconds (among; AP SteadyTests v1.9,
// Block 49). The plans come from the schema alone, so a small store's are
// a large one's.
func TestRestoreSearchesNoPairs(t *testing.T) {
	t.Parallel()
	a := newRestoreBox(t)
	from := backupDir(t, a.s)
	pairs := regexp.MustCompile(`\(\w+=\? AND rowid=\?\)`)
	seen := 0
	sel := RestoreSelection{Scopes: RestoreScopes, Source: from, TakeKey: true, DryRun: true}
	sel.statement = func(tx *sql.Tx, query string, args []any) {
		seen++
		if plan := planOf(t, tx, query, args...); pairs.MatchString(plan) {
			t.Errorf("by pairs: %s\n%s", plan, query)
		}
	}
	if _, err := a.s.Restore(context.Background(), sel); err != nil {
		t.Fatal(err)
	}
	if seen == 0 {
		t.Fatal("no statement of the restore seen")
	}
}

// A factor comes back with the users and sign-in, its secret and the key
// of its recovery codes sealed again where this server keeps its own
// opaque.key (AP SecondFactor, D65-B), so that the recovery codes are
// good either way; the role's flag and a key's mark come with them.
func TestRestoreFactor(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	for name, takeKey := range map[string]bool{"the backup's opaque.key": true, "this server's opaque.key": false} {
		t.Run(name, func(t *testing.T) {
			from := open(t, t.TempDir())
			if _, err := from.AddUser(ctx, User{Name: "root", Role: RoleOwner}, "", 0); err != nil {
				t.Fatal(err)
			}
			anna, codes := withFactor(t, from, "anna", 41)
			if ok, _ := useRecovery(t, from, anna.ID, codes[0]); !ok {
				t.Fatal("a code before the backup")
			}
			if err := from.SetCapabilitySecondFactor(ctx, "setpoint", true, 0); err != nil {
				t.Fatal(err)
			}
			// a setup code's row, its key sealed as the factor's secret is
			sealed, err := from.sealSecret("0d0a0101-0000-4000-8000-000000000001", string(testSecret))
			if err != nil {
				t.Fatal(err)
			}
			if _, err := from.db.ExecContext(ctx, `INSERT INTO setup_codes (user_id, uuid, key, mac, expires_at, created_at)
				VALUES (?, '0d0a0101-0000-4000-8000-000000000001', ?, 'abc', '2099-01-01T00:00:00.000Z', '2026-01-01T00:00:00.000Z')`, anna.ID, sealed); err != nil {
				t.Fatal(err)
			}
			_, key, err := from.AddKey(ctx, anna.ID, KeyOptions{Label: "anna's", Factor: true})
			if err != nil {
				t.Fatal(err)
			}
			dir := backupDir(t, from)

			to := open(t, t.TempDir())
			// a factor of this box's, which the backup lacks, goes
			withFactor(t, to, "carl", 0)
			if _, err := to.AddUser(ctx, User{Name: "here", Role: RoleOwner}, "", 0); err != nil {
				t.Fatal(err)
			}
			rep, err := to.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers}, Source: dir, TakeKey: takeKey})
			if err != nil || rep.Lost != 0 {
				t.Fatalf("%v %+v", err, rep)
			}
			keys := ""
			if takeKey {
				keys = dir
			}
			to = reopen(t, to, keys)
			u, ok, err := to.User(ctx, "anna")
			if err != nil || !ok || !u.HasFactor {
				t.Fatalf("anna %+v %v %v", u, ok, err)
			}
			f, ok, err := to.Factor(ctx, u.ID)
			if err != nil || !ok || f.SecretLost || string(f.Secret) != string(testSecret) || f.LastStep != 41 {
				t.Fatalf("factor %+v %v %v", f, ok, err)
			}
			if ok, _ := useRecovery(t, to, u.ID, codes[0]); ok {
				t.Error("a used code taken again")
			}
			if ok, _ := useRecovery(t, to, u.ID, codes[1]); !ok {
				t.Error("a recovery code refused after the restore")
			}
			if n, _ := to.RecoveryLeft(ctx, u.ID); n != 8 {
				t.Errorf("%d codes left, want 8", n)
			}
			if n, m := rows(t, to, "user_factors"), rows(t, to, "recovery_codes"); n != 1 || m != 10 {
				t.Errorf("%d factors, %d codes", n, m)
			}
			if marked, err := to.SecondFactorCapabilities(ctx); err != nil || fmt.Sprint(marked) != "[setpoint]" {
				t.Errorf("the capability's mark: %v %v", marked, err)
			}
			var uuid, box string
			if err := to.db.QueryRowContext(ctx, `SELECT uuid, key FROM setup_codes WHERE user_id = ?`, u.ID).Scan(&uuid, &box); err != nil {
				t.Fatalf("the setup code: %v", err)
			}
			if plain, ok := to.openFactorBox(uuid, box); !ok || string(plain) != string(testSecret) {
				t.Error("the setup code's key does not open under this store's opaque.key")
			}
			// and it comes back expired: one spent since the backup must not
			// work again
			if c, ok, err := to.SetupCodeOf(ctx, u.ID); err != nil || !ok || c.Good(time.Now()) {
				t.Errorf("the restored code: %+v %v %v, want expired", c, ok, err)
			}
			if tok, ok, _ := to.TokenByHash(ctx, HashToken(key)); !ok || !tok.Factor {
				t.Errorf("the key's mark %+v %v", tok, ok)
			}
		})
	}
}

// What was spent, replaced or reset of a second factor on this box since
// the backup stays so, under either opaque.key.
func TestRestoreKeepsFactorChanges(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	for name, takeKey := range map[string]bool{"the backup's opaque.key": true, "this server's opaque.key": false} {
		t.Run(name, func(t *testing.T) {
			from := open(t, t.TempDir())
			if _, err := from.AddUser(ctx, User{Name: "root", Role: RoleOwner}, "", 0); err != nil {
				t.Fatal(err)
			}
			names := []string{"spends", "renews", "reset", "again", "off"}
			ids, codes := map[string]int64{}, map[string][]string{}
			for _, n := range names {
				u, c := withFactor(t, from, n, 41)
				ids[n], codes[n] = u.ID, c
			}
			dir := backupDir(t, from)
			// the box, with a key of its own, that has these users
			to := open(t, t.TempDir())
			if _, err := to.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers}, Source: dir}); err != nil {
				t.Fatal(err)
			}
			to = reopen(t, to, "")
			for _, n := range names {
				u, ok, err := to.User(ctx, n)
				if err != nil || !ok {
					t.Fatal(n, ok, err)
				}
				ids[n] = u.ID
			}

			// since the backup
			if ok, _ := useRecovery(t, to, ids["spends"], codes["spends"][0]); !ok || !useStep(t, to, ids["spends"], 50) {
				t.Fatal("a code and a step after the backup")
			}
			renewed, err := to.RenewRecovery(ctx, ids["renews"])
			if err != nil {
				t.Fatal(err)
			}
			if _, _, err := to.ResetFactor(ctx, ids["reset"]); err != nil {
				t.Fatal(err)
			}
			if _, _, err := to.ResetFactor(ctx, ids["again"]); err != nil {
				t.Fatal(err)
			}
			newSecret := []byte("another secret of 20")
			newCodes, err := to.SetFactor(ctx, ids["again"], newSecret, 0)
			if err != nil {
				t.Fatal(err)
			}
			if err := to.DropFactor(ctx, ids["off"], false); err != nil {
				t.Fatal(err)
			}

			rep, err := to.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers}, Source: dir, TakeKey: takeKey})
			if err != nil || rep.Lost != 0 {
				t.Fatalf("%v %+v", err, rep)
			}
			keys := ""
			if takeKey {
				keys = dir
			}
			to = reopen(t, to, keys)

			if ok, _ := useRecovery(t, to, ids["spends"], codes["spends"][0]); ok {
				t.Error("a code spent since the backup taken again")
			}
			if useStep(t, to, ids["spends"], 50) {
				t.Error("a step spent since the backup taken again")
			}
			if ok, _ := useRecovery(t, to, ids["spends"], codes["spends"][1]); !ok {
				t.Error("an unspent code refused")
			}
			if ok, _ := useRecovery(t, to, ids["renews"], codes["renews"][0]); ok {
				t.Error("a replaced code taken again")
			}
			// two sets: every code is spent, the app's codes work
			if ok, _ := useRecovery(t, to, ids["renews"], renewed[0]); ok {
				t.Error("a code of the newer set taken")
			}
			if !useStep(t, to, ids["renews"], 60) {
				t.Error("an app's code refused")
			}
			// turned off leaves no mark of a reset: the factor comes back,
			// its recovery codes void
			if _, ok, err := to.Factor(ctx, ids["off"]); err != nil || !ok {
				t.Errorf("off: the backup's factor: %v %v", ok, err)
			}
			if left, _ := to.RecoveryLeft(ctx, ids["off"]); left != 0 {
				t.Errorf("off: %d codes to use", left)
			}
			// the report counts what was taken: three factors, their
			// codes, and no one-time code
			for table, want := range map[string]int{"user_factors": 3, "recovery_codes": 30, "setup_codes": 0} {
				if got := restored(rep, table); got.Restored != want || got.Removed != 0 && table != "recovery_codes" {
					t.Errorf("%s: %+v, want %d restored", table, got, want)
				}
			}
			for _, n := range []string{"reset"} {
				if _, ok, err := to.Factor(ctx, ids[n]); err != nil || ok {
					t.Errorf("%s: the factor is back: %v %v", n, ok, err)
				}
				if left, _ := to.RecoveryLeft(ctx, ids[n]); left != 0 {
					t.Errorf("%s: %d codes are back", n, left)
				}
			}
			if c, ok, err := to.SetupCodeOf(ctx, ids["reset"]); err != nil || !ok || !c.AtSignIn || !c.Good(time.Now()) {
				t.Errorf("the reset's one-time code: %+v %v %v", c, ok, err)
			}
			f, ok, err := to.Factor(ctx, ids["again"])
			if err != nil || !ok || f.SecretLost || string(f.Secret) != string(newSecret) {
				t.Fatalf("the factor set up anew: %+v %v %v", f, ok, err)
			}
			if ok, _ := useRecovery(t, to, ids["again"], codes["again"][0]); ok {
				t.Error("a code of the factor reset taken again")
			}
			if ok, _ := useRecovery(t, to, ids["again"], newCodes[0]); !ok {
				t.Error("a code of the new factor refused")
			}
		})
	}
}

// restored is the report's row of a table.
func restored(rep RestoreReport, table string) RestoreTable {
	for _, t := range rep.Tables {
		if t.Table == table {
			return t
		}
	}
	return RestoreTable{}
}

// Where the box is behind the backup, or lost the factor without a reset,
// a restore leaves neither a replaced code good nor the password alone.
func TestRestoreFactorFromAhead(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	const password = "a long password of anna 1"
	for name, takeKey := range map[string]bool{"the backup's opaque.key": true, "this server's opaque.key": false} {
		t.Run(name, func(t *testing.T) {
			// source is a store with anna, who has a password and a factor.
			source := func(t *testing.T) (*Store, int64, []string) {
				s := open(t, t.TempDir())
				if _, err := s.AddUser(ctx, User{Name: "root", Role: RoleOwner}, "", 0); err != nil {
					t.Fatal(err)
				}
				u, err := s.AddUser(ctx, User{Name: "anna", Role: RoleOperator}, password, 0)
				if err != nil {
					t.Fatal(err)
				}
				codes, err := s.SetFactor(ctx, u.ID, testSecret, 1)
				if err != nil {
					t.Fatal(err)
				}
				return s, u.ID, codes
			}
			// restore restores the users of dir onto s and opens it again,
			// with anna's id there.
			restore := func(t *testing.T, s *Store, dir string) (*Store, int64) {
				rep, err := s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers}, Source: dir, TakeKey: takeKey})
				if err != nil || rep.Lost != 0 {
					t.Fatalf("%v %+v", err, rep)
				}
				keys := ""
				if takeKey {
					keys = dir
				}
				s = reopen(t, s, keys)
				u, ok, err := s.User(ctx, "anna")
				if err != nil || !ok {
					t.Fatal(ok, err)
				}
				return s, u.ID
			}
			// check says what anna has: the factor, the codes left, and
			// whether a password is there.
			check := func(t *testing.T, s *Store, id int64, factor bool, left int) {
				t.Helper()
				_, ok, err := s.Factor(ctx, id)
				if err != nil || ok != factor {
					t.Errorf("factor %v %v, want %v", ok, err, factor)
				}
				if n, _ := s.RecoveryLeft(ctx, id); n != left {
					t.Errorf("%d codes left, want %d", n, left)
				}
				if u, _, _ := s.User(ctx, "anna"); !u.HasPassword {
					t.Error("no password")
				}
			}
			refused := func(t *testing.T, s *Store, id int64, what, code string) {
				t.Helper()
				if ok, _ := useRecovery(t, s, id, code); ok {
					t.Error("taken: " + what)
				}
			}

			// The box was filled from an older backup and used since; the
			// newer one holds renewed codes.
			t.Run("behind, codes renewed in the backup", func(t *testing.T) {
				s, id, old := source(t)
				a := backupDir(t, s)
				renewed, err := s.RenewRecovery(ctx, id)
				if err != nil {
					t.Fatal(err)
				}
				b := backupDir(t, s)
				box, id := restore(t, open(t, t.TempDir()), a)
				useStep(t, box, id, 60)
				useStep(t, box, id, 61)
				box, id = restore(t, box, b)
				check(t, box, id, true, 0)
				refused(t, box, id, "a replaced code", old[0])
				refused(t, box, id, "a code of a set nobody can date", renewed[0])
				if !useStep(t, box, id, 99) || useStep(t, box, id, 61) {
					t.Error("the app's codes: the next one taken, a spent step refused")
				}
			})
			t.Run("behind, reset in the backup", func(t *testing.T) {
				s, id, _ := source(t)
				a := backupDir(t, s)
				// a reset is told from the factor by its time
				// Built by hand, not through testkit: a later millisecond, not an event (tools/helpers).
				time.Sleep(testkit.Scale(2 * time.Millisecond))
				if _, _, err := s.ResetFactor(ctx, id); err != nil {
					t.Fatal(err)
				}
				b := backupDir(t, s)
				box, _ := restore(t, open(t, t.TempDir()), a)
				box, id = restore(t, box, b)
				check(t, box, id, false, 0)
				if c, ok, _ := box.SetupCodeOf(ctx, id); !ok || !c.AtSignIn {
					t.Errorf("the reset's code: %+v %v", c, ok)
				}
			})
			t.Run("behind, one set", func(t *testing.T) {
				s, id, codes := source(t)
				a := backupDir(t, s)
				useRecovery(t, s, id, codes[0])
				useStep(t, s, id, 50)
				useStep(t, s, id, 51)
				b := backupDir(t, s)
				box, id := restore(t, open(t, t.TempDir()), a)
				useRecovery(t, box, id, codes[1])
				box, id = restore(t, box, b)
				refused(t, box, id, "a code spent in the backup", codes[0])
				refused(t, box, id, "a code spent on the box", codes[1])
				check(t, box, id, true, 8)
			})
			t.Run("ahead, a code spent in the backup, wrong codes", func(t *testing.T) {
				s, id, codes := source(t)
				useRecovery(t, s, id, codes[0])
				dir := backupDir(t, s)
				failFactor(t, s, id, FactorMaxFailures)
				s, id = restore(t, s, dir)
				refused(t, s, id, "a code spent before the backup", codes[0])
				if f, _, _ := s.Factor(ctx, id); !f.CodesClosed() {
					t.Error("a closed factor is open again")
				}
			})
			t.Run("keys only since", func(t *testing.T) {
				s, id, _ := source(t)
				if err := s.SetProviderFactor(ctx, id, true); err != nil {
					t.Fatal(err)
				}
				dir := backupDir(t, s)
				if _, err := s.SetKeyOnly(ctx, "anna", 0, nil); err != nil {
					t.Fatal(err)
				}
				s, id = restore(t, s, dir)
				check(t, s, id, true, 0)
				if on, err := s.ProviderFactor(ctx, id); err != nil || !on {
					t.Errorf("provider_2fa %v %v", on, err)
				}
			})
			t.Run("behind with a pending code", func(t *testing.T) {
				s := open(t, t.TempDir())
				if _, err := s.AddUser(ctx, User{Name: "root", Role: RoleOwner}, "", 0); err != nil {
					t.Fatal(err)
				}
				u, _, _, err := s.AddCodeUser(ctx, User{Name: "anna", Role: RoleOperator}, 0)
				if err != nil {
					t.Fatal(err)
				}
				a := backupDir(t, s)
				if err := s.SetPassword(ctx, "anna", password, 0); err != nil {
					t.Fatal(err)
				}
				if _, err := s.SetFactor(ctx, u.ID, testSecret, 1); err != nil {
					t.Fatal(err)
				}
				b := backupDir(t, s)
				box, _ := restore(t, open(t, t.TempDir()), a)
				box, id := restore(t, box, b)
				check(t, box, id, true, 0)
			})
			t.Run("behind with an older reset", func(t *testing.T) {
				s, id, _ := source(t)
				if _, _, err := s.ResetFactor(ctx, id); err != nil {
					t.Fatal(err)
				}
				a := backupDir(t, s)
				if _, err := s.SetFactor(ctx, id, testSecret, 1); err != nil {
					t.Fatal(err)
				}
				b := backupDir(t, s)
				box, _ := restore(t, open(t, t.TempDir()), a)
				box, id = restore(t, box, b)
				// the factor comes back; the box had one, so no code of it
				check(t, box, id, true, 0)
			})
			t.Run("a password code after a reset", func(t *testing.T) {
				s, id, _ := source(t)
				dir := backupDir(t, s)
				if _, _, err := s.ResetFactor(ctx, id); err != nil {
					t.Fatal(err)
				}
				code, _, err := s.GivePasswordCode(ctx, id, 0)
				if err != nil {
					t.Fatal(err)
				}
				s, id = restore(t, s, dir)
				check(t, s, id, false, 0)
				c, ok, _, err := s.JudgeSetupCode(ctx, id, code, false)
				if err != nil || !ok || !c.AtSignIn || c.ReplacesPassword {
					t.Errorf("the code beside the password: %+v %v %v", c, ok, err)
				}
			})
			t.Run("a factor the backup lacks", func(t *testing.T) {
				s := open(t, t.TempDir())
				if _, err := s.AddUser(ctx, User{Name: "root", Role: RoleOwner}, "", 0); err != nil {
					t.Fatal(err)
				}
				u, err := s.AddUser(ctx, User{Name: "anna", Role: RoleOperator}, password, 0)
				if err != nil {
					t.Fatal(err)
				}
				bert, err := s.AddUser(ctx, User{Name: "bert", Role: RoleOperator}, password, 0)
				if err != nil {
					t.Fatal(err)
				}
				dir := backupDir(t, s)
				codes, err := s.SetFactor(ctx, u.ID, testSecret, 1)
				if err != nil {
					t.Fatal(err)
				}
				if err := s.SetProviderFactor(ctx, u.ID, true); err != nil {
					t.Fatal(err)
				}
				if _, err := s.SetFactor(ctx, bert.ID, testSecret, 1); err != nil {
					t.Fatal(err)
				}
				if _, _, err := s.ResetFactor(ctx, bert.ID); err != nil {
					t.Fatal(err)
				}
				s, id := restore(t, s, dir)
				check(t, s, id, true, RecoveryCodeCount)
				if ok, _ := useRecovery(t, s, id, codes[0]); !ok {
					t.Error("a code of the box's factor refused")
				}
				if begun, _ := s.FactorBegun(ctx, id); !begun {
					t.Error("factor_begun is gone")
				}
				if on, _ := s.ProviderFactor(ctx, id); !on {
					t.Error("provider_2fa is gone")
				}
				b, _, err := s.User(ctx, "bert")
				if err != nil {
					t.Fatal(err)
				}
				if c, ok, _ := s.SetupCodeOf(ctx, b.ID); !ok || !c.AtSignIn {
					t.Errorf("the reset's code: %+v %v", c, ok)
				}
				if begun, _ := s.FactorBegun(ctx, b.ID); !begun {
					t.Error("bert's factor_begun is gone")
				}
			})
			t.Run("removed in the backup", func(t *testing.T) {
				s, _, _ := source(t)
				a := backupDir(t, s)
				if err := s.DeleteUser(ctx, "anna", 0); err != nil {
					t.Fatal(err)
				}
				b := backupDir(t, s)
				box, _ := restore(t, open(t, t.TempDir()), a)
				if _, err := box.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers}, Source: b, TakeKey: takeKey}); err != nil {
					t.Fatal(err)
				}
				if n, m := rows(t, box, "user_factors"), rows(t, box, "recovery_codes"); n != 0 || m != 0 {
					t.Errorf("%d factors and %d codes of a removed user", n, m)
				}
			})
			t.Run("a password chosen and a reset since a password code", func(t *testing.T) {
				s, id, _ := source(t)
				if _, _, err := s.GivePasswordCode(ctx, id, 0); err != nil {
					t.Fatal(err)
				}
				dir := backupDir(t, s)
				// a reset is told from the factor by its time
				// Built by hand, not through testkit: a later millisecond, not an event (tools/helpers).
				time.Sleep(testkit.Scale(2 * time.Millisecond))
				if err := s.SetPassword(ctx, "anna", password, 0); err != nil {
					t.Fatal(err)
				}
				if _, _, err := s.ResetFactor(ctx, id); err != nil {
					t.Fatal(err)
				}
				s, id = restore(t, s, dir)
				u, _, _ := s.User(ctx, "anna")
				c, ok, err := s.SetupCodeOf(ctx, id)
				if err != nil || !ok || u.HasPassword || !c.ReplacesPassword || !c.AtSignIn {
					t.Errorf("password %v, code %+v %v %v", u.HasPassword, c, ok, err)
				}
			})
			t.Run("closed by wrong codes, renewed since", func(t *testing.T) {
				s, id, _ := source(t)
				dir := backupDir(t, s)
				if _, err := s.RenewRecovery(ctx, id); err != nil {
					t.Fatal(err)
				}
				failFactor(t, s, id, FactorMaxFailures)
				s, id = restore(t, s, dir)
				check(t, s, id, true, 0)
				if !useStep(t, s, id, 99) {
					t.Error("an app's code refused, and no recovery code is left")
				}
			})
			t.Run("closed in the backup, turned off since", func(t *testing.T) {
				s, id, _ := source(t)
				failFactor(t, s, id, FactorMaxFailures)
				dir := backupDir(t, s)
				if err := s.DropFactor(ctx, id, false); err != nil {
					t.Fatal(err)
				}
				s, id = restore(t, s, dir)
				check(t, s, id, true, 0)
				if !useStep(t, s, id, 99) {
					t.Error("an app's code refused, and no recovery code is left")
				}
			})
			t.Run("a new factor since a reset, no password", func(t *testing.T) {
				s := open(t, t.TempDir())
				if _, err := s.AddUser(ctx, User{Name: "root", Role: RoleOwner}, "", 0); err != nil {
					t.Fatal(err)
				}
				u, err := s.AddUser(ctx, User{Name: "anna", Role: RoleOperator}, "", 0)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := s.SetFactor(ctx, u.ID, testSecret, 1); err != nil {
					t.Fatal(err)
				}
				if _, _, err := s.ResetFactor(ctx, u.ID); err != nil {
					t.Fatal(err)
				}
				dir := backupDir(t, s)
				// a factor is told from the reset's backup by its time
				// Built by hand, not through testkit: a later millisecond, not an event (tools/helpers).
				time.Sleep(testkit.Scale(2 * time.Millisecond))
				if _, err := s.SetFactor(ctx, u.ID, testSecret, 1); err != nil {
					t.Fatal(err)
				}
				rep, err := s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers}, Source: dir, TakeKey: takeKey})
				if err != nil {
					t.Fatal(err)
				}
				if got := restored(rep, "setup_codes"); got.Restored != 0 {
					t.Errorf("the report: %+v", got)
				}
				if n, m := rows(t, s, "user_factors"), rows(t, s, "setup_codes"); n != 1 || m != 0 {
					t.Errorf("%d factors and %d one-time codes, want the factor alone", n, m)
				}
			})
			t.Run("removed since", func(t *testing.T) {
				s, id, codes := source(t)
				dir := backupDir(t, s)
				useRecovery(t, s, id, codes[0])
				if err := s.DeleteUser(ctx, "anna", 0); err != nil {
					t.Fatal(err)
				}
				s, id = restore(t, s, dir)
				check(t, s, id, true, 0)
			})
		})
	}
}

// A restore undoes no revocation: an API key revoked since the backup
// stays revoked, a backup key deleted since stays deleted.
func TestRestoreKeepsRevocations(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a := newRestoreBox(t)
	s := a.s
	k, err := s.AddServerBackupKey(ctx, ServerBackupKey{Label: "laptop", Recipient: "age1aaa", Fingerprint: "SHA256:a", Kind: "x25519"}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	from := backupDir(t, s)
	tok, ok, _ := s.TokenByHash(ctx, HashToken(a.bobKey))
	if !ok {
		t.Fatal("bob's key")
	}
	if _, err := s.RevokeToken(ctx, tok.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteServerBackupKey(ctx, k.UUID); err != nil {
		t.Fatal(err)
	}
	if rep, err := s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers, ScopeSettings}, Source: from, TakeKey: true}); err != nil {
		t.Fatalf("%v %+v", err, rep)
	}
	if tok, ok, _ := s.TokenByHash(ctx, HashToken(a.bobKey)); ok && tok.DeletedAt.IsZero() {
		t.Error("a key revoked since the backup is live again")
	}
	if keys, _ := s.ServerBackupKeys(ctx); len(keys) != 0 {
		t.Errorf("a backup key deleted since the backup is back: %+v", keys)
	}
}

// A running box keeps the backup keys added since the backup and takes
// none it deleted since; a new box takes the backup's keys.
func TestRestoreBackupKeys(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a := newRestoreBox(t)
	s := a.s
	old, err := s.AddServerBackupKey(ctx, ServerBackupKey{Label: "old", Recipient: "age1aaa", Fingerprint: "SHA256:a", Kind: "x25519"}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddServerBackupKey(ctx, ServerBackupKey{Label: "kept", Recipient: "age1ccc", Fingerprint: "SHA256:c", Kind: "x25519"}, "", 0); err != nil {
		t.Fatal(err)
	}
	from := backupDir(t, s)

	fresh := open(t, t.TempDir())
	if rep, err := fresh.Restore(ctx, RestoreSelection{Scopes: []string{ScopeSettings}, Source: from, NoUsers: true, NoData: true}); err != nil {
		t.Fatalf("new box: %v %+v", err, rep)
	}
	if keys, _ := fresh.ServerBackupKeys(ctx); len(keys) != 2 {
		t.Errorf("a new box took the keys %+v, not the backup's two", keys)
	}

	if err := s.DeleteServerBackupKey(ctx, old.UUID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddServerBackupKey(ctx, ServerBackupKey{Label: "new", Recipient: "age1bbb", Fingerprint: "SHA256:b", Kind: "x25519"}, "", 0); err != nil {
		t.Fatal(err)
	}
	if rep, err := s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeSettings}, Source: from}); err != nil {
		t.Fatalf("running box: %v %+v", err, rep)
	}
	keys, _ := s.ServerBackupKeys(ctx)
	var got []string
	for _, k := range keys {
		got = append(got, k.Fingerprint)
	}
	slices.Sort(got)
	if !slices.Equal(got, []string{"SHA256:b", "SHA256:c"}) {
		t.Errorf("a running box ends with the keys %v, not the one added since and the one it kept", got)
	}
}

// The history restored without the Cubes keeps a line's room where this
// store still has it, and clears it where it does not.
func TestRestoreHistoryRoomMissing(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a := newRestoreBox(t)
	cube := a.cubes[0]
	rooms, err := a.s.Rooms(ctx, cube.ID)
	if err != nil || len(rooms) != 2 {
		t.Fatalf("%+v %v", rooms, err)
	}
	for _, r := range rooms {
		if err := a.s.InsertEvent(ctx, Event{CubeID: cube.ID, Kind: "state", Source: "device", Data: []byte(`{}`), RoomID: r.ID, SetBy: "user"}); err != nil {
			t.Fatal(err)
		}
	}
	from := backupDir(t, a.s)
	if _, err := a.s.db.Exec(`DELETE FROM rooms WHERE id = ?`, rooms[1].ID); err != nil {
		t.Fatal(err)
	}
	rep, err := a.s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeHistory}, Source: from})
	if err != nil {
		t.Fatalf("%v %+v", err, rep)
	}
	if want := (RestoreCount{Table: "log", Column: "room_id", Rows: 1}); !slices.Contains(rep.Cleared, want) {
		t.Errorf("cleared %+v, want %+v", rep.Cleared, want)
	}
	page, err := a.s.Events(ctx, EventQuery{CubeID: cube.ID, Setpoints: true})
	if err != nil || len(page) != 2 {
		t.Fatalf("%+v %v", page, err)
	}
	if page[0].RoomID != 0 || page[1].RoomID != rooms[0].ID {
		t.Errorf("the rooms %d and %d, want 0 and %d", page[0].RoomID, page[1].RoomID, rooms[0].ID)
	}
}

// The Cubes restored without the history leave a line of a room that the
// backup does not hold without a room, and the line stays.
func TestRestoreCubesClearsALinesRoom(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a := newRestoreBox(t)
	cube := a.cubes[0]
	before, err := a.s.Rooms(ctx, cube.ID)
	if err != nil || len(before) != 2 {
		t.Fatalf("%+v %v", before, err)
	}
	from := backupDir(t, a.s)
	after, err := a.s.SyncRooms(ctx, cube.ID, []uint8{1, 2, 7})
	if err != nil || len(after) != 3 {
		t.Fatalf("%+v %v", after, err)
	}
	for _, r := range []Room{after[0], after[2]} {
		if err := a.s.InsertEvent(ctx, Event{CubeID: cube.ID, Kind: "state", Source: "device", Data: []byte(`{}`), RoomID: r.ID}); err != nil {
			t.Fatal(err)
		}
	}
	rep, err := a.s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeCubes}, Serials: []string{cube.Serial}, Source: from})
	if err != nil {
		t.Fatalf("%v %+v", err, rep)
	}
	if want := (RestoreCount{Table: "log", Column: "room_id", Rows: 1}); !slices.Contains(rep.Cleared, want) {
		t.Errorf("cleared %+v, want %+v", rep.Cleared, want)
	}
	page, err := a.s.Events(ctx, EventQuery{CubeID: cube.ID})
	if err != nil || len(page) != 2 {
		t.Fatalf("%+v %v", page, err)
	}
	if page[0].RoomID != 0 || page[1].RoomID != after[0].ID {
		t.Errorf("the rooms %d and %d, want 0 and %d", page[0].RoomID, page[1].RoomID, after[0].ID)
	}
}
