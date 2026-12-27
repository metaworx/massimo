-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- min_reader: 305
--
-- users.email_release_due (AP Mail v1.0, Block 6; docs/store.md section 6):
-- 1 while the address before is still to be mailed the link that drops it
-- at once. Additive, 0 where not written, so min_reader stays 305.
ALTER TABLE users ADD COLUMN email_release_due INTEGER NOT NULL DEFAULT 0;
