-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- Undoes 0301_config_runs.sql: the runs kept are lost, and only that.
DROP TABLE config_run_values;

DROP INDEX config_runs_command;

DROP INDEX config_runs_cube;

DROP TABLE config_runs;
