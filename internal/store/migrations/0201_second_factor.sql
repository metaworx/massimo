-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- min_reader: 201
--
-- A second factor (AP SecondFactor v1.1, Block 1; docs/store.md section
-- 6, "The second factor"). user_factors is a user's factor, one at most:
-- kind 'totp'; secret, the secret of its codes, and recovery_key, the 32
-- random bytes under which its recovery codes are kept, both sealed under
-- opaque.key with the row's uuid as additional data (D65-B); last_step,
-- the newest time step a code was taken for, below which none is taken
-- again; failures, the wrong codes in a row, 30 of which close the factor
-- to codes (D75-C). recovery_codes are its single-use codes, each as the
-- HMAC-SHA-256 under recovery_key, in hex, used_at set once it was taken.
-- roles.second_factor is 1 for a role that requires a factor (D69-A);
-- tokens.factor is 1 for a token that passed one (D61-A).
--
-- It raises min_reader (D74-A): a binary from before it reads none of
-- this and would sign a user in with the password alone, so it must not
-- open the file. The second number of 0.19's block; its down part drops
-- the factors.
CREATE TABLE user_factors (
    id           INTEGER PRIMARY KEY,
    uuid         TEXT    NOT NULL UNIQUE,
    user_id      INTEGER NOT NULL UNIQUE REFERENCES users (id) ON DELETE CASCADE,
    kind         TEXT    NOT NULL CHECK (kind IN ('totp')),
    secret       TEXT    NOT NULL,            -- sealed, the row's uuid its additional data
    recovery_key TEXT    NOT NULL,            -- sealed, as secret
    last_step    INTEGER NOT NULL DEFAULT 0,  -- the newest time step taken
    failures     INTEGER NOT NULL DEFAULT 0,  -- wrong codes in a row
    created_at   TEXT    NOT NULL,
    version      INTEGER NOT NULL DEFAULT 1,
    origin       TEXT    NOT NULL DEFAULT ''
);
CREATE TABLE recovery_codes (
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    mac     TEXT    NOT NULL,                 -- HMAC-SHA-256 of the code under the factor's recovery_key, hex
    used_at TEXT,                             -- NULL until the code is taken
    PRIMARY KEY (user_id, mac)
);
ALTER TABLE roles ADD COLUMN second_factor INTEGER NOT NULL DEFAULT 0;
ALTER TABLE tokens ADD COLUMN factor INTEGER NOT NULL DEFAULT 0;
