-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- The down part of 0306_units.sql (AP HeatSource v1.3, Block 1;
-- docs/store.md section 5, "Migrations"): massimo store downgrade runs it
-- to take a file back to schema 305. It drops the units table, the unit of
-- a command and of a log row, and the integrations' flag. Lost: the units,
-- and which commands and log rows were a unit's; a binary for 305 then
-- shows such a log row as one of the server's.
DROP INDEX log_unit_time;

DROP INDEX commands_unit;

ALTER TABLE log DROP COLUMN unit_id;

ALTER TABLE commands DROP COLUMN unit_id;

ALTER TABLE integrations DROP COLUMN units_to_integrations;

DROP TABLE units;
