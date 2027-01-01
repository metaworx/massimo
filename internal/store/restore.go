// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The restore of a server backup by scope (AP ServerBackup v1.0, Block 5,
// D6-A and D7-A; docs/store.md, "Restore by scope"): each table of the
// store belongs to scopes by its rows (scopeTables, a test fails on a
// table without one), and a scope is replaced whole, in one transaction,
// from the backup's massimo.db, opened and brought to this store's schema
// beside (internal/serverbackup):
//
//   - a row of the backup takes the id of the live row of the same uuid,
//     or of the same natural key (a role's key, a Cube's serial, a
//     target's name, a key's fingerprint), or a new one, and its
//     references follow through a map of the backup's ids to this
//     store's; a reference to a row of another scope maps by uuid;
//   - a reference to a row of another scope that this store lacks
//     refuses the restore with the list of what is missing, but one the
//     schema lets go (ON DELETE SET NULL) and one to a session, which
//     never comes back, are cleared;
//   - a live row the backup lacks is removed; where a row outside the
//     scopes still names it and its table keeps removed rows
//     (deleted_at), it stays, marked removed; what the schema removes
//     with it (ON DELETE CASCADE) goes, and what it clears is cleared;
//   - the sealed secrets of the rows taken are opened with the backup's
//     key file and sealed with this store's, or, where this store takes
//     the backup's key (D7-A), every sealed secret is sealed with that
//     one; the store's record of the keys (identitykey.go) is then
//     written for the key taken, in the same transaction, the keys it
//     replaced among the former ones.
//
// The references are read from the schema (PRAGMA foreign_key_list), so
// that a later table's are followed without new code; a dry run answers
// what a restore would do, and rolls it back.

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// The scopes a restore replaces, each whole (D6-A).
const (
	// ScopeSettings is the system settings: the settings but the box's
	// identifiers, and the server backups' targets and keys.
	ScopeSettings = "settings"
	// ScopeUsers is users and sign-in: the users that are not an
	// integration's, their second factors and recovery codes, the roles
	// and their capabilities, the sign-in
	// providers and their identities, the users' API keys, preferences
	// and push subscriptions; the key file travels with it (D7-A), and
	// with it alone: the identity scope takes no key.
	ScopeUsers = "users"
	// ScopeIntegrations is the integrations with their users, their
	// identities and their keys.
	ScopeIntegrations = "integrations"
	// ScopeUnits is the units the integrations provide, each with its
	// description and state (AP HeatSource, Block 1), and the owner's labels
	// of them (Block 7). Their commands and log rows are ScopeHistory's.
	ScopeUnits = "units"
	// ScopeCubes is Cubes by their serials, each with its rooms, its Cube
	// backups and its commands.
	ScopeCubes = "cubes"
	// ScopeApartments is the apartments with their rooms, their units and
	// their stays (AP Apartments v1.4, Block 4): the rooms, the units and
	// the users are held by uuid, so a restore of cubes, units or users
	// leaves them, and one whose target is gone is shown as lost; a restore
	// of this scope carries the stays' dates.
	ScopeApartments = "apartments"
	// ScopeHistory is the audit, the log and the commands of no Cube.
	ScopeHistory = "history"
	// ScopeIdentity is the box's identifiers, node.id and tenant.id, and
	// nothing of the keys: another box's key file placed with them alone
	// would break every OPAQUE record and sealed secret that is live.
	ScopeIdentity = "identity"
)

// RestoreScopes are the scopes, in the order a restore names them.
var RestoreScopes = []string{ScopeSettings, ScopeUsers, ScopeIntegrations, ScopeUnits, ScopeCubes, ScopeApartments, ScopeHistory, ScopeIdentity}

// The errors of a restore refused.
var (
	// ErrRestoreMissing is a backup whose rows name rows of a scope not
	// restored that this store lacks: RestoreReport.Missing lists them.
	ErrRestoreMissing = errors.New("store: the backup's rows name rows of other scopes that this store lacks; restore those scopes too")
	// ErrRestoreNoOwner is a restore of users and sign-in that would
	// leave a store with an owner without one, or a new box's
	// (RestoreSelection.NoUsers) without an enabled one.
	ErrRestoreNoOwner = errors.New("store: the backup holds no owner; restoring users and sign-in would leave this server without one")
	// ErrRestoreNoSourceKey is a restore whose rows taken hold a sealed
	// value, from a backup whose key file is not known (RestoreSelection
	// has no SourceKey and Source no key file): the value cannot be
	// opened, and the restore would count it lost and replace a live one
	// with it. Narrowest: only a sealed value in a row taken refuses;
	// a backup with none restores as it did.
	ErrRestoreNoSourceKey = errors.New("store: the backup's key file is not known, and the rows taken hold sealed secrets")
	// ErrRestoreKeyHeld is a restore after one that gave the store another
	// key, before the restart that reads it (KeyReplaced).
	ErrRestoreKeyHeld = errors.New("store: a restore gave the store another key and the server has not restarted since")
	// ErrRestoreHasData is a new box's restore (RestoreSelection.NoData)
	// on a store that holds what a restore without a backup first would
	// lose: a Cube, a room, an integration.
	ErrRestoreHasData = errors.New("store: this server holds data a restore without a backup first would lose")
)

// NewBoxHolds counts what a store holds that a restore without a backup
// first would lose (AP ServerBackup, Block 11): its configured Cubes,
// its rooms and its integrations, none removed. A Cube discovery found
// and nobody added is none.
type NewBoxHolds struct {
	Cubes        int `json:"cubes"`
	Rooms        int `json:"rooms"`
	Integrations int `json:"integrations"`
}

// Empty reports whether the store holds none of them.
func (h NewBoxHolds) Empty() bool { return h.Cubes == 0 && h.Rooms == 0 && h.Integrations == 0 }

// String names what the store holds, for a refusal: "1 Cube, 6 rooms".
func (h NewBoxHolds) String() string {
	var parts []string
	add := func(n int, one, many string) {
		switch {
		case n == 1:
			parts = append(parts, "1 "+one)
		case n > 1:
			parts = append(parts, fmt.Sprintf("%d %s", n, many))
		}
	}
	add(h.Cubes, "Cube", "Cubes")
	add(h.Rooms, "room", "rooms")
	add(h.Integrations, "integration", "integrations")
	return strings.Join(parts, ", ")
}

// NewBoxHolds counts what the store holds that a new box's restore,
// without a backup first, would lose.
func (s *Store) NewBoxHolds(ctx context.Context) (NewBoxHolds, error) {
	return newBoxHolds(ctx, s.db)
}

// newBoxHolds counts them through q, the store or a transaction.
func newBoxHolds(ctx context.Context, q queryer) (NewBoxHolds, error) {
	var h NewBoxHolds
	for _, c := range []struct {
		n     *int
		query string
	}{
		{&h.Cubes, `SELECT count(*) FROM main.cubes WHERE configured = 1 AND deleted_at IS NULL`},
		{&h.Rooms, `SELECT count(*) FROM main.rooms WHERE deleted_at IS NULL`},
		{&h.Integrations, `SELECT count(*) FROM main.integrations WHERE deleted_at IS NULL`},
	} {
		if err := q.QueryRowContext(ctx, c.query).Scan(c.n); err != nil {
			return NewBoxHolds{}, fmt.Errorf("store: what the store holds: %w", err)
		}
	}
	return h, nil
}

// scopeTable is the rows of a table that belong to a scope.
type scopeTable struct {
	table string
	// scope is one of RestoreScopes; "" is never restored.
	scope string
	// where selects the rows, over the table's columns, {db} naming the
	// schema of the tables it reads besides; "" is every row.
	where string
	// match are the columns a row is matched by after its uuid, among
	// the rows not removed.
	match []string
	// null are the columns a row taken from the backup is written
	// without.
	null []string
	// keep selects, over this store, the live rows the backup lacks that
	// stay as they are, {now} the store's time: a target that holds a
	// copy of a pinned backup, the one taken before the restore among
	// them, so that its copies stay in the catalogue; every backup key
	// added since the backup.
	keep string
	// keepLive leaves out a row of the backup that a live row outside
	// the scopes holds a unique value of: a push subscription's endpoint
	// that a session's subscription holds now, which registers itself
	// again anyway.
	keepLive bool
}

// The rows of the scopes' selections that the tables share.
const (
	regularIDs     = `SELECT id FROM {db}.users WHERE integration_id IS NULL`
	integrationIDs = `SELECT id FROM {db}.users WHERE integration_id IS NOT NULL`
	apiTokenIDs    = `SELECT id FROM {db}.tokens WHERE kind = 'api'`
	cubeSerials    = `serial IN (SELECT serial FROM temp.restore_serials)`
	cubeIDs        = `SELECT id FROM {db}.cubes WHERE ` + cubeSerials
)

// pinnedCopyTargets are the targets that hold a copy of a backup pinned
// now.
const pinnedCopyTargets = `id IN (SELECT c.target_id FROM main.server_backup_copies c JOIN main.server_backups b ON b.id = c.backup_id
	WHERE c.state = 'there' AND b.pinned_until > {now})`

// keptPushKey keeps this store's push key where the backup holds none,
// as one made before the key's first use, right after a new key among
// them: the browsers subscribed with it keep being told.
const keptPushKey = `key = '` + VAPIDKey + `' AND NOT EXISTS (SELECT 1 FROM bk.settings WHERE key = '` + VAPIDKey + `')`

