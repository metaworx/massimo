// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// Users (docs/store.md section 6): a login name, a display name, a
// password hash or none, one role, and for guests an end date. A
// removed user is a tombstone (deleted_at) that keeps its identifier and
// its name for the audit; a name is unique among the users that are not
// removed (migration 0024), so a user added under a removed one's name is
// a row of its own.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// Errors of the users.
var (
	ErrUserExists = errors.New("store: user exists")
	ErrNoUser     = errors.New("store: no such user")
	ErrBadName    = errors.New("store: bad user name")
	ErrLastOwner  = errors.New("store: the last enabled owner without an end date cannot be disabled, removed, demoted or given one")
	// ErrIntegrationUser is a key, a password or a provider's identity
	// asked for an integration's user, which acts through its
	// integration alone: the integration's own key is the one way in.
	ErrIntegrationUser = errors.New("store: an integration's user acts through its integration alone")
)

// regularUser is the condition of a regular user in the table users: one
// that is not removed and is not an integration's, a disabled one
// included. A server is open while it has none (AP LooseEnds, D1).
const regularUser = `deleted_at IS NULL AND integration_id IS NULL`

// integrationUser is regularUser's opposite among the users not
// removed: an integration's user.
const integrationUser = `deleted_at IS NULL AND integration_id IS NOT NULL`

// noWayIn reports ErrIntegrationUser where the user that where and arg
// name (for example "id = ?" and an id) is an integration's.
func noWayIn(ctx context.Context, q queryer, where string, arg any) error {
	var n int
	if err := q.QueryRowContext(ctx, `SELECT count(*) FROM users WHERE `+where+` AND `+integrationUser, arg).Scan(&n); err != nil {
		return fmt.Errorf("store: user: %w", err)
	}
	if n > 0 {
		return ErrIntegrationUser
	}
	return nil
}

// GoodName reports whether name, as NormalName gives it, is a login name.
func GoodName(name string) bool { return userName.MatchString(name) }

// NormalName is a login name as the store keeps it: trimmed, lower case.
func NormalName(name string) string { return strings.ToLower(strings.TrimSpace(name)) }

// User is one row of users.
type User struct {
	ID          int64
	UUID        string
	Name        string // the login name, lower case
	DisplayName string
	HasPassword bool
	// HasFactor says that the user has a second factor (factors.go).
	HasFactor bool
	RoleID    int64
	Role      string // the role's key
	Disabled  bool
	ExpiresAt time.Time // guests: disabled from then on; zero for none
	InvitedBy int64     // the user that created this one; 0 for none
	// IntegrationID is the integration whose user this is, 0 for none
	// (integrations.go).
	IntegrationID int64
	CreatedAt     time.Time
	UpdatedAt     time.Time
	LastLoginAt   time.Time
	// PasswordChangedAt is when the password was last set; zero for a user
	// without one, and for a password set before the store kept the date
	// (migration 0203).
	PasswordChangedAt time.Time
	AuthVersion       int // 1: the server hashes the password; 2: OPAQUE (opaque.go)
	Version           int64
	Origin            string
	// BoundByMaker says that the user was made while its maker's scope
	// was not nil (P4, migration 0405): its scope is bounded by the
	// maker's (Store.ScopeOf). Set by the store at creation.
	BoundByMaker bool
	// Scoped is the sticky flag of D56-A: the user has had a stay row, so
	// its own scope applies without one. Set by the first stay row,
	// cleared only by Store.ClearScoped.
	Scoped bool
	// GuestRole is the guest flag of the user's role (D42-A).
	GuestRole bool
}

// Expired reports whether the user's end date has passed at now.
func (u User) Expired(now time.Time) bool { return !u.ExpiresAt.IsZero() && !now.Before(u.ExpiresAt) }

const userColumns = `u.id, u.uuid, u.name, u.display_name, (u.password_hash <> '' OR u.opaque_record IS NOT NULL), u.role_id, r.key, u.disabled, u.expires_at, u.invited_by,
	coalesce(u.integration_id, 0), u.created_at, u.updated_at, u.last_login_at, u.auth_version, u.version, u.origin,
	EXISTS (SELECT 1 FROM user_factors f WHERE f.user_id = u.id), u.password_changed_at,
	u.bound_by_maker, u.scoped, r.guest`

const userFrom = ` FROM users u JOIN roles r ON r.id = u.role_id `

func scanUser(row scanner) (User, error) {
	var u User
	var expires, created, updated, last, changed sql.NullString
	var invited sql.NullInt64
	if err := row.Scan(&u.ID, &u.UUID, &u.Name, &u.DisplayName, &u.HasPassword, &u.RoleID, &u.Role, &u.Disabled, &expires, &invited,
		&u.IntegrationID, &created, &updated, &last, &u.AuthVersion, &u.Version, &u.Origin, &u.HasFactor, &changed,
		&u.BoundByMaker, &u.Scoped, &u.GuestRole); err != nil {
		return User{}, err
	}
	u.ExpiresAt, u.CreatedAt, u.UpdatedAt, u.LastLoginAt = parseTime(expires), parseTime(created), parseTime(updated), parseTime(last)
	u.PasswordChangedAt = parseTime(changed)
	u.InvitedBy = invited.Int64
	return u, nil
}

// nullTime is a time as the store writes it, NULL for the zero time.
func nullTime(t time.Time) any {
	if t.IsZero() {
		return nil
	}
	return formatTime(t)
}

// zeroTime is the zero time, for a token that never expires.
var zeroTime time.Time

// nullID is a row identifier, NULL for 0.
func nullID(id int64) any {
	if id <= 0 {
		return nil
	}
	return id
}

// Users returns every user that is not removed, by name.
func (s *Store) Users(ctx context.Context) ([]User, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+userColumns+userFrom+`WHERE u.deleted_at IS NULL ORDER BY u.name`)
	if err != nil {
		return nil, fmt.Errorf("store: users: %w", err)
	}
	defer rows.Close()
	var out []User
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, fmt.Errorf("store: users: %w", err)
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// User returns the user of a login name, and whether there is one.
func (s *Store) User(ctx context.Context, name string) (User, bool, error) {
	return s.user(ctx, s.db, name)
}

