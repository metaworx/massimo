// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// Roles and capabilities (docs/store.md section 6): a role is a set of
// capability keys, seeded by the first migration for the six default
// roles; owner has every capability by code and cannot be changed,
// disabled or removed. integration is fixed as well, at the ceiling of
// every call through an integration (migration 0021): it is the role of
// integrations and their users, and never changes. The capability keys themselves are the server's
// (internal/server/auth.go); the store keeps what it is given. A role
// replicates by its uuid (migration 0024); a removed role keeps its row
// and its key, which is unique among the roles that are not removed, so
// a role added under it later is a row of its own.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
)

// The keys of the default roles.
const (
	RoleOwner       = "owner"
	RoleManager     = "manager"
	RoleOperator    = "operator"
	RoleGuest       = "guest"
	RoleViewer      = "viewer"
	RoleIntegration = "integration"
)

// Fixed reports whether a role can never change: owner, and integration,
// the ceiling of the calls through an integration.
func Fixed(key string) bool { return key == RoleOwner || key == RoleIntegration }

// RoleIntegrationV0 is the role migration 0021 gave the users the role
// integration had before it became fixed: an ordinary role with their
// set, "integration (before 1.0)".
const RoleIntegrationV0 = "integration-v0"

// Errors of the roles.
var (
	ErrNoRole     = errors.New("store: no such role")
	ErrRoleExists = errors.New("store: role exists")
	ErrBadRole    = errors.New("store: bad role key")
	ErrImmutable  = errors.New("store: the role cannot be changed")
	ErrRoleInUse  = errors.New("store: the role still has users")
	// ErrGuestFlag is the guest flag on owner or integration, which never
	// carry it (D42-A).
	ErrGuestFlag = errors.New("store: owner and integration cannot be guest roles")
	// ErrGuestCapability is a capability a guest role may not hold (D59-A,
	// D60-B), or the guest flag on a role that holds one; the error is a
	// *GuestCapabilityError naming it.
	ErrGuestCapability = errors.New("store: a guest role cannot hold the capability")
)

// CapabilityMail is the capability of account mail, which the role owner
// holds by code and no other role can be given (AP Mail v1.0, D13-A):
// whoever sets the smarthost reads every link mailed.
const CapabilityMail = "mail"

// ErrOwnerCapability is a capability no role but owner can hold.
var ErrOwnerCapability = errors.New("store: only the owner holds the capability")

// guestCapabilities are the only capabilities a guest role may hold (AP
// Apartments v1.4, D59-A and D60-B): what D4-A leaves a scoped user
// (the server's scopeKept is these and `configure`), less `configure`,
// whose room config and programme outlive a guest's stay, since a guest
// reaches its rooms through its apartment's routes. This is the one list:
// the server builds scopeKept from it, and the role editor reads it from
// the roles list.
var guestCapabilities = []string{"read", "setpoint", "lock", "preferences", "guests", "notifications", "units.read", "units.control"}

// GuestCapabilities returns the capabilities a guest role may hold, a copy.
func GuestCapabilities() []string { return slices.Clone(guestCapabilities) }

// GuestMay reports whether a guest role may hold the capability.
func GuestMay(capability string) bool { return slices.Contains(guestCapabilities, capability) }

// GuestCapabilityError is ErrGuestCapability with the capability it names.
type GuestCapabilityError struct{ Capability string }

func (e *GuestCapabilityError) Error() string {
	return fmt.Sprintf("%v: %s", ErrGuestCapability, e.Capability)
}

func (e *GuestCapabilityError) Unwrap() error { return ErrGuestCapability }

// checkGuest refuses a guest-flagged role that holds a capability outside
// the guest set, the first in the sorted set. A capability that another
// includes (the server's includes) is the includer's to hold, which is none
// of the guest set's: the refusal is of the includer.
func checkGuest(r Role, caps []string) error {
	if !r.Guest {
		return nil
	}
	for _, c := range caps {
		if !GuestMay(c) {
			return &GuestCapabilityError{Capability: c}
		}
	}
	return nil
}

