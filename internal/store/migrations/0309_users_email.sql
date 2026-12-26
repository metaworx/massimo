-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- min_reader: 305
--
-- A user's e-mail address (AP Mail v1.0, Block 6; docs/store.md section
-- 6): the one in effect with the time it was verified, the one that waits
-- for its verification, and the one before with its end, which receives
-- notices until then. auth_providers.email_counts says whether an address
-- the provider vouches for counts as verified, on unless switched off.
-- The addresses are content columns: no index, no filter, matched in Go.
-- Additive, the columns '' and NULL where not written, so min_reader stays
-- 305: a binary for 305 reads the file and writes users and providers
-- without them.
ALTER TABLE users ADD COLUMN email TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN email_verified_at TEXT;
ALTER TABLE users ADD COLUMN email_pending TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN email_old TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN email_old_until TEXT;
ALTER TABLE auth_providers ADD COLUMN email_counts INTEGER NOT NULL DEFAULT 1;
