-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- Undoes 0304_config_run_steps.sql: the restores' steps kept are lost,
-- and the runs of the kind restore with them, which have nothing left.
DROP TABLE config_run_steps;

DROP TABLE config_run_restores;

DELETE FROM config_runs WHERE kind = 'restore';
