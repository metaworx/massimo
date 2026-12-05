-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- The down part of 0106_token_secret_at.sql (AP KeyLife v1.2, Block 8;
-- docs/store.md section 5, "Migrations"): massimo store downgrade runs
-- it to take a file back to schema 105. It loses what 0106 added, and
-- only that: when each key last took a new secret. A binary of 105
-- counts the idle clock from a key's last use or its making alone.
ALTER TABLE tokens DROP COLUMN secret_at;
