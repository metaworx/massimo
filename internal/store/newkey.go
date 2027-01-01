// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// A new key file in the place of a stolen one (AP ServerTrust v1.2,
// Block 12, D21-D, D23-A; docs/store.md, "A new key"): massimo store
// new-key, with the server stopped. The store is held alone
// (OpenAlone), and the order is what makes a stop half-way harmless:
//
//  1. the new key is written beside the old one as identity.key.new;
//  2. one transaction seals every sealed secret again under it, removes
//     every password record, ends every session and one-time code,
//     records the old keys as replaced (FormerNewKey) and the new ones
//     as the box's, and raises the warning that there is a new file to
//     keep;
//  3. the files move: the statement that leads the apps from the old CA
//     key to the new one is signed, the old key file is kept as
//     identity.key.retired, opaque.key takes the new bytes and node.key
//     is retired where they lie beside, and identity.key.new becomes
//     identity.key.
//
// identity.key.new marks a command that did not finish, and a writable
// open settles it before it reads the key files (settleNewKey): where
// the record names the new key, step 3 is done again, each part of it
// having no effect twice; where it names the old one, the new file is
// removed and the box is as it was.
//
// A process of root's makes no new key on a store that another user owns,
// and settles none (CheckNewKeyUser).
//
// What is keyed from the key file, and what a new one does with it:
//
//   - the OPAQUE keys are the file's bytes: every password record of
//     version 2 is useless, and every record is removed, those of version
//     1 too, whose passwords a thief with a copy of the store can guess;
//   - the sealing key derives from it: every sealed secret is sealed
//     again (the providers' client secrets, the backup targets' secrets,
//     the second factors and their recovery keys, the one-time codes'
//     keys), but for the push key;
//   - the CA key and the signing key derive from it: both are new, and
//     the server's next certificates are the new CA's;
//   - the key of a signed answer is made in memory and certified by the
//     CA key: it follows the CA's;
//   - sessions and API keys are 32 random bytes whose hashes alone are
//     kept, a phone's key proof is checked with the phone's own public
//     key, revoke codes derive from the token: none depends on the file.
//     Sessions end all the same; API keys stay;
//   - the push key is random, not derived, but kept sealed, so that its
//     secrecy rests on the file: whoever had it and a copy of the store
//     has the push key. It is retired, with every subscription made for it
//     (push_retired.go, D48-A);
//   - the recovery codes are kept under the factors' own keys, which are
//     sealed: they stay.

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"

	"go.metaworx.ch/massimo/internal/certs"
	"go.metaworx.ch/massimo/internal/safefile"
)

// The files of a new key: the one written beside the old, and the
// endings of what is kept of the old one.
const (
	newKeyFileName = IdentityKeyFileName + ".new"
	// maxRetired bounds the retired files of one name.
	maxRetired = 100
)

// NewKeyReport says what a new key changes, or has changed.
type NewKeyReport struct {
	// Before and After are the fingerprints of the box's keys; After is
	// zero in a plan.
	Before, After KeyFingerprints
	// Passwords are the names of the users who lose their password, the
	// removed users aside.
	Passwords []string
	// Sessions are the sessions that end, Codes the one-time codes that
	// stop working.
	Sessions, Codes int
	// Subscriptions are the push subscriptions, which all go with the
	// push key they were made for.
	Subscriptions int
	// Secrets are the sealed values sealed again, Lost those that did not
	// open before and are left as they are.
	Secrets, Lost int
	// APIKeys are the API keys and Factors the second factors, which both
	// stay.
	APIKeys, Factors int
	// Retired is the file the old key is kept in; "" in a plan.
	Retired string
}

// ErrNewKeyUser is a new key asked for, or one that stopped half-way, in
// a process of root's on a store that is another user's.
var ErrNewKeyUser = errors.New("store: a new key is made as the user that owns the store, not as root")

// CheckNewKeyUser is ErrNewKeyUser where a process of the user euid must
// not make a new key for the store in dir: root's, on a data directory, a
// store's file or a tls/ that another user owns or may write to. That
// user can put links there, which root's writes and changes of owner
// would follow out of the directory, and can swap them while root works,
// so that no check of a path holds.
func CheckNewKeyUser(dir string, euid int) error {
	if euid != 0 {
		return nil
	}
	if p, ok := notRoots(dir); ok {
		return fmt.Errorf("%w: %s is not root's alone; run it as the user the server runs as (sudo -u <that user> massimo …)", ErrNewKeyUser, p)
	}
	return nil
}

