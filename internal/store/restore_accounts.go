// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The restore of a restricted backup (RestoreSelection.Restricted;
// docs/store.md, "A backup from before the box's key"; the owner's
// decisions of 2026-12-16, D47-B, D49-A and D50-A): one that names this
// box and is not signed with its current key, so that whoever had a key
// the box had before, or any key of their own, can have made it. Nothing
// of it that lets someone in is restored. The users and sign-in, the
// integrations and the settings only add to what the store holds or
// change what opens no door:
//
//   - users and sign-in: the accounts that are missing here, with their
//     names and roles, without a password record, second factor, recovery
//     code, one-time code, identity, API key or session; a missing role of
//     theirs without capabilities; the sign-in providers that are missing,
//     disabled, without a client secret and creating no accounts. What is
//     here stays exactly as it is;
//   - integrations: those missing here, disabled, without keys, without a
//     maximum, without their links to accounts and without a request code;
//   - settings: those of restrictedSettings alone; no targets, no backup
//     keys.
//
// The units are not taken at all (AP HeatSource, D15-A): the box's own
// stay as they are, and each integration sends its units again.
//
// The Cubes and the history are replaced as by any restore. What the
// users and sign-in and the integrations bring back is listed
// (RestoreReport.AccountsOnly) and written only where the caller confirms
// that very list: its hash is over every value they write, so that
// another backup, which would add something else, is refused.

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// The refusals of a restricted restore.
var (
	// ErrRestoreAccountsUnconfirmed is users and sign-in of a restricted
	// backup without the confirmation of what comes back.
	ErrRestoreAccountsUnconfirmed = errors.New("store: this backup is from before this box's key: users, sign-in and integrations come back from it only " +
		"without anything to sign in with, and only once the list of what comes back is confirmed")
	// ErrRestoreAccountsChanged is a confirmation of another list than the
	// restore would bring back now.
	ErrRestoreAccountsChanged = errors.New("store: what would come back is not the list that was confirmed; read it again")
	// ErrRestoreAccountsNoUsers is accounts without passwords for a server
	// without a user, which would then ask for a sign-in that nobody has.
	ErrRestoreAccountsNoUsers = errors.New("store: the accounts would come back without a password, and this server has no user: " +
		"it would ask for a sign-in that nobody has; add its owner first")
	// ErrRestoreAccountsRole is a restricted backup whose role, missing
	// here by its key, has the uuid of a role this store holds under
	// another role key: to add it would rename that role.
	ErrRestoreAccountsRole = errors.New("store: a role in this backup is one this box has under another role key: " +
		"its accounts would change that role, so users and sign-in do not come back from it")
)

// restrictedSettings are the settings a restricted backup brings: how
// long things are kept and when the backups are made. Every other stays as
// the box has it, those that open a door or name the server among them,
// and a setting added later until it is listed here.
var restrictedSettings = []string{BackupsAutoMinKey, BackupsAutoMaxKey, BackupsKeepDaysAutoKey, BackupsKeepDaysManualKey, BackupsKeepNewestKey,
	LogKeepDaysKey, AuditKeepDaysKey, CommandsKeepDaysKey, ServerBackupTimeKey}

// AccountsOnly is what a restricted backup brings back that was not
// there: the accounts and sign-in providers of users and sign-in, the
// roles those accounts need and the integrations. Hash is what confirms
// it (RestoreSelection.AccountsConfirm).
type AccountsOnly struct {
	Accounts     []RestoreAccount     `json:"accounts"`
	Providers    []RestoreProvider    `json:"providers"`
	Roles        []string             `json:"roles"`
	Integrations []RestoreIntegration `json:"integrations"`
	Hash         string               `json:"hash"`
}

// RestoreAccount is an account that comes back. Role and RoleName are of
// the role it gets here, as this box has it, never what the backup calls
// a role this box has; NewRole is a role that comes with it, without any
// right.
type RestoreAccount struct {
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
	Role        string `json:"role"`
	RoleName    string `json:"role_name"`
	NewRole     bool   `json:"new_role,omitempty"`
	Disabled    bool   `json:"disabled"`
	// ExpiresAt is when the account ends; "" for one that does not.
	ExpiresAt string `json:"expires_at,omitempty"`
}

