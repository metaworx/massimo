-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- min_reader: 305
--
-- The owner's labels of a heating unit (AP HeatSource v1.3, Block 7;
-- docs/store.md section 5): a name in each of the UI's languages for the
-- unit and for its groups, fields, options and actions, shown in place of
-- the source's.
--
--   unit_labels   one row per unit, item and language. item is '' for the
--                 unit itself, else group:<key>, field:<key>,
--                 option:<field>:<value> or action:<key>; language one of
--                 the six or '', as the other label tables have it. The
--                 pair (unit_id, item, language) is unique among the rows
--                 not removed. unit_id is ON DELETE CASCADE: a label goes
--                 with its unit's row, also where a deleted unit is pruned
--                 (D22-D). In restore scope units. An item that leaves the
--                 description keeps its labels (L3).
--
-- Additive: it adds a table and an index, and drops nothing. A binary for
-- 305 reads the file and ignores them, and shows the source's names; where
-- it prunes a unit the labels go with it, by the foreign key.
CREATE TABLE unit_labels (
    id         INTEGER PRIMARY KEY,
    uuid       TEXT    NOT NULL UNIQUE,
    unit_id    INTEGER NOT NULL REFERENCES units (id) ON DELETE CASCADE,
    item       TEXT    NOT NULL,
    language   TEXT    NOT NULL CHECK (language IN ('', 'de', 'en', 'fr', 'it', 'nl', 'pl')),
    label      TEXT    NOT NULL,
    created_at TEXT    NOT NULL,
    updated_at TEXT    NOT NULL,
    updated_by INTEGER REFERENCES users (id) ON DELETE SET NULL,
    version    INTEGER NOT NULL DEFAULT 1,
    deleted_at TEXT,
    origin     TEXT    NOT NULL DEFAULT ''
);

CREATE UNIQUE INDEX unit_labels_target ON unit_labels (unit_id, item, language) WHERE deleted_at IS NULL;
