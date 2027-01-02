// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// What a restore of users keeps of this store's second factors
// (docs/store.md, "Restore by scope"). It is judged for a user who is here
// before the restore and in the backup under the same uuid, and not removed
// there; any other user's factor comes back as the backup has it. Each such
// user is of one kind, held in temp.restore_held:
//
//   - same: the factor is the backup's. The higher last step and this
//     store's count of wrong codes stay. Of one set of recovery codes, a
//     code spent on either side is spent; of two sets, nobody can say which
//     is the newer, and every code is spent.
//   - own: this store's factor is newer than the backup's, or the backup
//     has none and no reset of it. It stays whole.
//   - reset: no factor here, and the one-time code of a reset made after
//     the backup's factor, or where the backup has none. It stays off.
//   - void: the backup's factor comes back where this store has none but had
//     a factor or a one-time code, or to a user removed here, its recovery
//     codes spent: which of them were spent here is not known.
//
// The other way round, the backup's side stands as it is: a newer factor,
// and a reset made after this store's factor.
//
// Of every such user, of any kind or none, the record that a factor, a
// one-time code or a password taken away was there (users.factor_begun) is
// never lowered (keepBegun).

import "context"

// heldChanged are the kinds whose factor stays this store's.
const heldChanged = `('own', 'reset')`

// holdFactors puts aside, before the replace, what of this store's
// factors stays.
func (r *restorer) holdFactors(ctx context.Context) error {
	if !r.scopes[ScopeUsers] {
		return nil
	}
	// The + keeps SQLite from searching by uuid and rowid at once
	// (TestRestoreSearchesNoPairs).
	const held = `AS SELECT m.id AS uid, u.id AS bid,
		(u.password_hash != '' OR u.opaque_record IS NOT NULL) AS password,
		m.provider_2fa, m.factor_begun,
		(m.password_hash != '' OR m.opaque_record IS NOT NULL) AS had_password,
		c.uuid AS code, c.at_sign_in, c.replaces_password,
		coalesce(x.replaces_password, 0) AS backup_replaces,
		(c.uuid IS NOT NULL AND c.uuid IS x.uuid) AS code_in_backup,
		((SELECT count(*) FROM main.recovery_codes r WHERE r.user_id = m.id) != (SELECT count(*) FROM bk.recovery_codes r WHERE r.user_id = +u.id)
			OR EXISTS (SELECT 1 FROM main.recovery_codes r WHERE r.user_id = m.id
				AND NOT EXISTS (SELECT 1 FROM bk.recovery_codes o WHERE o.user_id = +u.id AND o.mac = r.mac))) AS codes_differ,
		CASE
			WHEN u.deleted_at IS NOT NULL THEN ''
			WHEN m.deleted_at IS NOT NULL THEN iif(b.uuid IS NULL, '', 'void')
			WHEN l.uuid = b.uuid THEN 'same'
			WHEN l.uuid IS NOT NULL AND b.uuid IS NOT NULL THEN iif(l.created_at > b.created_at, 'own', '')
			WHEN l.uuid IS NOT NULL THEN iif(x.at_sign_in = 1 AND x.created_at > l.created_at, '', 'own')
			WHEN c.at_sign_in = 1 AND (b.uuid IS NULL OR c.created_at > b.created_at) THEN 'reset'
			WHEN b.uuid IS NOT NULL AND m.factor_begun = 1 THEN 'void'
			ELSE ''
		END AS kind
		FROM main.users m
		JOIN bk.users u ON u.uuid = m.uuid
		LEFT JOIN main.user_factors l ON l.user_id = m.id
		LEFT JOIN bk.user_factors b ON b.user_id = +u.id
		LEFT JOIN main.setup_codes c ON c.user_id = m.id
		LEFT JOIN bk.setup_codes x ON x.user_id = +u.id`
	for _, t := range []struct{ name, def string }{
		{"restore_held", held},
		{"restore_live_codes", `AS SELECT * FROM main.recovery_codes WHERE user_id IN (SELECT uid FROM temp.restore_held WHERE kind IN ('same', 'own'))`},
		{"restore_live_factors", `AS SELECT * FROM main.user_factors WHERE user_id IN (SELECT uid FROM temp.restore_held WHERE kind IN ('same', 'own'))`},
		{"restore_live_setup", `AS SELECT * FROM main.setup_codes WHERE user_id IN (SELECT uid FROM temp.restore_held WHERE kind IN ` + heldChanged + `)`},
	} {
		if err := r.temp(ctx, t.name, t.def); err != nil {
			return err
		}
	}
	return nil
}

// unheld selects, of the backup's rows of a table (db "bk") or this
// store's ("main"), those the restore replaces: the others are not counted
// (counts), so that the report says what the store ends with.
func (r *restorer) unheld(table, db string) string {
	if !r.scopes[ScopeUsers] {
		return "1"
	}
	var held string
	switch table {
	case "user_factors", "recovery_codes":
		held = `kind IN ` + heldChanged
	case "setup_codes":
		// The backup's code is not taken where this store's stays, or where
		// it would stand in the place of a password the user has; this
		// store's goes only as passwordSet would take it.
		if db == "bk" {
			held = `kind IN ` + heldChanged + ` AND NOT code_in_backup AND (code IS NOT NULL OR password)
				OR kind = 'own' AND NOT backup_replaces`
		} else {
			held = `kind IN ` + heldChanged + ` AND NOT code_in_backup AND NOT (password AND replaces_password AND NOT at_sign_in)
				AND NOT (kind = 'own' AND replaces_password = 0)`
		}
	default:
		return "1"
	}
	id := "uid"
	if db == "bk" {
		id = "bid"
	}
	return `user_id NOT IN (SELECT ` + id + ` FROM temp.restore_held WHERE ` + held + `)`
}

