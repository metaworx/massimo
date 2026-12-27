-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- The down part of 0310_users_lang_seen.sql (AP Mail v1.0, Block 4;
-- docs/store.md section 5, "Migrations"): massimo store downgrade runs it
-- to take a file back to schema 309.
--
-- Lost: the language seen at each user's sign-in, and only that.
ALTER TABLE users DROP COLUMN lang_seen;
