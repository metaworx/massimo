-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- The down part of 0316_users_factor_asked.sql (AP Mail v1.0, Block 8;
-- docs/store.md section 5, "Migrations"): massimo store downgrade runs it
-- to take a file back to schema 315.
--
-- Lost: when each user last asked for a reset of its second factor, and
-- which factor a waiting request to a manager is about.
ALTER TABLE mail_outbox DROP COLUMN asked_factor;
ALTER TABLE users DROP COLUMN factor_asked_at;
