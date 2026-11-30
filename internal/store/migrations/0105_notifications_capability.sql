-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- min_reader: 24
--
-- The capability notifications (AP IntegrationLeftovers v1.1, Block 4,
-- D7-C, D11-A, D12-A, D16-A; docs/store.md section 6): being told, by
-- Web Push and on the event streams, with one's own subscriptions and the
-- rules of what notifies, which preferences gave until now; preferences
-- keeps one's settings alone. The sixth number of main's block, after
-- 0104_push_identity (docs/store.md, "Two lines of releases").
--
-- notifications goes wherever preferences is, so that whoever is told
-- today still is and nobody else: every role whose set holds
-- preferences, by default manager, operator, viewer and the role
-- integration, a role of the owner's alike (guest and integration-v0
-- hold neither, and owner holds every capability by code); every
-- integration's maximum that holds preferences, the list sorted as the
-- store writes it (roles.go, normalCaps); and where preferences is
-- disabled for every role, notifications is too, at the same time and by
-- the same user. No row's version or updated_at changes, as 0022 and
-- 0103 changed none: a raised version would name every default role in
-- the first regular user's open_setup (opensetup.go, roleSetUp).
--
-- Additive: it adds rows and entries of a list, and drops nothing. A
-- binary for 24 to 104 reads the file and ignores the capability it does
-- not know, which none of its routes asks and its ceiling drops from a
-- maximum; it lets subscribe and notifies by preferences, as before,
-- which is its code's, not the file's. A raise of min_reader would make
-- every rollback to 0.17 or to 104 a downgrade and keep nothing out: the
-- down part removes notifications, and that binary notifies by
-- preferences either way.
INSERT OR IGNORE INTO role_capabilities (role_id, capability)
SELECT role_id, 'notifications' FROM role_capabilities WHERE capability = 'preferences';
UPDATE integrations SET max_caps = (
    SELECT json_group_array(value ORDER BY value) FROM (
        SELECT value FROM json_each(integrations.max_caps)
        UNION SELECT 'notifications'))
WHERE EXISTS (SELECT 1 FROM json_each(integrations.max_caps) WHERE value = 'preferences');
INSERT OR IGNORE INTO capabilities_disabled (capability, disabled_at, disabled_by)
SELECT 'notifications', disabled_at, disabled_by FROM capabilities_disabled WHERE capability = 'preferences';