// RestoreProvider is a sign-in provider that comes back, disabled, with
// what restricts it once enabled (AuthProvider).
type RestoreProvider struct {
	Key           string   `json:"key"`
	Name          string   `json:"name"`
	Issuer        string   `json:"issuer"`
	ClientID      string   `json:"client_id"`
	Scopes        string   `json:"scopes"`
	AutoDomains   []string `json:"auto_domains"`
	GroupsClaim   string   `json:"groups_claim"`
	AllowedGroups []string `json:"allowed_groups"`
}

// RestoreIntegration is an integration that comes back, disabled and
// without a key, with the users of its own that come with it, by their
// display names.
type RestoreIntegration struct {
	Name       string   `json:"name"`
	Kind       string   `json:"kind"`
	URL        string   `json:"url"`
	InstanceID string   `json:"instance_id"`
	AppVersion string   `json:"app_version"`
	Users      []string `json:"users"`
}

// ConfirmAccounts is nil where confirm confirms what a says would come
// back.
func ConfirmAccounts(confirm string, a *AccountsOnly) error {
	switch {
	case confirm == "":
		return ErrRestoreAccountsUnconfirmed
	case a == nil || confirm != a.Hash:
		return ErrRestoreAccountsChanged
	}
	return nil
}

// accountRow is a row of the backup to add, with the uuid it keeps.
type accountRow struct {
	uuid string
	// old is the row's id in the backup.
	old int64
}

// additive runs the parts of a restricted restore that only add: what is
// missing of users and sign-in and of the integrations, and the settings
// that open no door. It reports what it did in r.rep.
func (r *restorer) additive(ctx context.Context) error {
	list := &AccountsOnly{Accounts: []RestoreAccount{}, Providers: []RestoreProvider{}, Roles: []string{}, Integrations: []RestoreIntegration{}}
	// what the confirmation is over besides the list: the rows' uuids
	var ids []string
	var err error
	if r.scopes[ScopeUsers] {
		if err = r.addAccounts(ctx, list, &ids); err != nil {
			return err
		}
		if err = r.addProviders(ctx, list, &ids); err != nil {
			return err
		}
	}
	if r.scopes[ScopeIntegrations] {
		if err = r.addIntegrations(ctx, list, &ids); err != nil {
			return err
		}
	}
	if r.scopes[ScopeSettings] {
		if err = r.addSettings(ctx); err != nil {
			return err
		}
	}
	raw, err := json.Marshal(struct {
		List         *AccountsOnly
		IDs, Applied []string
	}{list, ids, r.applied})
	if err != nil {
		return fmt.Errorf("store: restore: %w", err)
	}
	sum := sha256.Sum256(raw)
	list.Hash = hex.EncodeToString(sum[:])
	r.rep.AccountsOnly = list
	if len(list.Accounts) > 0 {
		n, err := countUsers(ctx, r.tx)
		if err != nil {
			return fmt.Errorf("store: restore: %w", err)
		}
		// the accounts just added are counted: a server that had none
		if n == len(list.Accounts) {
			return ErrRestoreAccountsNoUsers
		}
	}
	if (r.scopes[ScopeUsers] || r.scopes[ScopeIntegrations]) && !r.sel.DryRun {
		return ConfirmAccounts(r.sel.AccountsConfirm, list)
	}
	return nil
}

// added counts n rows of table added for scope.
func (r *restorer) added(scope, table string, n int) {
	if n > 0 {
		r.rep.Tables = append(r.rep.Tables, RestoreTable{Scope: scope, Table: table, Restored: n})
	}
}

// liveRow says whether table holds a row that is not removed and matches
// where.
func (r *restorer) liveRow(ctx context.Context, table, where string, args ...any) (bool, error) {
	n, err := r.count(ctx, `SELECT count(*) FROM main.`+q(table)+` WHERE deleted_at IS NULL AND (`+where+`)`, args...)
	return n > 0, err
}

