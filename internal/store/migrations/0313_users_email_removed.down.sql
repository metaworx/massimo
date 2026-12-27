-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- The down part of 0313_users_email_removed.sql (AP Mail v1.0, Block 6;
-- docs/store.md section 5, "Migrations"): massimo store downgrade runs it
-- to take a file back to schema 312.
--
-- Lost: that a user's address was removed: a sign-in provider may then fill
-- it in again.
ALTER TABLE users DROP COLUMN email_removed;