func (s *Store) user(ctx context.Context, q queryer, name string) (User, bool, error) {
	u, err := scanUser(q.QueryRowContext(ctx, `SELECT `+userColumns+userFrom+`WHERE u.name = ? AND u.deleted_at IS NULL`, NormalName(name)))
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, false, nil
	}
	if err != nil {
		return User{}, false, fmt.Errorf("store: user %s: %w", name, err)
	}
	return u, true, nil
}

// UserByID returns the user of a row identifier, removed or not.
func (s *Store) UserByID(ctx context.Context, id int64) (User, bool, error) {
	u, err := scanUser(s.db.QueryRowContext(ctx, `SELECT `+userColumns+userFrom+`WHERE u.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, false, nil
	}
	if err != nil {
		return User{}, false, fmt.Errorf("store: user %d: %w", id, err)
	}
	return u, true, nil
}

// UserIDByName returns the row identifier of a login name: the user's
// that is not removed, else the one removed last of that name.
func (s *Store) UserIDByName(ctx context.Context, name string) (int64, bool, error) {
	var id int64
	err := s.db.QueryRowContext(ctx, `SELECT id FROM users WHERE name = ? ORDER BY deleted_at IS NOT NULL, deleted_at DESC, id DESC LIMIT 1`, NormalName(name)).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("store: user %s: %w", name, err)
	}
	return id, true, nil
}

// countUsers counts the regular users (regularUser) through q, the
// store or a transaction.
func countUsers(ctx context.Context, q queryer) (int, error) {
	var n int
	if err := q.QueryRowContext(ctx, `SELECT count(*) FROM users WHERE `+regularUser).Scan(&n); err != nil {
		return 0, fmt.Errorf("store: users: %w", err)
	}
	return n, nil
}

// CountUsers counts the regular users, disabled ones included and an
// integration's not: with one, every request needs a token.
func (s *Store) CountUsers(ctx context.Context) (int, error) {
	return countUsers(ctx, s.db)
}

// CountIntegrationUsers counts the integrations' users that are not
// removed (integrationUser), which CountUsers leaves out.
func (s *Store) CountIntegrationUsers(ctx context.Context) (int, error) {
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM users WHERE `+integrationUser).Scan(&n); err != nil {
		return 0, fmt.Errorf("store: integration users: %w", err)
	}
	return n, nil
}

// roleID finds a role by key; ErrNoRole when there is none.
func (s *Store) roleID(ctx context.Context, q queryer, key string) (int64, error) {
	var id int64
	err := q.QueryRowContext(ctx, `SELECT id FROM roles WHERE key = ? AND deleted_at IS NULL`, key).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, fmt.Errorf("%w: %s", ErrNoRole, key)
	}
	if err != nil {
		return 0, fmt.Errorf("store: role %s: %w", key, err)
	}
	return id, nil
}

// credential is what a new user signs in with: a hash of version 1, a
// record of version 2 (opaque.go), or neither, for keys only.
type credential struct {
	hash   string
	record []byte
	ksf    string
}

// changedAt is the password_changed_at of a credential written at now:
// NULL for none, keys only.
func (c credential) changedAt(now string) any {
	if c.hash == "" && c.record == nil {
		return nil
	}
	return now
}

// authVersion is the auth_version of a credential.
func (c credential) authVersion() int {
	if c.record != nil {
		return 2
	}
	return 1
}

// newUser normalises a user to add: the name checked, the role viewer
// by default.
func (s *Store) newUser(u User) (User, error) {
	if err := s.writable(); err != nil {
		return User{}, err
	}
	u.Name = NormalName(u.Name)
	if !userName.MatchString(u.Name) {
		return User{}, fmt.Errorf("%w: %q", ErrBadName, u.Name)
	}
	if u.Role == "" {
		u.Role = RoleViewer
	}
	return u, nil
}

// AddUser adds a user with u's Name, DisplayName, Role (a key),
// Disabled and ExpiresAt, and the password (none when empty), created
// by the user by (0: nobody, the command line). A removed user's name is
// free, and a user added under it is a row of its own.
func (s *Store) AddUser(ctx context.Context, u User, password string, by int64) (User, error) {
	u, err := s.newUser(u)
	if err != nil {
		return User{}, err
	}
	hash := ""
	if password != "" {
		if err := s.addable(ctx, u); err != nil {
			return User{}, err
		}
		var err error
		if hash, err = s.hashPassword(ctx, password); err != nil {
			return User{}, err
		}
	}
	return s.addUser(ctx, u, credential{hash: hash}, by, false)
}

// AddFirstOwner adds the first owner, as AddUser does with the role
// owner and nobody as its creator, only while the server has no regular
// user (CountUsers): ErrHasUsers where it has one, also one that another
// request added since its caller looked, since the count is read again
// in the transaction that writes the user (AP FirstOwner, D15).
func (s *Store) AddFirstOwner(ctx context.Context, u User, password string) (User, error) {
	u.Role = RoleOwner
	u, err := s.newUser(u)
	if err != nil {
		return User{}, err
	}
	if err := s.noUsers(ctx, s.db); err != nil {
		return User{}, err // before the cost of a hash
	}
	hash := ""
	if password != "" {
		if err := s.addable(ctx, u); err != nil {
			return User{}, err
		}
		if hash, err = s.hashPassword(ctx, password); err != nil {
			return User{}, err
		}
	}
	return s.addUser(ctx, u, credential{hash: hash}, 0, true)
}

// AddFirstOpaqueOwner adds the first owner as AddFirstOwner does, with
// a password of version 2, as AddOpaqueUser takes it.
func (s *Store) AddFirstOpaqueOwner(ctx context.Context, u User, record []byte, ksf string) (User, error) {
	u.Role = RoleOwner
	u, err := s.newUser(u)
	if err != nil {
		return User{}, err
	}
	if err := s.checkRecord(record, ksf); err != nil {
		return User{}, err
	}
	return s.addUser(ctx, u, credential{record: record, ksf: ksf}, 0, true)
}

