-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- The down part of 0400_devices.sql (AP Apartments v1.1, Block 1;
-- docs/store.md section 5, "Migrations"): massimo store downgrade runs
-- it to take a file back to schema 303. It drops the devices table and
-- the log's device_id column; it loses the devices' lives and the life of
-- every log row, and only that. The log's room_id and its index are
-- 0300_log_setpoints', and stay.
ALTER TABLE log DROP COLUMN device_id;

DROP TABLE devices;
