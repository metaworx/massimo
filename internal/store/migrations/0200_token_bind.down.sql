-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- The down part of 0200_token_bind.sql (AP MobileApp v1.7, Block 22;
-- docs/store.md section 5, "Migrations"): massimo store downgrade runs
-- it to take a file back to schema 109. It loses what 0200 added, and
-- only that: each key's public key of its phone, so that every key is a
-- bearer again, and the last refusal of each key.
ALTER TABLE tokens DROP COLUMN bind_key;
ALTER TABLE tokens DROP COLUMN refused_from;
ALTER TABLE tokens DROP COLUMN refused_at;
