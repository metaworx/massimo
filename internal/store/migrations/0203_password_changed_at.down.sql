-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- The down part of 0203_password_changed_at.sql (AP UiCleanup v1.0, Block
-- 1; docs/store.md section 5, "Migrations"): massimo store downgrade runs
-- it to take a file back to schema 202.
--
-- Lost: when each password was last set, and only that.
ALTER TABLE users DROP COLUMN password_changed_at;
