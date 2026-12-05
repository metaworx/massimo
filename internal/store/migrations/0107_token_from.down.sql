-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- The down part of 0107_token_from.sql (AP KeyLife v1.3, Block 11;
-- docs/store.md section 5, "Migrations"): massimo store downgrade runs
-- it to take a file back to schema 106. It loses what 0107 added, and
-- only that: each key's list of addresses and each integration's list
-- for its key, so every key is let in from anywhere again.
ALTER TABLE tokens DROP COLUMN allowed_from;
ALTER TABLE integrations DROP COLUMN key_from;
