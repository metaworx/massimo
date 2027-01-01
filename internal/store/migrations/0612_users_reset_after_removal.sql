-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- min_reader: 405
-- Reset by mail after a removal of all passwords (AP IncidentTools v1.4,
-- Block 13). reset_removed_at is when the removal marked the account, NULL
-- for no mark; reset_before is the cut-off of that mark, before which the
-- address in effect must have been confirmed, NULL for no reset by mail.
ALTER TABLE users ADD COLUMN reset_removed_at TEXT;
ALTER TABLE users ADD COLUMN reset_before TEXT;
