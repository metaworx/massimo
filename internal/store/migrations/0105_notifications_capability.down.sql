-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- The down part of 0105_notifications_capability.sql (AP
-- IntegrationLeftovers v1.1, Block 4; docs/store.md section 5,
-- "Migrations"): massimo store downgrade runs it to take a file back to
-- schema 104. It removes notifications from every role's set, from every
-- integration's maximum, the list's other entries kept in their order,
-- and from the capabilities disabled for every role; it loses which
-- roles, maxima and switch-offs held it, and only that. A binary of 104
-- notifies by preferences, as before 0105.
DELETE FROM role_capabilities WHERE capability = 'notifications';
UPDATE integrations SET max_caps = (
    SELECT json_group_array(value ORDER BY key) FROM json_each(integrations.max_caps) WHERE value <> 'notifications')
WHERE EXISTS (SELECT 1 FROM json_each(integrations.max_caps) WHERE value = 'notifications');
DELETE FROM capabilities_disabled WHERE capability = 'notifications';