// scopeTables places every row of every table of the store in one scope,
// or among the rows never restored. A table added later is placed here
// (TestEveryTableInAScope), or a restore would leave it out.
var scopeTables = []scopeTable{
	{table: "settings", scope: ScopeSettings, where: `key NOT IN ('` + NodeIDKey + `', '` + TenantIDKey + `', '` + KeyRecordKey + `', '` + KeyWarningKey + `', '` + TimeZoneToldKey + `', '` + ProxyApartmentsToldKey + `', '` + MailRestoreKey + `', '` + WayInKey + `', '` + RetiredPushKey + `', '` + PushRenewalsKey + `', '` + MaintenanceKey + `', '` + AuthInvalidatedKey + `', '` + KeysInvalidatedKey + `', '` + AddressesInvalidatedKey + `', '` + InvalidationUntoldKey + `', '` + SettledKey + `')`, keep: keptPushKey},
	{table: "server_backup_targets", scope: ScopeSettings, match: []string{"name"}, keep: pinnedCopyTargets},
	{table: "server_backup_keys", scope: ScopeSettings, match: []string{"fingerprint"}, where: `fingerprint IN (SELECT fingerprint FROM temp.restore_live_keys)`, keep: `1`},

	{table: "roles", scope: ScopeUsers, match: []string{"key"}},
	{table: "role_labels", scope: ScopeUsers},
	{table: "role_capabilities", scope: ScopeUsers},
	{table: "capabilities_disabled", scope: ScopeUsers},
	{table: "capabilities_second_factor", scope: ScopeUsers},
	{table: "users", scope: ScopeUsers, where: `integration_id IS NULL`},
	{table: "user_bounds", scope: ScopeUsers, where: `user_id IN (` + regularIDs + `)`},
	{table: "user_factors", scope: ScopeUsers},
	{table: "recovery_codes", scope: ScopeUsers},
	{table: "setup_codes", scope: ScopeUsers},
	{table: "auth_providers", scope: ScopeUsers, match: []string{"key"}},
	{table: "user_identities", scope: ScopeUsers, where: `provider_id IS NOT NULL`},
	{table: "tokens", scope: ScopeUsers, where: `kind = 'api' AND user_id IN (` + regularIDs + `)`, null: []string{"parent_id"}},
	{table: "preferences", scope: ScopeUsers, where: `user_id IN (` + regularIDs + `)`},
	{table: "push_subscriptions", scope: ScopeUsers, where: `user_id IN (` + regularIDs + `) AND token_id IN (` + apiTokenIDs + `)`, keepLive: true},

	{table: "integrations", scope: ScopeIntegrations},
	{table: "users", scope: ScopeIntegrations, where: `integration_id IS NOT NULL`},
	{table: "user_identities", scope: ScopeIntegrations, where: `integration_id IS NOT NULL`},
	{table: "tokens", scope: ScopeIntegrations, where: `kind = 'api' AND user_id IN (` + integrationIDs + `)`, null: []string{"parent_id"}},
	{table: "preferences", scope: ScopeIntegrations, where: `user_id IN (` + integrationIDs + `)`},
	{table: "push_subscriptions", scope: ScopeIntegrations, where: `user_id IN (` + integrationIDs + `) AND token_id IN (` + apiTokenIDs + `)`, keepLive: true},

	// no match: buildMap joins each match column on its own, so source_key
	// would match a unit of another integration; units are joined by uuid
	{table: "units", scope: ScopeUnits},
	{table: "unit_labels", scope: ScopeUnits},

	{table: "cubes", scope: ScopeCubes, where: cubeSerials, match: []string{"serial"}},
	{table: "rooms", scope: ScopeCubes, where: `cube_id IN (` + cubeIDs + `)`},
	{table: "devices", scope: ScopeCubes, where: `cube_id IN (` + cubeIDs + `)`},
	{table: "room_labels", scope: ScopeCubes, where: `target_id IN (SELECT id FROM {db}.rooms WHERE cube_id IN (` + cubeIDs + `))`},
	{table: "device_labels", scope: ScopeCubes, where: `target_id IN (SELECT id FROM {db}.devices WHERE cube_id IN (` + cubeIDs + `))`},
	{table: "backups", scope: ScopeCubes, where: `cube_id IN (` + cubeIDs + `)`},
	{table: "backup_data", scope: ScopeCubes, where: `id IN (SELECT id FROM {db}.backups WHERE cube_id IN (` + cubeIDs + `))`},
	{table: "commands", scope: ScopeCubes, where: `cube_id IN (` + cubeIDs + `) OR parent_id IN (SELECT id FROM {db}.commands WHERE cube_id IN (` + cubeIDs + `))`},

	{table: "apartments", scope: ScopeApartments, match: []string{"key"}},
	{table: "apartment_rooms", scope: ScopeApartments},
	{table: "apartment_units", scope: ScopeApartments},
	{table: "apartment_users", scope: ScopeApartments},
	{table: "apartment_labels", scope: ScopeApartments},

	{table: "commands", scope: ScopeHistory, where: `cube_id IS NULL AND (parent_id IS NULL OR parent_id IN (SELECT id FROM {db}.commands WHERE cube_id IS NULL))`},
	{table: "audit", scope: ScopeHistory},
	{table: "log", scope: ScopeHistory},

	{table: "settings", scope: ScopeIdentity, where: `key IN ('` + NodeIDKey + `', '` + TenantIDKey + `')`},

	// Never restored: the sessions and what hangs on one, the schema's
	// own rows, the sign-in's lockouts, the Cube backups' pending
	// changes, and the live catalogue of the server's backups.
	{table: "tokens", where: `kind = 'session'`},
	// the box's own record of its keys and the state of the warning about
	// the key file (identitykey.go, keywarning.go)
	{table: "settings", where: `key IN ('` + KeyRecordKey + `', '` + KeyWarningKey + `', '` + TimeZoneToldKey + `', '` + ProxyApartmentsToldKey + `')`},
	// the push key a new key retired, and the browsers that may subscribe
	// again (push_retired.go): no restore brings them back
	{table: "settings", where: `key IN ('` + RetiredPushKey + `', '` + PushRenewalsKey + `', '` + SettledKey + `')`},
	// (SettledKey, how far the log's alerts are worked out, is the live
	// log's own: a restore of the log deletes it, logNames)
	// that the server has had a way in: a restore sets it and never clears
	// it (keepWayIn)
	{table: "settings", where: `key = '` + WayInKey + `'`},
	// that a restore switched mail off (mail_off.go)
	{table: "settings", where: `key = '` + MailRestoreKey + `'`},
	// the maintenance mode is the box's own: no restore switches it, or
	// hands the box another's key (maintenance.go)
	{table: "settings", where: `key = '` + MaintenanceKey + `'`},
	// when everybody's passwords and keys were last removed, and addresses
	// set back to be confirmed: no restore takes that away or replaces it; a
	// store that holds none takes the backup's (adoptLatches,
	// restore_invalidated.go)
	{table: "settings", where: `key IN ('` + AuthInvalidatedKey + `', '` + KeysInvalidatedKey + `', '` + AddressesInvalidatedKey + `')`},
	// a step whose notices are not queued yet is this box's to tell: no
	// restore brings one of another time or takes this one away
	// (invalidate_untold.go)
	{table: "settings", where: `key = '` + InvalidationUntoldKey + `'`},
	{table: "push_subscriptions", where: `token_id NOT IN (` + apiTokenIDs + `)`},
	{table: "schema_version"},
	{table: "auth_failures"},
	{table: "backup_pending"},
	{table: "server_backups"},
	{table: "server_backup_copies"},
	// the mail queued and sent: a restore must not send old mail; the
	// backup's waiting security notices alone come over (restore_notices.go)
	{table: "mail_outbox"},
	// the links mailed: a restore must not make one valid again
	{table: "mail_links"},
	// the confirmations of the last day, as the outbox they count
	{table: "mail_address_resets"},
	// a settings run goes on over a restore of the server; its command and
	// its Cube are cleared or kept by the schema
	{table: "config_runs"},
	{table: "config_run_values"},
	{table: "config_run_restores"},
	{table: "config_run_steps"},
}

// sealedColumn is a column that holds sealed secrets (secret.go), with
// the column of its additional data.
type sealedColumn struct {
	table, column, aad string
	// where selects the rows that hold one; "" every row.
	where string
	// json is a value kept as a JSON string, a setting's.
	json bool
}

// sealedColumns are the sealed secrets of the store: a provider's client
// secret, a target's secret, a second factor's secret and the key of its
// recovery codes, the key of a setup code, a mail's body, and the settings
// of sealedSettings.
var sealedColumns = []sealedColumn{
	{table: "auth_providers", column: "client_secret", aad: "uuid"},
	{table: "server_backup_targets", column: "secret", aad: "uuid"},
	{table: "user_factors", column: "secret", aad: "uuid"},
	{table: "user_factors", column: "recovery_key", aad: "uuid"},
	{table: "setup_codes", column: "key", aad: "uuid"},
	{table: "mail_outbox", column: "body", aad: "uuid"},
	{table: "settings", column: "value", aad: "key", where: `key IN (` + quotedList(sealedSettings) + `)`, json: true},
}

// quotedList is the SQL list of the texts, quoted.
func quotedList(vs []string) string {
	var parts []string
	for _, v := range vs {
		parts = append(parts, "'"+strings.ReplaceAll(v, "'", "''")+"'")
	}
	return strings.Join(parts, ", ")
}

// RestoreSelection is what Restore replaces, and from where.
type RestoreSelection struct {
	// Scopes are the scopes replaced, of RestoreScopes.
	Scopes []string
	// Serials are the Cubes of ScopeCubes; none is every Cube the backup
	// holds.
	Serials []string
	// Source is the backup's data directory: its massimo.db, at this
	// store's schema version, and its key file, identity.key or
	// opaque.key, which opens the backup's sealed secrets.
	Source string
	// SourceKey, 96 bytes, is the key file's bytes that open the
	// backup's sealed secrets where Source holds no key file: the key
	// the backup's record names, from this box or from a file the admin
	// named (internal/serverbackup). nil reads Source's.
	SourceKey []byte
	// TakeKey says that this store takes the backup's key (D7-A, with
	// ScopeUsers): every sealed secret, the live ones too, is then
	// sealed with it, and the store's record of the keys written for it
	// in the restore's transaction. The caller puts the files in place
	// once Restore has returned. A key that the store's record lists as
	// replaced on purpose is refused (ErrKeyReplaced).
	TakeKey bool
	// SignedBy is the key that signed the backup's manifest. With TakeKey,
	// a backup signed by a signing key this box's record lists as replaced
	// on purpose is refused (ErrKeyReplaced), whatever keys it names: who
	// holds that key can sign what it likes.
	SignedBy ed25519.PublicKey
	// OnBox says that the restore is the command's on the box, into the
	// store itself: it starts no wait for the sensitive mail settings (AP
	// Mail v1.0, Block 11). Never set for a restore a request asked for.
	OnBox bool
	// MergeFormer says that the former keys of the backup's own record of
	// the keys join this box's, with TakeKey: the caller proved the
	// record, by the backup's signature under the signing key derived
	// from the key file taken. A backup whose record is not proved, one
	// of the layout before the key file, one restored with this box's own
	// key, brings no former key (internal/serverbackup).
	MergeFormer bool
	// Restricted restores nothing of the backup that lets someone in
	// (restore_accounts.go): users and sign-in and the integrations only
	// add what is missing, without credentials, and the settings bring
	// restrictedSettings alone. It takes no key (TakeKey) and no identity.
	Restricted bool
	// AccountsConfirm is the Hash of the list a restricted restore of
	// users and sign-in brings back, as a dry run of it answered it.
	AccountsConfirm string
	// DryRun answers what the restore would do and changes nothing.
	DryRun bool
	// NoUsers refuses the restore with ErrHasUsers where this store has
	// a regular user, counted in the restore's transaction: a new box
	// started from a backup in the first owner's window (AP ServerBackup
	// v1.0, Block 11), which a first owner made meanwhile closes. With
	// users and sign-in it also refuses, with ErrRestoreNoOwner, a backup
	// that leaves no enabled regular owner: the box would stay open, or
	// have nobody to sign in as its owner.
	NoUsers bool
	// NoData refuses the restore with ErrRestoreHasData where this store
	// holds a configured Cube, a room or an integration (NewBoxHolds),
	// counted in the restore's transaction: a new box takes no backup
	// first, so a store with anything to lose is none.
	NoData bool

	// statement, set by a test alone, gets each statement that exec and
	// count run, before it runs, with the transaction it runs in.
	statement func(tx *sql.Tx, query string, args []any)
}

// RestoreReport is what a restore did, or would do.
type RestoreReport struct {
	// Tables are the rows per scope and table.
	Tables []RestoreTable `json:"tables"`
	// Missing are the rows of other scopes the backup's rows name and
	// this store lacks; any refuses the restore (ErrRestoreMissing).
	Missing []MissingRow `json:"missing"`
	// Cleared are the references let go: to a row this store lacks
	// that the schema lets go, to a session, or to a live row the
	// restore removed.
	Cleared []RestoreCount `json:"cleared"`
	// Removed are the live rows outside the scopes that went with a row
	// the restore removed (ON DELETE CASCADE).
	Removed []RestoreCount `json:"removed"`
	// Lost counts the sealed secrets that did not open: each is to be
	// entered again.
	Lost int `json:"secrets_lost"`
	// AccountsOnly is what a restricted restore brings back
	// (RestoreSelection.Restricted); nil for any other.
	AccountsOnly *AccountsOnly `json:"accounts_only,omitempty"`
	// Invalidated is what of the backup stays out since it was removed for
	// everybody after the backup was made; nil for nothing.
	Invalidated *RestoreInvalidated `json:"invalidated,omitempty"`
	// Cubes are the Cubes of ScopeCubes, as the store holds them after.
	Cubes []RestoredCube `json:"cubes"`
	// MailOff is set where the restore switched mail off.
	MailOff *RestoreMailOff `json:"mail_off,omitempty"`
	// Untied are the users whose addresses stood on a sign-in provider's
	// account that did not come with the restore, for their notices.
	Untied []Untied `json:"-"`
	// LeftOut are the scopes asked for that this restore does not take:
	// ScopeUnits of a restricted one.
	LeftOut []string `json:"left_out,omitempty"`
}

// RestoreMailOff is what a restore left behind that switched mail off:
// Waiting mails that wait for it to be switched on again.
type RestoreMailOff struct {
	Waiting int `json:"waiting"`
}

// Untied is a user's addresses before and after the restore untied them.
type Untied struct {
	UserID  int64
	Was, Is UserEmail
}

// RestoreTable is a table's rows in a scope: Restored taken from the
// backup, of which Replaced took the place of a live row; Removed the
// live rows the backup lacks, of which KeptRemoved stay, marked removed,
// since a row outside the scopes names them.
type RestoreTable struct {
	Scope       string `json:"scope"`
	Table       string `json:"table"`
	Restored    int    `json:"restored"`
	Replaced    int    `json:"replaced"`
	Removed     int    `json:"removed"`
	KeptRemoved int    `json:"kept_removed"`
}

