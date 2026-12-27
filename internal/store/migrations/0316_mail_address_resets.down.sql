-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- The down part of 0316_mail_address_resets.sql (AP Mail v1.0, Block 6;
-- docs/store.md section 5, "Migrations"): massimo store downgrade runs it
-- to take a file back to schema 315.
--
-- Lost: the counting's resets of the last day.
DROP TABLE mail_address_resets;
