-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- The down part of 0302_apartments.sql (AP Apartments v1.4, Block 4;
-- docs/store.md section 5, "Migrations"): massimo store downgrade runs it
-- to take a file back to schema 301. It drops the three tables of the
-- apartments with their rooms and their stays, the column tz_rules of
-- the Cubes (their last time-zone rules), and removes the
-- capability apartments from every role's set, from the capabilities
-- disabled for every role and from those that ask for a second factor;
-- it loses them and which roles held it, and only that. A binary for 301
-- keeps no apartments either way, and does not know the capability.
DROP TABLE apartment_users;

DROP TABLE apartment_rooms;

DROP TABLE apartments;

ALTER TABLE cubes DROP COLUMN tz_rules;

DELETE FROM role_capabilities WHERE capability = 'apartments';

DELETE FROM capabilities_disabled WHERE capability = 'apartments';

DELETE FROM capabilities_second_factor WHERE capability = 'apartments';
