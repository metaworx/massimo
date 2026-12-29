-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- min_reader: 405
--
-- The single-use links of account mail (AP Mail v1.0, Block 5;
-- docs/store.md section 5): one row per link that can still be used, its
-- token kept as the SHA-256 alone. A row is removed once its link is
-- used, has expired, is replaced by a newer one of the same kind, or its
-- user is removed or disabled. It adds a table only, so min_reader stays
-- 405: a binary for 405 does not know it and reads and writes the rest as
-- before. The table is never restored: a restore must not make a link
-- valid again.
CREATE TABLE mail_links (
    id                  INTEGER PRIMARY KEY AUTOINCREMENT,
    kind                TEXT    NOT NULL,            -- what the link does: verify, reset, invite
    user_id             INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    address             TEXT    NOT NULL DEFAULT '', -- the address it was mailed to; "" for a kind with none
    hash                TEXT    NOT NULL,            -- SHA-256 of the token, hex
    expires_at          TEXT    NOT NULL,
    password_changed_at TEXT    NOT NULL DEFAULT '', -- the user's when the link was made; "" for none
    registrations       INTEGER NOT NULL DEFAULT 0,  -- the password registrations begun with it
    created_at          TEXT    NOT NULL
);
CREATE INDEX mail_links_user ON mail_links (user_id);
CREATE UNIQUE INDEX mail_links_hash ON mail_links (hash);
