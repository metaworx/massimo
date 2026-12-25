-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- The down part of 0301_log_settled.sql (AP AlertsStored v1.3, Block 1;
-- docs/store.md section 5, "Migrations"): massimo store downgrade runs it
-- to take a file back to schema 300.
--
-- Lost: which line settled a warning or an error. The log itself stays,
-- and a binary for 300 works the state out at each read; after an update
-- the server works it out again for every row, so log.settled goes too.
DROP INDEX log_open;
ALTER TABLE log DROP COLUMN settled_by_id;
DELETE FROM settings WHERE key = 'log.settled';
