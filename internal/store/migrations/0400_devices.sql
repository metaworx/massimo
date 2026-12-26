-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- min_reader: 202
--
-- The devices table and the log's device column (AP Apartments v1.1,
-- Block 1; docs/store.md section 5): one row per device life, a physical
-- device on one Cube from one pairing to its removal, so that a device's
-- name, labels and history survive a factory reset and a move between
-- rooms, and the log can say which life each row belongs to. The first
-- number of AP Apartments' block, after 0300_log_setpoints
-- (docs/store.md, "Two lines of releases").
--
-- The log's room_id and its index log_room_time are not added here:
-- 0300_log_setpoints adds them, for the same purpose (AP SetpointHistory
-- v1.1, Block 2), and a second ALTER would stop the store from starting.
--
-- A device's uuid is a UUIDv8 (RFC 9562) built from three parts, each
-- also a column: device_key, 60 bits of HMAC-SHA-256(tenant.id, device
-- serial); the Cube's keyed part, 48 bits of HMAC-SHA-256(tenant.id,
-- Cube serial), held through cube_id; and life, 14 bits, 0 for the first
-- life on that Cube. The key is tenant.id, so a plain hash of a
-- ten-character serial cannot be reversed by trying them all, and it is
-- the same on every node of the tenant. key_tenant keeps the tenant.id
-- the row's key was made with, so a restore onto a box with another
-- tenant.id still matches (deviceid.go).
--
-- A life starts at a device's first sighting on a Cube, at a re-pairing
-- answered "new", or at a move answered "new"; it ends when the Cube
-- forgets the device, or at such a move. A re-pairing runs on a
-- provisional life until answered; revival marks the provisional row
-- merged_into the ended life, and never rewrites the log. replaces_id
-- links a successor with another serial.
--
-- The log's room_id (0300_log_setpoints) and device_id are set when the
-- event is emitted, so a room's own event (a room setpoint, a rename)
-- carries its room, and a device's carries its life. Both are ON DELETE
-- SET NULL: a restore of the Cubes or a purge of the history leaves the
-- other side.
--
-- Additive: it adds a table and a nullable column, and drops nothing. A
-- binary for 202 to 300 reads the file and ignores the table and the
-- column it does not know, which none of its routes asks. A raise of
-- min_reader would make every rollback to an earlier release or to 202 a
-- downgrade and keep nothing out: the down part drops the table and the
-- column, and that binary keeps no devices on the log either way.
CREATE TABLE devices (
    id           INTEGER PRIMARY KEY,
    uuid         TEXT    NOT NULL UNIQUE,            -- UUIDv8, the device's life in the API
    device_key   BLOB    NOT NULL,                   -- 8 bytes: HMAC-SHA-256(tenant.id, serial), cut to 60 bits
    key_tenant   TEXT    NOT NULL DEFAULT '',        -- the tenant.id the key was made with
    life         INTEGER NOT NULL DEFAULT 0,         -- 0, 1, 2, … on one Cube
    serial       TEXT    NOT NULL DEFAULT '',        -- the device's serial number, as the Cube reports it
    rf_address   TEXT    NOT NULL DEFAULT '',        -- the device's radio address, 6 hex digits
    type         TEXT    NOT NULL DEFAULT '',        -- the device's type, as the Cube reports it
    cube_name    TEXT    NOT NULL DEFAULT '',        -- the last name the Cube held for it
    cube_id      INTEGER NOT NULL REFERENCES cubes (id) ON DELETE CASCADE,
    room_id      INTEGER REFERENCES rooms (id) ON DELETE SET NULL,  -- the room now; NULL: none
    started_at   TEXT    NOT NULL,                   -- the life's first sighting
    ended_at     TEXT,                               -- the life's end; NULL: live
    provisional  INTEGER NOT NULL DEFAULT 0,         -- 1: a re-pairing not yet answered
    merged_into  INTEGER REFERENCES devices (id) ON DELETE SET NULL, -- a provisional life revived into an ended one
    replaces_id  INTEGER REFERENCES devices (id) ON DELETE SET NULL, -- a successor with another serial
    created_at   TEXT    NOT NULL,
    updated_at   TEXT    NOT NULL,
    updated_by   INTEGER REFERENCES users (id),
    version      INTEGER NOT NULL DEFAULT 1,
    deleted_at   TEXT,
    origin       TEXT    NOT NULL DEFAULT ''
);

CREATE UNIQUE INDEX devices_life ON devices (cube_id, device_key, life) WHERE deleted_at IS NULL;

CREATE UNIQUE INDEX devices_replaces ON devices (replaces_id) WHERE replaces_id IS NOT NULL AND deleted_at IS NULL;

CREATE INDEX devices_key ON devices (device_key);

CREATE UNIQUE INDEX devices_rf ON devices (cube_id, rf_address) WHERE ended_at IS NULL AND merged_into IS NULL AND deleted_at IS NULL;

ALTER TABLE log ADD COLUMN device_id INTEGER REFERENCES devices (id) ON DELETE SET NULL;
