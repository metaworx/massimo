-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- The down part of 0104_push_identity.sql (AP IntegrationLeftovers v1.0,
-- Block 1; docs/store.md section 5, "Migrations"): massimo store
-- downgrade runs it to take a file back to schema 103. It loses what
-- 0104 added, and only that: which identity and which installation made
-- a push subscription through an integration. The row stays, and a
-- binary of 103 sends to it by its own rule, as before 0104; the rows
-- 0104 removed stay removed.
DROP INDEX push_subscriptions_identity;
ALTER TABLE push_subscriptions DROP COLUMN instance_id;
ALTER TABLE push_subscriptions DROP COLUMN identity_id;
