-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- min_reader: 202
--
-- A second factor required by a capability (AP SecondFactor v1.12, Block
-- 13, D98-C; docs/store.md section 6, "The second factor").
-- capabilities_second_factor are the capabilities that need a factor,
-- once for all roles: a session that has given none has them off.
-- It takes the place of roles.second_factor, 0201's flag per role, which
-- is dropped; no release has it, and what was switched on is not carried
-- over, since a capability marked would require the factor of every role
-- that holds it.
--
-- setup_codes is the one-time code of a user, one at most (Block 14):
-- uuid names that one code; key, 32 random bytes sealed under opaque.key
-- with the uuid as additional data, and mac, the code's HMAC-SHA-256 under
-- them in hex, so that a copy of massimo.db cannot be searched; failures,
-- the wrong codes in a row; at_sign_in, 1 where a reset locks the password
-- sign-in to the code; replaces_password, 1 where the code stands in place
-- of the password (Block 23).
-- users.provider_2fa is 1 where a sign-in through a provider asks the
-- user's second factor (Block 24); users.factor_begun is 1 once a factor
-- or a code has been made for the user, and never goes back (Block 22).
--
-- A session without a parent key loses its mark where its user has no
-- factor, or has a provider's account: a build of 201 marked a provider's
-- session without a code, and the row does not say which sign-in made it.
--
-- It raises min_reader (D74-A): a binary for 201 reads neither the marks
-- nor a reset's lock on the password, and so asks less than this one,
-- and its queries name the dropped column. The third number of 0.19's
-- block.
CREATE TABLE capabilities_second_factor (
    capability TEXT    NOT NULL,
    set_at     TEXT    NOT NULL,
    set_by     INTEGER REFERENCES users (id),
    PRIMARY KEY (capability)
);
CREATE TABLE setup_codes (
    user_id           INTEGER PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    uuid              TEXT    NOT NULL UNIQUE,
    key               TEXT    NOT NULL,            -- sealed, the row's uuid its additional data
    mac               TEXT    NOT NULL,            -- HMAC-SHA-256 of the code under key, hex
    expires_at        TEXT    NOT NULL,
    failures          INTEGER NOT NULL DEFAULT 0,  -- wrong codes in a row
    at_sign_in        INTEGER NOT NULL DEFAULT 0,  -- 1: the password signs in only with it
    replaces_password INTEGER NOT NULL DEFAULT 0,  -- 1: it stands in place of the password
    created_at        TEXT    NOT NULL
);
ALTER TABLE users ADD COLUMN provider_2fa INTEGER NOT NULL DEFAULT 0;
ALTER TABLE users ADD COLUMN factor_begun INTEGER NOT NULL DEFAULT 0;
UPDATE users SET factor_begun = 1 WHERE id IN (SELECT user_id FROM user_factors);
ALTER TABLE roles DROP COLUMN second_factor;
UPDATE tokens SET factor = 0
    WHERE kind = 'session' AND parent_id IS NULL
        AND (user_id NOT IN (SELECT user_id FROM user_factors)
            OR user_id IN (SELECT effective_user_id FROM user_identities WHERE provider_id IS NOT NULL));
