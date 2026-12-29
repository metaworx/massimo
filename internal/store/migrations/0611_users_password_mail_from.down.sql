-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- The down part of 0611_users_password_mail_from.sql (AP Mail v1.0, Block
-- 11; docs/store.md section 5, "Migrations"): massimo store downgrade runs
-- it to take a file back to schema 610.
--
-- Lost: which users' passwords still wait for the mail settings.
ALTER TABLE users DROP COLUMN password_mail_from;
