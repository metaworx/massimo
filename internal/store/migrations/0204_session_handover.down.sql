-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- The down part of 0204_session_handover.sql (AP ServerTrust, Block 14;
-- docs/store.md section 5, "Migrations"): massimo store downgrade runs it
-- to take a file back to schema 203.
--
-- Lost: the handover tokens held, so that a browser takes its session home
-- again only after a sign-in, and which sessions were moved home.
DROP INDEX tokens_handover_hash;
ALTER TABLE tokens DROP COLUMN handover_hash;
ALTER TABLE tokens DROP COLUMN handover_expires_at;
ALTER TABLE tokens DROP COLUMN handed_over;
