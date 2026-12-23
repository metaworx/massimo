-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- min_reader: 202
--
-- A browser takes its session to the home address (AP ServerTrust, Block
-- 14, D46-B, D52-A; docs/store.md section 6): a session of a sign-in holds
-- the hash of its handover token (handover_hash, never the token) and the
-- time it ends (handover_expires_at), both NULL while it holds none; a
-- password change empties them. handed_over marks the session an exchange
-- made, which gets no handover token of its own. The fifth number of
-- 0.19's block. Additive, the columns NULL or 0 where not written: a
-- binary for 202 reads the file, writes passwords without emptying a hash,
-- and has no exchange, so that after a rollback to one and back a token of
-- before lives out its four hours at most.
ALTER TABLE tokens ADD COLUMN handover_hash TEXT;
ALTER TABLE tokens ADD COLUMN handover_expires_at TEXT;
ALTER TABLE tokens ADD COLUMN handed_over INTEGER NOT NULL DEFAULT 0;
CREATE UNIQUE INDEX tokens_handover_hash ON tokens (handover_hash) WHERE handover_hash IS NOT NULL;
