-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- The down part of 0405_scope_bound.sql (AP Apartments v1.4, Block 9,
-- part 9a, D57-A; docs/store.md section 5, "Migrations"): massimo store
-- downgrade runs it to take a file back to schema 404. It must not reach
-- more than 405 did. A binary for 404 knows no scope, so it would give each
-- user its role's whole reach: it first disables every user that 405
-- scopes, and an owner turns each back on by hand. A user is scoped as the
-- store's scopeRow.scopes and hasStayRow (scope.go, 9a; docs/store.md
-- section 6, "The scope of a user") decide: its role carries the guest flag
-- (the built-in guest included), users.scoped or users.bound_by_maker is
-- set, or it holds a stay row that is not deleted, of any date and any
-- apartment, a removed one included. A stay row that was deleted (a coming
-- stay ended, or a purge) scopes no one, and so it does not here: the user
-- reaches its role's house in 405 too. A removed user, which no binary lets
-- in, is left as it is. The role owner is never disabled: it holds every
-- capability in 404 as in 405, so it gains nothing, and the file would be
-- left with no enabled owner; a scoped owner is a data anomaly (a restore's).
-- A disabled user is refused at every request, a session or a key it holds
-- among them (the server's principalFor), so none of their tokens is
-- touched here: they work again when the user is turned on.
--
-- The capabilities 405 took from the guest roles (configure from a
-- built-in guest whose set 0302 left as it was) are not given back: a binary for 404 gets a guest with
-- fewer capabilities, which is the safe side, and every user of a guest role
-- is disabled above anyway.
--
-- It then drops the table, the three columns and the guest flag, taking the
-- file back to 404. Lost: which users were bound, which were flagged scoped,
-- which roles were guest roles and the makers' copies; and every user
-- scoped is disabled, the guests that existed before the upgrade among them.
UPDATE users SET disabled = 1, version = version + 1, updated_at = strftime('%Y-%m-%dT%H:%M:%fZ', 'now')
    WHERE disabled = 0 AND deleted_at IS NULL
        AND role_id NOT IN (SELECT id FROM roles WHERE key = 'owner')
        AND (scoped = 1 OR bound_by_maker = 1
            OR role_id IN (SELECT id FROM roles WHERE guest = 1)
            OR uuid IN (SELECT user_uuid FROM apartment_users WHERE deleted_at IS NULL));

DROP TABLE user_bounds;

ALTER TABLE users DROP COLUMN scoped;

ALTER TABLE users DROP COLUMN bound_by_maker;

ALTER TABLE roles DROP COLUMN guest;