// ErrNewKeyFinished is returned by NewKey where the open before it
// finished an earlier new key that had stopped: the box has its new key,
// and a further one is asked for again.
var ErrNewKeyFinished = errors.New("store: an earlier new key was finished at this open")

// NewKeyWasFinished reports whether this open finished a new key that had
// stopped half-way.
func (s *Store) NewKeyWasFinished() bool { return s.newKeyFinished }

// newKeyCounts reads what a new key changes, in q.
func newKeyCounts(ctx context.Context, q interface {
	queryer
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}, now string) (NewKeyReport, error) {
	var r NewKeyReport
	failed := func(err error) (NewKeyReport, error) { return r, fmt.Errorf("store: new key: %w", err) }
	rows, err := q.QueryContext(ctx, `SELECT name FROM users WHERE (password_hash <> '' OR opaque_record IS NOT NULL) AND deleted_at IS NULL ORDER BY name`)
	if err != nil {
		return failed(err)
	}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			rows.Close()
			return failed(err)
		}
		r.Passwords = append(r.Passwords, name)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return failed(err)
	}
	for _, c := range []struct {
		into  *int
		query string
		args  []any
	}{
		{&r.Sessions, `SELECT count(*) FROM tokens WHERE kind = ? AND deleted_at IS NULL AND (expires_at IS NULL OR expires_at > ?)`, []any{TokenSession, now}},
		{&r.Codes, `SELECT count(*) FROM setup_codes WHERE expires_at > ?`, []any{now}},
		{&r.APIKeys, `SELECT count(*) FROM tokens WHERE kind = ? AND deleted_at IS NULL`, []any{TokenAPI}},
		{&r.Factors, `SELECT count(*) FROM user_factors`, nil},
		{&r.Subscriptions, `SELECT count(*) FROM push_subscriptions`, nil},
	} {
		if err := q.QueryRowContext(ctx, c.query, c.args...).Scan(c.into); err != nil {
			return failed(err)
		}
	}
	for _, sc := range sealedColumns {
		where := "1"
		if sc.where != "" {
			where = sc.where
		}
		if sc.table == "settings" {
			// the push key goes, it is not sealed again
			where += ` AND key != '` + VAPIDKey + `'`
		}
		rows, err := q.QueryContext(ctx, `SELECT `+sc.column+` FROM `+sc.table+` WHERE `+where+` AND `+sc.column+` != ''`)
		if err != nil {
			return failed(err)
		}
		for rows.Next() {
			var v string
			if err := rows.Scan(&v); err != nil {
				rows.Close()
				return failed(err)
			}
			if sealedWith(sc, v) {
				r.Secrets++
			}
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return failed(err)
		}
	}
	return r, nil
}

// NewKeyPlan says what NewKey would change, and changes nothing.
func (s *Store) NewKeyPlan(ctx context.Context) (NewKeyReport, error) {
	if s.keys == nil {
		return NewKeyReport{}, errors.New("store: new key: the store holds no keys")
	}
	r, err := newKeyCounts(ctx, s.db, s.nowText())
	if err != nil {
		return r, err
	}
	r.Before, err = s.keys.Fingerprints()
	return r, err
}

