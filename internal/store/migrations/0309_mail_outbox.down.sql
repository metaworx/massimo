-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- The down part of 0309_mail_outbox.sql (AP Mail v1.0, Block 3;
-- docs/store.md section 5, "Migrations"): massimo store downgrade runs it
-- to take a file back to schema 308.
--
-- Lost: the mails queued and not sent, and the record of those sent.
--
-- The downgrade runs it last of mail's down parts, so that it takes what
-- mail wrote into tables that were there before besides: the mail settings,
-- the smarthost's password, the hold a restore set, and the capability mail.
DROP TABLE mail_outbox;
DELETE FROM settings WHERE key IN ('mail', 'mail.password', 'mail.off_by_restore');
DELETE FROM role_capabilities WHERE capability = 'mail';
DELETE FROM capabilities_disabled WHERE capability = 'mail';
DELETE FROM capabilities_second_factor WHERE capability = 'mail';