// write puts a row of values, by column, into table: over the row of the
// same uuid, a removed one, or as a new row. It returns the row's id.
func (r *restorer) write(ctx context.Context, table, uuid string, cols []string, vals []any) (int64, error) {
	if err := r.note(table, uuid, cols, vals); err != nil {
		return 0, err
	}
	var id int64
	err := r.tx.QueryRowContext(ctx, `SELECT id FROM main.`+q(table)+` WHERE uuid = ?`, uuid).Scan(&id)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		cols, vals = append(cols, "uuid"), append(vals, uuid)
		res, err := r.tx.ExecContext(ctx, `INSERT INTO main.`+q(table)+` (`+strings.Join(cols, ", ")+`) VALUES (?`+strings.Repeat(", ?", len(cols)-1)+`)`, vals...)
		if err != nil {
			return 0, fmt.Errorf("store: restore: %s: %w", table, err)
		}
		return res.LastInsertId()
	case err != nil:
		return 0, fmt.Errorf("store: restore: %s: %w", table, err)
	}
	set := make([]string, len(cols))
	for i, c := range cols {
		set[i] = c + " = ?"
	}
	if _, err := r.exec(ctx, `UPDATE main.`+q(table)+` SET `+strings.Join(set, ", ")+`, deleted_at = NULL, version = version + 1 WHERE id = ?`, append(vals, id)...); err != nil {
		return 0, err
	}
	return id, nil
}

// unhashed are the columns of a row write puts that are not the backup's:
// this store's own ids and the time and the node of the write.
var unhashed = []string{"role_id", "integration_id", "updated_at", "updated_by", "origin"}

// note keeps what a row written takes from the backup, for the hash of
// what is confirmed.
func (r *restorer) note(table, uuid string, cols []string, vals []any) error {
	row := map[string]any{}
	for i, c := range cols {
		if !slices.Contains(unhashed, c) {
			row[c] = vals[i]
		}
	}
	b, err := json.Marshal([]any{table, uuid, row})
	if err != nil {
		return fmt.Errorf("store: restore: %s: %w", table, err)
	}
	r.applied = append(r.applied, string(b))
	return nil
}

// noCredentials are a user row's columns that hold what signs it in, as a
// row without any has them.
func noCredentials() ([]string, []any) {
	return []string{"password_hash", "opaque_record", "opaque_ksf", "auth_version", "password_changed_at", "password_mail_from", "provider_2fa", "factor_begun", "last_login_at", "invited_by"},
		[]any{"", nil, "", 1, nil, nil, 0, 0, nil, nil}
}

// restoreRole is the role an account that comes back gets: this store's
// of the key, with its name, fresh where it comes with the accounts.
type restoreRole struct {
	id    int64
	name  string
	fresh bool
}

// roleFor is this store's role of the key, a role that is missing added
// without capabilities and listed. A guest-flagged one comes with the empty
// set, so none holds what a guest role may not (D59-A, D60-B; there is
// nothing to strip). It never changes a role this store
// holds: a missing one with the uuid of such a role, which write would
// take for that role, refuses the restore (ErrRestoreAccountsRole).
func (r *restorer) roleFor(ctx context.Context, key string, list *AccountsOnly, ids *[]string) (restoreRole, error) {
	var here restoreRole
	err := r.tx.QueryRowContext(ctx, `SELECT id, name FROM main.roles WHERE key = ? AND deleted_at IS NULL`, key).Scan(&here.id, &here.name)
	if err == nil {
		here.fresh = slices.Contains(list.Roles, key)
		return here, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return restoreRole{}, fmt.Errorf("store: restore: role %s: %w", key, err)
	}
	var uuid, name, created string
	var disabled, guest bool
	if err := r.tx.QueryRowContext(ctx, `SELECT uuid, name, disabled, created_at, guest FROM bk.roles WHERE key = ? AND deleted_at IS NULL`, key).Scan(&uuid, &name, &disabled, &created, &guest); err != nil {
		return restoreRole{}, fmt.Errorf("store: restore: the backup's role %s: %w", key, err)
	}
	// one removed here under the same key keeps its row, and its uuid
	var removed string
	switch err := r.tx.QueryRowContext(ctx, `SELECT uuid FROM main.roles WHERE key = ?`, key).Scan(&removed); {
	case err == nil:
		uuid = removed
	case !errors.Is(err, sql.ErrNoRows):
		return restoreRole{}, fmt.Errorf("store: restore: role %s: %w", key, err)
	default:
		// none of the key here: no row may have the backup's uuid
		var other string
		switch err := r.tx.QueryRowContext(ctx, `SELECT key FROM main.roles WHERE uuid = ?`, uuid).Scan(&other); {
		case err == nil:
			return restoreRole{}, fmt.Errorf("%w: %s here, %s in the backup", ErrRestoreAccountsRole, other, key)
		case !errors.Is(err, sql.ErrNoRows):
			return restoreRole{}, fmt.Errorf("store: restore: role %s: %w", key, err)
		}
	}
	now := r.s.nowText()
	id, err := r.write(ctx, "roles", uuid, []string{"key", "name", "builtin", "disabled", "guest", "created_at", "updated_at", "updated_by", "origin"},
		[]any{key, name, 0, disabled, guest, created, now, nil, r.s.nodeID})
	if err != nil {
		return restoreRole{}, err
	}
	if _, err := r.exec(ctx, `DELETE FROM main.role_capabilities WHERE role_id = ?`, id); err != nil {
		return restoreRole{}, err
	}
	list.Roles = append(list.Roles, key)
	*ids = append(*ids, uuid)
	r.added(ScopeUsers, "roles", 1)
	return restoreRole{id: id, name: name, fresh: true}, nil
}

