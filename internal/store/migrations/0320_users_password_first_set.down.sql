-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- The down part of 0320_users_password_first_set.sql (AP Mail v1.0, Block
-- 11; docs/store.md section 5, "Migrations"): massimo store downgrade runs
-- it to take a file back to schema 319.
--
-- Lost: which users' passwords are new.
ALTER TABLE users DROP COLUMN password_first_set_at;
