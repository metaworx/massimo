-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- min_reader: 202
--
-- The role guest loses configure (docs/store.md section 6): a guest reads
-- and sets temperatures, and changes no week programme, no room's or
-- device's settings and marks no new batteries. Only where the role still
-- holds exactly its seeded capabilities, read, setpoint and configure: an
-- owner who changed what a guest may do decided it, and an upgrade does
-- not change that, as 0012 did not.
--
-- No row's version or updated_at changes, as 0105 changed none: a raised
-- version would name the role as set up by somebody (opensetup.go).
-- min_reader stays: a binary for 202 or later reads the set like any
-- other.
DELETE FROM role_capabilities
WHERE capability = 'configure'
  AND role_id = (SELECT r.id FROM roles r
    WHERE r.key = 'guest' AND r.deleted_at IS NULL
      AND (SELECT count(*) FROM role_capabilities c WHERE c.role_id = r.id) = 3
      AND (SELECT count(*) FROM role_capabilities c
           WHERE c.role_id = r.id AND c.capability IN ('configure', 'read', 'setpoint')) = 3);