// addAccounts adds the backup's accounts that are missing: no user here
// has their uuid or their name.
func (r *restorer) addAccounts(ctx context.Context, list *AccountsOnly, ids *[]string) error {
	type account struct {
		RestoreAccount
		accountRow
		created string
		expires sql.NullString
		// the scope's flags travel with the account (migration 0405): an
		// account that was scoped is not unscoped by a restricted restore
		bound, scoped bool
		// whether its role is a guest role in the backup: where this box's
		// role is none, the account is flagged scoped (D56-A)
		guest bool
		// begun is users.factor_begun of the account: it comes without its
		// password, which counts as removed (passwordRemoved).
		begun bool
	}
	rows, err := r.tx.QueryContext(ctx, `SELECT u.uuid, u.name, u.display_name, u.disabled, u.expires_at, u.created_at, r.key, r.name, u.bound_by_maker, u.scoped, r.guest,
			u.factor_begun = 1 OR u.password_hash <> '' OR u.opaque_record IS NOT NULL OR EXISTS (SELECT 1 FROM main.users m
				WHERE m.uuid = u.uuid AND (m.factor_begun = 1 OR m.password_hash <> '' OR m.opaque_record IS NOT NULL))
		FROM bk.users u JOIN bk.roles r ON r.id = u.role_id WHERE u.integration_id IS NULL AND u.deleted_at IS NULL ORDER BY u.name`)
	if err != nil {
		return fmt.Errorf("store: restore: %w", err)
	}
	var all []account
	for rows.Next() {
		var a account
		if err := rows.Scan(&a.uuid, &a.Name, &a.DisplayName, &a.Disabled, &a.expires, &a.created, &a.Role, &a.RoleName, &a.bound, &a.scoped, &a.guest, &a.begun); err != nil {
			rows.Close()
			return fmt.Errorf("store: restore: %w", err)
		}
		all = append(all, a)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return fmt.Errorf("store: restore: %w", err)
	}
	n := 0
	var kept int
	for _, a := range all {
		here, err := r.liveRow(ctx, "users", "uuid = ? OR name = ?", a.uuid, a.Name)
		if err != nil {
			return err
		}
		if here {
			continue
		}
		role, err := r.roleFor(ctx, a.Role, list, ids)
		if err != nil {
			return err
		}
		a.RoleName, a.NewRole, a.ExpiresAt = role.name, role.fresh, a.expires.String
		if a.guest && !a.scoped && a.Role != RoleOwner {
			var still bool
			if err := r.tx.QueryRowContext(ctx, `SELECT guest FROM main.roles WHERE id = ?`, role.id).Scan(&still); err != nil {
				return fmt.Errorf("store: restore: role %s: %w", a.Role, err)
			}
			if !still {
				a.scoped = true
				kept++
			}
		}
		cols, vals := noCredentials()
		vals[slices.Index(cols, "factor_begun")] = a.begun
		now := r.s.nowText()
		cols = append(cols, "name", "display_name", "role_id", "integration_id", "disabled", "expires_at", "created_at", "updated_at", "updated_by", "origin", "bound_by_maker", "scoped")
		vals = append(vals, a.Name, a.DisplayName, role.id, nil, a.Disabled, a.expires, a.created, now, nil, r.s.nodeID, a.bound, a.scoped)
		if _, err := r.write(ctx, "users", a.uuid, cols, vals); err != nil {
			return err
		}
		list.Accounts = append(list.Accounts, a.RestoreAccount)
		*ids = append(*ids, a.uuid)
		n++
	}
	r.added(ScopeUsers, "users", n)
	r.keptGuests(kept)
	return nil
}

