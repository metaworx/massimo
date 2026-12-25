-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- min_reader: 301
--
-- Whether a warning or an error of the log is settled, on its own row (AP
-- AlertsStored v1.3, Block 1, D1-A, D3-A; docs/store.md section 9 (d),
-- "The open alerts"). log.settled_by_id is the id of the line that
-- settled the row, set in the transaction that writes that line; the
-- row's own id where it ended by its time; NULL where it is open or no
-- alert (below warn). No foreign key: a pruned line leaves the id behind,
-- and the row stays settled.
--
-- log_open holds the open rows alone, each Cube's in id order, with their
-- kind and their device, so that a read of a few kinds, or of one device's
-- rows of them, passes the others over in the index.
--
-- It raises min_reader: a binary for 300, or before, writes the
-- lines that settle a row without saying so on the row, and the backfill,
-- once through, would not look at them again: the alert would stay open
-- for good. So 301, and not 300, which knows no settled_by_id.
--
-- The rows that are there are brought to the same state by the server in
-- the background (BackfillSettled), not here; log.settled says how far,
-- and goes with either direction of the migration, so that it starts at
-- the first row.
ALTER TABLE log ADD COLUMN settled_by_id INTEGER;
CREATE INDEX log_open ON log (cube_id, id, kind, device) WHERE level >= 4 AND settled_by_id IS NULL;
DELETE FROM settings WHERE key = 'log.settled';
