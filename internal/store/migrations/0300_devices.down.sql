-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- The down part of 0300_devices.sql (AP Apartments v1.1, Block 1;
-- docs/store.md section 5, "Migrations"): massimo store downgrade runs
-- it to take a file back to schema 201. It drops the devices table and
-- the log's room_id and device_id columns; it loses the devices' lives
-- and the room and life of every log row, and only that. A binary of 201
-- keeps no devices and no room on the log either way.
DROP INDEX log_room_time;

ALTER TABLE log DROP COLUMN device_id;

ALTER TABLE log DROP COLUMN room_id;

DROP TABLE devices;
