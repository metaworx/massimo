-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- min_reader: 202
--
-- The proxy switch of a Cube (AP Apartments v1.4, Block 8, part 8a;
-- docs/store.md section 5): cubes.proxy_enabled says whether the Cube's
-- proxy listener runs. It runs only where this switch and the setting
-- proxy.enabled are both on (docs/proxy.md). On for every row, so that
-- no Cube loses its proxy by the migration. The fifth number of AP
-- Apartments' block, after 0303_labels. The column is in the restore
-- scope cubes with the rest of the row.

ALTER TABLE cubes ADD COLUMN proxy_enabled INTEGER NOT NULL DEFAULT 1;  -- 1: the Cube's proxy listener may run
