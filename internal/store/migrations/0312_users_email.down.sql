-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- The down part of 0312_users_email.sql (AP Mail v1.0, Block 6;
-- docs/store.md section 5, "Migrations"): massimo store downgrade runs it
-- to take a file back to schema 311.
--
-- Lost: every user's address, verified or waiting, and each provider's
-- switch for its verified address.
ALTER TABLE users DROP COLUMN email;
ALTER TABLE users DROP COLUMN email_verified_at;
ALTER TABLE users DROP COLUMN email_pending;
ALTER TABLE users DROP COLUMN email_old;
ALTER TABLE users DROP COLUMN email_old_until;
ALTER TABLE auth_providers DROP COLUMN email_counts;
