-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- min_reader: 24
--
-- The code of a server backup's and of a copy's error (AP ErrorCauses
-- v1.0, Block 3, D3-A; docs/store.md section 5, "Migrations", and
-- "Server backups"), the seventh number of main's block, after
-- 0105_notifications_capability (docs/store.md, "Two lines of releases"):
-- beside error, which keeps its English text for the command line,
-- error_code names what the error is, lower-case words joined by _, and
-- error_params holds the values the code's text names, as a JSON object,
-- which the page says in its language. '' and '{}' where the error has
-- no code, and for every row of before, which keeps its text alone.
--
-- Additive: columns with defaults. A binary for 24 to 105 reads the file
-- and writes its rows without them; its change of a row's error leaves
-- the code and the params of the error before beside the new text, until
-- a binary since 106 writes the row again. A row without an error has no
-- code, whatever the columns hold.
ALTER TABLE server_backups ADD COLUMN error_code TEXT NOT NULL DEFAULT '';
ALTER TABLE server_backups ADD COLUMN error_params TEXT NOT NULL DEFAULT '{}';
ALTER TABLE server_backup_copies ADD COLUMN error_code TEXT NOT NULL DEFAULT '';
ALTER TABLE server_backup_copies ADD COLUMN error_params TEXT NOT NULL DEFAULT '{}';
