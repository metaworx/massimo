-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- The down part of 0306_units_capabilities.sql (AP HeatSource v1.3,
-- Block 2; docs/store.md section 5, "Migrations"): massimo store downgrade
-- runs it in a downgrade below schema 305, the file's min_reader, and not
-- in one to 305, which finds nothing to do. It removes units.read and
-- units.control from every role's set, from every integration's maximum,
-- the list's other entries kept in their order, from the capabilities
-- disabled for every role and from those that ask for a second factor; it
-- loses them and which roles, maxima, switch-offs and marks held them, and
-- only that. A binary for 305 has no units.
DELETE FROM role_capabilities WHERE capability IN ('units.read', 'units.control');
UPDATE integrations SET max_caps = (
    SELECT json_group_array(value ORDER BY key) FROM json_each(integrations.max_caps)
        WHERE value NOT IN ('units.read', 'units.control'))
WHERE EXISTS (SELECT 1 FROM json_each(integrations.max_caps) WHERE value IN ('units.read', 'units.control'));
DELETE FROM capabilities_disabled WHERE capability IN ('units.read', 'units.control');
DELETE FROM capabilities_second_factor WHERE capability IN ('units.read', 'units.control');
