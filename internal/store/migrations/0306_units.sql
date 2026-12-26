-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- min_reader: 305
--
-- The units an integration provides (AP HeatSource v1.3, Block 1;
-- docs/store.md section 5): a heating unit as its source describes it, its
-- state, and what names it from a command and a log row.
--
--   units                        one row per unit, keyed by its integration
--                                and the source's own key for it, unique
--                                among the rows not removed. description is
--                                the source's, JSON as validated
--                                (internal/units), its labels included;
--                                state the values last reported, JSON;
--                                available 0 where the source says so or its
--                                integration is disabled. In restore scope
--                                units. The integration is ON DELETE
--                                RESTRICT: a restore of the integrations
--                                alone keeps the row of one it removes,
--                                marked removed, since its units name it.
--                                Those units stay in the table, and the
--                                store's reads leave them out; the restore
--                                repairs nothing (D6-C).
--   commands.unit_id             the unit of a unit command, set NULL when
--                                the unit goes.
--   log.unit_id                  the unit of a log row, so that the row is
--                                shown to who sees the unit (D8-A).
--   integrations.units_to_integrations
--                                1: other integrations see this one's units
--                                (D3-A), off by default.
--
-- Additive: it adds a table, three columns and three indexes, and drops
-- nothing. A binary for 305 reads the file and ignores them, which none of
-- its routes asks, so min_reader stays 305, the newest before it (the
-- loader refuses a lower one).
CREATE TABLE units (
    id             INTEGER PRIMARY KEY AUTOINCREMENT,  -- never reused: a queued row may still name a deleted unit
    uuid           TEXT    NOT NULL UNIQUE,        -- the unit's id in the API
    integration_id INTEGER NOT NULL REFERENCES integrations (id) ON DELETE RESTRICT,
    source_key     TEXT    NOT NULL,               -- the source's key for it
    kind           TEXT    NOT NULL,               -- heat_source, …
    description    TEXT    NOT NULL,               -- JSON, internal/units
    state          TEXT    NOT NULL DEFAULT '{}',  -- JSON: field key to value
    available      INTEGER NOT NULL DEFAULT 1,
    created_at     TEXT    NOT NULL,
    updated_at     TEXT    NOT NULL,
    updated_by     INTEGER REFERENCES users (id) ON DELETE SET NULL,
    version        INTEGER NOT NULL DEFAULT 1,
    deleted_at     TEXT,
    origin         TEXT    NOT NULL DEFAULT ''
);

CREATE UNIQUE INDEX units_source ON units (integration_id, source_key) WHERE deleted_at IS NULL;

ALTER TABLE commands ADD COLUMN unit_id INTEGER REFERENCES units (id) ON DELETE SET NULL;

CREATE INDEX commands_unit ON commands (unit_id) WHERE unit_id IS NOT NULL;

ALTER TABLE log ADD COLUMN unit_id INTEGER REFERENCES units (id) ON DELETE SET NULL;

CREATE INDEX log_unit_time ON log (unit_id, time) WHERE unit_id IS NOT NULL;

ALTER TABLE integrations ADD COLUMN units_to_integrations INTEGER NOT NULL DEFAULT 0;  -- 1: other integrations see its units (D3-A)
