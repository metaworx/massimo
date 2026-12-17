-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- The down part of 0304_cubes_proxy_enabled.sql (AP Apartments v1.4,
-- Block 8; docs/store.md section 5, "Migrations"): massimo store
-- downgrade runs it to take a file back to schema 303. It drops the
-- column proxy_enabled of the Cubes; a binary for 303 starts every
-- Cube's proxy listener where it is configured.

ALTER TABLE cubes DROP COLUMN proxy_enabled;
