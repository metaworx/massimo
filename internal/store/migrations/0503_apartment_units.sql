-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- min_reader: 405
--
-- The heating units of an apartment (AP HeatSource v1.3, Block 9;
-- docs/store.md section 5): one row per unit put into an apartment.
--
--   apartment_units   uuid (the row's id), the apartment, and unit_uuid,
--                     the unit, held by uuid as apartment_rooms holds a
--                     room, not by a foreign key: units are in restore
--                     scope units, apartments in scope apartments. The
--                     store checks the unit on write; a unit gone is shown
--                     as lost where the apartment's units are read. The
--                     pair (apartment_id, unit_uuid) is unique among the
--                     rows not removed; a removed one is a tombstone
--                     (deleted_at). In restore scope apartments.
--
-- Additive: it adds a table and two indexes, and drops nothing. A binary
-- for 405 reads the file and ignores them: none of its routes asks, and no
-- scope of it holds a unit.
CREATE TABLE apartment_units (
    id           INTEGER PRIMARY KEY,
    uuid         TEXT    NOT NULL UNIQUE,
    apartment_id INTEGER NOT NULL REFERENCES apartments (id) ON DELETE CASCADE,
    unit_uuid    TEXT    NOT NULL,                 -- units.uuid, held by uuid across restore scopes
    created_at   TEXT    NOT NULL,
    created_by   INTEGER REFERENCES users (id) ON DELETE SET NULL,
    updated_at   TEXT    NOT NULL,
    updated_by   INTEGER REFERENCES users (id) ON DELETE SET NULL,
    version      INTEGER NOT NULL DEFAULT 1,
    deleted_at   TEXT,
    origin       TEXT    NOT NULL DEFAULT ''
);

CREATE UNIQUE INDEX apartment_units_target ON apartment_units (apartment_id, unit_uuid) WHERE deleted_at IS NULL;

CREATE INDEX apartment_units_unit ON apartment_units (unit_uuid);