// NewKey gives the box a new key file in the place of the one it has, as
// the file's comment says, and reports what it changed. The store must
// be held alone (OpenAlone): a server that runs would go on with the old
// key. The certificates are the caller's, or the next start's, to make
// again. An error after the store's commit leaves the rest to the next
// writable open; before it the box is as it was.
func (s *Store) NewKey(ctx context.Context) (NewKeyReport, error) {
	var none NewKeyReport
	if err := s.writable(); err != nil {
		return none, err
	}
	if err := CheckNewKeyUser(s.dir, s.euid()); err != nil {
		return none, err
	}
	switch {
	case !s.exclusive:
		return none, errors.New("store: new key: the store must be held alone")
	case s.newKeyFinished:
		return none, ErrNewKeyFinished
	case s.keys == nil:
		return none, errors.New("store: new key: the store holds no keys")
	}
	old := s.keys
	identity, _, err := s.readKeyFiles()
	if err != nil {
		return none, err
	}
	if !bytes.Equal(identity, old.Raw) {
		return none, fmt.Errorf("store: new key: %s is not the key the store was opened with", IdentityKeyPath(s.dir))
	}
	fresh := NewIdentityKey()
	next, err := DeriveKeys(fresh)
	if err != nil {
		return none, err
	}
	made, err := s.createKeyFile(newKeyFileName, EncodeIdentityKey(fresh))
	if err != nil {
		return none, err
	}
	if !made {
		return none, fmt.Errorf("store: new key: %s is there already", filepath.Join(s.dir, newKeyFileName))
	}
	if err := s.newKeyStep("staged"); err != nil {
		return none, err
	}
	rep, stopped, err := s.newKeyRows(ctx, old, next)
	if stopped {
		return none, err
	}
	if err != nil {
		// The record says whether the change was made; the file beside goes
		// or stays by it.
		if _, serr := s.settleNewKey(context.WithoutCancel(ctx)); serr != nil {
			return none, errors.Join(err, serr)
		}
		return none, err
	}
	if err := s.newKeyStep("committed"); err != nil {
		return rep, err
	}
	// The files follow the store however ctx ends: the box has its new key.
	if err := s.finishNewKey(context.WithoutCancel(ctx)); err != nil {
		return rep, fmt.Errorf("store: the store has the new key, but its files are not all moved; the next start finishes it: %w", err)
	}
	rep.Retired = s.retiredKey
	if err := s.loadKeys(context.WithoutCancel(ctx), Options{}); err != nil {
		return rep, err
	}
	return rep, nil
}

// RetiredKeyFile is the file that keeps the old key of the new key this
// open made or finished; "" where it did neither.
func (s *Store) RetiredKeyFile() string { return s.retiredKey }

// newKeyStep lets a test stop NewKey after a step, as a crash would.
func (s *Store) newKeyStep(step string) error {
	if s.newKeyStop == nil {
		return nil
	}
	return s.newKeyStop(step)
}