// keepFactors puts what holdFactors put aside back over the replaced rows,
// before the reseal: a row of this store's is sealed with its key until
// then.
func (r *restorer) keepFactors(ctx context.Context) error {
	if !r.scopes[ScopeUsers] {
		return nil
	}
	const (
		own      = `(SELECT uid FROM temp.restore_held WHERE kind = 'own')`
		same     = `(SELECT uid FROM temp.restore_held WHERE kind = 'same')`
		spent    = `(SELECT uid FROM temp.restore_held WHERE kind = 'void' OR kind = 'same' AND codes_differ)`
		changed  = `(SELECT uid FROM temp.restore_held WHERE kind IN ` + heldChanged + `)`
		password = `(SELECT uid FROM temp.restore_held WHERE kind IN ` + heldChanged + ` AND password)`
		// noPassword are those whom only a code in the password's place
		// lets in, as the backup's code did.
		noPassword = `(SELECT uid FROM temp.restore_held WHERE kind IN ` + heldChanged + ` AND NOT password AND backup_replaces)`
	)
	liveOf := func(column string) string {
		return `(SELECT l.` + column + ` FROM temp.restore_live_factors l WHERE l.user_id = user_factors.user_id)`
	}
	for _, query := range []string{
		// The codes of the factor both have: one spent here is spent, and
		// all of them where the two sets differ.
		`UPDATE main.recovery_codes SET used_at = coalesce(used_at, (SELECT l.used_at FROM temp.restore_live_codes l
			WHERE l.user_id = recovery_codes.user_id AND l.mac = recovery_codes.mac)) WHERE user_id IN ` + same,
		`UPDATE main.recovery_codes SET used_at = coalesce(used_at, '` + r.s.nowText() + `') WHERE user_id IN ` + spent,
		// A step taken is not given again.
		`UPDATE main.user_factors SET last_step = max(last_step, ` + liveOf("last_step") + `), failures = ` + liveOf("failures") + `
			WHERE user_id IN ` + same,
		// A factor closed to the app's codes, with no recovery code left,
		// would have nothing that opens it.
		`UPDATE main.user_factors SET failures = 0 WHERE user_id IN ` + spent,

		// A factor that stays this store's, with its codes.
		`DELETE FROM main.recovery_codes WHERE user_id IN ` + changed,
		`INSERT INTO main.recovery_codes SELECT * FROM temp.restore_live_codes WHERE user_id IN ` + changed,
		`DELETE FROM main.user_factors WHERE user_id IN ` + changed,
		`INSERT INTO main.user_factors SELECT * FROM temp.restore_live_factors WHERE user_id IN ` + changed,

		// The one-time code of a factor that stays this store's: its own,
		// which after a reset locks the password's sign-in to it. A code of
		// the backup's goes, unless the user has neither it nor a password
		// without it; one in a password's place is then settled as a
		// password set settles it (passwordSet).
		`DELETE FROM main.setup_codes WHERE user_id IN ` + changed + ` AND uuid NOT IN (SELECT uuid FROM temp.restore_live_setup)
			AND (user_id IN (SELECT user_id FROM temp.restore_live_setup) OR user_id IN ` + password + `)`,
		`INSERT OR IGNORE INTO main.setup_codes SELECT * FROM temp.restore_live_setup`,
		`DELETE FROM main.setup_codes WHERE user_id IN ` + password + ` AND replaces_password = 1 AND at_sign_in = 0`,
		`UPDATE main.setup_codes SET replaces_password = 0 WHERE user_id IN ` + password + ` AND replaces_password = 1`,
		`UPDATE main.setup_codes SET replaces_password = 1 WHERE user_id IN ` + noPassword,
		// Beside a factor that stays, a reset's code is over, as
		// factorStored ends it.
		`DELETE FROM main.setup_codes WHERE user_id IN ` + own + ` AND replaces_password = 0`,
		`UPDATE main.setup_codes SET at_sign_in = 0 WHERE user_id IN ` + own,
		`UPDATE main.users SET (provider_2fa, factor_begun) = (SELECT h.provider_2fa, max(h.factor_begun, users.factor_begun) FROM temp.restore_held h WHERE h.uid = users.id)
			WHERE id IN ` + changed,
	} {
		if _, err := r.exec(ctx, query); err != nil {
			return err
		}
	}
	return nil
}

// keepBegun sets users.factor_begun of a user who is here before the
// restore and in the backup where it was set here, the backup being older
// than what set it, or where the user had a password here and ends without
// one, as a password removed is recorded (passwordRemoved). A user new
// from the backup keeps the backup's value. It stands behind every step
// that changes a password.
func (r *restorer) keepBegun(ctx context.Context) error {
	if !r.scopes[ScopeUsers] {
		return nil
	}
	_, err := r.exec(ctx, `UPDATE main.users SET factor_begun = 1 WHERE factor_begun = 0 AND id IN (SELECT h.uid FROM temp.restore_held h
		WHERE h.factor_begun = 1 OR h.had_password AND users.password_hash = '' AND users.opaque_record IS NULL)`)
	return err
}
