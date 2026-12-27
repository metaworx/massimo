-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- min_reader: 305
--
-- The capabilities units.read and units.control (AP HeatSource v1.3,
-- Block 2, D9-A, D17-A; docs/store.md section 6): the heating units, which
-- an integration bridges, seen and controlled.
--
-- units.read goes to every role whose set holds read, units.control to
-- every role whose set holds setpoint and is no guest role (roles.guest),
-- so that a role of the owner's is covered as the built-in ones are:
-- manager and operator and the role integration get both, viewer and guest
-- units.read alone (owner holds every capability by code). Every
-- integration's maximum gets the two by the same rules, none of them a
-- guest's, the list sorted as the store writes it (roles.go, normalCaps).
-- What is switched off for every role, and what asks for a second factor,
-- comes along (D17-A), so that the upgrade fails closed: where read is
-- switched off or marked, units.read is, and where setpoint is,
-- units.control is, at the same time and by the same user. A switch-off and
-- a mark only restrict, so no guest role is excepted from them. No row's
-- version or updated_at changes, as 0105 changed none.
--
-- Additive: it adds rows and entries of a list, and drops nothing, so it
-- declares what 0305 does.
INSERT OR IGNORE INTO role_capabilities (role_id, capability)
SELECT role_id, 'units.read' FROM role_capabilities WHERE capability = 'read';
INSERT OR IGNORE INTO role_capabilities (role_id, capability)
SELECT c.role_id, 'units.control' FROM role_capabilities c JOIN roles r ON r.id = c.role_id
    WHERE c.capability = 'setpoint' AND r.guest = 0;
UPDATE integrations SET max_caps = (
    SELECT json_group_array(value ORDER BY value) FROM (
        SELECT value FROM json_each(integrations.max_caps)
        UNION SELECT 'units.read'))
WHERE EXISTS (SELECT 1 FROM json_each(integrations.max_caps) WHERE value = 'read');
UPDATE integrations SET max_caps = (
    SELECT json_group_array(value ORDER BY value) FROM (
        SELECT value FROM json_each(integrations.max_caps)
        UNION SELECT 'units.control'))
WHERE EXISTS (SELECT 1 FROM json_each(integrations.max_caps) WHERE value = 'setpoint');
INSERT OR IGNORE INTO capabilities_disabled (capability, disabled_at, disabled_by)
SELECT 'units.read', disabled_at, disabled_by FROM capabilities_disabled WHERE capability = 'read';
INSERT OR IGNORE INTO capabilities_disabled (capability, disabled_at, disabled_by)
SELECT 'units.control', disabled_at, disabled_by FROM capabilities_disabled WHERE capability = 'setpoint';
INSERT OR IGNORE INTO capabilities_second_factor (capability, set_at, set_by)
SELECT 'units.read', set_at, set_by FROM capabilities_second_factor WHERE capability = 'read';
INSERT OR IGNORE INTO capabilities_second_factor (capability, set_at, set_by)
SELECT 'units.control', set_at, set_by FROM capabilities_second_factor WHERE capability = 'setpoint';
