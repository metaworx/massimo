-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- min_reader: 24
--
-- An API key bound to the phone that made it (AP MobileApp v1.7, Block
-- 22, D147-E; docs/store.md section 6, "The life of a key"):
-- tokens.bind_key is the public key of the key pair the phone keeps in
-- its Keystore, an SPKI in base64url, P-256 alone, NULL for every key
-- that is no phone's and for every session, which follows its key's at
-- each request; the server checks the phone's signature against it
-- (internal/server/keyproof.go) and holds no secret of the phone's.
-- tokens.refused_from and tokens.refused_at are the address and the time
-- of the last request of a key, or of its session, refused for a missing
-- or wrong signature or for an address outside the key's list (D150-F),
-- written at most once a minute per key, NULL until one is refused.
-- The first number of 0.19's block, after 0109_token_manages, which
-- closed 0.18's (docs/store.md, "Two lines of releases"). Additive,
-- columns NULL where not written: a binary for 24 to 109 reads the file
-- and takes a bound key as any key, its signature not asked for, so that
-- going back to such a binary loosens what this one holds (D155-C). No
-- index: the columns are read on a token's row the server has found.
ALTER TABLE tokens ADD COLUMN bind_key TEXT;
ALTER TABLE tokens ADD COLUMN refused_from TEXT;
ALTER TABLE tokens ADD COLUMN refused_at TEXT;