// roleKey is a role's key: lower case, 1 to 32 of letters, digits, '_'
// and '-', starting with a letter.
var roleKey = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,31}$`)

// Role is one row of roles with its set.
type Role struct {
	ID       int64
	UUID     string
	Key      string
	Name     string // display name; "" shows the key's translated default
	Builtin  bool
	Disabled bool
	// Guest is the guest flag (D42-A, migration 0305): a user of this role
	// is always scoped, the empty set where it has no stay (Store.ScopeOf).
	// owner and integration never carry it (ErrGuestFlag).
	Guest        bool
	Capabilities []string // sorted; empty for owner, which has every one
	Users        int      // users with this role, removed ones not counted
	CreatedAt    time.Time
	UpdatedAt    time.Time
	Version      int64
}

// normalCaps sorts a set and drops repeats and blanks.
func normalCaps(list []string) []string {
	out := []string{}
	seen := map[string]bool{}
	for _, c := range list {
		c = strings.TrimSpace(c)
		if c != "" && !seen[c] {
			seen[c] = true
			out = append(out, c)
		}
	}
	sort.Strings(out)
	return out
}

const roleColumns = `r.id, r.uuid, r.key, r.name, r.builtin, r.disabled, r.created_at, r.updated_at, r.version, r.guest,
	coalesce((SELECT group_concat(c.capability) FROM role_capabilities c WHERE c.role_id = r.id), ''),
	(SELECT count(*) FROM users u WHERE u.role_id = r.id AND u.deleted_at IS NULL)`

func scanRole(row scanner) (Role, error) {
	var r Role
	var created, updated sql.NullString
	var caps string
	if err := row.Scan(&r.ID, &r.UUID, &r.Key, &r.Name, &r.Builtin, &r.Disabled, &created, &updated, &r.Version, &r.Guest, &caps, &r.Users); err != nil {
		return Role{}, err
	}
	r.CreatedAt, r.UpdatedAt = parseTime(created), parseTime(updated)
	if caps != "" {
		r.Capabilities = normalCaps(strings.Split(caps, ","))
	} else {
		r.Capabilities = []string{}
	}
	// a row a restore brought from elsewhere gives nothing (D13-A)
	r.Capabilities = slices.DeleteFunc(r.Capabilities, func(c string) bool { return c == CapabilityMail })
	return r, nil
}

// Roles returns every role that is not removed, the default ones first
// in their order, then the created ones by key.
func (s *Store) Roles(ctx context.Context) ([]Role, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+roleColumns+` FROM roles r WHERE r.deleted_at IS NULL ORDER BY r.builtin DESC, CASE WHEN r.builtin THEN r.id END, r.key`)
	if err != nil {
		return nil, fmt.Errorf("store: roles: %w", err)
	}
	defer rows.Close()
	var out []Role
	for rows.Next() {
		r, err := scanRole(rows)
		if err != nil {
			return nil, fmt.Errorf("store: roles: %w", err)
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// Role returns the role of a key, and whether there is one.
func (s *Store) Role(ctx context.Context, key string) (Role, bool, error) {
	return s.role(ctx, s.db, key)
}

func (s *Store) role(ctx context.Context, q queryer, key string) (Role, bool, error) {
	r, err := scanRole(q.QueryRowContext(ctx, `SELECT `+roleColumns+` FROM roles r WHERE r.key = ? AND r.deleted_at IS NULL`, key))
	if errors.Is(err, sql.ErrNoRows) {
		return Role{}, false, nil
	}
	if err != nil {
		return Role{}, false, fmt.Errorf("store: role %s: %w", key, err)
	}
	return r, true, nil
}

// writeCaps replaces a role's set.
func writeCaps(ctx context.Context, tx *sql.Tx, roleID int64, caps []string) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM role_capabilities WHERE role_id = ?`, roleID); err != nil {
		return err
	}
	for _, c := range caps {
		if _, err := tx.ExecContext(ctx, `INSERT INTO role_capabilities (role_id, capability) VALUES (?, ?)`, roleID, c); err != nil {
			return err
		}
	}
	return nil
}

