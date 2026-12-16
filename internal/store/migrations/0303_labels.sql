-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- min_reader: 202
--
-- Labels (AP Apartments v1.4, Block 5, D2-B, D17-A, D18-A, D19-A;
-- docs/store.md section 5): a name for a room, a device, an apartment or a
-- role in each of the UI's languages, shown in place of the stored name
-- (the Cube's own for a room or a device) to a caller who reads that
-- language. The fourth number of AP Apartments' block, after 0302_apartments.
--
--   room_labels       a label of a room (rooms.id)
--   device_labels     a label of a device life (devices.id): a life of its
--                     own, so that a new life of the same device starts
--                     with a copy of the last one's (the server does it)
--   apartment_labels  a label of an apartment (apartments.id)
--   role_labels       a label of a role (roles.id), built-in ones too
--
-- Every table has target_id REFERENCES <target> (id) ON DELETE CASCADE:
-- a label lives as long as its target's row (D17-A). Nothing removes a
-- target row but a restore, which takes the labels of the rows it removes
-- with them; a target marked removed (deleted_at) keeps its labels, and no
-- route shows them. language is one of the six UI languages (de, en, fr,
-- it, nl, pl), or '' for the label that stands where no language is
-- asked for or none has a label (the API spells it default). The pair
-- (target_id, language) is unique among the rows not removed: a label deleted
-- is a tombstone, as every replicated row, and may be set again. The tables hold their targets by id,
-- each in its target's restore scope (cubes, cubes, apartments, users),
-- and a restore maps the ids by the foreign keys as it does for devices.
--
-- Additive: four tables and their unique indexes, nothing dropped. A binary
-- for 202 to 302 reads the file and ignores them, and shows the stored
-- names. A raise of min_reader would make every rollback a downgrade and
-- keep nothing out: the down part drops the four tables, and that binary
-- keeps no labels either way.

CREATE TABLE room_labels (
    id         INTEGER PRIMARY KEY,
    uuid       TEXT    NOT NULL UNIQUE,
    target_id  INTEGER NOT NULL REFERENCES rooms (id) ON DELETE CASCADE,
    language   TEXT    NOT NULL CHECK (language IN ('', 'de', 'en', 'fr', 'it', 'nl', 'pl')),
    label      TEXT    NOT NULL,
    created_at TEXT    NOT NULL,
    updated_at TEXT    NOT NULL,
    updated_by INTEGER REFERENCES users (id) ON DELETE SET NULL,
    version    INTEGER NOT NULL DEFAULT 1,
    deleted_at TEXT,
    origin     TEXT    NOT NULL DEFAULT ''
);

CREATE UNIQUE INDEX room_labels_target ON room_labels (target_id, language) WHERE deleted_at IS NULL;

CREATE TABLE device_labels (
    id         INTEGER PRIMARY KEY,
    uuid       TEXT    NOT NULL UNIQUE,
    target_id  INTEGER NOT NULL REFERENCES devices (id) ON DELETE CASCADE,
    language   TEXT    NOT NULL CHECK (language IN ('', 'de', 'en', 'fr', 'it', 'nl', 'pl')),
    label      TEXT    NOT NULL,
    created_at TEXT    NOT NULL,
    updated_at TEXT    NOT NULL,
    updated_by INTEGER REFERENCES users (id) ON DELETE SET NULL,
    version    INTEGER NOT NULL DEFAULT 1,
    deleted_at TEXT,
    origin     TEXT    NOT NULL DEFAULT ''
);

CREATE UNIQUE INDEX device_labels_target ON device_labels (target_id, language) WHERE deleted_at IS NULL;

CREATE TABLE apartment_labels (
    id         INTEGER PRIMARY KEY,
    uuid       TEXT    NOT NULL UNIQUE,
    target_id  INTEGER NOT NULL REFERENCES apartments (id) ON DELETE CASCADE,
    language   TEXT    NOT NULL CHECK (language IN ('', 'de', 'en', 'fr', 'it', 'nl', 'pl')),
    label      TEXT    NOT NULL,
    created_at TEXT    NOT NULL,
    updated_at TEXT    NOT NULL,
    updated_by INTEGER REFERENCES users (id) ON DELETE SET NULL,
    version    INTEGER NOT NULL DEFAULT 1,
    deleted_at TEXT,
    origin     TEXT    NOT NULL DEFAULT ''
);

CREATE UNIQUE INDEX apartment_labels_target ON apartment_labels (target_id, language) WHERE deleted_at IS NULL;

CREATE TABLE role_labels (
    id         INTEGER PRIMARY KEY,
    uuid       TEXT    NOT NULL UNIQUE,
    target_id  INTEGER NOT NULL REFERENCES roles (id) ON DELETE CASCADE,
    language   TEXT    NOT NULL CHECK (language IN ('', 'de', 'en', 'fr', 'it', 'nl', 'pl')),
    label      TEXT    NOT NULL,
    created_at TEXT    NOT NULL,
    updated_at TEXT    NOT NULL,
    updated_by INTEGER REFERENCES users (id) ON DELETE SET NULL,
    version    INTEGER NOT NULL DEFAULT 1,
    deleted_at TEXT,
    origin     TEXT    NOT NULL DEFAULT ''
);

CREATE UNIQUE INDEX role_labels_target ON role_labels (target_id, language) WHERE deleted_at IS NULL;
