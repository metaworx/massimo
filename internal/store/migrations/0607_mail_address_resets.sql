-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- min_reader: 405
--
-- The addresses confirmed within the last day (AP Mail v1.0, Block 6;
-- docs/store.md section 6): the mails to one before its confirmation count
-- no more into an address's limit. A row holds the address's keyed mark,
-- never the address. A new table, so min_reader stays 405.
CREATE TABLE mail_address_resets (
    mark     TEXT PRIMARY KEY,   -- as a forgotten recipient of mail_outbox
    reset_at TEXT NOT NULL       -- when the address was confirmed
);