// addProviders adds the backup's sign-in providers that are missing,
// disabled, without a client secret, creating no accounts.
func (r *restorer) addProviders(ctx context.Context, list *AccountsOnly, ids *[]string) error {
	type provider struct {
		RestoreProvider
		uuid, scopes, domains, claim, groups, created string
	}
	rows, err := r.tx.QueryContext(ctx, `SELECT uuid, key, name, issuer, client_id, scopes, auto_domains, groups_claim, allowed_groups, created_at
		FROM bk.auth_providers WHERE deleted_at IS NULL ORDER BY key`)
	if err != nil {
		return fmt.Errorf("store: restore: %w", err)
	}
	var all []provider
	for rows.Next() {
		var p provider
		if err := rows.Scan(&p.uuid, &p.Key, &p.Name, &p.Issuer, &p.ClientID, &p.scopes, &p.domains, &p.claim, &p.groups, &p.created); err != nil {
			rows.Close()
			return fmt.Errorf("store: restore: %w", err)
		}
		all = append(all, p)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return fmt.Errorf("store: restore: %w", err)
	}
	n := 0
	for _, p := range all {
		here, err := r.liveRow(ctx, "auth_providers", "uuid = ? OR key = ?", p.uuid, p.Key)
		if err != nil {
			return err
		}
		if here {
			continue
		}
		p.AutoDomains, p.AllowedGroups = providerLists(p.domains, p.groups)
		p.Scopes, p.GroupsClaim = p.scopes, p.claim
		now := r.s.nowText()
		if _, err := r.write(ctx, "auth_providers", p.uuid, []string{"key", "name", "issuer", "client_id", "client_secret", "scopes", "auto_create", "auto_role_id",
			"auto_domains", "groups_claim", "allowed_groups", "enabled", "created_at", "updated_at", "updated_by", "origin"},
			[]any{p.Key, p.Name, p.Issuer, p.ClientID, "", p.scopes, 0, nil, p.domains, p.claim, p.groups, 0, p.created, now, nil, r.s.nodeID}); err != nil {
			return err
		}
		list.Providers = append(list.Providers, p.RestoreProvider)
		*ids = append(*ids, p.uuid)
		n++
	}
	r.added(ScopeUsers, "auth_providers", n)
	return nil
}

