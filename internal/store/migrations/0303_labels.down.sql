-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- The down part of 0303_labels.sql (AP Apartments v1.4, Block 5;
-- docs/store.md section 5, "Migrations"): massimo store downgrade runs it
-- to take a file back to schema 302. It drops the four label tables and
-- the labels in them; a binary for 302 shows the stored names alone.

DROP TABLE role_labels;

DROP TABLE apartment_labels;

DROP TABLE device_labels;

DROP TABLE room_labels;