// AddFirstCommandOwner adds the first owner as AddFirstOwner does, with
// a password of version 2 registered here as AddUserOpaque does: for the
// phone's own server, whose first owner is made in the app, not over
// HTTP.
func (s *Store) AddFirstCommandOwner(ctx context.Context, u User, password string) (User, error) {
	u.Role = RoleOwner
	nu, err := s.newUser(u)
	if err != nil {
		return User{}, err
	}
	if err := s.noUsers(ctx, s.db); err != nil {
		return User{}, err // before the cost of the registration
	}
	nu, c, err := s.opaqueCredential(ctx, nu, password)
	if err != nil {
		return User{}, err
	}
	return s.addUser(ctx, nu, c, FromBox, true) // made on the box
}

// noUsers reports ErrHasUsers where a regular user exists
// (regularUser); an integration's users do not count.
func (s *Store) noUsers(ctx context.Context, q queryer) error {
	n, err := countUsers(ctx, q)
	if err != nil {
		return err
	}
	if n > 0 {
		return fmt.Errorf("%w: the first owner exists already", ErrHasUsers)
	}
	return nil
}

// addable answers what a user add would refuse, before the cost of a
// hash: an unknown role, a taken name. The transaction checks again for
// a race.
func (s *Store) addable(ctx context.Context, u User) error {
	if _, err := s.roleID(ctx, s.db, u.Role); err != nil {
		return err
	}
	return s.nameFree(ctx, s.db, u.Name)
}

// nameFree reports ErrUserExists where a user that is not removed has
// the name.
func (s *Store) nameFree(ctx context.Context, q queryer, name string) error {
	var n int
	if err := q.QueryRowContext(ctx, `SELECT count(*) FROM users WHERE name = ? AND deleted_at IS NULL`, name).Scan(&n); err != nil {
		return fmt.Errorf("store: user %s: %w", name, err)
	}
	if n > 0 {
		return fmt.Errorf("%w: %s", ErrUserExists, name)
	}
	return nil
}

// AddUserOpaque adds a user as AddUser does, with a password of version 2
// whose registration runs here, both halves (opaqueRecordFor): for the
// command line, which has the password and the store at hand.
func (s *Store) AddUserOpaque(ctx context.Context, u User, password string, by int64) (User, error) {
	u, c, err := s.opaqueCredential(ctx, u, password)
	if err != nil {
		return User{}, err
	}
	return s.addUser(ctx, u, c, by, false)
}

// opaqueCredential checks u as a user add does and registers its
// password of version 2 here, both halves (opaqueRecordFor): the user
// and the credential for addUser.
func (s *Store) opaqueCredential(ctx context.Context, u User, password string) (User, credential, error) {
	u, err := s.newUser(u)
	if err != nil {
		return User{}, credential{}, err
	}
	if err := s.addable(ctx, u); err != nil {
		return User{}, credential{}, err
	}
	record, err := s.opaqueRecordFor(ctx, u.Name, password)
	if err != nil {
		return User{}, credential{}, err
	}
	return u, credential{record: record, ksf: OpaqueKSF}, nil
}

// commandStep runs in AddCommandUser once the user is checked and its
// password registered, before the transaction that writes it; nil but
// in the tests, which add a user from another process there.
var commandStep func()

// AddCommandUser adds a user as the command line does: with a password
// of version 2 registered here where one is given (AddUserOpaque), else
// with keys only (AddUser). It reports whether the user is the store's
// first regular user (CountUsers), counted in the transaction that
// writes it, so that of a first owner another process makes at the same
// moment, while the registration runs, and this user one alone is first
// (AP AccessEnds, D12).
func (s *Store) AddCommandUser(ctx context.Context, u User, password string, by int64) (User, bool, error) {
	var c credential
	var err error
	if password != "" {
		u, c, err = s.opaqueCredential(ctx, u, password)
	} else {
		u, err = s.newUser(u)
	}
	if err != nil {
		return User{}, false, err
	}
	if commandStep != nil {
		commandStep()
	}
	return s.addCommandUser(ctx, u, c, by)
}

// addCommandUser writes a user of the command line's, with what then does
// in the same transaction, and reports whether it is the first regular one.
func (s *Store) addCommandUser(ctx context.Context, u User, c credential, by int64, then ...func(tx *sql.Tx, id int64) error) (User, bool, error) {
	first := false
	counted := func(tx *sql.Tx, _ int64) error {
		n, err := countUsers(ctx, tx)
		first = n == 1
		return err
	}
	created, err := s.addUser(ctx, u, c, by, false, append([]func(*sql.Tx, int64) error{counted}, then...)...)
	if err != nil {
		return User{}, false, err
	}
	return created, first, nil
}