// addIntegrations adds the backup's integrations that are missing, with
// their own user and their system user: no integration here has their
// uuid or serves their installation. A request that waits is none.
func (r *restorer) addIntegrations(ctx context.Context, list *AccountsOnly, ids *[]string) error {
	type integration struct {
		RestoreIntegration
		accountRow
		instance, url, version, created string
	}
	rows, err := r.tx.QueryContext(ctx, `SELECT id, uuid, kind, name, instance_id, url, app_version, created_at
		FROM bk.integrations WHERE deleted_at IS NULL AND state IN (?, ?) ORDER BY name, uuid`, IntegrationActive, IntegrationDisabled)
	if err != nil {
		return fmt.Errorf("store: restore: %w", err)
	}
	var all []integration
	for rows.Next() {
		var g integration
		if err := rows.Scan(&g.old, &g.uuid, &g.Kind, &g.Name, &g.instance, &g.url, &g.version, &g.created); err != nil {
			rows.Close()
			return fmt.Errorf("store: restore: %w", err)
		}
		all = append(all, g)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return fmt.Errorf("store: restore: %w", err)
	}
	n, users := 0, 0
	for _, g := range all {
		here, err := r.liveRow(ctx, "integrations", "uuid = ? OR kind = ? AND instance_id = ? AND state IN (?, ?)",
			g.uuid, g.Kind, g.instance, IntegrationActive, IntegrationDisabled)
		if err != nil {
			return err
		}
		if here {
			continue
		}
		now := r.s.nowText()
		id, err := r.write(ctx, "integrations", g.uuid, []string{"kind", "name", "instance_id", "pending_instance", "url", "app_version", "max_caps", "state",
			"request_code", "request_expires_at", "request_remote", "key_issued_at", "merged_into", "key_from", "created_at", "updated_at", "updated_by", "origin",
			"units_to_integrations"}, // off also on a removed row this revives
			[]any{g.Kind, g.Name, g.instance, "", g.url, g.version, "[]", IntegrationDisabled, "", nil, "", nil, nil, nil, g.created, now, nil, r.s.nodeID, 0})
		if err != nil {
			return err
		}
		g.URL, g.InstanceID, g.AppVersion = g.url, g.instance, g.version
		if g.Users, err = r.addIntegrationUsers(ctx, g.old, id, g.uuid, ids); err != nil {
			return err
		}
		list.Integrations = append(list.Integrations, g.RestoreIntegration)
		*ids = append(*ids, g.uuid)
		n, users = n+1, users+len(g.Users)
	}
	r.added(ScopeIntegrations, "integrations", n)
	r.added(ScopeIntegrations, "users", users)
	return nil
}

// addIntegrationUsers adds the integration's own user and its system
// user, which an approval needs. The users it made for its own users link
// them to accounts and stay out. It returns the display names of those it
// added.
func (r *restorer) addIntegrationUsers(ctx context.Context, old, id int64, integration string, ids *[]string) ([]string, error) {
	added := []string{}
	for _, name := range []string{integrationUserName(integration, ""), integrationUserName(integration, "system")} {
		var uuid, display, role, created string
		var disabled bool
		err := r.tx.QueryRowContext(ctx, `SELECT u.uuid, u.display_name, u.disabled, u.created_at, r.key FROM bk.users u JOIN bk.roles r ON r.id = u.role_id
			WHERE u.integration_id = ? AND u.name = ? AND u.deleted_at IS NULL`, old, name).Scan(&uuid, &display, &disabled, &created, &role)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return added, fmt.Errorf("store: restore: %w", err)
		}
		here, err := r.liveRow(ctx, "users", "uuid = ? OR name = ?", uuid, name)
		if err != nil {
			return added, err
		}
		if here {
			continue
		}
		// an integration's user holds the integration's role and no other
		roleID, err := r.s.roleID(ctx, r.tx, RoleIntegration)
		if err != nil {
			return added, err
		}
		cols, vals := noCredentials()
		now := r.s.nowText()
		cols = append(cols, "name", "display_name", "role_id", "integration_id", "disabled", "expires_at", "created_at", "updated_at", "updated_by", "origin")
		vals = append(vals, name, display, roleID, id, disabled, nil, created, now, nil, r.s.nodeID)
		if _, err := r.write(ctx, "users", uuid, cols, vals); err != nil {
			return added, err
		}
		*ids = append(*ids, uuid)
		added = append(added, display)
	}
	return added, nil
}

// addSettings takes the backup's restrictedSettings.
func (r *restorer) addSettings(ctx context.Context) error {
	n := 0
	for _, key := range restrictedSettings {
		var value, live string
		err := r.tx.QueryRowContext(ctx, `SELECT value FROM bk.settings WHERE key = ? AND deleted_at IS NULL`, key).Scan(&value)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return fmt.Errorf("store: restore: setting %s: %w", key, err)
		}
		if err := r.tx.QueryRowContext(ctx, `SELECT value FROM main.settings WHERE key = ? AND deleted_at IS NULL`, key).Scan(&live); err != nil && !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("store: restore: setting %s: %w", key, err)
		}
		if live == value || !json.Valid([]byte(value)) || !slices.Contains(restrictedSettings, key) {
			continue
		}
		if err := r.s.putSetting(ctx, r.tx, key, json.RawMessage(value)); err != nil {
			return fmt.Errorf("store: restore: %w", err)
		}
		n++
	}
	r.added(ScopeSettings, "settings", n)
	return nil
}