// MissingRow is a row of another scope that a row of the backup names
// and this store lacks: its table, uuid and name (a user's, a Cube's
// serial, a role's key, …), and the table that names it.
type MissingRow struct {
	Table string `json:"table"`
	UUID  string `json:"uuid"`
	Name  string `json:"name,omitempty"`
	By    string `json:"by"`
}

// RestoreCount is a number of rows of a table, or of a table's column.
type RestoreCount struct {
	Table  string `json:"table"`
	Column string `json:"column,omitempty"`
	Rows   int    `json:"rows"`
}

// RestoredCube is a Cube of a restore: Live where this store held it
// before, and Backup its newest Cube backup, the configuration the Cube
// restore could write onto it ("" none).
type RestoredCube struct {
	Serial string `json:"serial"`
	Name   string `json:"name"`
	Live   bool   `json:"live"`
	Backup string `json:"backup,omitempty"`
}

// Restore replaces the scopes of sel from the backup in sel.Source, in
// one transaction (see the file's comment), and reports what it did; with
// sel.DryRun what it would do. A reference this store cannot satisfy is
// ErrRestoreMissing, with the report's Missing; users and sign-in that
// would leave no owner is ErrRestoreNoOwner. Restore takes the store's
// connection for its duration: nothing else is written meanwhile.
func (s *Store) Restore(ctx context.Context, sel RestoreSelection) (RestoreReport, error) {
	if err := s.writable(); err != nil {
		return RestoreReport{}, err
	}
	// what this process would seal with its key of before, the next start
	// could not open
	if s.KeyReplaced() {
		return RestoreReport{}, ErrRestoreKeyHeld
	}
	scopes, err := checkScopes(sel.Scopes)
	if err != nil {
		return RestoreReport{}, err
	}
	if sel.Restricted {
		if scopes[ScopeIdentity] {
			return RestoreReport{}, errors.New("store: restore: a restricted backup gives no identity")
		}
		sel.TakeKey, sel.MergeFormer = false, false
	}
	src := Path(sel.Source)
	if _, err := os.Stat(src); err != nil {
		return RestoreReport{}, fmt.Errorf("store: restore: %w", err)
	}
	srcKey, err := sourceKey(sel)
	if err != nil {
		return RestoreReport{}, err
	}
	var bkKey []byte
	if srcKey != nil {
		if bkKey, err = deriveSealKey(srcKey); err != nil {
			return RestoreReport{}, err
		}
	}
	r := &restorer{s: s, sel: sel, scopes: scopes, liveKey: s.sealKey(), bkKey: bkKey, srcKey: srcKey}
	r.newKey = r.liveKey
	if sel.TakeKey {
		if bkKey == nil {
			return RestoreReport{}, errors.New("store: restore: there is no key file to take")
		}
		r.newKey = bkKey
	}
	conn, err := s.db.Conn(ctx)
	if err != nil {
		return RestoreReport{}, fmt.Errorf("store: restore: %w", err)
	}
	defer conn.Close()
	// The connection is the store's one: what is changed on it here is
	// changed back below, however ctx ends, so none of these statements
	// ends with ctx, which could report one done as failed, and neither
	// does the transaction (beginHeld).
	bg := context.WithoutCancel(ctx)
	// The references are followed by the restore itself, and checked at
	// its end; the pragma is a no-op within a transaction.
	if _, err := conn.ExecContext(bg, `PRAGMA foreign_keys = OFF`); err != nil {
		return RestoreReport{}, fmt.Errorf("store: restore: %w", err)
	}
	defer conn.ExecContext(bg, `PRAGMA foreign_keys = ON`)
	if _, err := conn.ExecContext(bg, `ATTACH DATABASE ? AS bk`, src); err != nil {
		return RestoreReport{}, fmt.Errorf("store: restore: the backup's store: %w", err)
	}
	defer conn.ExecContext(bg, `DETACH DATABASE bk`)
	tx, err := beginHeld(ctx, conn)
	if err != nil {
		return RestoreReport{}, fmt.Errorf("store: restore: %w", err)
	}
	defer tx.Rollback()
	r.tx = tx
	// A restore never takes away that the server has had a way in (WayInKey),
	// and takes it from a backup that says so.
	way := scopes[ScopeSettings] || scopes[ScopeUsers] || scopes[ScopeIntegrations]
	var had bool
	if way {
		if had, err = wayInOf(ctx, tx); err != nil {
			return r.rep, fmt.Errorf("store: restore: %w", err)
		}
	}
	// the accounts' waits for the mail settings, judged by what the
	// restore changes; a restricted one brings accounts without a password
	// and changes none
	waits := !sel.Restricted && (scopes[ScopeUsers] || scopes[ScopeIntegrations])
	// none starts where the command on the box restores, or the server,
	// as it is before anything is replaced, never had a way in
	exempt := sel.OnBox || !had
	if waits {
		if err := r.keepMailStanding(ctx); err != nil {
			return r.rep, fmt.Errorf("store: restore: the mail settings' waits: %w", err)
		}
	}
	// Before anything changes, and before a restricted restore narrows the
	// scopes: it tells of them too.
	if err := r.latches(ctx); err != nil {
		return r.rep, err
	}
	if err := r.restore(ctx); err != nil {
		return r.rep, err
	}
	if waits {
		if err := r.noteMailWaits(ctx, exempt); err != nil {
			return r.rep, fmt.Errorf("store: restore: the mail settings' waits: %w", err)
		}
	}
	// A restore may take the backup's passwords, or give the store another
	// key: no handover token of before outlives it.
	if err := endAllHandovers(ctx, tx); err != nil {
		return r.rep, fmt.Errorf("store: restore: %w", err)
	}
	if way {
		if err := s.keepWayIn(ctx, tx, had); err != nil {
			return r.rep, fmt.Errorf("store: restore: %w", err)
		}
	}
	// Not from a restricted backup: nothing that could be anyone's writes a
	// setting of the box's own.
	if !sel.Restricted {
		if err := r.adoptLatches(ctx); err != nil {
			return r.rep, err
		}
	}
	if sel.DryRun {
		return r.rep, nil
	}
	if err := commitHeld(ctx, tx); err != nil {
		return r.rep, fmt.Errorf("store: restore: %w", err)
	}
	// set while the restore holds the store's one connection, so that no
	// read of the restored rows comes before it
	if sel.TakeKey {
		var replaced []byte
		if !bytes.Equal(r.newKey, r.liveKey) {
			replaced = r.newKey
		}
		s.secretMu.Lock()
		s.replaced = replaced
		s.secretMu.Unlock()
	}
	if scopes[ScopeHistory] {
		s.logReplaced()
	}
	return r.rep, nil
}

// checkScopes refuses an empty or unknown scope, and returns them as a set.
func checkScopes(list []string) (map[string]bool, error) {
	if len(list) == 0 {
		return nil, errors.New("store: restore: no scope")
	}
	out := map[string]bool{}
	for _, sc := range list {
		if !slices.Contains(RestoreScopes, sc) {
			return nil, fmt.Errorf("store: restore: no scope %q", sc)
		}
		out[sc] = true
	}
	return out, nil
}

// sourceKey is the backup's key file's 96 bytes: the selection's
// SourceKey, else the identity.key or opaque.key of its directory; nil
// where there is none.
func sourceKey(sel RestoreSelection) ([]byte, error) {
	if sel.SourceKey != nil {
		if len(sel.SourceKey) != IdentityKeyLen {
			return nil, fmt.Errorf("store: restore: the key given has %d bytes, want %d", len(sel.SourceKey), IdentityKeyLen)
		}
		return sel.SourceKey, nil
	}
	for _, name := range []string{IdentityKeyFileName, OpaqueKeyFileName} {
		b, err := os.ReadFile(filepath.Join(sel.Source, name))
		switch {
		case errors.Is(err, fs.ErrNotExist):
			continue
		case err != nil:
			return nil, fmt.Errorf("store: restore: %w", err)
		}
		key, err := ParseIdentityKey(b)
		if err != nil {
			return nil, fmt.Errorf("store: restore: the backup's %s: %w", name, err)
		}
		return key, nil
	}
	return nil, nil
}

// column is a column of a table, as PRAGMA table_info gives it.
type column struct {
	name    string
	notNull bool
	pk      bool
}

// foreignKey is a reference of a table, as PRAGMA foreign_key_list gives
// it: its id, the parent table, the column and the action on delete.
type foreignKey struct {
	id       int
	parent   string
	from     string
	onDelete string
}

// tableInfo is what the restore knows of a table.
type tableInfo struct {
	cols []column
	fks  []foreignKey
}

func (t tableInfo) has(name string) bool {
	return slices.ContainsFunc(t.cols, func(c column) bool { return c.name == name })
}

func (t tableInfo) col(name string) column {
	for _, c := range t.cols {
		if c.name == name {
			return c
		}
	}
	return column{}
}

// fkOf is the reference of the column name, if any.
func (t tableInfo) fkOf(name string) (foreignKey, bool) {
	for _, fk := range t.fks {
		if fk.from == name {
			return fk, true
		}
	}
	return foreignKey{}, false
}

// identified reports whether the table's rows have an id of their own,
// not a reference, and a uuid: the rows the restore matches and maps.
func (t tableInfo) identified() bool {
	_, ref := t.fkOf("id")
	return t.col("id").pk && t.has("uuid") && !ref
}

// violation is a row that names a missing row, as PRAGMA
// foreign_key_check gives it.
type violation struct {
	table string
	rowid int64
	fkid  int
}

// restorer is one restore's state.
type restorer struct {
	s      *Store
	tx     *sql.Tx
	sel    RestoreSelection
	scopes map[string]bool
	rep    RestoreReport

	liveKey, bkKey, newKey []byte
	srcKey                 []byte // the backup's key file's bytes

	info     map[string]tableInfo
	order    []string            // the tables restored, in scopeTables' order
	mapped   map[string]bool     // the tables whose ids the map holds
	own      map[string]bool     // the tables restored whose rows take mapped ids
	offset   map[string]int64    // the tables restored whole whose ids go above the live ones by this
	temps    []string            // the temporary tables made
	kept     map[string]int      // the rows kept removed per table
	old      map[string]bool     // the tables whose removed rows are kept aside
	children map[string][]string // the tables that name a table
	applied  []string            // what a restricted restore wrote, row by row
}

// entries are the scopeTables of the scopes restored.
func (r *restorer) entries() []scopeTable {
	var out []scopeTable
	for _, e := range scopeTables {
		if e.scope != "" && r.scopes[e.scope] {
			out = append(out, r.latch(e))
		}
	}
	return out
}

// where is a selection of e over db.
func where(e scopeTable, db string) string {
	if e.where == "" {
		return "1"
	}
	return "(" + strings.ReplaceAll(e.where, "{db}", db) + ")"
}

// keptLive selects the live rows of a table that the backup lacks and
// that stay as they are (scopeTable.keep); "0" none. It reads the map,
// so it holds once the maps are built.
func (r *restorer) keptLive(table string) string {
	var parts []string
	for _, e := range r.entries() {
		if e.table == table && e.keep != "" {
			parts = append(parts, "("+strings.ReplaceAll(e.keep, "{now}", "'"+r.s.nowText()+"'")+")")
		}
	}
	switch {
	case len(parts) == 0:
		return "0"
	case !r.own[table]:
		// rows without ids of their own, a setting's: keep says alone which stay
		return "(" + strings.Join(parts, " OR ") + ")"
	}
	return "(" + strings.Join(parts, " OR ") + ` AND id NOT IN (SELECT new FROM temp.restore_map WHERE tbl = '` + table + `' AND mine = 1 AND matched = 1))`
}

// selOf is the rows of a table restored, over db: every entry's selection.
func (r *restorer) selOf(table, db string) string {
	var parts []string
	for _, e := range r.entries() {
		if e.table == table {
			parts = append(parts, where(e, db))
		}
	}
	if len(parts) == 0 {
		return "0"
	}
	return "(" + strings.Join(parts, " OR ") + ")"
}

// among selects the rows whose col, an id or a rowid, is among those the
// query ids selects, in a query that searches col's table by another
// column besides. The unary plus keeps SQLite from searching an index by
// both lists at once, which it does by probing every pair of their
// values: that took the square of a table's rows, and a plan of a
// restore over a few thousand lines of history ran for tens of seconds.
func among(col, ids string) string { return "+" + col + " IN (" + ids + ")" }

