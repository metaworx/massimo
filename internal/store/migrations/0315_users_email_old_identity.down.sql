-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- The down part of 0315_users_email_old_identity.sql (AP Mail v1.0, Block 6;
-- docs/store.md section 5, "Migrations"): massimo store downgrade runs it
-- to take a file back to schema 314.
--
-- Lost: which addresses before a provider verified: they stay when the
-- identity goes.
ALTER TABLE users DROP COLUMN email_old_identity;
