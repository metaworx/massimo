-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- min_reader: 305
--
-- The outbox of account mail (AP Mail v1.0, Block 3; docs/store.md
-- section 5): one row per mail queued, sent by one worker. It adds a table
-- only, so min_reader stays 305: a binary for 305 does not know it and
-- reads and writes the rest as before. A mail's body is sealed, the row's
-- uuid its additional data, and erased once the mail is sent or given up.
-- The table is never restored: a restore must not send old mail.
CREATE TABLE mail_outbox (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    uuid       TEXT    NOT NULL UNIQUE,
    message_id TEXT    NOT NULL,             -- the Message-ID of every try (D16-A)
    kind       TEXT    NOT NULL,             -- what the mail is, such as test
    class      INTEGER NOT NULL,             -- 0: security notice; 1: any other; 2: password reset
    recipient  TEXT    NOT NULL DEFAULT '',  -- the address; "" for a test mail
    user_id    INTEGER REFERENCES users (id) ON DELETE SET NULL,
    body       TEXT    NOT NULL DEFAULT '',  -- sealed; "" once sent or given up
    state      TEXT    NOT NULL CHECK (state IN ('queued', 'sending', 'sent', 'failed', 'cancelled')),
    tries      INTEGER NOT NULL DEFAULT 0,   -- the sends that failed, a configuration fault not counted
    reply_code INTEGER NOT NULL DEFAULT 0,   -- the last reply's; 0 where there was none
    expires_at TEXT,                         -- of its link; NULL for none
    give_up_at TEXT    NOT NULL,             -- the 24 h, put off by what the mail waited for a limit or a paused outbox
    held_since TEXT,                         -- waiting for a limit or a paused outbox since; NULL when not
    next_try   TEXT    NOT NULL,
    sent_at    TEXT,
    created_at TEXT    NOT NULL,
    updated_at TEXT    NOT NULL
);
CREATE INDEX mail_outbox_state ON mail_outbox (state);
CREATE INDEX mail_outbox_user ON mail_outbox (user_id);
