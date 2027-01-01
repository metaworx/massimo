-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- min_reader: 405
--
-- The scope bound (AP Apartments v1.4, Block 9, part 9a; D42-A, D56-A, P4,
-- Q1 and Q3; docs/store.md section 5): what the store keeps for a user's
-- scope, which the server reads from 9b on. The sixth number of AP
-- Apartments' block, after 0404_cubes_proxy_enabled.
--
--   roles.guest           the guest flag (D42-A): a user whose role carries
--                         it is always scoped, the empty set where it has
--                         no stay. Seeded on the built-in guest role, which
--                         holds no capability guests (Q3). owner and
--                         integration never carry it: the CHECK refuses it
--                         whatever writes the row, a restore among them.
--                         A guest role holds only read, setpoint, lock,
--                         preferences, guests and notifications (D59-A,
--                         D60-B): this migration takes every other
--                         capability from every guest role, so that the
--                         built-in guest loses configure. The store refuses
--                         them on a guest role from now on (roles.go).
--   users.bound_by_maker  set where the user was made by a user whose scope
--                         was not nil at that moment (P4): its scope is then
--                         bounded by the maker's.
--   users.scoped          sticky (D56-A): set when the user's first stay row
--                         is made, cleared only by Store.ClearScoped. With
--                         it a purge or a restore that removes the stay rows
--                         does not make the user unscoped. A user that holds
--                         a stay row now is flagged by this migration.
--   user_bounds           the maker's last scope (Q1), the rooms by uuid as
--                         apartment_rooms holds them: written, for each user
--                         a maker bounds, in the transaction in which the
--                         maker stops being scoped by a write (it is
--                         removed, or its flag is cleared and it has no row).
--                         Read only where the maker is not scoped; an
--                         absent copy is the empty set. In restore scope
--                         users, with the users it names.
--
-- It raises min_reader (D57-A): a binary for 303 to 404 knows no scope, and
-- reading this file it would give every guest and every scoped user its
-- role's whole house. It refuses the file instead, naming massimo store
-- downgrade -to <its version>, which the rollback of massimo update runs
-- itself; the down part disables every user this release scopes, but an owner, so that a
-- rollback fails closed. The store copies the file to massimo.db.before-405
-- first, as it does for every raise.
ALTER TABLE roles ADD COLUMN guest INTEGER NOT NULL DEFAULT 0 CHECK (guest = 0 OR key NOT IN ('owner', 'integration'));  -- 1: a user of this role is always scoped (D42-A)

UPDATE roles SET guest = 1 WHERE key = 'guest' AND builtin = 1;

-- A guest role holds only the guest set (D59-A, D60-B; store.GuestCapabilities):
-- every other capability goes from every guest role. Only the built-in guest
-- is flagged here, so it loses configure where 0302 left it, in a set an
-- owner changed. The role's version stays as the
-- flag's seeding left it, so that the default role does not read as one the
-- owner changed (OpenSetup).
DELETE FROM role_capabilities
    WHERE role_id IN (SELECT id FROM roles WHERE guest = 1)
        AND capability NOT IN ('read', 'setpoint', 'lock', 'preferences', 'guests', 'notifications');

ALTER TABLE users ADD COLUMN bound_by_maker INTEGER NOT NULL DEFAULT 0;  -- 1: made by a scoped user; its scope is bounded by the maker's (P4)

ALTER TABLE users ADD COLUMN scoped INTEGER NOT NULL DEFAULT 0;  -- 1: has had a stay row; stays scoped without one (D56-A)

UPDATE users SET scoped = 1 WHERE uuid IN (SELECT user_uuid FROM apartment_users WHERE deleted_at IS NULL);

CREATE TABLE user_bounds (
    user_id    INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    room_uuid  TEXT    NOT NULL,              -- the room's uuid, held across restore scopes
    created_at TEXT    NOT NULL,
    PRIMARY KEY (user_id, room_uuid)
);
