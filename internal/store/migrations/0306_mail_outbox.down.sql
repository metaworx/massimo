-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- The down part of 0306_mail_outbox.sql (AP Mail v1.0, Block 3;
-- docs/store.md section 5, "Migrations"): massimo store downgrade runs it
-- to take a file back to schema 305.
--
-- Lost: the mails queued and not sent, and the record of those sent.
DROP TABLE mail_outbox;
