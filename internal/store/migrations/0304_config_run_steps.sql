-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- min_reader: 303
--
-- A Cube's restore as a run (AP HouseSettings v1.16, Block 8;
-- docs/store.md section 5): the run's row in config_runs, of the kind
-- restore, with what it restores, and one row per step.
--
-- config_run_restores holds the backup restored as JSON, the plan's
-- options, the hash of the file's configuration, which becomes the backup
-- reference once every step is accepted, the plan's hash, its radio
-- commands, the backup taken before the restore (NULL for none; a plain
-- number, the backup may be pruned) and whether it was aborted and still
-- has a move to finish.
--
-- config_run_steps holds no command lines: a step is planned again at its
-- turn. kind is clock, portal, names, move, device or state; device a
-- radio address or ''; room the step's room; text what the plan said;
-- state and why how far it got; attempts the commands queued with it; data,
-- JSON, what the plan saw and what a judgement needs after a restart.
--
-- Additive: two tables, nothing changed. A binary for 303 or later opens
-- the file and leaves the rows; one from before this migration finds a run
-- of the kind restore without values and ends it without sending anything.
-- The down part drops the two tables, and with them only the restores'
-- steps.
CREATE TABLE config_run_restores (
    run_id           INTEGER PRIMARY KEY REFERENCES config_runs (id) ON DELETE CASCADE,
    backup           TEXT    NOT NULL,
    options          TEXT    NOT NULL,
    hash             TEXT    NOT NULL,
    plan             TEXT    NOT NULL,
    radio_commands   INTEGER NOT NULL DEFAULT 0,
    before_backup_id INTEGER,
    aborting         INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE config_run_steps (
    run_id   INTEGER NOT NULL REFERENCES config_runs (id) ON DELETE CASCADE,
    pos      INTEGER NOT NULL,
    kind     TEXT    NOT NULL,
    device   TEXT    NOT NULL DEFAULT '',
    room     INTEGER NOT NULL DEFAULT 0,
    text     TEXT    NOT NULL,
    state    TEXT    NOT NULL,
    why      TEXT    NOT NULL DEFAULT '',
    attempts INTEGER NOT NULL DEFAULT 0,
    data     TEXT    NOT NULL DEFAULT '{}',
    PRIMARY KEY (run_id, pos)
);
