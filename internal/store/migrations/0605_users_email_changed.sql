-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- min_reader: 405
--
-- users.email_changed_at (AP Mail v1.0, Block 6; docs/store.md section 6):
-- when the user's address in effect last changed, NULL where it never did.
-- An address verified before the column existed changed then at the latest.
-- Additive, so min_reader stays 405.
ALTER TABLE users ADD COLUMN email_changed_at TEXT;
UPDATE users SET email_changed_at = email_verified_at WHERE email_verified_at IS NOT NULL;
