-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- The down part of 0317_users_email_release.sql (AP Mail v1.0, Block 6;
-- docs/store.md section 5, "Migrations"): massimo store downgrade runs it
-- to take a file back to schema 316.
--
-- Lost: the release links not yet mailed.
ALTER TABLE users DROP COLUMN email_release_due;
