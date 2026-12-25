-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- Undoes 0300_log_setpoints.sql: the room and the setpoint source of
-- every log row are lost, and only that.
DROP INDEX log_set;

DROP INDEX log_set_room;

DROP INDEX log_room_time;

ALTER TABLE log DROP COLUMN set_by;

ALTER TABLE log DROP COLUMN room_id;
