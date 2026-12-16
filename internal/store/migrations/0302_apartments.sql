-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- min_reader: 202
--
-- Apartments (AP Apartments v1.4, Block 4, D12-A, D41-A, D43-A, D51-E;
-- docs/store.md section 5): an apartment is the access group of Block 12,
-- a name and a short key for people, with the rooms that belong to it and
-- the users that stay in it, each stay one row with its dates. The third
-- number of AP Apartments' block, after 0301_devices_replaced.
--
--   apartments        the apartment: uuid (its id in the API), key (unique
--                     among the rows not removed, so a removed apartment's
--                     key is free again), name, time_zone (its own zone's
--                     name or fixed offset, '' for none: the server's
--                     setting server.time_zone then), the replication
--                     columns.
--   apartment_rooms   a room that belongs to an apartment, held by the
--                     room's uuid, not by a foreign key: rooms are in
--                     restore scope cubes, apartments in scope apartments,
--                     and a restore of one leaves the other's rows. The
--                     store checks the room on write; a room gone is
--                     shown as lost where the apartment is read.
--   apartment_users   one row per stay: a user (by uuid, as the rooms) in
--                     an apartment from starts_local to ends_local, nullable
--                     local date-times without a zone, YYYY-MM-DDTHH:MM,
--                     read in the apartment's zone as it is at each check
--                     (D51-E), the interval half-open. Both NULL is
--                     always; a start only an open end; an end only runs
--                     from the row's creation until then. No unique
--                     (apartment, user): a user may stay again; that two
--                     stays of one user in one apartment do not overlap is
--                     the store's check, in the writing transaction. The
--                     index on user_uuid is for every request, which reads
--                     the principal's stays.
--
-- The references to users and to the apartment are ON DELETE SET NULL or
-- CASCADE, so that a restore of one scope never refuses for a row of
-- another.
--
--   cubes.tz_rules    the winter and summer rules of the Cube's last
--                     greeting, JSON {"winter": {...}, "summer": {...}}
--                     in the form of the Cube's time-zone rule, '' for
--                     none. Written like the discovery columns (mac,
--                     rf_address, firmware): only when they differ from
--                     what is stored, and without a bump of the row's
--                     version. The apartments' zone check reads it (D51-E).
--
-- Additive: it adds three tables, three indexes and a column, and drops
-- nothing. A binary for 202 to 301 reads the file and ignores them, which
-- none of its routes asks, and no capability of it reaches an apartment.
-- A raise of min_reader would make every rollback a downgrade and keep
-- nothing out: the down part drops the tables and the column, and that
-- binary keeps no apartments either way.
CREATE TABLE apartments (
    id         INTEGER PRIMARY KEY,
    uuid       TEXT    NOT NULL UNIQUE,            -- the apartment's id in the API
    key        TEXT    NOT NULL,                   -- for people, in the routes and the page; unique among the live rows
    name       TEXT    NOT NULL DEFAULT '',
    time_zone  TEXT    NOT NULL DEFAULT '',        -- a zone's name or a fixed offset; '': the server's setting
    created_at TEXT    NOT NULL,
    updated_at TEXT    NOT NULL,
    updated_by INTEGER REFERENCES users (id) ON DELETE SET NULL,
    version    INTEGER NOT NULL DEFAULT 1,
    deleted_at TEXT,
    origin     TEXT    NOT NULL DEFAULT ''
);

CREATE UNIQUE INDEX apartments_key ON apartments (key) WHERE deleted_at IS NULL;

CREATE TABLE apartment_rooms (
    apartment_id INTEGER NOT NULL REFERENCES apartments (id) ON DELETE CASCADE,
    room_uuid    TEXT    NOT NULL,                 -- rooms.uuid, held by uuid across restore scopes
    created_at   TEXT    NOT NULL,
    PRIMARY KEY (apartment_id, room_uuid)
);

CREATE TABLE apartment_users (
    id           INTEGER PRIMARY KEY,
    uuid         TEXT    NOT NULL UNIQUE,          -- the stay's id in the API
    apartment_id INTEGER NOT NULL REFERENCES apartments (id) ON DELETE CASCADE,
    user_uuid    TEXT    NOT NULL,                 -- users.uuid, held by uuid across restore scopes
    starts_local TEXT,                             -- YYYY-MM-DDTHH:MM in the apartment's zone; NULL: no start
    ends_local   TEXT,                             -- YYYY-MM-DDTHH:MM in the apartment's zone; NULL: no end
    created_at   TEXT    NOT NULL,
    created_by   INTEGER REFERENCES users (id) ON DELETE SET NULL,
    updated_at   TEXT    NOT NULL,
    updated_by   INTEGER REFERENCES users (id) ON DELETE SET NULL,
    version      INTEGER NOT NULL DEFAULT 1,
    deleted_at   TEXT,
    origin       TEXT    NOT NULL DEFAULT '',
    CHECK (starts_local IS NULL OR ends_local IS NULL OR starts_local < ends_local)
);

CREATE INDEX apartment_users_user ON apartment_users (user_uuid);

CREATE INDEX apartment_users_apartment ON apartment_users (apartment_id);

ALTER TABLE cubes ADD COLUMN tz_rules TEXT NOT NULL DEFAULT '';  -- JSON of the last greeting's winter and summer rules; '' for none
