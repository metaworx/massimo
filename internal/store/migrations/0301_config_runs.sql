-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- min_reader: 202
--
-- The settings runs kept across a restart (AP HouseSettings v1.5, Block 3;
-- docs/store.md section 5): per Cube one run, finished ones too, with what
-- it sends, field by field, so that a server that stops or is killed in
-- the middle of a run knows what it had sent and goes on with it. The
-- next run of the Cube takes the row's place.
--
-- A run goes with its Cube's row (ON DELETE CASCADE; a Cube removed is
-- only marked, and its run is ended by RemoveCube). command_id is the
-- run's request, which a start must not drop while the run is live.
-- user_id and token_id are plain numbers, as in commands, so that a run of
-- a user who is gone stays readable; token_id names an API key alone.
-- A call through an integration for one of its users leaves identity_id
-- (user_identities), its level and installation id, as commands keep none
-- of them; forced is a value sent whatever the device shows.
-- real_user_id is the real user of the starting call, NULL for none. A
-- restore of the server's users or integrations ends the live runs, as
-- their user and token ids may be somebody else's after it.
-- started, ended and alive are times; idle is the seconds the run has sent
-- nothing for, counted on the server's clock.
--
-- id is never given out twice: a run that is set live again keeps its
-- uuid, and a late write of the row before must not reach it.
--
-- A value row is one field of one thermostat, in the order the run sends
-- them (pos): old and new as JSON, was what the thermostat showed right
-- before the field was sent, and what the run has made of it since.
--
-- Additive: two tables and two indexes, nothing changed. A binary for 202
-- or later opens the file, neither resumes nor locks, and leaves the rows.
-- The down part drops the tables, and with them only the runs.
CREATE TABLE config_runs (
    id         INTEGER PRIMARY KEY AUTOINCREMENT, -- never given out twice
    uuid       TEXT    NOT NULL UNIQUE,
    cube_id    INTEGER NOT NULL REFERENCES cubes (id) ON DELETE CASCADE,
    kind       TEXT    NOT NULL,
    state      TEXT    NOT NULL,
    why        TEXT    NOT NULL DEFAULT '',
    command_id INTEGER REFERENCES commands (id) ON DELETE SET NULL,
    user_id    INTEGER,
    token_id    INTEGER,
    identity_id INTEGER,
    real_user_id INTEGER,
    level       TEXT    NOT NULL DEFAULT '',
    instance    TEXT    NOT NULL DEFAULT '',
    started    TEXT    NOT NULL,
    ended      TEXT,
    alive      TEXT    NOT NULL,
    idle       INTEGER NOT NULL DEFAULT 0
);

CREATE UNIQUE INDEX config_runs_cube ON config_runs (cube_id);

CREATE INDEX config_runs_command ON config_runs (command_id) WHERE command_id IS NOT NULL;

CREATE TABLE config_run_values (
    run_id    INTEGER NOT NULL REFERENCES config_runs (id) ON DELETE CASCADE,
    pos       INTEGER NOT NULL,
    room      INTEGER NOT NULL,
    device    TEXT    NOT NULL,
    field     TEXT    NOT NULL,
    old       TEXT    NOT NULL,
    new       TEXT    NOT NULL,
    was       TEXT    NOT NULL DEFAULT 'null',
    state     TEXT    NOT NULL,
    why       TEXT    NOT NULL DEFAULT '',
    attempts  INTEGER NOT NULL DEFAULT 0,
    partial   INTEGER NOT NULL DEFAULT 0,
    resent    INTEGER NOT NULL DEFAULT 0,
    restarted INTEGER NOT NULL DEFAULT 0,
    cut_at    TEXT,
    sent_at   TEXT,
    stale     INTEGER NOT NULL DEFAULT 0,
    forced    INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (run_id, pos)
);
