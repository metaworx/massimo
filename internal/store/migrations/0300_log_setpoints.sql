-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- min_reader: 202
--
-- The log's room and setpoint source columns (AP SetpointHistory v1.1,
-- Block 2; docs/store.md section 5), so that the log can say which room
-- a row belongs to and who or what changed a setpoint. The first number
-- of the block after 0204.
--
-- room_id is set when the event is emitted: a device's row carries the
-- room the device is in then, a room's own event (a room setpoint, a
-- rename) that room. It is ON DELETE SET NULL: a restore of the Cubes or
-- of the history leaves the other side. log_room_time is for a page of a
-- room's rows by time, which AP Apartments reads; the list of setpoint
-- changes is ordered by id and does not use it.
--
-- set_by is NULL but on the row of a setpoint change. log_set_room is for
-- a room's list of them and log_set for the list without a room, both in
-- id order.
--
-- Additive: two nullable columns and three indexes, nothing dropped. A
-- binary for 202 or later reads the file and writes its log rows without
-- the two columns. A raise of min_reader would make every rollback to 202
-- a downgrade and keep nothing out: the down part drops the indexes and
-- the columns, and that binary keeps neither on the log either way.
ALTER TABLE log ADD COLUMN room_id INTEGER REFERENCES rooms (id) ON DELETE SET NULL;

ALTER TABLE log ADD COLUMN set_by TEXT;

CREATE INDEX log_room_time ON log (room_id, time) WHERE room_id IS NOT NULL;

CREATE INDEX log_set_room ON log (cube_id, room_id) WHERE set_by IS NOT NULL;

CREATE INDEX log_set ON log (cube_id) WHERE set_by IS NOT NULL;
