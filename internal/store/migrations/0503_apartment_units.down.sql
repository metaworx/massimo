-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- The down part of 0503_apartment_units.sql (AP HeatSource v1.3, Block 9;
-- docs/store.md section 5, "Migrations"): massimo store downgrade runs it
-- to take a file back to schema 502. It drops the apartment_units table;
-- it loses which units were in which apartment, and only that.

DROP TABLE apartment_units;
