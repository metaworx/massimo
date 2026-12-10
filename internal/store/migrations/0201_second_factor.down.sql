-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- The down part of 0201_second_factor.sql (AP SecondFactor v1.1, Block 1;
-- docs/store.md section 5, "Migrations"): massimo store downgrade runs it
-- to take a file back to schema 200. It loses what 0201 added, and only
-- that: every user's second factor with its recovery codes, which roles
-- require one, and which tokens passed one. A user who had a factor then
-- signs in with the password alone.
DROP TABLE recovery_codes;
DROP TABLE user_factors;
ALTER TABLE roles DROP COLUMN second_factor;
ALTER TABLE tokens DROP COLUMN factor;
