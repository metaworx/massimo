-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- min_reader: 405
--
-- users.email_old_identity (AP Mail v1.0, Block 6; docs/store.md section 6):
-- the identity through whose provider the address before was verified, so
-- that it goes with that identity too. No foreign key, as email_identity.
-- Additive, so min_reader stays 405.
ALTER TABLE users ADD COLUMN email_old_identity INTEGER;
