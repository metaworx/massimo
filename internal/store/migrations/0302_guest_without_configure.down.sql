-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- The down part of 0302_guest_without_configure.sql changes nothing: a
-- guest's set of read and setpoint may as well be one an owner narrowed,
-- and a downgrade gives nobody a capability. An owner who wants a guest
-- to configure there adds it to the role.
SELECT 1;
