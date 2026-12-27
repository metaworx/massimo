-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- The down part of 0308_unit_labels.sql (AP HeatSource v1.3, Block 7;
-- docs/store.md section 5, "Migrations"): massimo store downgrade runs it
-- to take a file back to schema 307. It drops the unit_labels table and
-- the labels in it; a binary for 307 shows the source's names alone.

DROP TABLE unit_labels;
