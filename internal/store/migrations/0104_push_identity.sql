-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- min_reader: 24
--
-- A push subscription made through an integration for one of its users
-- names the identity it was made through and the installation id of its
-- call (AP IntegrationLeftovers v1.0, Block 1, D1-A, D2-A; docs/store.md
-- section 5, push_subscriptions), so that the end of that link removes
-- it: push_subscriptions.identity_id is the integration's identity of
-- user_identities the call acted through, NULL for every other row, and
-- instance_id the installation id the call came with, '' for every
-- other row. The fifth number of main's block, after 0103_server_backups
-- (docs/store.md, "Two lines of releases").
--
-- A row whose user is not its key's user was made through an
-- integration for one of its users, and only such a row is: every other
-- caller is its key's user. The rows of before name no identity, so they
-- are removed (D1-A); the integration's next subscription of its
-- endpoint makes the row again, whole.
--
-- Additive: a binary for 24 to 103 reads the file and writes its rows
-- without the columns, and its update of a known endpoint for another
-- caller leaves the columns of the row's maker before, which this binary
-- takes only where the row's key is a key of the identity's integration.
-- A raise of min_reader would keep out no row such a binary makes: it
-- sends to every row by its own rule, which is its code's, not the
-- file's. The column's foreign key goes with it in the down part, which
-- drops it after its index.
ALTER TABLE push_subscriptions ADD COLUMN identity_id INTEGER REFERENCES user_identities (id) ON DELETE CASCADE;
ALTER TABLE push_subscriptions ADD COLUMN instance_id TEXT NOT NULL DEFAULT '';
CREATE INDEX push_subscriptions_identity ON push_subscriptions (identity_id);
DELETE FROM push_subscriptions WHERE user_id <> (SELECT t.user_id FROM tokens t WHERE t.id = push_subscriptions.token_id);