// neverOf is the rows of table that are never restored, over db; "0"
// none.
func neverOf(table, db string) string {
	var parts []string
	for _, e := range scopeTables {
		if e.table == table && e.scope == "" && e.where != "" {
			parts = append(parts, where(e, db))
		}
	}
	if len(parts) == 0 {
		return "0"
	}
	return "(" + strings.Join(parts, " OR ") + ")"
}

// q quotes an identifier.
func q(name string) string { return `"` + strings.ReplaceAll(name, `"`, `""`) + `"` }

// next tells a test's hook, where one is set, of the statement to come.
func (r *restorer) next(query string, args []any) {
	if r.sel.statement != nil {
		r.sel.statement(r.tx, query, args)
	}
}

// exec runs a statement of the restore.
func (r *restorer) exec(ctx context.Context, query string, args ...any) (int, error) {
	r.next(query, args)
	res, err := r.tx.ExecContext(ctx, query, args...)
	if err != nil {
		return 0, fmt.Errorf("store: restore: %w", err)
	}
	n, _ := res.RowsAffected()
	return int(n), nil
}

// count runs a count of the restore.
func (r *restorer) count(ctx context.Context, query string, args ...any) (int, error) {
	r.next(query, args)
	var n int
	if err := r.tx.QueryRowContext(ctx, query, args...).Scan(&n); err != nil {
		return 0, fmt.Errorf("store: restore: %w", err)
	}
	return n, nil
}

// temp makes a temporary table of the restore, dropped at its end.
func (r *restorer) temp(ctx context.Context, name, def string) error {
	if _, err := r.exec(ctx, `CREATE TEMP TABLE `+q(name)+` `+def); err != nil {
		return err
	}
	r.temps = append(r.temps, name)
	return nil
}

// restore is the restore inside its transaction: what a restricted one
// only adds first, so that the rows replaced after it find the accounts,
// then every other scope, replaced whole (run).
func (r *restorer) restore(ctx context.Context) error {
	if r.sel.NoUsers {
		if err := r.s.noUsers(ctx, r.tx); err != nil {
			return err
		}
	}
	if r.sel.NoData {
		h, err := newBoxHolds(ctx, r.tx)
		if err != nil {
			return err
		}
		if !h.Empty() {
			return fmt.Errorf("%w: it holds %s", ErrRestoreHasData, h)
		}
	}
	var bkVersion int
	if err := r.tx.QueryRowContext(ctx, `SELECT coalesce(max(version), 0) FROM bk.schema_version`).Scan(&bkVersion); err != nil {
		return fmt.Errorf("store: restore: the backup's store: %w", err)
	}
	if bkVersion != r.s.schema {
		return fmt.Errorf("store: restore: the backup's store is of schema version %d, this one of %d", bkVersion, r.s.schema)
	}
	if !r.sel.Restricted {
		return r.run(ctx)
	}
	if err := r.additive(ctx); err != nil {
		return err
	}
	whole := maps.Clone(r.scopes)
	delete(whole, ScopeSettings)
	delete(whole, ScopeUsers)
	delete(whole, ScopeIntegrations)
	// The units are never taken: the box's stay, and each integration
	// sends its own again (AP HeatSource, D15-A).
	if whole[ScopeUnits] {
		r.rep.LeftOut = []string{ScopeUnits}
		delete(whole, ScopeUnits)
	}
	if len(whole) == 0 {
		return nil
	}
	r.scopes = whole
	return r.run(ctx)
}

// run replaces the restorer's scopes, each whole.
func (r *restorer) run(ctx context.Context) error {
	if err := r.loadInfo(ctx); err != nil {
		return err
	}
	if err := r.temp(ctx, "restore_serials", `(serial TEXT PRIMARY KEY)`); err != nil {
		return err
	}
	// A backup key deleted since the backup stays deleted: the restore
	// takes only the keys the store holds now, and keeps those the backup
	// lacks. A new box (NoData) holds none and takes the backup's.
	keys := `AS SELECT fingerprint FROM main.server_backup_keys`
	if r.sel.NoData {
		keys += ` UNION SELECT fingerprint FROM bk.server_backup_keys`
	}
	if err := r.temp(ctx, "restore_live_keys", keys); err != nil {
		return err
	}
	// An API key revoked or rotated since the backup stays revoked: its
	// hash is revoked again after the replace.
	if err := r.temp(ctx, "restore_revoked", `AS SELECT hash FROM main.tokens WHERE kind = 'api' AND deleted_at IS NOT NULL`); err != nil {
		return err
	}
	if r.keysLatched() {
		if err := r.temp(ctx, keysSince, `AS SELECT hash FROM main.tokens WHERE kind = 'api' AND deleted_at IS NULL`); err != nil {
			return err
		}
	}
	if r.passwordsLatched() {
		if err := r.temp(ctx, livePasswords, `AS SELECT uuid, name, `+passwordColumns+` FROM main.users WHERE deleted_at IS NULL`); err != nil {
			return err
		}
	}
	if err := r.temp(ctx, "restore_map", `(tbl TEXT NOT NULL, old INTEGER NOT NULL, new INTEGER NOT NULL, mine INTEGER NOT NULL, matched INTEGER NOT NULL, PRIMARY KEY (tbl, old))`); err != nil {
		return err
	}
	if _, err := r.exec(ctx, `CREATE INDEX temp.restore_map_new ON restore_map (tbl, new)`); err != nil {
		return err
	}
	if err := r.serials(ctx); err != nil {
		return err
	}
	if err := r.buildMaps(ctx); err != nil {
		return err
	}
	if err := r.holdFactors(ctx); err != nil {
		return err
	}
	if err := r.counts(ctx); err != nil {
		return err
	}
	if err := r.missing(ctx); err != nil {
		return err
	}
	if len(r.rep.Missing) > 0 {
		return fmt.Errorf("%w: %d rows", ErrRestoreMissing, len(r.rep.Missing))
	}
	ownersBefore, err := r.owners(ctx)
	if err != nil {
		return err
	}
	baseline, err := r.violations(ctx)
	if err != nil {
		return err
	}
	// A user flagged scoped stays so (D56-A), whichever scope the restore
	// replaces: its stay rows are in one scope and its flag in another.
	if r.scopes[ScopeUsers] || r.scopes[ScopeApartments] || r.scopes[ScopeIntegrations] {
		if err := r.temp(ctx, "restore_scoped", `AS SELECT uuid FROM main.users WHERE scoped = 1`); err != nil {
			return err
		}
	}
	reset, err := r.resetSwitch(ctx)
	if err != nil {
		return err
	}
	// The users and the roles of a guest role now, and the users who are
	// here: the restore brings the backup's flags and roles, and keepScoped
	// keeps who would lose a guest role's limit by them limited.
	if r.scopes[ScopeUsers] || r.scopes[ScopeIntegrations] {
		if err := r.temp(ctx, "restore_users_here", `AS SELECT uuid FROM main.users WHERE deleted_at IS NULL`); err != nil {
			return err
		}
		if err := r.temp(ctx, "restore_guest_users", `AS SELECT u.uuid FROM main.users u JOIN main.roles r ON r.id = u.role_id WHERE r.guest = 1`); err != nil {
			return err
		}
		if err := r.temp(ctx, "restore_guest_roles", `AS SELECT key FROM main.roles WHERE guest = 1 AND deleted_at IS NULL`); err != nil {
			return err
		}
	}
	if err := r.replace(ctx); err != nil {
		return err
	}
	if err := r.keepResetOff(ctx, reset); err != nil {
		return err
	}
	if err := r.keepScoped(ctx); err != nil {
		return err
	}
	if err := r.stripGuestCapabilities(ctx); err != nil {
		return err
	}
	if err := r.logNames(ctx); err != nil {
		return err
	}
	if err := r.keepFactors(ctx); err != nil {
		return err
	}
	if err := r.reseal(ctx); err != nil {
		return err
	}
	if err := r.takeKey(ctx); err != nil {
		return err
	}
	if err := r.expireCodes(ctx); err != nil {
		return err
	}
	if err := r.withhold(ctx); err != nil {
		return err
	}
	if err := r.cancelMail(ctx); err != nil {
		return err
	}
	if err := r.bringNotices(ctx); err != nil {
		return err
	}
	if err := r.mailOff(ctx, reset); err != nil {
		return err
	}
	if err := r.keepBegun(ctx); err != nil {
		return err
	}
	if err := r.repair(ctx, baseline); err != nil {
		return err
	}
	if r.scopes[ScopeUsers] {
		after, err := r.owners(ctx)
		if err != nil {
			return err
		}
		switch {
		case after == 0 && ownersBefore > 0:
			return ErrRestoreNoOwner
		case after == 0 && r.sel.NoUsers:
			// a new box: open again after its restart, or closed with
			// nobody to sign in as its owner
			return fmt.Errorf("%w: a new box starts only from a backup with an enabled owner", ErrRestoreNoOwner)
		}
	}
	if r.scopes[ScopeUsers] || r.scopes[ScopeIntegrations] {
		// The sessions of a user the restore removed end with it, as
		// DeleteUser ends them.
		if _, err := r.exec(ctx, `UPDATE main.tokens SET deleted_at = ? WHERE deleted_at IS NULL AND user_id IN (SELECT id FROM main.users WHERE deleted_at IS NOT NULL)`, r.s.nowText()); err != nil {
			return err
		}
		// A key revoked or rotated since the backup stays revoked.
		if _, err := r.exec(ctx, `UPDATE main.tokens SET deleted_at = ? WHERE deleted_at IS NULL AND kind = 'api' AND hash IN (SELECT hash FROM temp.restore_revoked)`, r.s.nowText()); err != nil {
			return err
		}
	}
	if err := r.cubes(ctx); err != nil {
		return err
	}
	// A settings run goes on over a restore of other scopes. After one of
	// users or integrations its user and key ids may be somebody else's, so
	// a live run is over: it ends as one whose starter may not send.
	// A Cube's restore never ends for its starter, since one that stops half
	// way leaves a mixed Cube (AP HouseSettings, D13-A): it goes on, and
	// is no longer anybody's.
	if r.scopes[ScopeUsers] || r.scopes[ScopeIntegrations] {
		if _, err := r.exec(ctx, `UPDATE main.config_runs SET user_id = NULL, token_id = NULL, identity_id = NULL, real_user_id = NULL,
			command_id = NULL WHERE kind = 'restore' AND state IN (?, ?)`, ConfigRunRunning, ConfigRunWaiting); err != nil {
			return err
		}
		if _, err := r.exec(ctx, `UPDATE main.config_runs SET state = ?, why = 'starter', ended = coalesce(ended, ?)
			WHERE kind <> 'restore' AND state IN (?, ?)`, configRunInterrupted, r.s.nowText(), ConfigRunRunning, ConfigRunWaiting); err != nil {
			return err
		}
	}
	for i := len(r.temps) - 1; i >= 0; i-- {
		if _, err := r.exec(ctx, `DROP TABLE temp.`+q(r.temps[i])); err != nil {
			return err
		}
	}
	r.temps = nil
	return nil
}

// loadInfo reads the columns and references of every table of the store.
func (r *restorer) loadInfo(ctx context.Context) error {
	tables, err := tableNames(ctx, r.tx, "main")
	if err != nil {
		return err
	}
	r.info = map[string]tableInfo{}
	r.children = map[string][]string{}
	for _, t := range tables {
		var ti tableInfo
		rows, err := r.tx.QueryContext(ctx, `PRAGMA main.table_info(`+q(t)+`)`)
		if err != nil {
			return fmt.Errorf("store: restore: %w", err)
		}
		for rows.Next() {
			var cid, notNull, pk int
			var name, typ string
			var dflt sql.NullString
			if err := rows.Scan(&cid, &name, &typ, &notNull, &dflt, &pk); err != nil {
				rows.Close()
				return fmt.Errorf("store: restore: %w", err)
			}
			ti.cols = append(ti.cols, column{name: name, notNull: notNull != 0, pk: pk == 1})
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return fmt.Errorf("store: restore: %w", err)
		}
		rows, err = r.tx.QueryContext(ctx, `PRAGMA main.foreign_key_list(`+q(t)+`)`)
		if err != nil {
			return fmt.Errorf("store: restore: %w", err)
		}
		for rows.Next() {
			var fk foreignKey
			var seq int
			var to sql.NullString
			var onUpdate, match string
			if err := rows.Scan(&fk.id, &seq, &fk.parent, &fk.from, &to, &onUpdate, &fk.onDelete, &match); err != nil {
				rows.Close()
				return fmt.Errorf("store: restore: %w", err)
			}
			ti.fks = append(ti.fks, fk)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return fmt.Errorf("store: restore: %w", err)
		}
		r.info[t] = ti
		for _, fk := range ti.fks {
			if !slices.Contains(r.children[fk.parent], t) {
				r.children[fk.parent] = append(r.children[fk.parent], t)
			}
		}
	}
	for _, e := range r.entries() {
		if _, ok := r.info[e.table]; !ok {
			return fmt.Errorf("store: restore: no table %s", e.table)
		}
		if !slices.Contains(r.order, e.table) {
			r.order = append(r.order, e.table)
		}
	}
	return nil
}

