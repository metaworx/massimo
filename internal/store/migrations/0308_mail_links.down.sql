-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- The down part of 0308_mail_links.sql (AP Mail v1.0, Block 5;
-- docs/store.md section 5, "Migrations"): massimo store downgrade runs it
-- to take a file back to schema 307.
--
-- Lost: the links mailed and not yet used, which then open nothing.
DROP TABLE mail_links;