// AddRole creates a role with r's Key, Name and Capabilities, created
// by the user by: a row of its own, also where a removed role had the
// key.
func (s *Store) AddRole(ctx context.Context, r Role, by int64) (Role, error) {
	if err := s.writable(); err != nil {
		return Role{}, err
	}
	r.Key = strings.ToLower(strings.TrimSpace(r.Key))
	if !roleKey.MatchString(r.Key) {
		return Role{}, fmt.Errorf("%w: %q", ErrBadRole, r.Key)
	}
	if r.Guest && Fixed(r.Key) {
		return Role{}, fmt.Errorf("%w: %s", ErrGuestFlag, r.Key)
	}
	caps := normalCaps(r.Capabilities)
	if slices.Contains(caps, CapabilityMail) {
		return Role{}, fmt.Errorf("%w: %s", ErrOwnerCapability, CapabilityMail)
	}
	if err := checkGuest(r, caps); err != nil {
		return Role{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Role{}, fmt.Errorf("store: add role %s: %w", r.Key, err)
	}
	defer tx.Rollback()
	if _, ok, err := s.role(ctx, tx, r.Key); err != nil {
		return Role{}, err
	} else if ok {
		return Role{}, fmt.Errorf("%w: %s", ErrRoleExists, r.Key)
	}
	now := s.nowText()
	res, err := tx.ExecContext(ctx, `INSERT INTO roles (uuid, key, name, builtin, guest, created_at, updated_at, updated_by, created_by, origin) VALUES (?, ?, ?, 0, ?, ?, ?, ?, ?, ?)`,
		newUUID(), r.Key, r.Name, r.Guest, now, now, nullID(by), nullID(by), s.nodeID)
	if err != nil {
		return Role{}, fmt.Errorf("store: add role %s: %w", r.Key, err)
	}
	id, _ := res.LastInsertId()
	if err := writeCaps(ctx, tx, id, caps); err != nil {
		return Role{}, fmt.Errorf("store: add role %s: %w", r.Key, err)
	}
	if err := tx.Commit(); err != nil {
		return Role{}, fmt.Errorf("store: add role %s: %w", r.Key, err)
	}
	out, _, err := s.Role(ctx, r.Key)
	return out, err
}

// UpdateRole changes a role's Name, Guest flag and Capabilities with change, in one
// transaction; owner and integration are ErrImmutable.
func (s *Store) UpdateRole(ctx context.Context, key string, change func(*Role) error, by int64, own ...*OwnCode) (Role, error) {
	if err := s.writable(); err != nil {
		return Role{}, err
	}
	if Fixed(key) {
		return Role{}, fmt.Errorf("%w: %s", ErrImmutable, key)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Role{}, fmt.Errorf("store: role %s: %w", key, err)
	}
	defer tx.Rollback()
	r, ok, err := s.role(ctx, tx, key)
	if err != nil {
		return Role{}, err
	}
	if !ok {
		return Role{}, fmt.Errorf("%w: %s", ErrNoRole, key)
	}
	if err := change(&r); err != nil {
		return Role{}, err
	}
	caps := normalCaps(r.Capabilities)
	if slices.Contains(caps, CapabilityMail) {
		return Role{}, fmt.Errorf("%w: %s", ErrOwnerCapability, CapabilityMail)
	}
	if err := checkGuest(r, caps); err != nil {
		return Role{}, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE roles SET name = ?, guest = ?, updated_at = ?, updated_by = ?, origin = ?, version = version + 1 WHERE id = ?`,
		r.Name, r.Guest, s.nowText(), nullID(by), s.nodeID, r.ID); err != nil {
		return Role{}, fmt.Errorf("store: role %s: %w", key, err)
	}
	if err := writeCaps(ctx, tx, r.ID, caps); err != nil {
		return Role{}, fmt.Errorf("store: role %s: %w", key, err)
	}
	// who the role may be reset for changed with it
	if err := s.voidResets(ctx, tx, `r.id = ?`, r.ID); err != nil {
		return Role{}, fmt.Errorf("store: role %s: %w", key, err)
	}
	if err := s.giveOwnCode(ctx, tx, own); err != nil {
		return Role{}, err
	}
	if err := tx.Commit(); err != nil {
		return Role{}, fmt.Errorf("store: role %s: %w", key, err)
	}
	out, _, err := s.Role(ctx, key)
	return out, err
}

// SetRoleDisabled disables or enables a role; owner and integration are
// ErrImmutable. A
// disabled role's users keep their login and are refused everything.
func (s *Store) SetRoleDisabled(ctx context.Context, key string, disabled bool, by int64, own ...*OwnCode) error {
	return s.SetRoleDisabledIf(ctx, key, disabled, nil, by, own...)
}

// SetRoleDisabledIf is SetRoleDisabled that first asks may, where not nil,
// of the role as the write's transaction reads it, and writes nothing where
// may refuses: what the role holds may have changed since the caller read
// it.
func (s *Store) SetRoleDisabledIf(ctx context.Context, key string, disabled bool, may func(Role) error, by int64, own ...*OwnCode) error {
	if err := s.writable(); err != nil {
		return err
	}
	if Fixed(key) {
		return fmt.Errorf("%w: %s", ErrImmutable, key)
	}
	return s.changeWith(ctx, own, func(tx *sql.Tx) error {
		if may != nil {
			r, ok, err := s.role(ctx, tx, key)
			if err != nil {
				return err
			}
			if !ok {
				return fmt.Errorf("%w: %s", ErrNoRole, key)
			}
			if err := may(r); err != nil {
				return err
			}
		}
		res, err := tx.ExecContext(ctx, `UPDATE roles SET disabled = ?, updated_at = ?, updated_by = ?, origin = ?, version = version + 1 WHERE key = ? AND deleted_at IS NULL`,
			disabled, s.nowText(), nullID(by), s.nodeID, key)
		if err != nil {
			return fmt.Errorf("store: role %s: %w", key, err)
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return fmt.Errorf("%w: %s", ErrNoRole, key)
		}
		if err := s.voidResets(ctx, tx, `r.key = ?`, key); err != nil {
			return fmt.Errorf("store: role %s: %w", key, err)
		}
		return nil
	})
}

// DeleteRole removes a created role that no user has: a tombstone that
// keeps its set. A default role is ErrImmutable, one in use ErrRoleInUse.
func (s *Store) DeleteRole(ctx context.Context, key string, by int64) error {
	if err := s.writable(); err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: role %s: %w", key, err)
	}
	defer tx.Rollback()
	r, ok, err := s.role(ctx, tx, key)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("%w: %s", ErrNoRole, key)
	}
	if r.Builtin {
		return fmt.Errorf("%w: %s is a default role", ErrImmutable, key)
	}
	if r.Users > 0 {
		return fmt.Errorf("%w: %s", ErrRoleInUse, key)
	}
	now := s.nowText()
	if _, err := tx.ExecContext(ctx, `UPDATE roles SET deleted_at = ?, updated_at = ?, updated_by = ?, origin = ?, version = version + 1 WHERE id = ?`, now, now, nullID(by), s.nodeID, r.ID); err != nil {
		return fmt.Errorf("store: role %s: %w", key, err)
	}
	if err := s.dropResetExcluded(ctx, tx, key, by); err != nil {
		return fmt.Errorf("store: role %s: %w", key, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("store: role %s: %w", key, err)
	}
	return nil
}

// dropResetExcluded takes a removed role's key out of the roles the password
// reset leaves out (Mail.ResetExcluded), in tx.
func (s *Store) dropResetExcluded(ctx context.Context, tx *sql.Tx, key string, by int64) error {
	m := DefaultMail()
	if err := readSettingIn(ctx, tx, MailKey, &m); err != nil {
		return err
	}
	if !slices.Contains(m.ResetExcluded, key) {
		return nil
	}
	m.ResetExcluded = slices.DeleteFunc(m.ResetExcluded, func(k string) bool { return k == key })
	raw, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return s.writeSettingIn(ctx, tx, MailKey, string(raw), by)
}

// DisabledCapabilities lists the capabilities disabled for every role
// but owner, sorted.
func (s *Store) DisabledCapabilities(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT capability FROM capabilities_disabled ORDER BY capability`)
	if err != nil {
		return nil, fmt.Errorf("store: capabilities: %w", err)
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			return nil, fmt.Errorf("store: capabilities: %w", err)
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// SetCapabilityDisabled disables a capability for every role but owner,
// or enables it again.
func (s *Store) SetCapabilityDisabled(ctx context.Context, capability string, disabled bool, by int64, own ...*OwnCode) error {
	if err := s.writable(); err != nil {
		return err
	}
	return s.changeWith(ctx, own, func(tx *sql.Tx) error {
		var err error
		if disabled {
			_, err = tx.ExecContext(ctx, `INSERT INTO capabilities_disabled (capability, disabled_at, disabled_by) VALUES (?, ?, ?) ON CONFLICT (capability) DO NOTHING`, capability, s.nowText(), nullID(by))
		} else {
			_, err = tx.ExecContext(ctx, `DELETE FROM capabilities_disabled WHERE capability = ?`, capability)
		}
		if err != nil {
			return fmt.Errorf("store: capability %s: %w", capability, err)
		}
		return nil
	})
}

// SecondFactorCapabilities lists the capabilities that need a second
// factor, sorted (AP SecondFactor v1.12, Block 13, D98-C): marked once
// for all roles, owner's too.
func (s *Store) SecondFactorCapabilities(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT capability FROM capabilities_second_factor ORDER BY capability`)
	if err != nil {
		return nil, fmt.Errorf("store: capabilities: %w", err)
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			return nil, fmt.Errorf("store: capabilities: %w", err)
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// SetCapabilitySecondFactor marks a capability as needing a second factor,
// or takes the mark away.
func (s *Store) SetCapabilitySecondFactor(ctx context.Context, capability string, required bool, by int64, own ...*OwnCode) error {
	if err := s.writable(); err != nil {
		return err
	}
	return s.changeWith(ctx, own, func(tx *sql.Tx) error {
		var err error
		if required {
			_, err = tx.ExecContext(ctx, `INSERT INTO capabilities_second_factor (capability, set_at, set_by) VALUES (?, ?, ?) ON CONFLICT (capability) DO NOTHING`, capability, s.nowText(), nullID(by))
		} else {
			_, err = tx.ExecContext(ctx, `DELETE FROM capabilities_second_factor WHERE capability = ?`, capability)
		}
		if err != nil {
			return fmt.Errorf("store: capability %s: %w", capability, err)
		}
		return nil
	})
}

// WithoutFactor counts, by role key, the regular users who sign in by a
// password or through a provider and have no second factor.
func (s *Store) WithoutFactor(ctx context.Context) (map[string]int, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT r.key, count(*) FROM users u JOIN roles r ON r.id = u.role_id
		WHERE u.deleted_at IS NULL AND u.integration_id IS NULL AND r.deleted_at IS NULL
		AND (u.password_hash <> '' OR u.opaque_record IS NOT NULL
			OR EXISTS (SELECT 1`+identityFrom+`WHERE i.effective_user_id = u.id AND i.deleted_at IS NULL AND p.deleted_at IS NULL))
		AND NOT EXISTS (SELECT 1 FROM user_factors f WHERE f.user_id = u.id)
		GROUP BY r.key`)
	if err != nil {
		return nil, fmt.Errorf("store: users without a second factor: %w", err)
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var key string
		var n int
		if err := rows.Scan(&key, &n); err != nil {
			return nil, fmt.Errorf("store: users without a second factor: %w", err)
		}
		out[key] = n
	}
	return out, rows.Err()
}

// Effective returns the capabilities a role grants: every one of all for
// owner, none for a disabled role, else the role's set minus the
// disabled capabilities. The second result lists the disabled
// capabilities it read, so that a caller granting more beside the set
// (the server's includes) grants none of them without reading them
// again: none for owner, whom they do not bind, nor for a disabled role.
// The third says whether the role is disabled.
func (s *Store) Effective(ctx context.Context, roleKey string, all []string) (caps, off []string, roleDisabled bool, err error) {
	r, ok, err := s.Role(ctx, roleKey)
	if err != nil {
		return nil, nil, false, err
	}
	if !ok {
		return nil, nil, false, fmt.Errorf("%w: %s", ErrNoRole, roleKey)
	}
	if r.Key == RoleOwner {
		return normalCaps(all), nil, false, nil
	}
	if r.Disabled {
		return []string{}, nil, true, nil
	}
	off, err = s.DisabledCapabilities(ctx)
	if err != nil {
		return nil, nil, false, err
	}
	disabled := map[string]bool{}
	for _, c := range off {
		disabled[c] = true
	}
	out := []string{}
	for _, c := range r.Capabilities {
		if !disabled[c] {
			out = append(out, c)
		}
	}
	return out, off, false, nil
}