// tableNames are the tables of the schema db, without SQLite's own.
func tableNames(ctx context.Context, q interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}, db string) ([]string, error) {
	rows, err := q.QueryContext(ctx, `SELECT name FROM `+db+`.sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite\_%' ESCAPE '\' ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("store: tables: %w", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return nil, fmt.Errorf("store: tables: %w", err)
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// serials fills restore_serials with the Cubes of ScopeCubes: those
// asked for, each of which the backup must hold, or every Cube it holds.
func (r *restorer) serials(ctx context.Context) error {
	if !r.scopes[ScopeCubes] {
		return nil
	}
	if len(r.sel.Serials) == 0 {
		_, err := r.exec(ctx, `INSERT OR IGNORE INTO temp.restore_serials SELECT serial FROM bk.cubes WHERE deleted_at IS NULL`)
		return err
	}
	for _, sn := range r.sel.Serials {
		sn = strings.ToUpper(strings.TrimSpace(sn))
		n, err := r.count(ctx, `SELECT count(*) FROM bk.cubes WHERE serial = ? AND deleted_at IS NULL`, sn)
		if err != nil {
			return err
		}
		if n == 0 {
			return fmt.Errorf("store: restore: the backup holds no Cube %s", sn)
		}
		if _, err := r.exec(ctx, `INSERT OR IGNORE INTO temp.restore_serials VALUES (?)`, sn); err != nil {
			return err
		}
	}
	return nil
}

// matchFor are the natural keys of a table, from its entries.
func (r *restorer) matchFor(table string) []string {
	var out []string
	for _, e := range scopeTables {
		if e.table == table {
			for _, m := range e.match {
				if !slices.Contains(out, m) {
					out = append(out, m)
				}
			}
		}
	}
	return out
}

// buildMaps maps the backup's ids to this store's: of the tables
// restored whose rows have an id and a uuid, and of every table a
// restored row names.
func (r *restorer) buildMaps(ctx context.Context) error {
	r.mapped, r.own, r.offset = map[string]bool{}, map[string]bool{}, map[string]int64{}
	for _, t := range r.order {
		ti := r.info[t]
		// A table restored whole that nothing names, the audit and the
		// log, needs no map: every live row goes, and no reference is to
		// follow. Its ids go above the live ones all the same, as a new
		// row's would, so that what was seen of the log before
		// (preferences' log.seen, the newest id seen) does not hide what
		// comes after.
		whole := r.selOf(t, "bk") == "(1)" && len(r.children[t]) == 0
		switch {
		case ti.identified() && !whole:
			r.mapped[t], r.own[t] = true, true
		case whole && ti.col("id").pk:
			base, err := r.idBase(ctx, t)
			if err != nil {
				return err
			}
			r.offset[t] = base
		}
		for _, fk := range ti.fks {
			if r.info[fk.parent].identified() {
				r.mapped[fk.parent] = true
			}
		}
	}
	tables := make([]string, 0, len(r.mapped))
	for t := range r.mapped {
		tables = append(tables, t)
	}
	slices.Sort(tables)
	for _, t := range tables {
		if err := r.buildMap(ctx, t); err != nil {
			return err
		}
	}
	return nil
}

// buildMap maps the ids of a table.
func (r *restorer) buildMap(ctx context.Context, t string) error {
	ti := r.info[t]
	qt := q(t)
	notMapped := `b.id NOT IN (SELECT old FROM temp.restore_map WHERE tbl = '` + t + `')`
	liveFree := `m.id NOT IN (SELECT new FROM temp.restore_map WHERE tbl = '` + t + `')`
	alive := ""
	if ti.has("deleted_at") {
		alive = ` AND b.deleted_at IS NULL AND m.deleted_at IS NULL`
	}
	natural := func(mine int, scoped string) error {
		for _, k := range r.matchFor(t) {
			eq := `m.` + q(k) + ` = b.` + q(k)
			if t == "server_backup_targets" && k == "name" {
				eq += ` COLLATE NOCASE`
			}
			if _, err := r.exec(ctx, `INSERT INTO temp.restore_map SELECT '`+t+`', b.id, m.id, ?, 1 FROM bk.`+qt+` b JOIN main.`+qt+` m ON `+eq+
				` WHERE `+notMapped+` AND `+liveFree+alive+scoped, mine); err != nil {
				return err
			}
		}
		return nil
	}
	if r.own[t] {
		// the two are joined by the uuid, or by the natural key
		scoped := ` AND ` + among("b.id", `SELECT id FROM bk.`+qt+` WHERE `+r.selOf(t, "bk")) +
			` AND ` + among("m.id", `SELECT id FROM main.`+qt+` WHERE `+r.selOf(t, "main"))
		if _, err := r.exec(ctx, `INSERT INTO temp.restore_map SELECT '`+t+`', b.id, m.id, 1, 1 FROM bk.`+qt+` b JOIN main.`+qt+` m ON m.uuid = b.uuid WHERE 1`+scoped); err != nil {
			return err
		}
		if err := natural(1, scoped); err != nil {
			return err
		}
		base, err := r.idBase(ctx, t)
		if err != nil {
			return err
		}
		if _, err := r.exec(ctx, `INSERT INTO temp.restore_map SELECT '`+t+`', b.id, ? + row_number() OVER (ORDER BY b.id), 1, 0 FROM bk.`+qt+` b
			WHERE b.id IN (SELECT id FROM bk.`+qt+` WHERE `+r.selOf(t, "bk")+`) AND `+notMapped, base); err != nil {
			return err
		}
	}
	// The other rows a restored row may name: the live row of the same
	// uuid, or of the same natural key.
	if _, err := r.exec(ctx, `INSERT INTO temp.restore_map SELECT '`+t+`', b.id, m.id, 0, 1 FROM bk.`+qt+` b JOIN main.`+qt+` m ON m.uuid = b.uuid WHERE `+notMapped+` AND `+liveFree); err != nil {
		return err
	}
	return natural(0, "")
}

// idBase is the highest id a table has given: its largest, or its
// sequence's for an AUTOINCREMENT table, whichever is higher.
func (r *restorer) idBase(ctx context.Context, t string) (int64, error) {
	var base int64
	if err := r.tx.QueryRowContext(ctx, `SELECT coalesce(max(id), 0) FROM main.`+q(t)).Scan(&base); err != nil {
		return 0, fmt.Errorf("store: restore: %w", err)
	}
	var seq sql.NullInt64
	err := r.tx.QueryRowContext(ctx, `SELECT seq FROM main.sqlite_sequence WHERE name = ?`, t).Scan(&seq)
	if err != nil && !errors.Is(err, sql.ErrNoRows) && !strings.Contains(err.Error(), "no such table") {
		return 0, fmt.Errorf("store: restore: %w", err)
	}
	if seq.Valid && seq.Int64 > base {
		base = seq.Int64
	}
	return base, nil
}

// counts counts each entry's rows: in the backup, of them those that take
// a live row's place, and the live rows the backup lacks.
func (r *restorer) counts(ctx context.Context) error {
	for _, e := range r.entries() {
		qt := q(e.table)
		bkSel := `SELECT rowid FROM bk.` + qt + ` WHERE ` + where(e, "bk") + ` AND ` + r.unheld(e.table, "bk")
		liveSel := `SELECT rowid FROM main.` + qt + ` WHERE ` + where(e, "main") + ` AND NOT ` + r.keptLive(e.table) + ` AND ` + r.unheld(e.table, "main")
		restored, err := r.count(ctx, `SELECT count(*) FROM (`+bkSel+`)`)
		if err != nil {
			return err
		}
		live, err := r.count(ctx, `SELECT count(*) FROM (`+liveSel+`)`)
		if err != nil {
			return err
		}
		replaced := 0
		ti := r.info[e.table]
		switch {
		case r.own[e.table]:
			replaced, err = r.count(ctx, `SELECT count(*) FROM bk.`+qt+` b JOIN temp.restore_map m ON m.tbl = '`+e.table+`' AND m.old = b.id AND m.mine = 1 AND m.matched = 1 WHERE b.rowid IN (`+bkSel+`)`)
		case ti.has("uuid"):
			replaced, err = r.count(ctx, `SELECT count(*) FROM bk.`+qt+` b WHERE `+among("b.rowid", bkSel)+` AND b.uuid IN (SELECT uuid FROM main.`+qt+` WHERE rowid IN (`+liveSel+`))`)
		case e.table == "settings":
			replaced, err = r.count(ctx, `SELECT count(*) FROM bk.settings b WHERE `+among("b.rowid", bkSel)+` AND b.key IN (SELECT key FROM main.settings WHERE rowid IN (`+liveSel+`))`)
		}
		if err != nil {
			return err
		}
		r.rep.Tables = append(r.rep.Tables, RestoreTable{Scope: e.scope, Table: e.table, Restored: restored, Replaced: replaced, Removed: live - replaced})
	}
	return nil
}

// missing finds the rows of other scopes the backup's rows name that this
// store lacks: each in Missing, or, where the schema lets the reference
// go or it is to a session, counted in Cleared.
func (r *restorer) missing(ctx context.Context) error {
	seen := map[string]bool{}
	cleared := map[[2]string]int{}
	for _, e := range r.entries() {
		ti := r.info[e.table]
		qt := q(e.table)
		for _, fk := range ti.fks {
			if slices.Contains(e.null, fk.from) || !r.mapped[fk.parent] {
				continue
			}
			col := `b.` + q(fk.from)
			rows, err := r.tx.QueryContext(ctx, `SELECT `+col+`, count(*) FROM bk.`+qt+` b WHERE b.rowid IN (SELECT rowid FROM bk.`+qt+` WHERE `+where(e, "bk")+`)
				AND `+col+` IS NOT NULL AND NOT EXISTS (SELECT 1 FROM temp.restore_map m WHERE m.tbl = '`+fk.parent+`' AND m.old = `+col+`) GROUP BY `+col)
			if err != nil {
				return fmt.Errorf("store: restore: %w", err)
			}
			type ref struct {
				id int64
				n  int
			}
			var refs []ref
			for rows.Next() {
				var f ref
				if err := rows.Scan(&f.id, &f.n); err != nil {
					rows.Close()
					return fmt.Errorf("store: restore: %w", err)
				}
				refs = append(refs, f)
			}
			rows.Close()
			if err := rows.Err(); err != nil {
				return fmt.Errorf("store: restore: %w", err)
			}
			for _, f := range refs {
				never, err := r.count(ctx, `SELECT count(*) FROM bk.`+q(fk.parent)+` WHERE id = ? AND `+neverOf(fk.parent, "bk"), f.id)
				if err != nil {
					return err
				}
				// a key that stays out is let go as a session is
				gone := never > 0
				if !gone && fk.parent == "tokens" && r.keysLatched() {
					if gone, err = r.wouldTake(ctx, f.id); err != nil {
						return err
					}
				}
				if fk.onDelete == "SET NULL" || gone && !ti.col(fk.from).notNull {
					cleared[[2]string{e.table, fk.from}] += f.n
					continue
				}
				key := fk.parent + "/" + fmt.Sprint(f.id)
				if seen[key] {
					continue
				}
				seen[key] = true
				m := MissingRow{Table: fk.parent, By: e.table}
				r.describe(ctx, fk.parent, f.id, &m)
				r.rep.Missing = append(r.rep.Missing, m)
			}
		}
	}
	for k, n := range cleared {
		r.rep.Cleared = append(r.rep.Cleared, RestoreCount{Table: k[0], Column: k[1], Rows: n})
	}
	slices.SortFunc(r.rep.Cleared, func(a, b RestoreCount) int { return strings.Compare(a.Table+"."+a.Column, b.Table+"."+b.Column) })
	return nil
}

// describe names a row of the backup for MissingRow: its uuid, and its
// name, serial, key or label.
func (r *restorer) describe(ctx context.Context, table string, id int64, m *MissingRow) {
	ti := r.info[table]
	name := "''"
	for _, c := range []string{"name", "serial", "key", "label"} {
		if ti.has(c) {
			name = q(c)
			break
		}
	}
	r.tx.QueryRowContext(ctx, `SELECT uuid, `+name+` FROM bk.`+q(table)+` WHERE id = ?`, id).Scan(&m.UUID, &m.Name)
}

// owners counts the owners who may sign in.
func (r *restorer) owners(ctx context.Context) (int, error) {
	return r.count(ctx, `SELECT count(*) FROM main.users u JOIN main.roles o ON o.id = u.role_id
		WHERE o.key = ? AND u.deleted_at IS NULL AND u.integration_id IS NULL AND u.disabled = 0`, RoleOwner)
}

// checked are the tables whose references the restore checks: those that
// name a table restored.
func (r *restorer) checked() []string {
	var out []string
	for _, t := range r.order {
		for _, c := range r.children[t] {
			if !slices.Contains(out, c) {
				out = append(out, c)
			}
		}
	}
	slices.Sort(out)
	return out
}

// violations are the rows of the checked tables that name a missing row.
func (r *restorer) violations(ctx context.Context) (map[violation]bool, error) {
	out := map[violation]bool{}
	for _, t := range r.checked() {
		rows, err := r.tx.QueryContext(ctx, `PRAGMA main.foreign_key_check(`+q(t)+`)`)
		if err != nil {
			return nil, fmt.Errorf("store: restore: %w", err)
		}
		for rows.Next() {
			var v violation
			var rowid sql.NullInt64
			var parent string
			if err := rows.Scan(&v.table, &rowid, &parent, &v.fkid); err != nil {
				rows.Close()
				return nil, fmt.Errorf("store: restore: %w", err)
			}
			v.rowid = rowid.Int64
			out[v] = true
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("store: restore: %w", err)
		}
	}
	return out, nil
}

// replace removes the live rows of the scopes, keeping aside those the
// backup lacks in a table that keeps removed rows, and inserts the
// backup's, their ids and references mapped.
func (r *restorer) replace(ctx context.Context) error {
	r.old, r.kept = map[string]bool{}, map[string]int{}
	// The live selections first: a selection reads other tables, which
	// the removal changes.
	for _, t := range r.order {
		if err := r.temp(ctx, "restore_live_"+t, `AS SELECT rowid AS rid FROM main.`+q(t)+` WHERE `+r.selOf(t, "main")+` AND NOT `+r.keptLive(t)); err != nil {
			return err
		}
		if r.own[t] && r.info[t].has("deleted_at") {
			if err := r.temp(ctx, "restore_old_"+t, `AS SELECT * FROM main.`+q(t)+` WHERE rowid IN (SELECT rid FROM temp.`+q("restore_live_"+t)+`)
				AND id NOT IN (SELECT new FROM temp.restore_map WHERE tbl = '`+t+`' AND mine = 1 AND matched = 1)`); err != nil {
				return err
			}
			r.old[t] = true
		}
	}
	for _, t := range r.order {
		if _, err := r.exec(ctx, `DELETE FROM main.`+q(t)+` WHERE rowid IN (SELECT rid FROM temp.`+q("restore_live_"+t)+`)`); err != nil {
			return err
		}
	}
	for _, t := range r.order {
		ti := r.info[t]
		var nulls []string
		insert := "INSERT"
		for _, e := range r.entries() {
			if e.table == t {
				nulls = append(nulls, e.null...)
				if e.keepLive {
					insert = "INSERT OR IGNORE"
				}
			}
		}
		var cols, exprs []string
		for _, c := range ti.cols {
			cols = append(cols, q(c.name))
			fk, ref := ti.fkOf(c.name)
			switch {
			case slices.Contains(nulls, c.name):
				exprs = append(exprs, "NULL")
			case t == "users" && (c.name == "email_identity" || c.name == "email_old_identity") && r.mapped["user_identities"]:
				// The identity an address was verified through, without a
				// foreign key: it follows the identity's new id. One that
				// does not come with the backup is -1, which vouches for
				// nothing, so that cancelMail removes the address rather
				// than count it as the user's own.
				exprs = append(exprs, `CASE WHEN b.`+q(c.name)+` IS NOT NULL THEN coalesce((SELECT m.new FROM temp.restore_map m WHERE m.tbl = 'user_identities' AND m.old = b.`+q(c.name)+`), -1) END`)
			case ref && r.mapped[fk.parent]:
				exprs = append(exprs, `(SELECT m.new FROM temp.restore_map m WHERE m.tbl = '`+fk.parent+`' AND m.old = b.`+q(c.name)+`)`)
			case c.name == "id" && r.own[t]:
				exprs = append(exprs, `(SELECT m.new FROM temp.restore_map m WHERE m.tbl = '`+t+`' AND m.old = b.id)`)
			case c.name == "id" && r.offset[t] > 0:
				exprs = append(exprs, fmt.Sprintf(`b.id + %d`, r.offset[t]))
			default:
				exprs = append(exprs, `b.`+q(c.name))
			}
		}
		if _, err := r.exec(ctx, insert+` INTO main.`+q(t)+` (`+strings.Join(cols, ", ")+`) SELECT `+strings.Join(exprs, ", ")+
			` FROM bk.`+q(t)+` b WHERE b.rowid IN (SELECT rowid FROM bk.`+q(t)+` WHERE `+r.selOf(t, "bk")+`)`); err != nil {
			return fmt.Errorf("%w (the table %s)", err, t)
		}
		// A line that counts a proxy's repeated ones, or its clients' failed
		// commands, names another line by its id (LogRef), which moved with
		// the log's.
		if t == "log" && r.offset[t] > 0 {
			if _, err := r.exec(ctx, `UPDATE main.log SET data = json_set(data, '$.summary.like', json_extract(data, '$.summary.like') + ?)
				WHERE id > ? AND (source = 'proxy' OR kind = 'command') AND json_type(data, '$.summary.like') = 'integer'`, r.offset[t], r.offset[t]); err != nil {
				return fmt.Errorf("%w (the log's counts)", err)
			}
		}
	}
	return nil
}

// keepScoped raises users.scoped (D56-A) for every user that was flagged
// before the restore and is still there, and, where the users or the
// apartments are restored, every user that holds a stay row after it: a
// restore of the users brings the backup's flag, which may be older than a
// stay row the apartments hold, and a restore of the apartments brings stay
// rows for users whose flag it does not carry. The flag is never lowered by
// a restore, so none widens a scope by accident.
// A guest role's flag limits its users without theirs: who was of such a
// role before, or comes back into one that was such before, and is of none
// after, the owner excepted, is flagged too, and one line says how many. The
// users of integrations are restored with their scope, under the same rule.
func (r *restorer) keepScoped(ctx context.Context) error {
	users := r.scopes[ScopeUsers] || r.scopes[ScopeIntegrations]
	if !users && !r.scopes[ScopeApartments] {
		return nil
	}
	if _, err := r.exec(ctx, `UPDATE main.users SET scoped = 1 WHERE scoped = 0 AND uuid IN (SELECT uuid FROM temp.restore_scoped)`); err != nil {
		return err
	}
	// The integrations bring neither a stay row nor a regular user, whose
	// flag an administrator may have cleared.
	if r.scopes[ScopeUsers] || r.scopes[ScopeApartments] {
		if _, err := r.exec(ctx, `UPDATE main.users SET scoped = 1 WHERE scoped = 0
			AND uuid IN (SELECT user_uuid FROM main.apartment_users WHERE deleted_at IS NULL)`); err != nil {
			return err
		}
	}
	if !users {
		return nil
	}
	n, err := r.exec(ctx, `UPDATE main.users SET scoped = 1 WHERE scoped = 0
		AND role_id IN (SELECT id FROM main.roles WHERE guest = 0 AND key <> ?)
		AND (uuid IN (SELECT uuid FROM temp.restore_guest_users)
			OR uuid NOT IN (SELECT uuid FROM temp.restore_users_here)
				AND role_id IN (SELECT id FROM main.roles WHERE key IN (SELECT key FROM temp.restore_guest_roles)))`, RoleOwner)
	if err != nil {
		return err
	}
	r.keptGuests(n)
	return nil
}

// keptGuests logs the users a restore flagged because their guest role's
// flag did not come with it.
func (r *restorer) keptGuests(n int) {
	if n > 0 && !r.sel.DryRun {
		r.s.log.Warn("store: restore: users whose role is a guest role no longer stay limited to their apartments", "users", n)
	}
}

// stripGuestCapabilities takes from every guest-flagged role the
// capabilities a guest role may not hold (D59-A, D60-B): a backup from a
// build before the rule has them, the built-in guest's configure among them.
// A restore never fails on it; it logs one line with the count.
func (r *restorer) stripGuestCapabilities(ctx context.Context) error {
	if !r.scopes[ScopeUsers] {
		return nil
	}
	marks := strings.TrimSuffix(strings.Repeat("?, ", len(guestCapabilities)), ", ")
	args := make([]any, len(guestCapabilities))
	for i, c := range guestCapabilities {
		args[i] = c
	}
	n, err := r.exec(ctx, `DELETE FROM main.role_capabilities WHERE capability NOT IN (`+marks+`)
		AND role_id IN (SELECT id FROM main.roles WHERE guest = 1)`, args...)
	if err != nil {
		return err
	}
	if n > 0 && !r.sel.DryRun {
		r.s.log.Warn("store: restore: capabilities a guest role may not hold were taken from the restored guest roles", "capabilities", n)
	}
	return nil
}

// logNames moves the ids the restored rows of the log name with the rows
// (AP AlertsStored v1.3, Block 1): the line that settled a warning, and
// the line a settled line names in its summary. Which rows are settled is
// then worked out again over them (BackfillSettled), since a backup may be
// from before the log said so.
func (r *restorer) logNames(ctx context.Context) error {
	if !r.scopes[ScopeHistory] {
		return nil
	}
	if by := r.offset["log"]; by > 0 {
		if _, err := r.exec(ctx, `UPDATE main.log SET settled_by_id = settled_by_id + ? WHERE settled_by_id IS NOT NULL`, by); err != nil {
			return err
		}
		if _, err := r.exec(ctx, `UPDATE main.log SET data = json_set(data, '$.summary.line', json_extract(data, '$.summary.line') + ?)
			WHERE kind IN ('settled', 'unit_settled') AND json_valid(data) AND json_type(data, '$.summary.line') = 'integer'`, by); err != nil {
			return err
		}
	}
	_, err := r.exec(ctx, `DELETE FROM main.settings WHERE key = ?`, SettledKey)
	return err
}

// fromBackup selects the rows of a table that the restore took from the
// backup; "0" none.
func (r *restorer) fromBackup(t string) string {
	switch {
	case !slices.Contains(r.order, t):
		return "0"
	case r.own[t]:
		return `id IN (SELECT new FROM temp.restore_map WHERE tbl = '` + t + `' AND mine = 1)`
	case r.info[t].has("uuid"):
		return `uuid IN (SELECT uuid FROM bk.` + q(t) + ` WHERE ` + r.selOf(t, "bk") + `)`
	case t == "settings":
		return `key IN (SELECT key FROM bk.settings WHERE ` + r.selOf(t, "bk") + `)`
	}
	return "0"
}

// expireCodes ends every one-time code the restore brought back, so that
// one spent or replaced since the backup does not work again; what the
// sign-in asks of it stays, until a new one is made.
func (r *restorer) expireCodes(ctx context.Context) error {
	if _, ok := r.info["setup_codes"]; !ok {
		return nil
	}
	_, err := r.exec(ctx, `UPDATE main.setup_codes SET expires_at = ? WHERE `+r.fromBackup("setup_codes"), r.s.nowText())
	return err
}

// reseal opens the sealed secrets of the rows taken with the backup's
// key, and, where the store takes the backup's opaque.key, the live ones
// with the live key, and seals them with the key the store keeps after.
// One that does not open is left, and counted in Lost.
func (r *restorer) reseal(ctx context.Context) error {
	for _, sc := range sealedColumns {
		if _, ok := r.info[sc.table]; !ok {
			continue
		}
		filter := "1"
		if sc.where != "" {
			filter = sc.where
		}
		rows, err := r.tx.QueryContext(ctx, `SELECT rowid, `+q(sc.aad)+`, `+q(sc.column)+`, `+r.fromBackup(sc.table)+` FROM main.`+q(sc.table)+` WHERE `+filter+` AND `+q(sc.column)+` != ''`)
		if err != nil {
			return fmt.Errorf("store: restore: %w", err)
		}
		type kept struct {
			rowid     int64
			aad, val  string
			fromTaken bool
		}
		var all []kept
		for rows.Next() {
			var k kept
			if err := rows.Scan(&k.rowid, &k.aad, &k.val, &k.fromTaken); err != nil {
				rows.Close()
				return fmt.Errorf("store: restore: %w", err)
			}
			all = append(all, k)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return fmt.Errorf("store: restore: %w", err)
		}
		for _, k := range all {
			key := r.liveKey
			if k.fromTaken {
				key = r.bkKey
			}
			if bytes.Equal(key, r.newKey) {
				continue
			}
			if k.fromTaken && key == nil && sealedWith(sc, k.val) {
				return fmt.Errorf("%w: a row of %s is sealed", ErrRestoreNoSourceKey, sc.table)
			}
			val, ok, err := r.resealOne(sc, key, k.aad, k.val)
			if err != nil {
				return err
			}
			if !ok {
				r.rep.Lost++
				continue
			}
			if _, err := r.exec(ctx, `UPDATE main.`+q(sc.table)+` SET `+q(sc.column)+` = ? WHERE rowid = ?`, val, k.rowid); err != nil {
				return err
			}
		}
	}
	return nil
}

// sealedWith reports whether a stored value is sealed with a key file's
// key (the v2 form), as resealOne reads it.
func sealedWith(sc sealedColumn, kept string) bool {
	text := kept
	if sc.json {
		var s string
		if json.Unmarshal([]byte(kept), &s) == nil {
			text = s
		}
	}
	return strings.HasPrefix(text, sealedPrefix)
}

// resealOne opens a kept secret with key and seals it with the new key;
// false where it does not open.
func (r *restorer) resealOne(sc sealedColumn, key []byte, aad, kept string) (string, bool, error) {
	text := kept
	if sc.json {
		// A setting is a JSON string when sealed; one kept plain, from
		// before the sealing, is sealed as its JSON, as
		// sealPlainSettings does.
		var s string
		if json.Unmarshal([]byte(kept), &s) == nil && (strings.HasPrefix(s, sealedPrefix) || strings.HasPrefix(s, legacyPrefix)) {
			text = s
		}
	}
	var plain string
	switch {
	case strings.HasPrefix(text, sealedPrefix):
		if key == nil {
			return "", false, nil
		}
		out, err := openBox(key, aad, strings.TrimPrefix(text, sealedPrefix))
		if err != nil {
			return "", false, nil
		}
		plain = out
	case strings.HasPrefix(text, legacyPrefix):
		// secret.key's, which no backup carries.
		return "", false, nil
	default:
		plain = text
	}
	if r.newKey == nil {
		return "", false, errors.New("store: restore: no identity.key to seal with")
	}
	box, err := sealBox(r.newKey, aad, plain)
	if err != nil {
		return "", false, err
	}
	sealed := sealedPrefix + box
	if sc.json {
		b, err := json.Marshal(sealed)
		if err != nil {
			return "", false, fmt.Errorf("store: restore: %w", err)
		}
		return string(b), true, nil
	}
	return sealed, true, nil
}

// repair follows the references to the live rows the restore removed, as
// a removal does: a reference the schema removes with its row (CASCADE)
// removes the row naming it, one it lets go (SET NULL) is cleared, and
// any other keeps the removed row, marked removed, where its table keeps
// removed rows; else the restore is refused. Each round may make more.
// Then, where users and sign-in or the integrations are restored, a push
// subscription made through an integration whose identity no longer acts
// for its user goes, as the end of its link takes it
// (removeEndedLinkPush): the backup may hold one whose link has ended
// since, and the identities it holds may end a link.
func (r *restorer) repair(ctx context.Context, baseline map[violation]bool) error {
	cleared, removed := map[[2]string]int{}, map[string]int{}
	now := r.s.nowText()
	for round := 0; ; round++ {
		vs, err := r.violations(ctx)
		if err != nil {
			return err
		}
		var todo []violation
		for v := range vs {
			if !baseline[v] {
				todo = append(todo, v)
			}
		}
		if len(todo) == 0 {
			break
		}
		if round == 64 {
			return fmt.Errorf("store: restore: %d references still name removed rows", len(todo))
		}
		slices.SortFunc(todo, func(a, b violation) int {
			if c := strings.Compare(a.table, b.table); c != 0 {
				return c
			}
			return int(a.rowid - b.rowid)
		})
		for _, v := range todo {
			var fk foreignKey
			for _, f := range r.info[v.table].fks {
				if f.id == v.fkid {
					fk = f
				}
			}
			// A row put back earlier in this round settles the
			// references to it.
			if n, err := r.count(ctx, `SELECT count(*) FROM main.`+q(v.table)+` c JOIN main.`+q(fk.parent)+` p ON p.id = c.`+q(fk.from)+` WHERE c.rowid = ?`, v.rowid); err != nil {
				return err
			} else if n > 0 {
				continue
			}
			switch fk.onDelete {
			case "CASCADE":
				n, err := r.exec(ctx, `DELETE FROM main.`+q(v.table)+` WHERE rowid = ?`, v.rowid)
				if err != nil {
					return err
				}
				removed[v.table] += n
			case "SET NULL":
				n, err := r.exec(ctx, `UPDATE main.`+q(v.table)+` SET `+q(fk.from)+` = NULL WHERE rowid = ?`, v.rowid)
				if err != nil {
					return err
				}
				cleared[[2]string{v.table, fk.from}] += n
			default:
				if err := r.keepRemoved(ctx, v, fk, now); err != nil {
					return err
				}
			}
		}
	}
	if r.scopes[ScopeUsers] || r.scopes[ScopeIntegrations] {
		n, err := removeEndedLinkPush(ctx, r.tx)
		if err != nil {
			return fmt.Errorf("store: restore: %w", err)
		}
		if n > 0 {
			removed["push_subscriptions"] += n
		}
	}
	for k, n := range cleared {
		r.rep.Cleared = append(r.rep.Cleared, RestoreCount{Table: k[0], Column: k[1], Rows: n})
	}
	for t, n := range removed {
		r.rep.Removed = append(r.rep.Removed, RestoreCount{Table: t, Rows: n})
	}
	slices.SortFunc(r.rep.Removed, func(a, b RestoreCount) int { return strings.Compare(a.Table, b.Table) })
	for i, tb := range r.rep.Tables {
		// The rows kept are counted on the table's first entry.
		if n := r.kept[tb.Table]; n > 0 {
			r.rep.Tables[i].KeptRemoved = n
			r.kept[tb.Table] = 0
		}
	}
	return nil
}

// resetSwitch is the mail settings, with them the password reset, as the box
// has them before the settings are replaced; the default where they are not.
func (r *restorer) resetSwitch(ctx context.Context) (Mail, error) {
	m := DefaultMail()
	if !r.scopes[ScopeSettings] {
		return m, nil
	}
	if err := readSettingIn(ctx, r.tx, MailKey, &m); err != nil {
		return Mail{}, fmt.Errorf("store: restore: %w", err)
	}
	return m, nil
}

// keepResetOff keeps a restore of the settings from turning the password
// reset on, or from taking a role back into it: the reset stays on only
// where it was before and the backup has it, every role left out before or
// by the backup stays out, and every reset link and mail is void.
func (r *restorer) keepResetOff(ctx context.Context, before Mail) error {
	if !r.scopes[ScopeSettings] {
		return nil
	}
	failed := func(err error) error { return fmt.Errorf("store: restore: %w", err) }
	m := DefaultMail()
	if err := readSettingIn(ctx, r.tx, MailKey, &m); err != nil {
		return failed(err)
	}
	reset, excluded := m.Reset && before.Reset, append(slices.Clone(m.ResetExcluded), before.ResetExcluded...)
	slices.Sort(excluded)
	excluded = slices.Compact(excluded)
	// a role the box does not have is left out of nothing
	roles, err := strings1(ctx, r.tx, `SELECT key FROM main.roles WHERE deleted_at IS NULL`)
	if err != nil {
		return failed(err)
	}
	excluded = slices.DeleteFunc(excluded, func(k string) bool { return !slices.Contains(roles, k) })
	if len(excluded) == 0 {
		excluded = nil
	}
	if reset != m.Reset || !slices.Equal(excluded, m.ResetExcluded) {
		m.Reset, m.ResetExcluded = reset, excluded
		raw, err := json.Marshal(m)
		if err != nil {
			return failed(err)
		}
		if err := r.s.writeSettingIn(ctx, r.tx, MailKey, string(raw), 0); err != nil {
			return failed(err)
		}
	}
	if err := r.s.voidResets(ctx, r.tx, ""); err != nil {
		return failed(err)
	}
	return nil
}

// cancelMail cancels the waiting mails of a user that the restore removed
// or disabled, their bodies erased. The outbox is never restored, and repair
// would only clear such a row's user_id, so that the mail still went out.
// Every link goes too: the accounts it was made for are replaced, and an id
// may be another user's after the restore. And a row that no longer waits
// keeps no recipient that is not an address of its user as restored.
func (r *restorer) cancelMail(ctx context.Context) error {
	if !r.scopes[ScopeUsers] && !r.scopes[ScopeIntegrations] {
		return nil
	}
	if _, err := r.exec(ctx, `DELETE FROM main.mail_links`); err != nil {
		return err
	}
	if _, err := r.exec(ctx, `UPDATE main.mail_outbox SET state = ?, body = '', held_since = NULL, updated_at = ?
		WHERE state IN (?, ?) AND user_id IS NOT NULL AND user_id NOT IN (SELECT id FROM main.users WHERE deleted_at IS NULL AND (disabled = 0 OR mail_outbox.class = ?))`,
		MailCancelled, r.s.nowText(), MailQueued, MailSending, MailNotice); err != nil {
		return err
	}
	// a request to a manager was judged against the accounts replaced
	if r.scopes[ScopeUsers] {
		if _, err := r.exec(ctx, `UPDATE main.mail_outbox SET state = ?, body = '', held_since = NULL, updated_at = ?
			WHERE state IN (?, ?) AND class = ?`, MailCancelled, r.s.nowText(), MailQueued, MailSending, MailAsk); err != nil {
			return err
		}
	}
	// no mail goes out with a link that was just removed
	if _, err := r.exec(ctx, `UPDATE main.mail_outbox SET state = ?, body = '', held_since = NULL, updated_at = ?
		WHERE state IN (?, ?) AND kind IN (?, ?, ?)`, MailCancelled, r.s.nowText(), MailQueued, MailSending, KindResetMail, LinkVerify, LinkRelease); err != nil {
		return err
	}
	// a provider's address whose identity or provider did not come with it
	// is removed
	before, err := userEmails(ctx, r.tx)
	if err != nil {
		return fmt.Errorf("store: restore: %w", err)
	}
	if err := r.s.dropUnvouched(ctx, r.tx, 0); err != nil {
		return fmt.Errorf("store: restore: %w", err)
	}
	after, err := userEmails(ctx, r.tx)
	if err != nil {
		return fmt.Errorf("store: restore: %w", err)
	}
	for id, was := range before {
		if is := after[id]; is != was {
			r.rep.Untied = append(r.rep.Untied, Untied{UserID: id, Was: was, Is: is})
		}
	}
	if err := r.cancelUnreceived(ctx); err != nil {
		return err
	}
	// a restore mails no release link
	if _, err := r.exec(ctx, `UPDATE main.users SET email_release_due = 0`); err != nil {
		return err
	}
	rows, err := r.tx.QueryContext(ctx, `SELECT DISTINCT user_id FROM main.mail_outbox WHERE user_id IS NOT NULL`)
	if err != nil {
		return fmt.Errorf("store: restore: %w", err)
	}
	defer rows.Close()
	var users []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return fmt.Errorf("store: restore: %w", err)
		}
		users = append(users, id)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("store: restore: %w", err)
	}
	for _, id := range users {
		if err := r.s.forgetGone(ctx, r.tx, id); err != nil {
			return fmt.Errorf("store: restore: %w", err)
		}
	}
	return nil
}

// cancelUnreceived cancels the mails that wait for an address their restored
// user does not get security notices at: an address confirmed after the
// backup, whoever confirmed it, would get them when mail is switched on.
func (r *restorer) cancelUnreceived(ctx context.Context) error {
	waiting, err := r.s.outbox(ctx, r.tx, `user_id IS NOT NULL AND state IN (?, ?)`, MailQueued, MailSending)
	if err != nil {
		return fmt.Errorf("store: restore: %w", err)
	}
	emails, err := userEmails(ctx, r.tx)
	if err != nil {
		return fmt.Errorf("store: restore: %w", err)
	}
	now := r.s.Now()
	for _, m := range waiting {
		if emails[m.UserID].Receiving(m.Recipient, now) {
			continue
		}
		if _, err := r.exec(ctx, `UPDATE main.mail_outbox SET state = ?, body = '', held_since = NULL, updated_at = ? WHERE id = ?`,
			MailCancelled, r.s.nowText(), m.ID); err != nil {
			return err
		}
	}
	return nil
}

// keepRemoved puts back the removed row a violation names, marked
// removed.
func (r *restorer) keepRemoved(ctx context.Context, v violation, fk foreignKey, now string) error {
	var id sql.NullInt64
	if err := r.tx.QueryRowContext(ctx, `SELECT `+q(fk.from)+` FROM main.`+q(v.table)+` WHERE rowid = ?`, v.rowid).Scan(&id); err != nil {
		return fmt.Errorf("store: restore: %w", err)
	}
	refused := fmt.Errorf("store: restore: a row of %s names a row of %s that the restore removes, and %s keeps no removed rows", v.table, fk.parent, fk.parent)
	if !id.Valid {
		return refused
	}
	if n, err := r.count(ctx, `SELECT count(*) FROM main.`+q(fk.parent)+` WHERE id = ?`, id.Int64); err != nil || n > 0 {
		// Put back already, for another reference of this round.
		return err
	}
	if !r.old[fk.parent] {
		return refused
	}
	var cols, exprs []string
	for _, c := range r.info[fk.parent].cols {
		cols = append(cols, q(c.name))
		if c.name == "deleted_at" {
			exprs = append(exprs, `coalesce(deleted_at, '`+now+`')`)
		} else {
			exprs = append(exprs, q(c.name))
		}
	}
	old := `temp.` + q("restore_old_"+fk.parent)
	n, err := r.exec(ctx, `INSERT INTO main.`+q(fk.parent)+` (`+strings.Join(cols, ", ")+`) SELECT `+strings.Join(exprs, ", ")+` FROM `+old+` WHERE id = ?`, id.Int64)
	if err != nil {
		return err
	}
	if n == 0 {
		return refused
	}
	if _, err := r.exec(ctx, `DELETE FROM `+old+` WHERE id = ?`, id.Int64); err != nil {
		return err
	}
	r.kept[fk.parent] += n
	return nil
}

// cubes reports the Cubes of ScopeCubes as the store holds them after:
// whether it held each before, and its newest Cube backup.
func (r *restorer) cubes(ctx context.Context) error {
	if !r.scopes[ScopeCubes] {
		return nil
	}
	rows, err := r.tx.QueryContext(ctx, `SELECT c.serial, c.name, c.id, EXISTS (SELECT 1 FROM temp.restore_map m WHERE m.tbl = 'cubes' AND m.new = c.id AND m.mine = 1 AND m.matched = 1)
		FROM main.cubes c WHERE c.`+cubeSerials+` AND c.deleted_at IS NULL ORDER BY c.serial`)
	if err != nil {
		return fmt.Errorf("store: restore: %w", err)
	}
	type cube struct {
		RestoredCube
		id int64
	}
	var all []cube
	for rows.Next() {
		var c cube
		if err := rows.Scan(&c.Serial, &c.Name, &c.id, &c.Live); err != nil {
			rows.Close()
			return fmt.Errorf("store: restore: %w", err)
		}
		all = append(all, c)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return fmt.Errorf("store: restore: %w", err)
	}
	for _, c := range all {
		var b sql.NullString
		err := r.tx.QueryRowContext(ctx, `SELECT uuid FROM main.backups WHERE cube_id = ? AND deleted_at IS NULL ORDER BY taken_at DESC, id DESC LIMIT 1`, c.id).Scan(&b)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("store: restore: %w", err)
		}
		c.Backup = b.String
		r.rep.Cubes = append(r.rep.Cubes, c.RestoredCube)
	}
	return nil
}

// IntegrityCheck runs PRAGMA integrity_check on the store file at path,
// opened read-only and immutable: "ok", or what it found (for "Check with
// the key", AP ServerBackup, Block 5).
func IntegrityCheck(ctx context.Context, path string) ([]string, error) {
	db, err := openImmutable(path)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.QueryContext(ctx, `PRAGMA integrity_check`)
	if err != nil {
		return nil, fmt.Errorf("store: integrity check: %w", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			return nil, fmt.Errorf("store: integrity check: %w", err)
		}
		out = append(out, line)
	}
	return out, rows.Err()
}

// takeKey writes the store's record of the keys in the restore's
// transaction, for the key a restore takes: the fingerprints of the keys
// derived from it, the keys it replaces among the former ones (reason
// FormerRestore), and, where the caller proved the backup's record
// (MergeFormer), the former keys that record lists. A key that the record
// lists as replaced on purpose is refused, and the restore with it. The
// record only grows: nothing a backup brings removes a former key or makes
// the reason of one weaker; the keys the box replaces itself are always
// written, and a record too full for them refuses the restore
// (ErrFormerFull).
func (r *restorer) takeKey(ctx context.Context) error {
	if !r.sel.TakeKey {
		return nil
	}
	var rec KeyRecord
	var raw sql.NullString
	err := r.tx.QueryRowContext(ctx, `SELECT value FROM main.settings WHERE key = ? AND deleted_at IS NULL`, KeyRecordKey).Scan(&raw)
	switch {
	case errors.Is(err, sql.ErrNoRows):
	case err != nil:
		return fmt.Errorf("store: restore: %w", err)
	default:
		if err := json.Unmarshal([]byte(raw.String), &rec); err != nil {
			return fmt.Errorf("store: restore: %s: %w", KeyRecordKey, err)
		}
	}
	ks, err := DeriveKeys(r.srcKey)
	if err != nil {
		return err
	}
	fp, err := ks.Fingerprints()
	if err != nil {
		return err
	}
	if rec.SignerReplaced(r.sel.SignedBy) {
		return fmt.Errorf("%w: the backup is signed by a key that this box replaced", ErrKeyReplaced)
	}
	if rec.replaced(fp) {
		return fmt.Errorf("%w: the CA key %s and the signing key %s are on this box's list of replaced keys", ErrKeyReplaced, fp.CA, fp.Signing)
	}
	today := day(r.s.now())
	add := func(f FormerKey) error {
		if rec.has(f.Kind, f.Fingerprint) {
			return nil
		}
		if len(rec.Former) >= maxFormerKeys+ownFormerKeys {
			return fmt.Errorf("%w: it lists %d", ErrFormerFull, len(rec.Former))
		}
		rec.Former = append(rec.Former, f)
		return nil
	}
	if live := r.s.keys; live != nil {
		if cur, err := live.Fingerprints(); err == nil && cur.Signing != fp.Signing {
			if err := add(formerSigning(live.SigningPublic(), today, FormerRestore)); err != nil {
				return err
			}
		}
		if der, err := live.CAPublicDER(); err == nil && Fingerprint(der) != fp.CA {
			if err := add(formerCA(der, today, FormerRestore)); err != nil {
				return err
			}
		}
	}
	if r.sel.MergeFormer {
		if err := r.mergeFormer(ctx, &rec, fp, today); err != nil {
			return err
		}
	}
	rec.KeyFingerprints, rec.Version = fp, keyRecordVersion
	b, err := json.Marshal(rec)
	if err != nil {
		return fmt.Errorf("store: restore: %w", err)
	}
	_, err = r.exec(ctx, `INSERT INTO main.settings (key, value, updated_at, origin) VALUES (?, ?, ?, ?)
		ON CONFLICT (key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at, origin = excluded.origin, version = settings.version + 1, deleted_at = NULL`,
		KeyRecordKey, string(b), r.s.nowText(), r.s.nodeID)
	return err
}

// The bounds of the record's list of former keys: a backup may add
// at most maxFromBackup entries at a restore, and none
// once the list holds maxFormerKeys; the keys the box replaces itself
// are written up to ownFormerKeys more, beyond which a restore is
// refused rather than a key forgotten.
const (
	maxFromBackup = 50
	maxFormerKeys = 1000
	ownFormerKeys = 100
)

// ErrFormerFull is a record of keys with no room for a key the box
// replaces: the restore is refused, never the key dropped.
var ErrFormerFull = errors.New("store: the record of the box's former keys is full")

// FormerToAdd is what a restore that proved a backup's record adds to the
// box's record of former keys: the entries of the backup's list that are
// new to the box, and only those. An entry the box's record has already
// is never touched, upgraded or given another reason (a backup of another
// box may name this box's own keys, which are public); a key that the box
// holds now (current), that the restore takes (taken) or that the restore
// has added (box already lists it) is skipped; the entry of a key of the
// box taken is no former key. The backup's record counts only where it
// names the key taken. Entries are read by their public keys, so that no
// stated fingerprint, kind or day is believed. At most maxFromBackup are
// added, and none beyond maxFormerKeys in all. The restore and its plan
// (serverbackup) both ask it, so that the plan counts what is added.
func FormerToAdd(box, backup KeyRecord, current *KeyFingerprints, taken KeyFingerprints, today string) []FormerKey {
	if backup.KeyFingerprints != taken {
		return nil
	}
	held := map[string]bool{}
	for _, fp := range []KeyFingerprints{taken, {}} {
		held[fp.CA], held[fp.Signing], held[fp.Opaque] = true, true, true
	}
	if current != nil {
		held[current.CA], held[current.Signing], held[current.Opaque] = true, true, true
	}
	delete(held, "")
	var out []FormerKey
	for i, f := range backup.Former {
		if i >= 4*maxFromBackup || len(out) >= maxFromBackup || len(box.Former)+len(out) >= maxFormerKeys {
			break
		}
		pub := f.public()
		switch {
		case f.Kind == KindSigning && len(pub) == ed25519.PublicKeySize:
		case f.Kind == KindCA && len(pub) > 0 && len(pub) <= 256:
		default:
			continue
		}
		fpr := Fingerprint(pub)
		if held[fpr] || box.has(f.Kind, fpr) || slices.ContainsFunc(out, func(e FormerKey) bool { return e.Kind == f.Kind && e.Fingerprint == fpr }) {
			continue
		}
		reason := f.Reason
		if reason != FormerNodeKey && reason != FormerRestore && reason != FormerNewKey {
			reason = FormerRestore
		}
		d := f.Day
		if _, err := time.Parse("2006-01-02", d); err != nil {
			d = today
		}
		out = append(out, FormerKey{Kind: f.Kind, PublicKey: base64.StdEncoding.EncodeToString(pub), Fingerprint: fpr, Day: d, Reason: reason})
	}
	return out
}

// mergeFormer appends to rec what FormerToAdd says of the backup's own
// record. It is asked for only where the caller proved the backup's
// record (RestoreSelection.MergeFormer).
func (r *restorer) mergeFormer(ctx context.Context, rec *KeyRecord, taken KeyFingerprints, today string) error {
	var raw sql.NullString
	err := r.tx.QueryRowContext(ctx, `SELECT value FROM bk.settings WHERE key = ? AND deleted_at IS NULL`, KeyRecordKey).Scan(&raw)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil
	case err != nil:
		return fmt.Errorf("store: restore: the backup's %s: %w", KeyRecordKey, err)
	}
	var bk KeyRecord
	if err := json.Unmarshal([]byte(raw.String), &bk); err != nil {
		return nil
	}
	var cur *KeyFingerprints
	if live := r.s.keys; live != nil {
		if fp, err := live.Fingerprints(); err == nil {
			cur = &fp
		}
	}
	rec.Former = append(rec.Former, FormerToAdd(*rec, bk, cur, taken, today)...)
	return nil
}