// SetPasswordOpaque sets a user's password of version 2, registered here
// as AddUserOpaque does. Its sessions end only with EndSessions.
func (s *Store) SetPasswordOpaque(ctx context.Context, name, password string, by int64, end ...SessionsEnd) error {
	if err := s.writable(); err != nil {
		return err
	}
	var live int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM users WHERE name = ? AND deleted_at IS NULL`, NormalName(name)).Scan(&live); err != nil {
		return fmt.Errorf("store: user %s: %w", name, err)
	}
	if live == 0 {
		return fmt.Errorf("%w: %s", ErrNoUser, NormalName(name))
	}
	record, err := s.opaqueRecordFor(ctx, name, password)
	if err != nil {
		return err
	}
	return s.SetOpaqueRecord(ctx, name, record, OpaqueKSF, by, end...)
}

// AddOpaqueUser adds a user as AddUser does, with a password of
// version 2: the client's registration record and its key stretching
// (OpaqueRegistration, SetOpaqueRecord).
func (s *Store) AddOpaqueUser(ctx context.Context, u User, record []byte, ksf string, by int64) (User, error) {
	u, err := s.newUser(u)
	if err != nil {
		return User{}, err
	}
	if err := s.checkRecord(record, ksf); err != nil {
		return User{}, err
	}
	return s.addUser(ctx, u, credential{record: record, ksf: ksf}, by, false)
}

// addUser writes a user that newUser checked, with its credential, and
// removes the setting KeepOpenKey in the same transaction; first, only
// while the server has no regular user (AddFirstOwner). The transaction begins
// IMMEDIATE (the store's _txlock), so it holds the database's one write
// lock from its start: a second one waits for the first to commit, and
// its count then sees the first one's user. then, where given, runs in
// the same transaction with the new user's id, before it commits: what
// must not be left undone beside the user (the owner's key at a start,
// Bootstrap).
func (s *Store) addUser(ctx context.Context, u User, c credential, by int64, first bool, then ...func(tx *sql.Tx, id int64) error) (User, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return User{}, fmt.Errorf("store: add user %s: %w", u.Name, err)
	}
	defer tx.Rollback()
	if first {
		if err := s.noUsers(ctx, tx); err != nil {
			return User{}, err
		}
	}
	role, err := s.roleID(ctx, tx, u.Role)
	if err != nil {
		return User{}, err
	}
	if err := s.nameFree(ctx, tx, u.Name); err != nil {
		return User{}, err
	}
	// bound by its maker where the maker's scope is not nil (P4)
	bound, err := s.boundOnMake(ctx, tx, by)
	if err != nil {
		return User{}, fmt.Errorf("store: add user %s: %w", u.Name, err)
	}
	now := s.nowText()
	// read before the row is written: it is no way in of before
	sets := c.changedAt(now) != nil
	hadWayIn := false
	if sets {
		if hadWayIn, err = wayInOf(ctx, tx); err != nil {
			return User{}, fmt.Errorf("store: add user %s: %w", u.Name, err)
		}
	}
	res, err := tx.ExecContext(ctx, `INSERT INTO users (uuid, name, display_name, password_hash, opaque_record, opaque_ksf, auth_version, password_changed_at, role_id, disabled, expires_at, invited_by, bound_by_maker, created_at, updated_at, updated_by, origin)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		newUUID(), u.Name, u.DisplayName, c.hash, c.record, c.ksf, c.authVersion(), c.changedAt(now), role, u.Disabled, nullTime(u.ExpiresAt), nullID(by), bound, now, now, nullID(by), s.nodeID)
	if err != nil {
		return User{}, fmt.Errorf("store: add user %s: %w", u.Name, err)
	}
	id, _ := res.LastInsertId()
	if sets {
		if err := s.noteMailWait(ctx, tx, hadWayIn, by, "id = ?", id); err != nil {
			return User{}, fmt.Errorf("store: add user %s: %w", u.Name, err)
		}
	}
	for _, f := range then {
		if err := f(tx, id); err != nil {
			return User{}, err
		}
	}
	dropped, err := s.dropKeepOpen(ctx, tx)
	if err != nil {
		return User{}, err
	}
	if err := tx.Commit(); err != nil {
		return User{}, fmt.Errorf("store: add user %s: %w", u.Name, err)
	}
	s.keepOpenDropped(dropped, "user added", "user", u.Name)
	out, _, err := s.User(ctx, u.Name)
	return out, err
}

// ownerLeft reports whether a user counts as an owner that is left: an
// enabled owner without an end date, who can sign in for good. An
// integration's user is none, whatever its role: it signs in nowhere.
func ownerLeft(u User) bool {
	return u.Role == RoleOwner && !u.Disabled && u.ExpiresAt.IsZero() && u.IntegrationID == 0
}

// ownersLeft counts the owners left (ownerLeft) among the regular users
// (regularUser), other than the user id.
func (s *Store) ownersLeft(ctx context.Context, q queryer, id int64) (int, error) {
	var n int
	err := q.QueryRowContext(ctx, `SELECT count(*) FROM users u JOIN roles r ON r.id = u.role_id
		WHERE r.key = ? AND u.disabled = 0 AND u.expires_at IS NULL AND u.id <> ?
		AND u.id IN (SELECT id FROM users WHERE `+regularUser+`)`, RoleOwner, id).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("store: owners: %w", err)
	}
	return n, nil
}