// newKeyRows is the one transaction of a new key; stopped says that a
// test stopped it, which leaves the files as they are.
func (s *Store) newKeyRows(ctx context.Context, old, next *KeySet) (rep NewKeyReport, stopped bool, err error) {
	failed := func(err error) (NewKeyReport, bool, error) {
		return NewKeyReport{}, false, fmt.Errorf("store: new key: %w", err)
	}
	oldSeal, err := deriveSealKey(old.Raw)
	if err != nil {
		return failed(err)
	}
	newSeal, err := deriveSealKey(next.Raw)
	if err != nil {
		return failed(err)
	}
	before, err := old.Fingerprints()
	if err != nil {
		return failed(err)
	}
	after, err := next.Fingerprints()
	if err != nil {
		return failed(err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return failed(s.inUse(err))
	}
	defer tx.Rollback()
	now := s.nowText()
	if rep, err = newKeyCounts(ctx, tx, now); err != nil {
		return NewKeyReport{}, false, err
	}
	rep.Before, rep.After = before, after
	retired, err := s.takePush(ctx, tx, oldSeal)
	if err != nil {
		return failed(err)
	}
	rep.Secrets, rep.Lost, err = resealRows(ctx, tx, oldSeal, newSeal)
	if err != nil {
		return failed(err)
	}
	if err := s.keepRetiredPush(ctx, tx, newSeal, retired); err != nil {
		return failed(err)
	}
	// A server that had a way in stays one that had it: without the latch a
	// store whose passwords are all gone would let a first one be set
	// without one being asked (WayInEver).
	hadWayIn, err := wayInOf(ctx, tx)
	if err != nil {
		return failed(err)
	}
	if hadWayIn {
		if err := s.putSetting(ctx, tx, WayInKey, true); err != nil {
			return failed(err)
		}
	}
	for _, q := range []struct {
		query string
		args  []any
	}{
		// every row, a removed user's too, whose record a removal keeps
		{`UPDATE users SET password_hash = '', opaque_record = NULL, opaque_ksf = '', auth_version = 1, password_changed_at = NULL, updated_at = ?, updated_by = NULL, origin = ?, version = version + 1
			WHERE password_hash <> '' OR opaque_record IS NOT NULL`, []any{now, s.nodeID}},
		// and with them what a removal of all had marked for a reset by mail
		{`UPDATE users SET reset_removed_at = NULL, reset_before = NULL WHERE reset_removed_at IS NOT NULL`, nil},
		// as a restore ends a code: what the sign-in asks of it stays
		{`UPDATE setup_codes SET expires_at = ? WHERE expires_at > ?`, []any{now, now}},
		{`UPDATE tokens SET deleted_at = ?, origin = ?, version = version + 1 WHERE kind = ? AND deleted_at IS NULL`, []any{now, s.nodeID, TokenSession}},
		// every password is gone: no reset link stands
		{`DELETE FROM mail_links WHERE kind = ?`, []any{LinkReset}},
	} {
		if _, err := tx.ExecContext(ctx, q.query, q.args...); err != nil {
			return failed(err)
		}
	}
	if err := endAllHandovers(ctx, tx); err != nil {
		return failed(err)
	}
	if err := s.newKeyRecord(ctx, tx, old, after); err != nil {
		return failed(err)
	}
	// The warning of D20-D, open again whatever was settled before; the
	// line in the log is the server's at its next start.
	var w KeyWarning
	if err := readSettingIn(ctx, tx, KeyWarningKey, &w); err != nil {
		return failed(err)
	}
	w.Open, w.Occasion, w.Pending, w.Raised = true, OccasionNewKey, true, s.now().UTC()
	if err := s.putSetting(ctx, tx, KeyWarningKey, w); err != nil {
		return failed(err)
	}
	if err := s.newKeyStep("rows"); err != nil {
		return NewKeyReport{}, true, err
	}
	if err := tx.Commit(); err != nil {
		return failed(err)
	}
	return rep, false, nil
}

// resealRows seals every sealed value that opens with the old sealing key
// with the new one; lost are those that do not open, left as they are. A
// value that is not sealed stays as it is.
func resealRows(ctx context.Context, tx *sql.Tx, oldSeal, newSeal []byte) (sealed, lost int, err error) {
	r := &restorer{newKey: newSeal}
	for _, sc := range sealedColumns {
		where := "1"
		if sc.where != "" {
			where = sc.where
		}
		rows, err := tx.QueryContext(ctx, `SELECT rowid, `+q(sc.aad)+`, `+q(sc.column)+` FROM `+q(sc.table)+` WHERE `+where+` AND `+q(sc.column)+` != ''`)
		if err != nil {
			return 0, 0, err
		}
		type row struct {
			id       int64
			aad, val string
		}
		var all []row
		for rows.Next() {
			var k row
			if err := rows.Scan(&k.id, &k.aad, &k.val); err != nil {
				rows.Close()
				return 0, 0, err
			}
			if sealedWith(sc, k.val) {
				all = append(all, k)
			}
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return 0, 0, err
		}
		for _, k := range all {
			val, ok, err := r.resealOne(sc, oldSeal, k.aad, k.val)
			if err != nil {
				return 0, 0, err
			}
			if !ok {
				lost++
				continue
			}
			if _, err := tx.ExecContext(ctx, `UPDATE `+q(sc.table)+` SET `+q(sc.column)+` = ? WHERE rowid = ?`, val, k.id); err != nil {
				return 0, 0, err
			}
			sealed++
		}
	}
	return sealed, lost, nil
}

// newKeyRecord writes the record of the keys for the new one: the old
// signing and CA keys join the former ones as replaced on purpose, which
// a restore never takes again, one listed already taking that reason. A
// node.key of the build before takes it too: it lay beside the key file,
// and the command retires it.
func (s *Store) newKeyRecord(ctx context.Context, tx *sql.Tx, old *KeySet, after KeyFingerprints) error {
	var rec KeyRecord
	if err := readSettingIn(ctx, tx, KeyRecordKey, &rec); err != nil {
		return err
	}
	der, err := old.CAPublicDER()
	if err != nil {
		return err
	}
	today := day(s.now())
	for _, f := range []FormerKey{formerSigning(old.SigningPublic(), today, FormerNewKey), formerCA(der, today, FormerNewKey)} {
		listed := false
		for i := range rec.Former {
			if rec.Former[i].Kind == f.Kind && rec.Former[i].Fingerprint == f.Fingerprint {
				rec.Former[i], listed = f, true
			}
		}
		if !listed {
			rec.Former = append(rec.Former, f)
		}
	}
	for i := range rec.Former {
		if rec.Former[i].Kind == KindSigning && rec.Former[i].Reason == FormerNodeKey {
			rec.Former[i].Reason = FormerNewKey
		}
	}
	rec.KeyFingerprints, rec.Version, rec.Announce, rec.TookNewKey = after, keyRecordVersion, true, true
	return s.putSetting(ctx, tx, KeyRecordKey, rec)
}

// putSetting writes a setting within tx, as SetSetting does.
func (s *Store) putSetting(ctx context.Context, tx *sql.Tx, key string, value any) error {
	raw, err := json.Marshal(value)
	if err == nil {
		_, err = tx.ExecContext(ctx, `INSERT INTO settings (key, value, updated_at, origin) VALUES (?, ?, ?, ?)
			ON CONFLICT (key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at, updated_by = NULL,
				origin = excluded.origin, version = settings.version + 1, deleted_at = NULL`, key, string(raw), s.nowText(), s.nodeID)
	}
	if err != nil {
		return fmt.Errorf("setting %s: %w", key, err)
	}
	return nil
}

// readSettingIn reads a setting's JSON into v within tx; v stays as it is
// where the setting is not set.
func readSettingIn(ctx context.Context, tx *sql.Tx, key string, v any) error {
	var raw string
	err := tx.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ? AND deleted_at IS NULL`, key).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("setting %s: %w", key, err)
	}
	if err := json.Unmarshal([]byte(raw), v); err != nil {
		return fmt.Errorf("setting %s: %w", key, err)
	}
	return nil
}

// settleNewKey finishes or drops a new key that stopped half-way, which
// identity.key.new marks: finished where the record of the keys names its
// key, removed where it names the key the box had, left where it names
// neither, for the start to refuse. A process of root's on another user's
// store (CheckNewKeyUser) writes, moves and removes nothing here: it goes
// on where the box still has its old key, and is refused where the store
// has taken the new one.
func (s *Store) settleNewKey(ctx context.Context) (finished bool, err error) {
	p := filepath.Join(s.dir, newKeyFileName)
	if _, err := os.Lstat(p); errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	rec, ok, err := s.keyRecord(ctx)
	if err != nil {
		return false, err
	}
	names := func(key []byte) bool {
		ks, err := DeriveKeys(key)
		if err != nil {
			return false
		}
		fp, err := ks.Fingerprints()
		return err == nil && ok && fp == rec.KeyFingerprints
	}
	// the box still has its old key: its file is the one the record names
	kept := func() (bool, error) {
		identity, opq, err := s.readKeyFiles()
		if err != nil {
			return false, err
		}
		return identity != nil && names(identity) || identity == nil && opq != nil && names(opq), nil
	}
	if refused := CheckNewKeyUser(s.dir, s.euid()); refused != nil {
		if old, err := kept(); err != nil || old {
			if old {
				s.log.Warn("store: a new key stopped half-way, and this process of root's leaves it to the store's owner", "path", p)
			}
			return false, err
		}
		return false, fmt.Errorf("%w; a new key stopped half-way, which the server's next start finishes", refused)
	}
	b, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("store: %w", err)
	}
	if fresh, perr := ParseIdentityKey(b); perr == nil && names(fresh) {
		if err := s.finishNewKey(ctx); err != nil {
			return false, fmt.Errorf("store: the new key that stopped half-way is not finished: %w", err)
		}
		s.log.Info("the new key that stopped half-way is finished", "path", IdentityKeyPath(s.dir))
		return true, nil
	}
	old, err := kept()
	if err != nil {
		return false, err
	}
	if old {
		if err := safefile.Remove(p, 0); err != nil {
			return false, fmt.Errorf("store: %w", err)
		}
		s.log.Info("a new key that was never taken is removed; the box keeps the key it had", "path", p)
		return false, nil
	}
	s.log.Warn("store: the store's record of the keys names neither the key file nor the new one beside it", "path", p)
	return false, nil
}

// finishNewKey moves the files for a store that has taken the new key of
// identity.key.new. identity.key holds the old key until the last step,
// so that this can be done again from any point. Where another open
// finished it meanwhile there is nothing to do.
func (s *Store) finishNewKey(ctx context.Context) error {
	p := filepath.Join(s.dir, newKeyFileName)
	read := func(path string) ([]byte, error) {
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		key, err := ParseIdentityKey(b)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		return key, nil
	}
	fresh, err := read(p)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	old, err := read(IdentityKeyPath(s.dir))
	if err != nil {
		return err
	}
	if !bytes.Equal(old, fresh) {
		oldCA, err := DeriveCAKey(old)
		if err != nil {
			return err
		}
		next, err := DeriveKeys(fresh)
		if err != nil {
			return err
		}
		spki, err := next.CAPublicDER()
		if err != nil {
			return err
		}
		// First, while the key that signs it is still in its place.
		if err := certs.SignNewKeyStatement(s.dir, s.nodeID, oldCA, spki, s.log, s.now()); err != nil {
			return err
		}
		if err := s.newKeyStep("statement"); err != nil {
			return err
		}
		if s.retiredKey, err = s.retireKey(IdentityKeyFileName, old); err != nil {
			return err
		}
		if err := s.newKeyStep("retired"); err != nil {
			return err
		}
	}
	// opaque.key and node.key, where they lie beside: the build before
	// identity.key starts on the new key, and makes itself a signing key.
	switch _, err := os.Stat(OpaqueKeyPath(s.dir)); {
	case err == nil:
		if err := safefile.Write(OpaqueKeyPath(s.dir), EncodeOpaqueKey(fresh), safefile.Options{Mode: 0o600, Logger: s.log}); err != nil {
			return err
		}
	case !errors.Is(err, fs.ErrNotExist):
		return err
	}
	if err := s.newKeyStep("opaque"); err != nil {
		return err
	}
	if _, err := os.Stat(KeyPath(s.dir)); err == nil {
		to, err := freeRetired(KeyPath(s.dir))
		if err != nil {
			return err
		}
		if err := safefile.Rename(KeyPath(s.dir), to, 0); err != nil {
			return err
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := s.newKeyStep("node"); err != nil {
		return err
	}
	if err := safefile.Rename(p, IdentityKeyPath(s.dir), 0); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	syncDir(s.dir)
	return nil
}

// freeRetired is the first free name for the retired file of path:
// <path>.retired, else <path>.retired-2 and on. A file kept before is
// never replaced.
func freeRetired(path string) (string, error) {
	for n := 1; n <= maxRetired; n++ {
		to := path + retiredSuffix
		if n > 1 {
			to += "-" + strconv.Itoa(n)
		}
		switch _, err := os.Lstat(to); {
		case errors.Is(err, fs.ErrNotExist):
			return to, nil
		case err != nil:
			return "", err
		}
	}
	return "", fmt.Errorf("%s: %d retired files already", path, maxRetired)
}

// retireKey keeps the key file's old bytes beside it, as the first free
// identity.key.retired, unless a retired file holds them already, and
// returns the file that holds them.
func (s *Store) retireKey(name string, key []byte) (string, error) {
	held, _ := filepath.Glob(filepath.Join(s.dir, name+retiredSuffix+"*"))
	for _, p := range held {
		if b, err := os.ReadFile(p); err == nil {
			if k, err := ParseIdentityKey(b); err == nil && bytes.Equal(k, key) {
				return p, nil
			}
		}
	}
	to, err := freeRetired(filepath.Join(s.dir, name))
	if err != nil {
		return "", err
	}
	made, err := s.createKeyFile(filepath.Base(to), EncodeIdentityKey(key))
	if err == nil && !made {
		err = fmt.Errorf("%s is there already", to)
	}
	return to, err
}

// syncDir syncs a directory, best effort: not every system syncs one.
func syncDir(dir string) {
	if d, err := os.Open(dir); err == nil {
		_ = d.Sync()
		d.Close()
	}
}

// TakeNewKeyNotice returns the fingerprints of a new key that no start
// has logged yet, and marks it logged.
func (s *Store) TakeNewKeyNotice(ctx context.Context) (KeyFingerprints, bool, error) {
	if err := s.writable(); err != nil {
		return KeyFingerprints{}, false, err
	}
	s.keyMu.Lock()
	defer s.keyMu.Unlock()
	r, ok, err := s.keyRecord(ctx)
	if err != nil || !ok || !r.Announce {
		return KeyFingerprints{}, false, err
	}
	r.Announce = false
	return r.KeyFingerprints, true, s.writeKeyRecord(ctx, r)
}
