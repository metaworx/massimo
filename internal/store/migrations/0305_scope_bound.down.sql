-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- The down part of 0305_scope_bound.sql (AP Apartments v1.4, Block 9,
-- part 9a; docs/store.md section 5, "Migrations"): massimo store downgrade
-- runs it to take a file back to schema 304. It drops the copies of the
-- makers' scopes, the two flags of the users and the guest flag of the
-- roles; it loses which users were bound by their makers, which were
-- scoped, and which roles were guest roles, and only that. A binary for
-- 304 knows no scope, so every user has its role's whole reach there.
DROP TABLE user_bounds;

ALTER TABLE users DROP COLUMN scoped;

ALTER TABLE users DROP COLUMN bound_by_maker;

ALTER TABLE roles DROP COLUMN guest;