// UpdateUser changes a user with change, in one transaction, and
// writes back DisplayName, Role, Disabled and ExpiresAt. A change that
// would leave no owner without an end date is ErrLastOwner.
func (s *Store) UpdateUser(ctx context.Context, name string, change func(*User) error, by int64, own ...*OwnCode) (User, error) {
	if err := s.writable(); err != nil {
		return User{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return User{}, fmt.Errorf("store: user %s: %w", name, err)
	}
	defer tx.Rollback()
	u, ok, err := s.user(ctx, tx, name)
	if err != nil {
		return User{}, err
	}
	if !ok {
		return User{}, fmt.Errorf("%w: %s", ErrNoUser, NormalName(name))
	}
	was := u
	if err := change(&u); err != nil {
		return User{}, err
	}
	role, err := s.roleID(ctx, tx, u.Role)
	if err != nil {
		return User{}, err
	}
	if ownerLeft(was) && !ownerLeft(u) {
		if n, err := s.ownersLeft(ctx, tx, u.ID); err != nil {
			return User{}, err
		} else if n == 0 {
			return User{}, ErrLastOwner
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE users SET display_name = ?, role_id = ?, disabled = ?, expires_at = ?, updated_at = ?, updated_by = ?, origin = ?, version = version + 1 WHERE id = ?`,
		u.DisplayName, role, u.Disabled, nullTime(u.ExpiresAt), s.nowText(), nullID(by), s.nodeID, u.ID); err != nil {
		return User{}, fmt.Errorf("store: user %s: %w", u.Name, err)
	}
	// a role that gives the mail settings, given to an account that has not
	// had them: its password, whoever knows it, waits
	if by != FromBox && changesMail(u.Role) && !changesMail(was.Role) {
		had, err := wayInOf(ctx, tx)
		if err == nil && had {
			_, err = tx.ExecContext(ctx, `UPDATE users SET password_mail_from = max(coalesce(password_mail_from, ''), ?) WHERE id = ?`, s.mailWaitEnd(), u.ID)
		}
		if err != nil {
			return User{}, fmt.Errorf("store: user %s: %w", u.Name, err)
		}
	}
	if err := s.giveOwnCode(ctx, tx, own); err != nil {
		return User{}, err
	}
	if u.Disabled && !was.Disabled {
		if err := s.cancelUserMail(ctx, tx, u.ID); err != nil {
			return User{}, fmt.Errorf("store: user %s: %w", u.Name, err)
		}
		if err := s.dropMailLinks(ctx, tx, u.ID); err != nil {
			return User{}, fmt.Errorf("store: user %s: %w", u.Name, err)
		}
	}
	// an end written or taken away past its date: what was mailed before
	// stays void, though the date is cleared again
	ended := !u.ExpiresAt.Equal(was.ExpiresAt) && (u.Expired(s.now()) || was.Expired(s.now()))
	if u.Role != was.Role || ended {
		if err := s.dropResetLinks(ctx, tx, u.ID); err != nil {
			return User{}, fmt.Errorf("store: user %s: %w", u.Name, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return User{}, fmt.Errorf("store: user %s: %w", u.Name, err)
	}
	out, _, err := s.User(ctx, u.Name)
	return out, err
}

// SetPassword sets a user's password of version 1, or removes it when
// empty, a record of version 2 with it. The date it was set
// (password_changed_at) is now, or none where removed. A password set takes
// away a one-time code that stood in its place (passwordSet). Its sessions
// end only with EndSessions, which whoever sets another's password gives.
// An integration's user gets
// none (ErrIntegrationUser); one it holds may be removed.
func (s *Store) SetPassword(ctx context.Context, name, password string, by int64, end ...SessionsEnd) error {
	_, err := s.SetPasswordIf(ctx, name, password, nil, by, end...)
	return err
}

// SetPasswordIf is SetPassword that, with expect, writes only while the
// user's password is the one of that state (ErrPasswordChanged): one's
// own change, checked against the password it had. The hash is made
// before the comparison, which is one with the write. It returns the
// state of the password it wrote, read in the write's transaction.
func (s *Store) SetPasswordIf(ctx context.Context, name, password string, expect *PasswordState, by int64, end ...SessionsEnd) (PasswordState, error) {
	var none PasswordState
	if err := s.writable(); err != nil {
		return none, err
	}
	hash := ""
	if password != "" {
		if err := noWayIn(ctx, s.db, "name = ?", NormalName(name)); err != nil {
			return none, err
		}
		// No hash for a user that is not there.
		var live int
		if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM users WHERE name = ? AND deleted_at IS NULL`, NormalName(name)).Scan(&live); err != nil {
			return none, fmt.Errorf("store: user %s: %w", name, err)
		}
		if live == 0 {
			return none, fmt.Errorf("%w: %s", ErrNoUser, NormalName(name))
		}
		var err error
		if hash, err = s.hashPassword(ctx, password); err != nil {
			return none, err
		}
	}
	now := s.nowText()
	return s.setCredential(ctx, name, expect, password != "", true, by, end,
		`UPDATE users SET password_hash = ?, opaque_record = NULL, opaque_ksf = '', auth_version = 1, password_changed_at = ?, updated_at = ?, updated_by = ?, origin = ?, version = version + 1 WHERE name = ? AND deleted_at IS NULL`,
		hash, credential{hash: hash}.changedAt(now), now, nullID(by), s.nodeID, NormalName(name))
}

// PasswordState is a user's password as the store holds it: the three
// columns of its row, to compare and for nothing else. A sign-in started and
// a proof of the password remember it and are refused once it is another
// (PasswordStands), whichever process stored the new one. It holds what the
// row holds, hashes and the record of version 2, so it stays in memory: it is
// never logged, printed or serialized. The zero value is the state of no
// user's password, and of no user without one either (NoPassword).
type PasswordState struct {
	// set says that the state was read from a row, or is NoPassword.
	set               bool
	hash, record, ksf string
}

// String says nothing of the columns, for a state that is printed.
func (PasswordState) String() string { return "PasswordState" }

// passwordState is the state of the columns of a user's row that hold its
// password.
func passwordState(hash string, record []byte, ksf string) PasswordState {
	return PasswordState{set: true, hash: hash, record: string(record), ksf: ksf}
}

// NoPassword is the state of a user that has no password.
var NoPassword = passwordState("", nil, "")

// ErrPasswordChanged is a write refused because the user's password is no
// longer the one it expects: SetPasswordIf, SetOpaqueRecordIf and
// AddPasswordSession.
var ErrPasswordChanged = errors.New("store: the password has changed")

// CurrentPasswordState is the state of the password of the user id as it
// is now; false for a user that is removed.
func (s *Store) CurrentPasswordState(ctx context.Context, id int64) (PasswordState, bool, error) {
	return readPasswordState(ctx, s.db, "id = ?", id)
}

// PasswordStands reports whether the password of the user id is still the
// one of state: false after a new one or its removal, and for a user that
// is removed. What is written on the strength of the answer is written by
// a method that asks again in its own transaction (ErrPasswordChanged).
func (s *Store) PasswordStands(ctx context.Context, id int64, state PasswordState) (bool, error) {
	return passwordStands(ctx, s.db, "id = ?", id, state)
}

// passwordStands is PasswordStands of the user that where finds, read
// through q.
func passwordStands(ctx context.Context, q queryer, where string, arg any, state PasswordState) (bool, error) {
	now, ok, err := readPasswordState(ctx, q, where, arg)
	return ok && now == state, err
}

// readPasswordState reads through q the state of the password of the user
// that where finds; false for none.
func readPasswordState(ctx context.Context, q queryer, where string, arg any) (PasswordState, bool, error) {
	var hash, ksf string
	var record []byte
	err := q.QueryRowContext(ctx, `SELECT password_hash, opaque_record, opaque_ksf FROM users WHERE `+where+` AND deleted_at IS NULL`, arg).Scan(&hash, &record, &ksf)
	if errors.Is(err, sql.ErrNoRows) {
		return PasswordState{}, false, nil
	}
	if err != nil {
		return PasswordState{}, false, fmt.Errorf("store: password of %v: %w", arg, err)
	}
	return passwordState(hash, record, ksf), true, nil
}

// Pruned says what SetKeyOnly took besides the password: the second factor
// with its recovery codes, and a pending one-time code.
type Pruned struct {
	Factor bool
	Code   bool
}

// SetKeyOnly makes the user one with keys only (AP Dropdowns v1.6, Block 17):
// the password is removed, as SetPassword removes it with an empty one, and
// the second factor with its recovery codes, whatever asks it at a provider's
// sign-in (provider_2fa) and a pending one-time code, the sessions end, and
// all of it in one transaction, so that a failure of any step leaves the user
// as it was; API keys stay, as GivePasswordCode's do. It reports what was
// taken beside the password. ErrNoUser for no user. check, where not nil, is
// asked of the user as the transaction reads it, as UpdateUser's change is,
// before anything is written: the caller's rule, judged again on the row
// written, since a role changed after the caller looked would leave it a
// user the caller may not remove; its error ends the call with nothing taken.
// check runs inside the transaction, which holds the store's one connection:
// it must read nothing from the store, a read would wait for it for ever.
// It does not look at who the user is otherwise: an integration's user has
// no factor and no code to take, and the caller, the server's PUT of a user,
// lets another's removal through only to a holder of users.
func (s *Store) SetKeyOnly(ctx context.Context, name string, by int64, check func(User) error) (Pruned, error) {
	if err := s.writable(); err != nil {
		return Pruned{}, err
	}
	failed := func(err error) (Pruned, error) { return Pruned{}, fmt.Errorf("store: user %s: %w", name, err) }
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return failed(err)
	}
	defer tx.Rollback()
	u, ok, err := s.user(ctx, tx, name)
	if err != nil {
		return Pruned{}, err
	}
	if !ok {
		return Pruned{}, fmt.Errorf("%w: %s", ErrNoUser, NormalName(name))
	}
	if check != nil {
		if err := check(u); err != nil {
			return Pruned{}, err
		}
	}
	id := u.ID
	if err := passwordRemoved(ctx, tx, "id = ?", id); err != nil {
		return failed(err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE users SET password_hash = '', opaque_record = NULL, opaque_ksf = '', auth_version = 1, password_changed_at = NULL, provider_2fa = 0, updated_at = ?, updated_by = ?, origin = ?, version = version + 1 WHERE id = ?`,
		s.nowText(), nullID(by), s.nodeID, id); err != nil {
		return failed(err)
	}
	var took Pruned
	if took.Factor, err = dropFactor(ctx, tx, id); err != nil {
		return failed(err)
	}
	res, err := tx.ExecContext(ctx, `DELETE FROM setup_codes WHERE user_id = ?`, id)
	if err != nil {
		return failed(err)
	}
	n, _ := res.RowsAffected()
	took.Code = n > 0
	if err := s.revokeSessions(ctx, tx, id); err != nil {
		return Pruned{}, err
	}
	if err := endHandovers(ctx, tx, id); err != nil {
		return failed(err)
	}
	if err := s.passwordReplaced(ctx, tx, id); err != nil {
		return failed(err)
	}
	if err := tx.Commit(); err != nil {
		return failed(err)
	}
	return took, nil
}

// userReadWait is how long CheckPassword's read of the user may wait,
// for the store's one connection (a backup, a burst of writes, the event
// writer) or for the file, inside its hold of the gate. Past it the read
// ends, the hold is given back and the caller has ErrBusy: a stalled
// database would otherwise keep every hold, and with the holds every
// sign-in, for as long as the busy timeout, five seconds. The hold comes
// first, so that a caller the gate refuses costs no SQL and the row is read
// after the wait for its turn, not before it. The rehash's write has no
// such deadline: it is rare, one write for each user and each change of
// the parameters. A read that ends this way is logged, rate-limited
// (readStallLog), since the 503 it answers leaves no trace of its own.
const userReadWait = 500 * time.Millisecond

// CheckPassword verifies a user's password; ErrBadPassword when it is
// wrong or the user has none. The check costs the same time either way,
// in a slot of the store's gate (ErrBusy when there is none, or when the
// read of the user waited longer than userReadWait, the store's readWait).
// A match against a stale hash rehashes the password (rehash).
func (s *Store) CheckPassword(ctx context.Context, name, password string) error {
	_, err := s.CheckPasswordState(ctx, name, password)
	return err
}

// CheckPasswordState is CheckPassword that also returns the state the
// password matched, a rehash of this check included.
func (s *Store) CheckPasswordState(ctx context.Context, name, password string) (PasswordState, error) {
	var none PasswordState
	leave, err := s.hashes.enter(ctx)
	if err != nil {
		return none, err
	}
	defer leave()
	var id int64
	var hash, ksf string
	var record []byte
	readCtx, endRead := context.WithTimeout(ctx, s.readWait)
	err = s.db.QueryRowContext(readCtx, `SELECT id, password_hash, opaque_record, opaque_ksf FROM users WHERE name = ? AND deleted_at IS NULL`, NormalName(name)).Scan(&id, &hash, &record, &ksf)
	endRead()
	if errors.Is(err, context.DeadlineExceeded) && ctx.Err() == nil {
		// The read's own deadline ended it. Where the caller's context ended
		// first, the error stays the one that context gives.
		s.stall.note(s.readWait)
		return none, ErrBusy
	}
	if errors.Is(err, sql.ErrNoRows) || err == nil && hash == "" {
		DummyVerify(password)
		return none, ErrBadPassword
	}
	if err != nil {
		return none, fmt.Errorf("store: user %s: %w", name, err)
	}
	if !VerifyPassword(hash, password) {
		return none, ErrBadPassword
	}
	return passwordState(s.rehash(ctx, id, hash, password), record, ksf), nil
}

// rehash replaces a stale hash, whose password has just matched, by one
// of the current parameters, in the caller's slot, where its write has no
// deadline: it is rare, one for each user and each change of the
// parameters. Only the hash is written, as the last login is: the password
// is the same, so the row keeps its version and update time. A hash
// changed meanwhile is left alone, and so is the hash of a read-only
// store; a failure is logged, since the old hash still verifies. It returns
// the hash the row holds for this password: the new one, another sign-in's
// rehash of it, or old.
func (s *Store) rehash(ctx context.Context, id int64, old, password string) string {
	if !stale(old) || s.writable() != nil {
		return old
	}
	fresh, err := HashPassword(password)
	var res sql.Result
	if err == nil {
		res, err = s.db.ExecContext(context.WithoutCancel(ctx), `UPDATE users SET password_hash = ? WHERE id = ? AND password_hash = ?`, fresh, id, old)
	}
	if err != nil {
		s.log.Warn("store: password not rehashed", "user", id, "error", err)
		return old
	}
	if n, _ := res.RowsAffected(); n == 1 {
		s.log.Info("store: password rehashed with the current parameters", "user", id)
		return fresh
	}
	var now string
	if err := s.db.QueryRowContext(ctx, `SELECT password_hash FROM users WHERE id = ?`, id).Scan(&now); err != nil || !VerifyPassword(now, password) {
		return old
	}
	return now
}

// NoteLogin records a login at now.
func (s *Store) NoteLogin(ctx context.Context, id int64) error {
	if err := s.writable(); err != nil {
		return err
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE users SET last_login_at = ? WHERE id = ?`, s.nowText(), id); err != nil {
		return fmt.Errorf("store: user %d: %w", id, err)
	}
	return nil
}

// NoteLanguage records lang as the language a user's sign-in asked for.
// Like the last login it is no change of the user: the row keeps its
// version and update time.
func (s *Store) NoteLanguage(ctx context.Context, id int64, lang string) error {
	if err := s.writable(); err != nil {
		return err
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE users SET lang_seen = ? WHERE id = ? AND lang_seen <> ?`, lang, id, lang); err != nil {
		return fmt.Errorf("store: language of user %d: %w", id, err)
	}
	return nil
}

// ClaimFactorAsk records that the user id asks at now for a reset of its
// second factor, and answers false, writing nothing, where it asked less
// than window before now (AP Mail v1.0, Block 8). A time after now, of a
// clock once wrong, holds nothing back. The row's version stays.
func (s *Store) ClaimFactorAsk(ctx context.Context, id int64, now time.Time, window time.Duration) (bool, error) {
	if err := s.writable(); err != nil {
		return false, err
	}
	res, err := s.db.ExecContext(ctx, `UPDATE users SET factor_asked_at = ? WHERE id = ? AND deleted_at IS NULL
		AND (factor_asked_at IS NULL OR factor_asked_at <= ? OR factor_asked_at > ?)`, formatTime(now), id, formatTime(now.Add(-window)), formatTime(now))
	if err != nil {
		return false, fmt.Errorf("store: ask of user %d: %w", id, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("store: ask of user %d: %w", id, err)
	}
	return n == 1, nil
}

// SeenLanguage is the language NoteLanguage recorded of a user; "" for none.
func (s *Store) SeenLanguage(ctx context.Context, id int64) (string, error) {
	var lang string
	err := s.db.QueryRowContext(ctx, `SELECT lang_seen FROM users WHERE id = ?`, id).Scan(&lang)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("store: language of user %d: %w", id, err)
	}
	return lang, nil
}

// DeleteUser removes a user: a tombstone that keeps its name, with every
// token of the user revoked, and the keys they made, and theirs, of any
// user (revokeHeirs, AP KeyLife, D5-A), its second factor and recovery
// codes deleted, every preference and every
// identity a tombstone too, those that act as the user and an
// integration's user's own, linked or not, so that its integration's
// next call makes it anew, unlinked. Its push subscriptions go, and so
// do those made through those identities, for the Massimo user one was
// linked to (AP IntegrationLeftovers, Block 1). The name is free again,
// and a user added under it later is a row of its own, with none of the
// removed one's history. The last owner without an end date is
// ErrLastOwner.
func (s *Store) DeleteUser(ctx context.Context, name string, by int64) error {
	if err := s.writable(); err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: user %s: %w", name, err)
	}
	defer tx.Rollback()
	u, ok, err := s.user(ctx, tx, name)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("%w: %s", ErrNoUser, NormalName(name))
	}
	if ownerLeft(u) {
		if n, err := s.ownersLeft(ctx, tx, u.ID); err != nil {
			return err
		} else if n == 0 {
			return ErrLastOwner
		}
	}
	now := s.nowText()
	// a maker removed leaves the users it bounds its last scope (Q1)
	if err := s.keepBounds(ctx, tx, u.ID, func() error {
		_, err := tx.ExecContext(ctx, `UPDATE users SET deleted_at = ?, updated_at = ?, updated_by = ?, origin = ?, version = version + 1,
			email = '', email_verified_at = NULL, email_pending = '', email_old = '', email_old_until = NULL, email_old_identity = NULL,
			email_removed = 0, email_changed_at = NULL, email_identity = NULL, email_release_due = 0 WHERE id = ?`, now, now, nullID(by), s.nodeID, u.ID)
		return err
	}); err != nil {
		return fmt.Errorf("store: user %s: %w", u.Name, err)
	}
	// The keys its tokens made, and theirs, of any user (AP KeyLife, D5-A):
	// its tokens are revoked, so their heirs go with them.
	heirs, err := s.revokeHeirs(ctx, tx, `SELECT id FROM tokens WHERE user_id = ? AND deleted_at IS NULL`, []any{u.ID}, now)
	if err != nil {
		return fmt.Errorf("store: user %s: %w", u.Name, err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE tokens SET deleted_at = ?, origin = ?, version = version + 1 WHERE user_id = ? AND deleted_at IS NULL`, now, s.nodeID, u.ID); err != nil {
		return fmt.Errorf("store: user %s: %w", u.Name, err)
	}
	if _, err := dropFactor(ctx, tx, u.ID); err != nil {
		return fmt.Errorf("store: user %s: %w", u.Name, err)
	}
	if err := s.cancelUserMail(ctx, tx, u.ID); err != nil {
		return fmt.Errorf("store: user %s: %w", u.Name, err)
	}
	if err := s.forgetRecipients(ctx, tx, u.ID); err != nil {
		return fmt.Errorf("store: user %s: %w", u.Name, err)
	}
	if err := s.dropMailLinks(ctx, tx, u.ID); err != nil {
		return fmt.Errorf("store: user %s: %w", u.Name, err)
	}
	// The user's row stays, so nothing cascades.
	if _, err := tx.ExecContext(ctx, `DELETE FROM setup_codes WHERE user_id = ?`, u.ID); err != nil {
		return fmt.Errorf("store: user %s: %w", u.Name, err)
	}
	if err := s.removePreferences(ctx, tx, u.ID, now); err != nil {
		return fmt.Errorf("store: user %s: %w", u.Name, err)
	}
	if err := removePushSubscriptions(ctx, tx, u.ID, 0); err != nil {
		return fmt.Errorf("store: user %s: %w", u.Name, err)
	}
	// Its identities: no sign-in finds it any more, and no call through
	// an integration acts as it, nor as the Massimo user that an
	// integration's user it was is linked to (AP AccessEnds, D54-A); the
	// push subscriptions made through them go with the link (AP
	// IntegrationLeftovers, Block 1).
	const identities = `SELECT id FROM user_identities WHERE (effective_user_id = ? OR real_user_id = ?) AND deleted_at IS NULL`
	if err := removeLinkPush(ctx, tx, `p.identity_id IN (`+identities+`)`, u.ID, u.ID); err != nil {
		return fmt.Errorf("store: user %s: %w", u.Name, err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE user_identities SET deleted_at = ?, updated_at = ?, origin = ?, version = version + 1
		WHERE id IN (`+identities+`)`, now, now, s.nodeID, u.ID, u.ID); err != nil {
		return fmt.Errorf("store: user %s: %w", u.Name, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("store: user %s: %w", u.Name, err)
	}
	if len(heirs) > 0 {
		s.log.Info("keys made by a removed user's keys revoked", "user", u.ID, "heirs", heirs)
	}
	return nil
}

// RenameUser gives a user the login name to, with the password password
// under it, or none when empty; the date the password was set
// (password_changed_at) is now, or none, since the password is typed again
// and the store cannot know that it is the old one. The password goes with
// the name: a
// record of version 2 holds the name it was registered under (the
// credential identifier, credentialID), so it is registered here again,
// both halves, as AddUserOpaque does. Sessions end only with EndSessions,
// in the rename's transaction, as with SetPassword; keys, preferences and push subscriptions
// stay with the row. A name taken by a user that is not removed is
// ErrUserExists.
func (s *Store) RenameUser(ctx context.Context, from, to, password string, by int64, end ...SessionsEnd) (User, error) {
	if err := s.writable(); err != nil {
		return User{}, err
	}
	to = NormalName(to)
	if !userName.MatchString(to) {
		return User{}, fmt.Errorf("%w: %q", ErrBadName, to)
	}
	if _, ok, err := s.User(ctx, from); err != nil {
		return User{}, err
	} else if !ok {
		return User{}, fmt.Errorf("%w: %s", ErrNoUser, NormalName(from))
	}
	if err := s.nameFree(ctx, s.db, to); err != nil {
		return User{}, err
	}
	c := credential{}
	if password != "" {
		record, err := s.opaqueRecordFor(ctx, to, password)
		if err != nil {
			return User{}, err
		}
		c = credential{record: record, ksf: OpaqueKSF}
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return User{}, fmt.Errorf("store: rename user %s: %w", from, err)
	}
	defer tx.Rollback()
	u, ok, err := s.user(ctx, tx, from)
	if err != nil {
		return User{}, err
	}
	if !ok {
		return User{}, fmt.Errorf("%w: %s", ErrNoUser, NormalName(from))
	}
	if err := s.nameFree(ctx, tx, to); err != nil {
		return User{}, err
	}
	now := s.nowText()
	if c.changedAt(now) != nil {
		had, err := wayInOf(ctx, tx)
		if err == nil {
			err = s.noteMailWait(ctx, tx, had, by, "id = ?", u.ID)
		}
		if err != nil {
			return User{}, fmt.Errorf("store: rename user %s: %w", u.Name, err)
		}
	}
	if password == "" {
		if err := passwordRemoved(ctx, tx, "id = ?", u.ID); err != nil {
			return User{}, fmt.Errorf("store: rename user %s: %w", u.Name, err)
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE users SET name = ?, password_hash = '', opaque_record = ?, opaque_ksf = ?, auth_version = ?, password_changed_at = ?, updated_at = ?, updated_by = ?, origin = ?, version = version + 1 WHERE id = ?`,
		to, c.record, c.ksf, c.authVersion(), c.changedAt(now), now, nullID(by), s.nodeID, u.ID); err != nil {
		return User{}, fmt.Errorf("store: rename user %s: %w", u.Name, err)
	}
	if err := endHandovers(ctx, tx, u.ID); err != nil {
		return User{}, fmt.Errorf("store: rename user %s: %w", u.Name, err)
	}
	if err := s.passwordReplaced(ctx, tx, u.ID); err != nil {
		return User{}, fmt.Errorf("store: rename user %s: %w", u.Name, err)
	}
	if slices.Contains(end, EndSessions) {
		if err := s.revokeSessions(ctx, tx, u.ID); err != nil {
			return User{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return User{}, fmt.Errorf("store: rename user %s: %w", u.Name, err)
	}
	out, _, err := s.User(ctx, to)
	return out, err
}

// LiveUser returns the user of a row identifier; false for one that is
// removed.
func (s *Store) LiveUser(ctx context.Context, id int64) (User, bool, error) {
	u, err := scanUser(s.db.QueryRowContext(ctx, `SELECT `+userColumns+userFrom+`WHERE u.id = ? AND u.deleted_at IS NULL`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, false, nil
	}
	if err != nil {
		return User{}, false, fmt.Errorf("store: user %d: %w", id, err)
	}
	return u, true, nil
}
