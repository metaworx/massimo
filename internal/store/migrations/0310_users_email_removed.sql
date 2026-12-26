-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- min_reader: 305
--
-- users.email_removed (AP Mail v1.0, Block 6; docs/store.md section 6):
-- 1 where the user's address was removed and none was set since, so that
-- no sign-in provider fills one in again. Additive, 0 where not written,
-- so min_reader stays 305.
ALTER TABLE users ADD COLUMN email_removed INTEGER NOT NULL DEFAULT 0;
