-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- The down part of 0202_second_factor_marks.sql (AP SecondFactor v1.12,
-- Block 13; docs/store.md section 5, "Migrations"): massimo store
-- downgrade runs it to take a file back to schema 201. It must not ask
-- less than 202 did: every role, the integration's left out, that holds a
-- marked capability, or one that includes a marked one (the server's
-- includes, written out below), requires the factor in their place, and
-- so does the owner's where anything is marked.
--
-- Lost: which capabilities were marked, a role requiring the factor in
-- their place; the one-time codes, so that a user a reset locked to a
-- code signs in with the password alone unless their role requires a
-- factor, and a user with a code in place of a password cannot sign in
-- until a password is set; and who had the sign-in through a provider ask
-- the second factor.
ALTER TABLE roles ADD COLUMN second_factor INTEGER NOT NULL DEFAULT 0;
UPDATE roles SET second_factor = 1
    WHERE key <> 'integration' AND id IN (SELECT role_id FROM role_capabilities
        WHERE capability IN (SELECT capability FROM capabilities_second_factor)
            OR capability IN ('update', 'reboot') AND EXISTS (SELECT 1 FROM capabilities_second_factor WHERE capability = 'restart')
            OR capability = 'backup.server' AND EXISTS (SELECT 1 FROM capabilities_second_factor WHERE capability = 'backup.retry'));
UPDATE roles SET second_factor = 1
    WHERE key = 'owner' AND EXISTS (SELECT 1 FROM capabilities_second_factor);
ALTER TABLE users DROP COLUMN factor_begun;
ALTER TABLE users DROP COLUMN provider_2fa;
DROP TABLE setup_codes;
DROP TABLE capabilities_second_factor;
