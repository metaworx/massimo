-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- The down part of 0106_server_backup_errors.sql (AP ErrorCauses v1.0,
-- Block 3; docs/store.md section 5, "Migrations"): massimo store
-- downgrade runs it to take a file back to schema 105. It loses what
-- 0106 added, and only that: the codes and the params of the server
-- backups' and their copies' errors. The errors' texts stay, which a
-- binary of 105 shows, and a binary of 106 that opens the file again
-- shows them alone.
ALTER TABLE server_backups DROP COLUMN error_code;
ALTER TABLE server_backups DROP COLUMN error_params;
ALTER TABLE server_backup_copies DROP COLUMN error_code;
ALTER TABLE server_backup_copies DROP COLUMN error_params;
