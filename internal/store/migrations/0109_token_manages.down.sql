-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- The down part of 0109_token_manages.sql (AP KeyLife v1.3, Block 12;
-- docs/store.md section 5, "Migrations"): massimo store downgrade runs
-- it to take a file back to schema 108. It loses what 0109 added, and
-- only that: which keys manage other users without the password.
ALTER TABLE tokens DROP COLUMN manages_users;
