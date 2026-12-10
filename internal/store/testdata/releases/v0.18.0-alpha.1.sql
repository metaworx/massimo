-- The store that massimo v0.18.0-alpha.1 (410727b8) wrote against the fake Cube,
-- made by tools/store-fixture/make.sh on 2026-12-09: a text dump
-- (sqlite3 .dump) that TestMigratesReleasedStores loads and migrates.
PRAGMA foreign_keys=OFF;
BEGIN TRANSACTION;
CREATE TABLE schema_version (
    version    INTEGER NOT NULL,   -- the migration applied
    min_reader INTEGER NOT NULL,   -- the oldest schema version a binary may be built for and still open this file
    applied_at TEXT    NOT NULL,
    applied_by TEXT    NOT NULL    -- the massimo version string
, down_sql TEXT);
INSERT INTO schema_version VALUES(1,1,'2026-12-09T15:05:51.616Z','massimo v0.18.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(2,1,'2026-12-09T15:05:51.621Z','massimo v0.18.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(3,1,'2026-12-09T15:05:51.622Z','massimo v0.18.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(4,1,'2026-12-09T15:05:51.622Z','massimo v0.18.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(5,1,'2026-12-09T15:05:51.625Z','massimo v0.18.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(6,1,'2026-12-09T15:05:51.625Z','massimo v0.18.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(7,1,'2026-12-09T15:05:51.627Z','massimo v0.18.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(8,1,'2026-12-09T15:05:51.627Z','massimo v0.18.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(9,1,'2026-12-09T15:05:51.629Z','massimo v0.18.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(10,1,'2026-12-09T15:05:51.630Z','massimo v0.18.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(11,1,'2026-12-09T15:05:51.630Z','massimo v0.18.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(12,1,'2026-12-09T15:05:51.630Z','massimo v0.18.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(13,1,'2026-12-09T15:05:51.633Z','massimo v0.18.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(14,1,'2026-12-09T15:05:51.637Z','massimo v0.18.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(15,1,'2026-12-09T15:05:51.638Z','massimo v0.18.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(16,1,'2026-12-09T15:05:51.639Z','massimo v0.18.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(17,1,'2026-12-09T15:05:51.639Z','massimo v0.18.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(18,1,'2026-12-09T15:05:51.640Z','massimo v0.18.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(19,1,'2026-12-09T15:05:51.643Z','massimo v0.18.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(20,1,'2026-12-09T15:05:51.645Z','massimo v0.18.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(21,1,'2026-12-09T15:05:51.649Z','massimo v0.18.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(22,1,'2026-12-09T15:05:51.649Z','massimo v0.18.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(23,1,'2026-12-09T15:05:51.650Z','massimo v0.18.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(24,24,'2026-12-09T15:05:51.719Z','massimo v0.18.0-alpha.1 (go1.26.8, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0024_raise.sql (AP StoreRaise v1.2, Block 3, D1-D;\n-- docs/store.md section 5, "Migrations"): massimo store downgrade runs\n-- it, with foreign keys off and checked before the commit, to take a file\n-- back to schema 23, which a binary built for any earlier version opens\n-- again. Every table has the text of schema 23 again, as\n-- migrations/store.sql held it, and every row a binary for 23 wrote comes\n-- back as it was; what the raised schema added is lost, and so is what\n-- schema 23 cannot hold. A table is made again by copying it to a TEMP\n-- table, dropping it and creating it under its own name and text, so that\n-- sqlite_master is that of schema 23 to the byte.\n--\n-- The losses, which downgrade_test.go (TestRaiseDownLosses) and\n-- docs/store.md ("Migrations") name by their numbers:\n--\n-- L1. log.real_user_id and audit.real_user_id go: who made a row where\n--     an integration acted for a linked user. An audit row keeps the\n--     integration and its user in detail (via, for).\n-- L2. user_identities: a removed identity (deleted_at) is deleted;\n--     updated_at, version and origin go.\n-- L3. An integration''s users are named <key>, <key>.system and\n--     <key>.<the subject''s first 8 characters> again, the whole subject\n--     where another of its users has those 8.\n-- L4. integrations.key is made from the name again, as the approval made\n--     it: where the name changed after the approval, or a -2 told it from\n--     another integration''s, it may differ; where a user that is no\n--     integration''s has that name, -<id> is added.\n-- L5. A removed user is named <name>-del-YYYYMMDD-HHNN of its removal\n--     again, -<id> added where another user removed in that minute, or\n--     one not removed, had that name first.\n-- L6. roles.uuid goes. Of several rows of one key (a role added again\n--     after its removal), the one not removed stays, else the newest\n--     removed; the others go with their capabilities.\n-- L7. cubes.proxy_virtual goes back into cube_options: a row for each\n--     Cube row with the option on, its updated_at and updated_by the\n--     Cube''s; a row with the option off is not made again.\n--\n-- Not lost (D15-C): of several rows of one serial (a Cube added again\n-- after its removal), the one not removed keeps the serial, else the\n-- newest removed; each other, removed, is named <serial>~<its id> in\n-- cubes.serial alone, so that schema 23''s UNIQUE (serial) holds, and\n-- keeps its log, backups, rooms, commands and audit rows. log.serial and\n-- the serials in JSON (log.data, audit.detail) are history and stay as\n-- written. A binary for 23 reads the Cubes not removed alone, and 0024\n-- takes the ~<id> off again.\n-- L8. tokens.revoked_at is deleted_at again, and the old deleted_at,\n--     which no release wrote, is NULL; commands.deleted_at, never\n--     written either, is NULL.\n--\n-- Without loss: the view events and its triggers, the backups'' files\n-- (x'''' for a tombstone), auth_providers.auto_domains comma-separated,\n-- the indexes of schema 23, and the sequences of backups and commands.\n-- What the up part did to the rows of schema 23 stays: the sources its\n-- fill gave rows of a binary before 0009, and the '''' it made of a\n-- last_level outside '''', view, control and admin.\n\n-- What the tables made again need, kept while they are dropped: the\n-- integrations'' keys, the names of the users, the role rows that go, the\n-- Cube rows renamed, and the sequences.\nCREATE TEMP TABLE down_keys (integration_id INTEGER PRIMARY KEY, key TEXT NOT NULL);\nWITH RECURSIVE\n    walk(id, rest, out) AS (\n        SELECT g.id, lower(g.name), '''' FROM integrations g\n        WHERE EXISTS (SELECT 1 FROM users u WHERE u.integration_id = g.id AND u.name = g.uuid || '':'')\n        UNION ALL\n        SELECT id, substr(rest, 2),\n               CASE WHEN substr(rest, 1, 1) BETWEEN ''a'' AND ''z'' OR substr(rest, 1, 1) BETWEEN ''0'' AND ''9'' THEN out || substr(rest, 1, 1)\n                    WHEN out <> '''' AND substr(out, -1) <> ''-'' THEN out || ''-''\n                    ELSE out END\n        FROM walk WHERE rest <> ''''),\n    base(id, key) AS (\n        SELECT id, CASE WHEN length(trim(out, ''-'')) > 40 THEN trim(substr(trim(out, ''-''), 1, 40), ''-'') ELSE trim(out, ''-'') END\n        FROM walk WHERE rest = ''''),\n    ranked(id, key, n) AS (\n        SELECT id, key, row_number() OVER (PARTITION BY key ORDER BY id)\n        FROM (SELECT id, CASE key WHEN '''' THEN ''integration'' ELSE key END AS key FROM base))\nINSERT INTO temp.down_keys (integration_id, key)\nSELECT id, CASE WHEN n = 1 THEN key ELSE key || ''-'' || n END FROM ranked;\nUPDATE temp.down_keys SET key = key || ''-'' || integration_id\nWHERE integration_id > (SELECT min(k.integration_id) FROM temp.down_keys k WHERE k.key = down_keys.key)\n   OR EXISTS (SELECT 1 FROM users u WHERE u.integration_id IS NULL AND u.name IN (down_keys.key, down_keys.key || ''.system''));\nINSERT INTO temp.down_keys (integration_id, key)\nSELECT id, ''request-'' || uuid FROM integrations WHERE id NOT IN (SELECT integration_id FROM temp.down_keys);\n\nCREATE TEMP TABLE down_users (user_id INTEGER PRIMARY KEY, integration_id INTEGER NOT NULL, kind TEXT NOT NULL, name TEXT NOT NULL);\nINSERT OR IGNORE INTO temp.down_users (user_id, integration_id, kind, name)\nSELECT u.id, g.id, ''own'', k.key FROM users u JOIN integrations g ON g.id = u.integration_id JOIN temp.down_keys k ON k.integration_id = g.id\nWHERE u.name = g.uuid || '':'';\nINSERT OR IGNORE INTO temp.down_users (user_id, integration_id, kind, name)\nSELECT u.id, g.id, ''system'', k.key || ''.system'' FROM users u JOIN integrations g ON g.id = u.integration_id JOIN temp.down_keys k ON k.integration_id = g.id\nWHERE u.name = g.uuid || '':system'';\nWITH ranked(user_id, integration_id, key, subject, n) AS (\n    SELECT i.real_user_id, i.integration_id, k.key, lower(i.subject),\n           row_number() OVER (PARTITION BY i.integration_id, substr(lower(i.subject), 1, 8) ORDER BY i.id)\n    FROM user_identities i JOIN temp.down_keys k ON k.integration_id = i.integration_id\n    WHERE i.real_user_id IS NOT NULL AND i.subject IS NOT NULL AND i.subject <> ''system'')\nINSERT OR IGNORE INTO temp.down_users (user_id, integration_id, kind, name)\nSELECT user_id, integration_id, ''user'', key || ''.'' || CASE WHEN n = 1 THEN substr(subject, 1, 8) ELSE subject END FROM ranked;\n\nCREATE TEMP TABLE down_names (user_id INTEGER PRIMARY KEY, name TEXT NOT NULL);\nINSERT INTO temp.down_names (user_id, name)\nSELECT u.id, coalesce(n.name, u.name) || CASE WHEN u.deleted_at IS NULL THEN '''' ELSE ''-del-'' || strftime(''%Y%m%d-%H%M'', u.deleted_at) END\nFROM users u LEFT JOIN temp.down_users n ON n.user_id = u.id;\nUPDATE temp.down_names SET name = name || ''-'' || user_id\nWHERE user_id IN (SELECT user_id FROM (\n    SELECT d.user_id, row_number() OVER (PARTITION BY d.name ORDER BY u.deleted_at IS NOT NULL, u.deleted_at, u.id) AS n\n    FROM temp.down_names d JOIN users u ON u.id = d.user_id) WHERE n > 1);\n\nCREATE TEMP TABLE down_roles (id INTEGER PRIMARY KEY, keep INTEGER NOT NULL);\nINSERT INTO temp.down_roles (id, keep)\nSELECT r.id, (SELECT k.id FROM roles k WHERE k.key = r.key ORDER BY k.deleted_at IS NOT NULL, k.deleted_at DESC, k.id DESC LIMIT 1) FROM roles r;\nDELETE FROM temp.down_roles WHERE id = keep;\n\nCREATE TEMP TABLE down_cubes (id INTEGER PRIMARY KEY);\nINSERT INTO temp.down_cubes (id)\nSELECT c.id FROM cubes c\nWHERE c.id <> (SELECT k.id FROM cubes k WHERE k.serial = c.serial ORDER BY k.deleted_at IS NOT NULL, k.deleted_at DESC, k.id DESC LIMIT 1);\n\nCREATE TEMP TABLE down_sequence AS SELECT name, seq FROM sqlite_sequence WHERE name IN (''backups'', ''commands'');\n\n-- D15-C: the other rows of a serial named <serial>~<id>, cubes.serial alone.\nUPDATE cubes SET serial = serial || ''~'' || id WHERE id IN (SELECT id FROM temp.down_cubes);\n\n-- L6: what the role rows that go leave.\nUPDATE users SET role_id = (SELECT keep FROM temp.down_roles WHERE id = users.role_id) WHERE role_id IN (SELECT id FROM temp.down_roles);\nUPDATE auth_providers SET auto_role_id = (SELECT keep FROM temp.down_roles WHERE id = auth_providers.auto_role_id)\nWHERE auto_role_id IN (SELECT id FROM temp.down_roles);\nDELETE FROM role_capabilities WHERE role_id IN (SELECT id FROM temp.down_roles);\n\n-- 12. auth_providers and commands (L8).\nCREATE TEMP TABLE down_rows AS SELECT * FROM auth_providers;\nDROP TABLE auth_providers;\nCREATE TABLE auth_providers (\n    id            INTEGER PRIMARY KEY,\n    uuid          TEXT    NOT NULL UNIQUE,\n    key           TEXT    NOT NULL,                -- in the routes, as a role''s key\n    name          TEXT    NOT NULL DEFAULT '''',     -- on the sign-in button; '''' shows the key\n    issuer        TEXT    NOT NULL,                -- https://…, its discovery under /.well-known/openid-configuration\n    client_id     TEXT    NOT NULL,\n    client_secret TEXT    NOT NULL DEFAULT '''',\n    scopes        TEXT    NOT NULL DEFAULT ''openid email profile'',\n    auto_create   INTEGER NOT NULL DEFAULT 0,      -- 1: a sign-in without an identity creates the user\n    auto_role_id  INTEGER REFERENCES roles (id),   -- the role of a user created so; NULL: viewer\n    auto_domains  TEXT    NOT NULL DEFAULT '''',     -- the e-mail domains it creates users for, comma-separated; '''': any\n    enabled       INTEGER NOT NULL DEFAULT 1,\n    created_at    TEXT    NOT NULL,\n    updated_at    TEXT    NOT NULL,\n    updated_by    INTEGER REFERENCES users (id),\n    version       INTEGER NOT NULL DEFAULT 1,\n    deleted_at    TEXT,\n    origin        TEXT    NOT NULL DEFAULT ''''\n, groups_claim TEXT NOT NULL DEFAULT ''groups'', allowed_groups TEXT NOT NULL DEFAULT ''[]'');\nINSERT INTO auth_providers (id, uuid, key, name, issuer, client_id, client_secret, scopes, auto_create, auto_role_id, auto_domains, enabled,\n                            created_at, updated_at, updated_by, version, deleted_at, origin, groups_claim, allowed_groups)\nSELECT p.id, p.uuid, p.key, p.name, p.issuer, p.client_id, p.client_secret, p.scopes, p.auto_create, p.auto_role_id,\n       (SELECT coalesce(group_concat(value, '',''), '''') FROM json_each(p.auto_domains)), p.enabled,\n       p.created_at, p.updated_at, p.updated_by, p.version, p.deleted_at, p.origin, p.groups_claim, p.allowed_groups\nFROM temp.down_rows p;\nDROP TABLE temp.down_rows;\nCREATE UNIQUE INDEX auth_providers_key ON auth_providers (key) WHERE deleted_at IS NULL;\n\nCREATE TEMP TABLE down_rows AS SELECT * FROM commands;\nDROP TABLE commands;\nCREATE TABLE "commands" (\n    id              INTEGER PRIMARY KEY AUTOINCREMENT,  -- never given out twice\n    uuid            TEXT    NOT NULL UNIQUE,\n    parent_id       INTEGER REFERENCES commands (id) ON DELETE CASCADE,  -- a step''s request\n    cube_id         INTEGER REFERENCES cubes (id),\n    user_id         INTEGER REFERENCES users (id),                       -- NULL: no authentication, or the server itself\n    token_id        INTEGER REFERENCES tokens (id),\n    idempotency_key TEXT    NOT NULL DEFAULT '''',   -- the client''s Idempotency-Key; '''' after 24 hours\n    action          TEXT    NOT NULL,              -- as audit.action; ''step'' for a step\n    target          TEXT    NOT NULL DEFAULT '''',   -- ''device:0abc12'', ''room:3'', ''user:anna''\n    request         TEXT    NOT NULL DEFAULT ''{}'', -- JSON: the method, the path, the body (secrets removed) and its hash; a step: its key and lines\n    state           TEXT    NOT NULL CHECK (state IN (''queued'', ''sent'', ''acknowledged'', ''failed'', ''dropped'')),\n    status          INTEGER NOT NULL DEFAULT 0,    -- the HTTP status answered; 0 while running, and for a step\n    result          TEXT    NOT NULL DEFAULT ''{}'', -- JSON: the response body; a step: discarded, the budget, the error\n    created_at      TEXT    NOT NULL,\n    updated_at      TEXT    NOT NULL,\n    finished_at     TEXT,\n    version         INTEGER NOT NULL DEFAULT 1,\n    deleted_at      TEXT,\n    origin          TEXT    NOT NULL DEFAULT ''''\n);\nINSERT INTO commands (id, uuid, parent_id, cube_id, user_id, token_id, idempotency_key, action, target, request, state, status, result,\n                      created_at, updated_at, finished_at, version, deleted_at, origin)\nSELECT id, uuid, parent_id, cube_id, user_id, token_id, idempotency_key, action, target, request, state, status, result,\n       created_at, updated_at, finished_at, version, NULL, origin\nFROM temp.down_rows;\nDROP TABLE temp.down_rows;\nCREATE INDEX commands_cube_time ON commands (cube_id, created_at);\nCREATE INDEX commands_key ON commands (user_id, idempotency_key);\nCREATE INDEX commands_parent ON commands (parent_id);\nCREATE INDEX commands_pending ON commands (state, created_at) WHERE state IN (''queued'', ''sent'');\n\n-- 11. tokens (L8).\nCREATE TEMP TABLE down_rows AS SELECT * FROM tokens;\nDROP TABLE tokens;\nCREATE TABLE tokens (\n    id             INTEGER PRIMARY KEY,\n    uuid           TEXT    NOT NULL UNIQUE,\n    user_id        INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,\n    kind           TEXT    NOT NULL CHECK (kind IN (''session'', ''api'')),\n    hash           TEXT    NOT NULL UNIQUE,      -- SHA-256 of the token, hex; the token itself is never stored\n    label          TEXT    NOT NULL DEFAULT '''',  -- ''MASSIMO_API_TOKEN'', ''Loxone'', ''Firefox on the laptop''\n    created_at     TEXT    NOT NULL,\n    expires_at     TEXT,                         -- NULL: never (API keys); sessions: moved on every use\n    last_used_at   TEXT,\n    last_used_from TEXT    NOT NULL DEFAULT '''',  -- the client''s address\n    revoked_at     TEXT,\n    version        INTEGER NOT NULL DEFAULT 1,\n    deleted_at     TEXT,\n    origin         TEXT    NOT NULL DEFAULT ''''\n);\nINSERT INTO tokens (id, uuid, user_id, kind, hash, label, created_at, expires_at, last_used_at, last_used_from, revoked_at, version, deleted_at, origin)\nSELECT id, uuid, user_id, kind, hash, label, created_at, expires_at, last_used_at, last_used_from, deleted_at, version, NULL, origin\nFROM temp.down_rows;\nDROP TABLE temp.down_rows;\nCREATE INDEX tokens_user ON tokens (user_id);\n\n-- 10. cubes and cube_options (L7).\nCREATE TABLE cube_options (\n    cube_id       INTEGER PRIMARY KEY REFERENCES cubes (id) ON DELETE CASCADE,\n    proxy_virtual INTEGER NOT NULL DEFAULT 0,\n    updated_at    TEXT    NOT NULL,\n    updated_by    INTEGER REFERENCES users (id)\n);\nINSERT INTO cube_options (cube_id, proxy_virtual, updated_at, updated_by)\nSELECT id, 1, updated_at, updated_by FROM cubes WHERE proxy_virtual = 1;\nCREATE TEMP TABLE down_rows AS SELECT * FROM cubes;\nDROP TABLE cubes;\nCREATE TABLE cubes (\n    id                 INTEGER PRIMARY KEY,\n    uuid               TEXT    NOT NULL UNIQUE,\n    serial             TEXT    NOT NULL,              -- upper case, as printed on the Cube\n    configured         INTEGER NOT NULL DEFAULT 1,    -- 0: found by discovery, or removed; not served\n    name               TEXT    NOT NULL DEFAULT '''',\n    address            TEXT    NOT NULL DEFAULT '''',   -- host[:port]; '''' with follow_discovery: from discovery\n    follow_discovery   INTEGER NOT NULL DEFAULT 0,    -- the address follows the Cube''s discovery answers\n    proxy_address      TEXT    NOT NULL DEFAULT '''',   -- the server''s listener for this Cube, host[:port]; '''' = :62910 with a single Cube, none with several\n    proxy_serial       TEXT    NOT NULL DEFAULT '''',   -- the serial used in discovery replies; '''' = the Cube''s\n    hidden             TEXT    NOT NULL DEFAULT ''[]'', -- JSON list of radio addresses, as _IGNORE\n    source             TEXT    NOT NULL DEFAULT ''env'' CHECK (source IN (''env'', ''ui'', ''discovery'', ''flag'')),\n    -- what discovery reported last, for GET /api/v1/cubes\n    mac                TEXT    NOT NULL DEFAULT '''',\n    rf_address         TEXT    NOT NULL DEFAULT '''',\n    firmware           TEXT    NOT NULL DEFAULT '''',\n    discovered_address TEXT    NOT NULL DEFAULT '''',\n    first_seen         TEXT,\n    last_seen          TEXT,\n    created_at         TEXT    NOT NULL,\n    updated_at         TEXT    NOT NULL,\n    updated_by         INTEGER REFERENCES users (id),\n    version            INTEGER NOT NULL DEFAULT 1,\n    deleted_at         TEXT,\n    origin             TEXT    NOT NULL DEFAULT '''',\n    UNIQUE (serial)\n);\nINSERT INTO cubes (id, uuid, serial, configured, name, address, follow_discovery, proxy_address, proxy_serial, hidden, source,\n                   mac, rf_address, firmware, discovered_address, first_seen, last_seen, created_at, updated_at, updated_by, version, deleted_at, origin)\nSELECT id, uuid, serial, configured, name, address, follow_discovery, proxy_address, proxy_serial, hidden, source,\n       mac, rf_address, firmware, discovered_address, first_seen, last_seen, created_at, updated_at, updated_by, version, deleted_at, origin\nFROM temp.down_rows;\nDROP TABLE temp.down_rows;\n\n-- 9. roles (L6).\nCREATE TEMP TABLE down_rows AS SELECT * FROM roles WHERE id NOT IN (SELECT id FROM temp.down_roles);\nDROP TABLE roles;\nCREATE TABLE roles (\n    id         INTEGER PRIMARY KEY,\n    key        TEXT    NOT NULL,              -- ''owner'', ''manager'', ''operator'', ''guest'', ''viewer'', ''integration'', or the key of a created role\n    name       TEXT    NOT NULL DEFAULT '''',   -- display name; '''' shows the key''s translated default\n    builtin    INTEGER NOT NULL DEFAULT 0,    -- 1: seeded; owner is builtin and immutable\n    disabled   INTEGER NOT NULL DEFAULT 0,\n    created_at TEXT    NOT NULL,\n    updated_at TEXT    NOT NULL,\n    updated_by INTEGER REFERENCES users (id),\n    created_by INTEGER REFERENCES users (id),\n    version    INTEGER NOT NULL DEFAULT 1,    -- a role replicates with its set; a change of the set bumps it\n    deleted_at TEXT,\n    origin     TEXT    NOT NULL DEFAULT '''',   -- node.id of the node that made the last change\n    UNIQUE (key)\n);\nINSERT INTO roles (id, key, name, builtin, disabled, created_at, updated_at, updated_by, created_by, version, deleted_at, origin)\nSELECT id, key, name, builtin, disabled, created_at, updated_at, updated_by, created_by, version, deleted_at, origin FROM temp.down_rows;\nDROP TABLE temp.down_rows;\n\n-- 8. users (L3, L5).\nCREATE TEMP TABLE down_rows AS SELECT * FROM users;\nDROP TABLE users;\nCREATE TABLE users (\n    id            INTEGER PRIMARY KEY,\n    uuid          TEXT    NOT NULL UNIQUE,\n    name          TEXT    NOT NULL,              -- the login name, lower case\n    display_name  TEXT    NOT NULL DEFAULT '''',\n    password_hash TEXT    NOT NULL DEFAULT '''',   -- argon2id in PHC string form; '''' = no password login (keys only)\n    role_id       INTEGER NOT NULL REFERENCES roles (id),\n    disabled      INTEGER NOT NULL DEFAULT 0,\n    expires_at    TEXT,                          -- guests: disabled from this time on\n    invited_by    INTEGER REFERENCES users (id),\n    created_at    TEXT    NOT NULL,\n    updated_at    TEXT    NOT NULL,\n    updated_by    INTEGER REFERENCES users (id),\n    last_login_at TEXT,\n    version       INTEGER NOT NULL DEFAULT 1,\n    deleted_at    TEXT,\n    origin        TEXT    NOT NULL DEFAULT '''', auth_version INTEGER NOT NULL DEFAULT 1, opaque_record BLOB, opaque_ksf TEXT NOT NULL DEFAULT '''',\n    UNIQUE (name)\n);\nINSERT INTO users (id, uuid, name, display_name, password_hash, role_id, disabled, expires_at, invited_by, created_at, updated_at, updated_by,\n                   last_login_at, version, deleted_at, origin, auth_version, opaque_record, opaque_ksf)\nSELECT u.id, u.uuid, n.name, u.display_name, u.password_hash, u.role_id, u.disabled, u.expires_at, u.invited_by, u.created_at, u.updated_at, u.updated_by,\n       u.last_login_at, u.version, u.deleted_at, u.origin, u.auth_version, u.opaque_record, u.opaque_ksf\nFROM temp.down_rows u JOIN temp.down_names n ON n.user_id = u.id;\nDROP TABLE temp.down_rows;\n\n-- 7. user_identities (L2).\nCREATE TEMP TABLE down_rows AS SELECT * FROM user_identities WHERE deleted_at IS NULL;\nDROP TABLE user_identities;\nCREATE TABLE "user_identities" (\n    id               INTEGER PRIMARY KEY,\n    uuid             TEXT    NOT NULL UNIQUE,\n    user_id          INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,\n    provider_id      INTEGER REFERENCES auth_providers (id) ON DELETE CASCADE,\n    integration_id   INTEGER REFERENCES integrations (id) ON DELETE CASCADE,\n    subject          TEXT,                             -- the provider''s sub, the integration''s user id, or system; NULL until a sign-in binds an e-mail\n    email            TEXT    NOT NULL DEFAULT '''',      -- lower case: the e-mail assigned, or the one of the sign-in that bound it\n    created_at       TEXT    NOT NULL,\n    created_by       INTEGER REFERENCES users (id),\n    bound_at         TEXT,\n    last_used_at     TEXT,\n    name             TEXT    NOT NULL DEFAULT '''',\n    username         TEXT    NOT NULL DEFAULT '''',\n    groups           TEXT    NOT NULL DEFAULT ''[]'',\n    own_user_id      INTEGER REFERENCES users (id),   -- an integration''s: the user made at its first call, kept when linked\n    system_generated INTEGER NOT NULL DEFAULT 0,      -- an integration''s own system user (Home Assistant''s Supervisor, Cloud, …)\n    last_level       TEXT    NOT NULL DEFAULT '''',     -- the level of its last call, for display\n    CHECK ((provider_id IS NULL) <> (integration_id IS NULL))\n);\nINSERT INTO user_identities (id, uuid, user_id, provider_id, integration_id, subject, email, created_at, created_by, bound_at, last_used_at,\n                             name, username, groups, own_user_id, system_generated, last_level)\nSELECT id, uuid, effective_user_id, provider_id, integration_id, subject, email, created_at, created_by, bound_at, last_used_at,\n       name, username, groups, real_user_id, system_generated, last_level\nFROM temp.down_rows;\nDROP TABLE temp.down_rows;\nCREATE UNIQUE INDEX user_identities_email ON user_identities (provider_id, email) WHERE subject IS NULL AND provider_id IS NOT NULL;\nCREATE UNIQUE INDEX user_identities_subject ON user_identities (provider_id, subject) WHERE subject IS NOT NULL AND provider_id IS NOT NULL;\nCREATE UNIQUE INDEX user_identities_integration ON user_identities (integration_id, subject) WHERE integration_id IS NOT NULL;\nCREATE INDEX user_identities_user ON user_identities (user_id);\n\n-- 6. integrations (L4).\nCREATE TEMP TABLE down_rows AS SELECT * FROM integrations;\nDROP TABLE integrations;\nCREATE TABLE integrations (\n    id               INTEGER PRIMARY KEY,\n    uuid             TEXT    NOT NULL UNIQUE,\n    kind             TEXT    NOT NULL CHECK (kind IN (''homeassistant'')),\n    key              TEXT    NOT NULL,                -- in user names and routes: lower case, from the name\n    name             TEXT    NOT NULL DEFAULT '''',     -- the installation''s name (Home Assistant''s location_name)\n    instance_id      TEXT    NOT NULL DEFAULT '''',     -- the installation id as accepted by the owner (32 hex)\n    pending_instance TEXT    NOT NULL DEFAULT '''',     -- an installation id seen and not accepted yet\n    url              TEXT    NOT NULL DEFAULT '''',     -- the installation''s address, for display\n    app_version      TEXT    NOT NULL DEFAULT '''',     -- the installation''s version, for display\n    max_caps         TEXT    NOT NULL DEFAULT ''[]'',   -- JSON list: the key''s maximum, within the role integration\n    user_id          INTEGER REFERENCES users (id),   -- the integration''s own user, holding its key\n    system_user_id   INTEGER REFERENCES users (id),   -- the user "system": calls no user started\n    state            TEXT    NOT NULL DEFAULT ''pending'' CHECK (state IN (''pending'', ''active'', ''disabled'', ''refused'')),\n    request_code     TEXT    NOT NULL DEFAULT '''',     -- the short code both sides show while pending\n    request_expires  TEXT,                            -- a pending request''s end\n    request_remote   TEXT    NOT NULL DEFAULT '''',     -- the address the request came from\n    key_issued_at    TEXT,                            -- when its key was handed out\n    merged_into      INTEGER REFERENCES integrations (id),  -- a request the owner attached to an integration it was before\n    created_at       TEXT    NOT NULL,\n    updated_at       TEXT    NOT NULL,\n    updated_by       INTEGER REFERENCES users (id),\n    version          INTEGER NOT NULL DEFAULT 1,\n    deleted_at       TEXT,\n    origin           TEXT    NOT NULL DEFAULT ''''\n);\nINSERT INTO integrations (id, uuid, kind, key, name, instance_id, pending_instance, url, app_version, max_caps, user_id, system_user_id, state,\n                          request_code, request_expires, request_remote, key_issued_at, merged_into, created_at, updated_at, updated_by, version, deleted_at, origin)\nSELECT g.id, g.uuid, g.kind, k.key, g.name, g.instance_id, g.pending_instance, g.url, g.app_version, g.max_caps,\n       (SELECT u.user_id FROM temp.down_users u WHERE u.integration_id = g.id AND u.kind = ''own''),\n       (SELECT u.user_id FROM temp.down_users u WHERE u.integration_id = g.id AND u.kind = ''system''), g.state,\n       g.request_code, g.request_expires_at, g.request_remote, g.key_issued_at, g.merged_into, g.created_at, g.updated_at, g.updated_by, g.version, g.deleted_at, g.origin\nFROM temp.down_rows g JOIN temp.down_keys k ON k.integration_id = g.id;\nDROP TABLE temp.down_rows;\nCREATE UNIQUE INDEX integrations_key ON integrations (key) WHERE deleted_at IS NULL;\n\n-- 4. The log and the audit (L1).\nDROP INDEX log_real_user;\nALTER TABLE log DROP COLUMN real_user_id;\nALTER TABLE log RENAME COLUMN effective_user_id TO user_id;\nDROP INDEX audit_real_user;\nDROP INDEX audit_user;\nALTER TABLE audit DROP COLUMN real_user_id;\nALTER TABLE audit RENAME COLUMN effective_user_id TO user_id;\nCREATE INDEX audit_user ON audit (user_id, time);\n\n-- 3. backups.\nCREATE TEMP TABLE down_rows AS SELECT b.*, d.data AS data FROM backups b LEFT JOIN backup_data d ON d.id = b.id;\nDROP TABLE backup_data;\nDROP TABLE backups;\nCREATE TABLE "backups" (\n    id         INTEGER PRIMARY KEY AUTOINCREMENT,  -- never given out twice\n    uuid       TEXT    NOT NULL UNIQUE,\n    cube_id    INTEGER NOT NULL REFERENCES cubes (id) ON DELETE CASCADE,\n    taken_at   TEXT    NOT NULL,\n    reason     TEXT    NOT NULL CHECK (reason IN (''auto'', ''manual'', ''before_restore'', ''upload'')),\n    format     TEXT    NOT NULL CHECK (format IN (''json'', ''yaml'')),\n    tool       TEXT    NOT NULL DEFAULT '''',      -- backup.File.Tool, the version that took it\n    size       INTEGER NOT NULL,                 -- bytes before compression\n    sha256     TEXT    NOT NULL,                 -- of the file before compression\n    body       BLOB    NOT NULL,                 -- the backup file, gzip; empty in a tombstone\n    user_id    INTEGER REFERENCES users (id),    -- who asked, for manual, before_restore and upload\n    note       TEXT    NOT NULL DEFAULT '''',\n    version    INTEGER NOT NULL DEFAULT 1,\n    deleted_at TEXT,\n    origin     TEXT    NOT NULL DEFAULT ''''\n);\nINSERT INTO backups (id, uuid, cube_id, taken_at, reason, format, tool, size, sha256, body, user_id, note, version, deleted_at, origin)\nSELECT id, uuid, cube_id, taken_at, reason, format, tool, size, sha256, coalesce(data, x''''), user_id, note, version, deleted_at, origin\nFROM temp.down_rows;\nDROP TABLE temp.down_rows;\nCREATE INDEX backups_cube_time ON backups (cube_id, taken_at);\n\n-- The sequences, which the tables made again start at their highest id.\nDELETE FROM sqlite_sequence WHERE name IN (''backups'', ''commands'');\nINSERT INTO sqlite_sequence (name, seq) SELECT name, seq FROM temp.down_sequence;\n\n-- 1. The view and its triggers, as 0014 made them.\nCREATE VIEW events AS\nSELECT id, uuid, cube_id, time, kind, source, level, device, serial, user_id, data FROM log;\nCREATE TRIGGER events_insert INSTEAD OF INSERT ON events\nBEGIN\n    INSERT INTO log (id, uuid, cube_id, time, kind, source, level, device, serial, user_id, data)\n    VALUES (NEW.id, NEW.uuid, NEW.cube_id, NEW.time, NEW.kind, coalesce(NEW.source, ''''), coalesce(NEW.level, 0),\n            coalesce(NEW.device, ''''), coalesce(NEW.serial, ''''), NEW.user_id, NEW.data);\nEND;\nCREATE TRIGGER events_update INSTEAD OF UPDATE ON events\nBEGIN\n    UPDATE log SET uuid = NEW.uuid, cube_id = NEW.cube_id, time = NEW.time, kind = NEW.kind, source = NEW.source,\n                   level = NEW.level, device = NEW.device, serial = NEW.serial, user_id = NEW.user_id, data = NEW.data\n    WHERE id = OLD.id;\nEND;\nCREATE TRIGGER events_delete INSTEAD OF DELETE ON events\nBEGIN\n    DELETE FROM log WHERE id = OLD.id;\nEND;\n\nDROP TABLE temp.down_keys;\nDROP TABLE temp.down_users;\nDROP TABLE temp.down_names;\nDROP TABLE temp.down_roles;\nDROP TABLE temp.down_cubes;\nDROP TABLE temp.down_sequence;\n','\n',char(10)));
INSERT INTO schema_version VALUES(25,24,'2026-12-09T15:05:51.724Z','massimo v0.18.0-alpha.1 (go1.26.8, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0025_token_parent.sql (AP MobileApp v1.1, Block 8;\n-- docs/store.md section 5, "Migrations"): massimo store downgrade runs\n-- it to take a file back to schema 24. It loses what 0025 added, and\n-- only that: which key made a session. A session made from a key lives\n-- on as a session of a sign-in does, and revoking its key no longer ends\n-- it; it is listed and revoked under its user''s tokens.\nDROP INDEX tokens_parent;\nALTER TABLE tokens DROP COLUMN parent_id;\n','\n',char(10)));
INSERT INTO schema_version VALUES(26,24,'2026-12-09T15:05:51.724Z','massimo v0.18.0-alpha.1 (go1.26.8, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0026_backup_pending.sql (AP BackupWatch v1.0, Block\n-- 1; docs/store.md section 5, "Migrations"): massimo store downgrade\n-- runs it to take a file back to schema 25. It loses what 0026 added,\n-- and only that: the windows of a Cube''s pending automatic backup. The\n-- binary of 25 starts them again at its first look, as every start did\n-- before 0026.\nDROP TABLE backup_pending;\n','\n',char(10)));
INSERT INTO schema_version VALUES(100,24,'2026-12-09T15:05:51.725Z','massimo v0.18.0-alpha.1 (go1.26.8, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0100_token_revoke.sql (AP MobileApp v1.6, Block 21;\n-- docs/store.md section 5, "Migrations"): massimo store downgrade runs\n-- it to take a file back to schema 26. It loses what 0100 added, and\n-- only that: each token''s revoke code. A code a client still posts then\n-- ends nothing, and the client falls back to ending its token at its\n-- next sign-in.\nDROP INDEX tokens_revoke;\nALTER TABLE tokens DROP COLUMN revoke_hash;\n','\n',char(10)));
INSERT INTO schema_version VALUES(101,24,'2026-12-09T15:05:51.726Z','massimo v0.18.0-alpha.1 (go1.26.8, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0101_token_maker.sql (AP KeyLife v1.0, Block 2;\n-- docs/store.md section 5, "Migrations"): massimo store downgrade runs\n-- it to take a file back to schema 100. It loses what 0101 added, and\n-- only that: which key made a key. A key made by a key lives on as one\n-- made by a session does, and revoking its maker no longer revokes it;\n-- it is listed and revoked under its user''s tokens.\nDROP INDEX tokens_made_by;\nALTER TABLE tokens DROP COLUMN made_by;\n','\n',char(10)));
INSERT INTO schema_version VALUES(102,24,'2026-12-09T15:05:51.727Z','massimo v0.18.0-alpha.1 (go1.26.8, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0102_token_idle.sql (AP KeyLife v1.0, Block 3;\n-- docs/store.md section 5, "Migrations"): massimo store downgrade runs\n-- it to take a file back to schema 101. It loses what 0102 added, and\n-- only that: which keys were kept from the idle limit. A binary of 101\n-- knows no idle limit, so no key ends by it there; a binary of 102 or\n-- later that opens the file again holds every key to the limit.\nALTER TABLE tokens DROP COLUMN idle_exempt;\n','\n',char(10)));
INSERT INTO schema_version VALUES(103,24,'2026-12-09T15:05:51.729Z','massimo v0.18.0-alpha.1 (go1.26.8, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0103_server_backups.sql (AP ServerBackup v1.0, Block\n-- 2; docs/store.md section 5, "Migrations"): massimo store downgrade\n-- runs it to take a file back to schema 102. It loses what 0103 added,\n-- and only that: the catalogue of the server''s backups, their keys and\n-- targets, and the capabilities backup.server and backup.retry of every\n-- role. The backups'' files stay where they are, and a later 0103 finds\n-- them again by a scan of the target added anew.\nDROP TABLE server_backup_copies;\nDROP TABLE server_backups;\nDROP TABLE server_backup_targets;\nDROP TABLE server_backup_keys;\nDELETE FROM role_capabilities WHERE capability IN (''backup.server'', ''backup.retry'');\n','\n',char(10)));
INSERT INTO schema_version VALUES(104,24,'2026-12-09T15:05:51.732Z','massimo v0.18.0-alpha.1 (go1.26.8, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0104_push_identity.sql (AP IntegrationLeftovers v1.0,\n-- Block 1; docs/store.md section 5, "Migrations"): massimo store\n-- downgrade runs it to take a file back to schema 103. It loses what\n-- 0104 added, and only that: which identity and which installation made\n-- a push subscription through an integration. The row stays, and a\n-- binary of 103 sends to it by its own rule, as before 0104; the rows\n-- 0104 removed stay removed.\nDROP INDEX push_subscriptions_identity;\nALTER TABLE push_subscriptions DROP COLUMN instance_id;\nALTER TABLE push_subscriptions DROP COLUMN identity_id;\n','\n',char(10)));
INSERT INTO schema_version VALUES(105,24,'2026-12-09T15:05:51.732Z','massimo v0.18.0-alpha.1 (go1.26.8, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0105_notifications_capability.sql (AP\n-- IntegrationLeftovers v1.1, Block 4; docs/store.md section 5,\n-- "Migrations"): massimo store downgrade runs it to take a file back to\n-- schema 104. It removes notifications from every role''s set, from every\n-- integration''s maximum, the list''s other entries kept in their order,\n-- and from the capabilities disabled for every role; it loses which\n-- roles, maxima and switch-offs held it, and only that. A binary of 104\n-- notifies by preferences, as before 0105.\nDELETE FROM role_capabilities WHERE capability = ''notifications'';\nUPDATE integrations SET max_caps = (\n    SELECT json_group_array(value ORDER BY key) FROM json_each(integrations.max_caps) WHERE value <> ''notifications'')\nWHERE EXISTS (SELECT 1 FROM json_each(integrations.max_caps) WHERE value = ''notifications'');\nDELETE FROM capabilities_disabled WHERE capability = ''notifications'';\n','\n',char(10)));
INSERT INTO schema_version VALUES(106,24,'2026-12-09T15:05:51.733Z','massimo v0.18.0-alpha.1 (go1.26.8, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0106_token_secret_at.sql (AP KeyLife v1.2, Block 8;\n-- docs/store.md section 5, "Migrations"): massimo store downgrade runs\n-- it to take a file back to schema 105. It loses what 0106 added, and\n-- only that: when each key last took a new secret. A binary of 105\n-- counts the idle clock from a key''s last use or its making alone.\nALTER TABLE tokens DROP COLUMN secret_at;\n','\n',char(10)));
INSERT INTO schema_version VALUES(107,24,'2026-12-09T15:05:51.737Z','massimo v0.18.0-alpha.1 (go1.26.8, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0107_server_backup_errors.sql (AP ErrorCauses v1.0,\n-- Block 3; docs/store.md section 5, "Migrations"): massimo store\n-- downgrade runs it to take a file back to schema 106. It loses what\n-- 0107 added, and only that: the codes and the params of the server\n-- backups'' and their copies'' errors. The errors'' texts stay, which a\n-- binary of 106 shows, and a binary of 107 that opens the file again\n-- shows them alone.\nALTER TABLE server_backups DROP COLUMN error_code;\nALTER TABLE server_backups DROP COLUMN error_params;\nALTER TABLE server_backup_copies DROP COLUMN error_code;\nALTER TABLE server_backup_copies DROP COLUMN error_params;\n','\n',char(10)));
INSERT INTO schema_version VALUES(108,24,'2026-12-09T15:05:51.739Z','massimo v0.18.0-alpha.1 (go1.26.8, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0108_token_from.sql (AP KeyLife v1.3, Block 11;\n-- docs/store.md section 5, "Migrations"): massimo store downgrade runs\n-- it to take a file back to schema 107. It loses what 0108 added, and\n-- only that: each key''s list of addresses and each integration''s list\n-- for its key, so every key is let in from anywhere again.\nALTER TABLE tokens DROP COLUMN allowed_from;\nALTER TABLE integrations DROP COLUMN key_from;\n','\n',char(10)));
INSERT INTO schema_version VALUES(109,24,'2026-12-09T15:05:51.740Z','massimo v0.18.0-alpha.1 (go1.26.8, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0109_token_manages.sql (AP KeyLife v1.3, Block 12;\n-- docs/store.md section 5, "Migrations"): massimo store downgrade runs\n-- it to take a file back to schema 108. It loses what 0109 added, and\n-- only that: which keys manage other users without the password.\nALTER TABLE tokens DROP COLUMN manages_users;\n','\n',char(10)));
CREATE TABLE role_capabilities (
    role_id    INTEGER NOT NULL REFERENCES roles (id) ON DELETE CASCADE,
    capability TEXT    NOT NULL,              -- a capability key, docs/store.md section 6
    PRIMARY KEY (role_id, capability)
);
INSERT INTO role_capabilities VALUES(2,'read');
INSERT INTO role_capabilities VALUES(2,'setpoint');
INSERT INTO role_capabilities VALUES(2,'lock');
INSERT INTO role_capabilities VALUES(2,'configure');
INSERT INTO role_capabilities VALUES(2,'rename');
INSERT INTO role_capabilities VALUES(2,'structure');
INSERT INTO role_capabilities VALUES(2,'pair');
INSERT INTO role_capabilities VALUES(2,'discover');
INSERT INTO role_capabilities VALUES(2,'backup');
INSERT INTO role_capabilities VALUES(2,'restore');
INSERT INTO role_capabilities VALUES(2,'guests');
INSERT INTO role_capabilities VALUES(3,'read');
INSERT INTO role_capabilities VALUES(3,'setpoint');
INSERT INTO role_capabilities VALUES(3,'lock');
INSERT INTO role_capabilities VALUES(3,'configure');
INSERT INTO role_capabilities VALUES(3,'discover');
INSERT INTO role_capabilities VALUES(3,'backup');
INSERT INTO role_capabilities VALUES(4,'read');
INSERT INTO role_capabilities VALUES(4,'setpoint');
INSERT INTO role_capabilities VALUES(4,'configure');
INSERT INTO role_capabilities VALUES(5,'read');
INSERT INTO role_capabilities VALUES(2,'preferences');
INSERT INTO role_capabilities VALUES(3,'preferences');
INSERT INTO role_capabilities VALUES(5,'preferences');
INSERT INTO role_capabilities VALUES(2,'restart');
INSERT INTO role_capabilities VALUES(2,'passwords');
INSERT INTO role_capabilities VALUES(6,'read');
INSERT INTO role_capabilities VALUES(6,'preferences');
INSERT INTO role_capabilities VALUES(6,'setpoint');
INSERT INTO role_capabilities VALUES(6,'lock');
INSERT INTO role_capabilities VALUES(6,'configure');
INSERT INTO role_capabilities VALUES(6,'rename');
INSERT INTO role_capabilities VALUES(6,'structure');
INSERT INTO role_capabilities VALUES(6,'pair');
INSERT INTO role_capabilities VALUES(6,'discover');
INSERT INTO role_capabilities VALUES(6,'backup');
INSERT INTO role_capabilities VALUES(6,'restore');
INSERT INTO role_capabilities VALUES(6,'guests');
INSERT INTO role_capabilities VALUES(6,'cubes');
INSERT INTO role_capabilities VALUES(6,'cubes.reboot');
INSERT INTO role_capabilities VALUES(6,'settings');
INSERT INTO role_capabilities VALUES(6,'update');
INSERT INTO role_capabilities VALUES(6,'restart');
INSERT INTO role_capabilities VALUES(6,'reboot');
INSERT INTO role_capabilities VALUES(6,'audit');
INSERT INTO role_capabilities VALUES(2,'integrations');
INSERT INTO role_capabilities VALUES(6,'repair');
INSERT INTO role_capabilities VALUES(2,'repair');
INSERT INTO role_capabilities VALUES(2,'backup.retry');
INSERT INTO role_capabilities VALUES(2,'notifications');
INSERT INTO role_capabilities VALUES(3,'notifications');
INSERT INTO role_capabilities VALUES(5,'notifications');
INSERT INTO role_capabilities VALUES(6,'notifications');
CREATE TABLE capabilities_disabled (
    capability  TEXT    NOT NULL,
    disabled_at TEXT    NOT NULL,
    disabled_by INTEGER REFERENCES users (id),
    PRIMARY KEY (capability)
);
CREATE TABLE tokens (
    id             INTEGER PRIMARY KEY,
    uuid           TEXT    NOT NULL UNIQUE,
    user_id        INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    kind           TEXT    NOT NULL CHECK (kind IN ('session', 'api')),
    hash           TEXT    NOT NULL UNIQUE,      -- SHA-256 of the token, hex; the token itself is never stored
    label          TEXT    NOT NULL DEFAULT '',  -- 'MASSIMO_API_TOKEN', 'Loxone', 'Firefox on the laptop'
    created_at     TEXT    NOT NULL,
    expires_at     TEXT,                         -- NULL: never (API keys); sessions: moved on every use
    last_used_at   TEXT,
    last_used_from TEXT    NOT NULL DEFAULT '',  -- the client's address
    deleted_at     TEXT,
    version        INTEGER NOT NULL DEFAULT 1,
    origin         TEXT    NOT NULL DEFAULT ''
, parent_id INTEGER, revoke_hash TEXT, made_by INTEGER, idle_exempt INTEGER NOT NULL DEFAULT 0, secret_at TEXT, allowed_from TEXT, manages_users INTEGER NOT NULL DEFAULT 0);
INSERT INTO tokens VALUES(1,'01a25b56-e782-71f0-8dec-5495d276003b',1,'api','3dbd5e608845edf5f2de485da50c0a11655a49b1b5a2188168036453ab3f1b64','MASSIMO_API_TOKEN','2026-12-09T15:05:51.746Z',NULL,'2026-12-09T15:05:51.808Z','127.0.0.1',NULL,1,'01a25b56-e700-7613-8caf-3159ff41c1b5',NULL,NULL,NULL,0,NULL,NULL,0);
INSERT INTO tokens VALUES(2,'01a25b56-eaf9-71e8-b37e-33a03faa154e',2,'api','8796f27f15d41d444e8b16353139fe8694bfc8e97a361cfcc475639d1b89d025','fixture','2026-12-09T15:05:52.633Z',NULL,'2026-12-09T15:05:52.656Z','127.0.0.1',NULL,1,'01a25b56-e700-7613-8caf-3159ff41c1b5',NULL,'300930a1444d256f5f4799bbb0a72de7ab0c2bfe45c6de2d391f7e3cbfef82f0',NULL,0,NULL,NULL,0);
CREATE TABLE settings (
    key        TEXT    NOT NULL,   -- 'stale_after', 'poll_interval', 'node.id', 'tenant.id', …
    value      TEXT    NOT NULL,   -- JSON: a string, a number or a document
    updated_at TEXT    NOT NULL,
    updated_by INTEGER REFERENCES users (id),
    version    INTEGER NOT NULL DEFAULT 1,
    deleted_at TEXT,
    origin     TEXT    NOT NULL DEFAULT '',
    PRIMARY KEY (key)
);
INSERT INTO settings VALUES('node.id','"01a25b56-e700-7613-8caf-3159ff41c1b5"','2026-12-09T15:05:51.616Z',NULL,1,NULL,'01a25b56-e700-7613-8caf-3159ff41c1b5');
INSERT INTO settings VALUES('tenant.id','"01a25b56-e700-761b-9379-677b7d313d50"','2026-12-09T15:05:51.616Z',NULL,1,NULL,'01a25b56-e700-7613-8caf-3159ff41c1b5');
INSERT INTO settings VALUES('log.server_version','"v0.18.0-alpha.1"','2026-12-09T15:05:51.758Z',NULL,1,NULL,'01a25b56-e700-7613-8caf-3159ff41c1b5');
INSERT INTO settings VALUES('stale_after','"36h"','2026-12-09T15:05:51.845Z',1,1,NULL,'01a25b56-e700-7613-8caf-3159ff41c1b5');
CREATE TABLE preferences (
    uuid       TEXT    NOT NULL UNIQUE,
    user_id    INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    key        TEXT    NOT NULL,   -- 'scheme' (the massimo-scheme/1 document), 'ui' (poll, expert, clock, language)
    value      TEXT    NOT NULL,   -- JSON
    updated_at TEXT    NOT NULL,
    version    INTEGER NOT NULL DEFAULT 1,
    deleted_at TEXT,
    origin     TEXT    NOT NULL DEFAULT '',
    PRIMARY KEY (user_id, key)
);
CREATE TABLE audit (
    id        INTEGER PRIMARY KEY,
    uuid      TEXT    NOT NULL UNIQUE,
    time      TEXT    NOT NULL,
    effective_user_id   INTEGER REFERENCES users (id),     -- NULL: no authentication configured, or the server itself
    token_id  INTEGER REFERENCES tokens (id),
    remote    TEXT    NOT NULL DEFAULT '',       -- the client's address
    action    TEXT    NOT NULL,                  -- 'setpoint', 'room.config', 'cube.update', 'user.add', 'login', …
    cube_id   INTEGER REFERENCES cubes (id),
    target    TEXT    NOT NULL DEFAULT '',       -- 'device:0abc12', 'room:3', 'user:anna'
    detail    TEXT    NOT NULL DEFAULT '{}',     -- JSON: the request as received, secrets removed, and the result
    result    TEXT    NOT NULL DEFAULT 'ok' CHECK (result IN ('ok', 'refused', 'failed'))
, command_id INTEGER REFERENCES commands (id) ON DELETE SET NULL, real_user_id INTEGER REFERENCES users (id));
INSERT INTO audit VALUES(1,'01a25b56-e7e6-724a-a91a-43ee7240f0df','2026-12-09T15:05:51.844Z',1,1,'127.0.0.1','settings.update',NULL,'','{"body":{"stale_after":"36h"},"bytes":22,"method":"PUT","ms":1,"path":"/api/v1/settings","status":200}','ok',1,1);
INSERT INTO audit VALUES(2,'01a25b56-e7f6-7048-aa1f-b443ecd01175','2026-12-09T15:05:51.860Z',1,1,'127.0.0.1','setpoint',1,'room:1','{"body":{"mode":"manual","temp":21.5},"bytes":32,"method":"PUT","ms":1,"path":"/api/v1/cubes/KEQ0000100/devices/000001/setpoint","status":200}','ok',2,1);
INSERT INTO audit VALUES(3,'01a25b56-e8bf-759e-93e6-052b3f32bc8a','2026-12-09T15:05:51.875Z',1,1,'127.0.0.1','setpoint',1,'room:5','{"body":{"mode":"manual","temp":20},"bytes":30,"method":"PUT","ms":187,"path":"/api/v1/cubes/KEQ0000100/rooms/5/setpoint","status":200}','ok',4,1);
INSERT INTO audit VALUES(4,'01a25b56-e98a-713f-80d8-df57027f47d5','2026-12-09T15:05:52.075Z',1,1,'127.0.0.1','room.rename',1,'room:5','{"body":{"name":"Fixture room"},"bytes":24,"method":"PUT","ms":188,"path":"/api/v1/cubes/KEQ0000100/rooms/5","status":200}','ok',6,1);
INSERT INTO audit VALUES(5,'01a25b56-ea54-7988-8535-4c392fb49034','2026-12-09T15:05:52.279Z',1,1,'127.0.0.1','backup.take',1,'cube:KEQ0000100','{"body":{},"bytes":2,"method":"POST","ms":189,"path":"/api/v1/cubes/KEQ0000100/backups","status":201}','ok',8,1);
INSERT INTO audit VALUES(6,'01a25b56-eada-77c9-abe8-74941accbf83','2026-12-09T15:05:52.602Z',NULL,NULL,'cli','user.add',NULL,'user:anna','{"password":true,"role":"viewer"}','ok',NULL,NULL);
INSERT INTO audit VALUES(7,'01a25b56-eafe-78e5-8488-f98bbfa5ece0','2026-12-09T15:05:52.638Z',NULL,NULL,'cli','token.add',NULL,'token:2','{"label":"fixture","user":"anna"}','ok',NULL,NULL);
CREATE TABLE auth_failures (
    key          TEXT    PRIMARY KEY,            -- 'addr:<ip>' or 'user:<name>'
    window_start TEXT    NOT NULL,
    count        INTEGER NOT NULL,
    locked_until TEXT
);
CREATE TABLE push_subscriptions (
    id         INTEGER PRIMARY KEY,
    uuid       TEXT    NOT NULL UNIQUE,
    user_id    INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_id   INTEGER NOT NULL REFERENCES tokens (id) ON DELETE CASCADE,
    endpoint   TEXT    NOT NULL UNIQUE,
    p256dh     TEXT    NOT NULL,             -- the browser's P-256 key, base64url
    auth       TEXT    NOT NULL,             -- the browser's auth secret, base64url
    label      TEXT    NOT NULL DEFAULT '',  -- 'Firefox on the phone'
    created_at TEXT    NOT NULL,
    last_ok_at TEXT,                         -- the last message the push service took
    failures   INTEGER NOT NULL DEFAULT 0    -- failed deliveries since then
, identity_id INTEGER REFERENCES user_identities (id) ON DELETE CASCADE, instance_id TEXT NOT NULL DEFAULT '');
CREATE TABLE IF NOT EXISTS "backups" (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,  -- never given out twice
    uuid       TEXT    NOT NULL UNIQUE,
    cube_id    INTEGER NOT NULL REFERENCES cubes (id) ON DELETE CASCADE,
    taken_at   TEXT    NOT NULL,
    reason     TEXT    NOT NULL CHECK (reason IN ('auto', 'manual', 'before_restore', 'upload')),
    format     TEXT    NOT NULL CHECK (format IN ('json', 'yaml')),
    tool       TEXT    NOT NULL DEFAULT '',      -- backup.File.Tool, the version that took it
    size       INTEGER NOT NULL,                 -- bytes before compression
    sha256     TEXT    NOT NULL,                 -- of the file before compression
    user_id    INTEGER REFERENCES users (id),    -- who asked, for manual, before_restore and upload
    note       TEXT    NOT NULL DEFAULT '',
    version    INTEGER NOT NULL DEFAULT 1,
    deleted_at TEXT,
    origin     TEXT    NOT NULL DEFAULT ''
);
INSERT INTO backups VALUES(1,'01a25b56-ea53-7bbe-9c6f-659c4ad597da',1,'2026-12-09T15:05:52.467Z','manual','json','massimo v0.18.0-alpha.1 (go1.26.8, linux/amd64)',26167,'98e6d5627ab39c7b3cd1bafe0f1739af3b1c31fd05ad5d203f9a15124d07ed62',1,'',1,NULL,'01a25b56-e700-7613-8caf-3159ff41c1b5');
CREATE TABLE IF NOT EXISTS "commands" (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,  -- never given out twice
    uuid            TEXT    NOT NULL UNIQUE,
    parent_id       INTEGER REFERENCES commands (id) ON DELETE CASCADE,  -- a step's request
    cube_id         INTEGER REFERENCES cubes (id),
    user_id         INTEGER REFERENCES users (id),                       -- NULL: no authentication, or the server itself
    token_id        INTEGER REFERENCES tokens (id),
    idempotency_key TEXT    NOT NULL DEFAULT '',   -- the client's Idempotency-Key; '' after 24 hours
    action          TEXT    NOT NULL,              -- as audit.action; 'step' for a step
    target          TEXT    NOT NULL DEFAULT '',   -- 'device:0abc12', 'room:3', 'user:anna'
    request         TEXT    NOT NULL DEFAULT '{}', -- JSON: the method, the path, the body (secrets removed) and its hash; a step: its key and lines
    state           TEXT    NOT NULL CHECK (state IN ('queued', 'sent', 'acknowledged', 'failed', 'dropped')),
    status          INTEGER NOT NULL DEFAULT 0,    -- the HTTP status answered; 0 while running, and for a step
    result          TEXT    NOT NULL DEFAULT '{}', -- JSON: the response body; a step: discarded, the budget, the error
    created_at      TEXT    NOT NULL,
    updated_at      TEXT    NOT NULL,
    finished_at     TEXT,
    version         INTEGER NOT NULL DEFAULT 1,
    origin          TEXT    NOT NULL DEFAULT ''
);
INSERT INTO commands VALUES(1,'01a25b56-e7e4-74e2-87a3-5a152364beef',NULL,NULL,1,1,'','settings.update','','{"hash":"a1a56e0ab8f245f264cab562d3430faa07b670437af7d261b6497c8824be7018","method":"PUT","path":"/api/v1/settings","query":""}','acknowledged',200,replace('{\n  "announce": {\n    "value": "auto",\n    "default": "auto",\n    "set": false,\n    "in_effect": "off",\n    "applies": "restart"\n  },\n  "audit.keep_days": {\n    "value": "365",\n    "default": "365",\n    "set": false,\n    "in_effect": "365",\n    "applies": "now"\n  },\n  "auth.keep_open": {\n    "value": "false",\n    "default": "false",\n    "set": false,\n    "in_effect": "false",\n    "applies": "now"\n  },\n  "auth.key_idle_days": {\n    "value": "0",\n    "default": "0",\n    "set": false,\n    "in_effect": "0",\n    "applies": "now"\n  },\n  "auth.password_login": {\n    "value": "true",\n    "default": "true",\n    "set": false,\n    "in_effect": "true",\n    "applies": "now"\n  },\n  "auth.password_reveal": {\n    "value": "true",\n    "default": "true",\n    "set": false,\n    "in_effect": "true",\n    "applies": "now"\n  },\n  "backups.auto_max": {\n    "value": "120",\n    "default": "120",\n    "set": false,\n    "in_effect": "120",\n    "applies": "now"\n  },\n  "backups.auto_min": {\n    "value": "60",\n    "default": "60",\n    "set": false,\n    "in_effect": "60",\n    "applies": "now"\n  },\n  "backups.keep_days_auto": {\n    "value": "90",\n    "default": "90",\n    "set": false,\n    "in_effect": "90",\n    "applies": "now"\n  },\n  "backups.keep_days_manual": {\n    "value": "365",\n    "default": "365",\n    "set": false,\n    "in_effect": "365",\n    "applies": "now"\n  },\n  "backups.keep_newest": {\n    "value": "10",\n    "default": "10",\n    "set": false,\n    "in_effect": "10",\n    "applies": "now"\n  },\n  "commands.keep_days": {\n    "value": "0",\n    "default": "0",\n    "set": false,\n    "in_effect": "0",\n    "applies": "now"\n  },\n  "discover_interval": {\n    "value": "30m",\n    "default": "30m",\n    "set": false,\n    "in_effect": "30m",\n    "applies": "restart"\n  },\n  "duty_wait": {\n    "value": "10m",\n    "default": "10m",\n    "set": false,\n    "in_effect": "10m",\n    "applies": "restart"\n  },\n  "integrations.requests": {\n    "value": "true",\n    "default": "true",\n    "set": false,\n    "in_effect": "true",\n    "applies": "now"\n  },\n  "log.keep_days": {\n    "value": "30",\n    "default": "30",\n    "set": false,\n    "in_effect": "30",\n    "applies": "now"\n  },\n  "node.id": {\n    "value": "01a25b56-e700-7613-8caf-3159ff41c1b5",\n    "set": true,\n    "read_only": true\n  },\n  "poll_interval": {\n    "value": "10s",\n    "default": "10s",\n    "set": false,\n    "in_effect": "10s",\n    "applies": "restart"\n  },\n  "refresh_interval": {\n    "value": "6h",\n    "default": "6h",\n    "set": false,\n    "in_effect": "6h",\n    "applies": "restart"\n  },\n  "serverbackup.time": {\n    "value": "03:30",\n    "default": "03:30",\n    "set": false,\n    "in_effect": "03:30",\n    "applies": "now"\n  },\n  "stale_after": {\n    "value": "36h",\n    "default": "50h",\n    "set": true,\n    "in_effect": "36h",\n    "applies": "now"\n  },\n  "stale_after_wall": {\n    "value": "24h",\n    "default": "24h",\n    "set": false,\n    "in_effect": "24h",\n    "applies": "now"\n  },\n  "tenant.id": {\n    "value": "01a25b56-e700-761b-9379-677b7d313d50",\n    "set": true,\n    "read_only": true\n  },\n  "update.auto": {\n    "value": "off",\n    "default": "off",\n    "set": false,\n    "in_effect": "off",\n    "applies": "now"\n  },\n  "update.auto_window": {\n    "value": "03:00-05:00",\n    "default": "03:00-05:00",\n    "set": false,\n    "in_effect": "03:00-05:00",\n    "applies": "now"\n  },\n  "update.channel": {\n    "value": "alpha",\n    "default": "alpha",\n    "set": false,\n    "in_effect": "alpha",\n    "applies": "now"\n  },\n  "window_alert_after": {\n    "value": "10m",\n    "default": "10m",\n    "set": false,\n    "in_effect": "10m",\n    "applies": "now"\n  },\n  "window_warn_after": {\n    "value": "5m",\n    "default": "5m",\n    "set": false,\n    "in_effect": "5m",\n    "applies": "now"\n  }\n}\n','\n',char(10)),'2026-12-09T15:05:51.844Z','2026-12-09T15:05:51.846Z','2026-12-09T15:05:51.846Z',2,'01a25b56-e700-7613-8caf-3159ff41c1b5');
INSERT INTO commands VALUES(2,'01a25b56-e7f4-74d9-ae1e-ec90548eee08',NULL,1,1,1,'','setpoint','room:1','{"hash":"5f293fe771d4140c4d78bd5ca35c947081e85a71e01c32ef3516aa9c167b428a","method":"PUT","path":"/api/v1/cubes/KEQ0000100/devices/000001/setpoint","query":""}','acknowledged',200,replace('{\n  "budget": {\n    "duty_cycle_pct": 0,\n    "free_memory_slots": 49,\n    "updated_at": "2026-12-09T16:05:51.861484332+01:00",\n    "max_memory_slots": 50\n  },\n  "confirmation": "pending",\n  "discarded": false,\n  "ok": true\n}\n','\n',char(10)),'2026-12-09T15:05:51.860Z','2026-12-09T15:05:51.862Z','2026-12-09T15:05:51.862Z',3,'01a25b56-e700-7613-8caf-3159ff41c1b5');
INSERT INTO commands VALUES(3,'01a25b56-e7f5-72f2-8f83-e0ba53908bea',2,1,1,1,'','step','','{"key":"setpoint:room:1","lines":1,"priority":2,"radio":1,"reconnect":false,"room":0,"wakeup":false}','acknowledged',0,'{"answers":["S:00,0,31"],"budget":{"duty_cycle_pct":0,"free_memory_slots":49,"updated_at":"2026-12-09T16:05:51.861484332+01:00","max_memory_slots":50},"discarded":false}','2026-12-09T15:05:51.861Z','2026-12-09T15:05:51.861Z','2026-12-09T15:05:51.861Z',3,'01a25b56-e700-7613-8caf-3159ff41c1b5');
INSERT INTO commands VALUES(4,'01a25b56-e804-72da-a6a9-dc8cccfdfd56',NULL,1,1,1,'','setpoint','room:5','{"hash":"a9a58674ca9751b99aedd555853431c98e615da74c321f416726add642100bb3","method":"PUT","path":"/api/v1/cubes/KEQ0000100/rooms/5/setpoint","query":""}','acknowledged',200,replace('{\n  "budget": {\n    "duty_cycle_pct": 0,\n    "free_memory_slots": 49,\n    "updated_at": "2026-12-09T16:05:52.062894138+01:00",\n    "max_memory_slots": 50\n  },\n  "confirmation": "pending",\n  "discarded": false,\n  "ok": true\n}\n','\n',char(10)),'2026-12-09T15:05:51.876Z','2026-12-09T15:05:52.063Z','2026-12-09T15:05:52.063Z',3,'01a25b56-e700-7613-8caf-3159ff41c1b5');
INSERT INTO commands VALUES(5,'01a25b56-e804-7be8-8823-b8441a0a4ff7',4,1,1,1,'','step','','{"key":"setpoint:room:5","lines":1,"priority":2,"radio":1,"reconnect":false,"room":0,"wakeup":false}','acknowledged',0,'{"answers":["S:00,0,31"],"budget":{"duty_cycle_pct":0,"free_memory_slots":49,"updated_at":"2026-12-09T16:05:52.062894138+01:00","max_memory_slots":50},"discarded":false}','2026-12-09T15:05:51.876Z','2026-12-09T15:05:52.063Z','2026-12-09T15:05:52.063Z',3,'01a25b56-e700-7613-8caf-3159ff41c1b5');
INSERT INTO commands VALUES(6,'01a25b56-e8cb-7ef5-9fec-fad70e11887d',NULL,1,1,1,'','room.rename','room:5','{"hash":"7d19666eb667d8055bcb96ccb00bb6094c6e85e3933dcb23c7b62574be0875e0","method":"PUT","path":"/api/v1/cubes/KEQ0000100/rooms/5","query":""}','acknowledged',200,replace('{\n  "ok": true\n}\n','\n',char(10)),'2026-12-09T15:05:52.075Z','2026-12-09T15:05:52.266Z','2026-12-09T15:05:52.266Z',3,'01a25b56-e700-7613-8caf-3159ff41c1b5');
INSERT INTO commands VALUES(7,'01a25b56-e8cc-7a35-b0d5-71a034e7bf0e',6,1,1,1,'','step','','{"key":"metadata","lines":1,"priority":2,"radio":0,"reconnect":false,"room":0,"wakeup":false}','acknowledged',0,'{"answers":["A:"],"budget":{"duty_cycle_pct":0,"free_memory_slots":49,"updated_at":"2026-12-09T16:05:52.062894138+01:00","max_memory_slots":50},"discarded":false}','2026-12-09T15:05:52.076Z','2026-12-09T15:05:52.265Z','2026-12-09T15:05:52.265Z',3,'01a25b56-e700-7613-8caf-3159ff41c1b5');
INSERT INTO commands VALUES(8,'01a25b56-e997-7978-b741-b5d7286d8a3f',NULL,1,1,1,'','backup.take','cube:KEQ0000100','{"hash":"100f64b5013f924491098335cbb093208b009a8b0461887abc12f9c6cdb591d1","method":"POST","path":"/api/v1/cubes/KEQ0000100/backups","query":""}','acknowledged',201,replace('{\n  "id": 1,\n  "taken_at": "2026-12-09T15:05:52.467Z",\n  "reason": "manual",\n  "format": "json",\n  "tool": "massimo v0.18.0-alpha.1 (go1.26.8, linux/amd64)",\n  "size": 26167,\n  "sha256": "98e6d5627ab39c7b3cd1bafe0f1739af3b1c31fd05ad5d203f9a15124d07ed62",\n  "user": "owner"\n}\n','\n',char(10)),'2026-12-09T15:05:52.279Z','2026-12-09T15:05:52.468Z','2026-12-09T15:05:52.468Z',3,'01a25b56-e700-7613-8caf-3159ff41c1b5');
INSERT INTO commands VALUES(9,'01a25b56-e998-715e-ad8c-b358f8730f46',8,1,1,1,'','step','','{"key":"","lines":1,"priority":2,"radio":0,"reconnect":false,"room":0,"wakeup":false}','acknowledged',0,'{"answers":["F:ntp.homematic.com,ntp.homematic.com"],"budget":{"duty_cycle_pct":0,"free_memory_slots":49,"updated_at":"2026-12-09T16:05:52.062894138+01:00","max_memory_slots":50},"discarded":false}','2026-12-09T15:05:52.280Z','2026-12-09T15:05:52.466Z','2026-12-09T15:05:52.466Z',3,'01a25b56-e700-7613-8caf-3159ff41c1b5');
CREATE TABLE log (
    id         INTEGER PRIMARY KEY,
    uuid       TEXT    NOT NULL UNIQUE,
    cube_id    INTEGER REFERENCES cubes (id) ON DELETE CASCADE, -- NULL: the server's
    time       TEXT    NOT NULL,
    kind       TEXT    NOT NULL,                  -- connected, state, paired, cube_found, … as the stream names them
    source     TEXT    NOT NULL DEFAULT '',       -- device, cube, system, config, …; '' a row of a binary before 0009
    level      INTEGER NOT NULL DEFAULT 0,        -- slog's: -4 debug, 0 info, 4 warn, 8 error
    device     TEXT    NOT NULL DEFAULT '',       -- radio address, '' when none
    serial     TEXT    NOT NULL DEFAULT '',       -- the device's serial number, or the Cube's for its own lines
    effective_user_id    INTEGER REFERENCES users (id),     -- who started it; NULL: the Cube, the server's own jobs, a server without users
    data       TEXT    NOT NULL,                  -- JSON: the event object as GET …/log returns it
    command_id INTEGER REFERENCES commands (id) ON DELETE SET NULL, -- the command the row belongs to
    visibility TEXT    NOT NULL DEFAULT 'read' CHECK (visibility IN ('read', 'audit'))
, real_user_id INTEGER REFERENCES users (id));
INSERT INTO log VALUES(1,'01a25b56-e79c-734d-9f5b-1c99296d0011',NULL,'2026-12-09T15:05:51.758Z','server_started','system',0,'','',NULL,'{"kind":"server_started","source":"system","level":"info","summary":{"version":"v0.18.0-alpha.1"},"time":"2026-12-09T16:05:51.758903129+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(2,'01a25b56-e79c-7413-815b-1b6437869699',1,'2026-12-09T15:05:51.764Z','hello','cube',-4,'','',NULL,'{"kind":"hello","source":"cube","level":"debug","summary":{"duty_cycle_pct":0,"firmware":"1.1.3","free_memory_slots":50},"time":"2026-12-09T16:05:51.764819129+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(3,'01a25b56-e79c-7453-a01e-d54ee68cd455',1,'2026-12-09T15:05:51.765Z','metadata','cube',-4,'','',NULL,'{"kind":"metadata","source":"cube","level":"debug","summary":{"devices":8,"rooms":6},"time":"2026-12-09T16:05:51.765379429+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(4,'01a25b56-e79c-7499-b8e5-e8aff16c84a1',1,'2026-12-09T15:05:51.766Z','config','cube',-4,'0a0107','KEQ0000100',NULL,'{"kind":"config","device":"0a0107","serial":"KEQ0000100","source":"cube","level":"debug","summary":{"portal_enabled":false,"tz_summer":"BST","tz_winter":"GMT"},"time":"2026-12-09T16:05:51.766138929+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(5,'01a25b56-e79c-74e1-9180-7ec4a3444c90',1,'2026-12-09T15:05:51.766Z','config','device',-4,'0a010d','MEQ0000106',NULL,'{"kind":"config","device":"0a010d","serial":"MEQ0000106","source":"device","level":"debug","state":{"rf_address":"0a010d","type":"radiator_thermostat","name":"Radiator Schlafzimmer","room_id":6,"serial":"MEQ0000106","reported":true,"state":{"mode":"auto","setpoint":21,"actual_temp":21.3,"valve_pct":20,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-09T16:05:51.762077929+01:00","battery":"ok","comfort_temp":21.5,"eco_temp":16.5},"summary":{"comfort_temp":21.5,"eco_temp":16.5,"temp_offset":0},"time":"2026-12-09T16:05:51.76636873+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(6,'01a25b56-e79c-752c-b006-b25409adbf74',1,'2026-12-09T15:05:51.766Z','config','device',-4,'0a0108','MEQ0000103',NULL,'{"kind":"config","device":"0a0108","serial":"MEQ0000103","source":"device","level":"debug","state":{"rf_address":"0a0108","type":"radiator_thermostat","name":"Radiator Thermostat 1","room_id":3,"serial":"MEQ0000103","reported":true,"state":{"mode":"manual","setpoint":20.5,"actual_temp":19.8,"valve_pct":25,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-09T16:05:51.762077929+01:00","battery":"ok","comfort_temp":22,"eco_temp":15},"summary":{"comfort_temp":22,"eco_temp":15,"temp_offset":0},"time":"2026-12-09T16:05:51.76660193+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(7,'01a25b56-e79c-7572-98fb-3a25c8ce3391',1,'2026-12-09T15:05:51.767Z','config','device',-4,'0a0109','MEQ0000102',NULL,'{"kind":"config","device":"0a0109","serial":"MEQ0000102","source":"device","level":"debug","state":{"rf_address":"0a0109","type":"radiator_thermostat","name":"Radiator Büro","room_id":2,"serial":"MEQ0000102","reported":true,"state":{"mode":"auto","setpoint":20,"actual_temp":22.4,"valve_pct":30,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-09T16:05:51.762077929+01:00","battery":"ok","comfort_temp":22,"eco_temp":15},"summary":{"comfort_temp":22,"eco_temp":15,"temp_offset":0},"time":"2026-12-09T16:05:51.76749373+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(8,'01a25b56-e79c-759e-889d-4e68b6e3c85f',1,'2026-12-09T15:05:51.767Z','config','device',-4,'0a010b','MEQ0000104',NULL,'{"kind":"config","device":"0a010b","serial":"MEQ0000104","source":"device","level":"debug","state":{"rf_address":"0a010b","type":"radiator_thermostat","name":"Radiator Kind 2","room_id":4,"serial":"MEQ0000104","reported":true,"state":{"mode":"manual","setpoint":19.5,"actual_temp":20.5,"valve_pct":35,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-09T16:05:51.762077929+01:00","battery":"ok","comfort_temp":22,"eco_temp":15},"summary":{"comfort_temp":22,"eco_temp":15,"temp_offset":0},"time":"2026-12-09T16:05:51.76787423+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(9,'01a25b56-e79c-75db-80f4-a5c89f131154',1,'2026-12-09T15:05:51.768Z','config','device',-4,'0a010a','MEQ0000101',NULL,'{"kind":"config","device":"0a010a","serial":"MEQ0000101","source":"device","level":"debug","state":{"rf_address":"0a010a","type":"radiator_thermostat","name":"Radiator Wohnzimmer","room_id":1,"serial":"MEQ0000101","reported":true,"state":{"mode":"auto","setpoint":19,"actual_temp":18.7,"valve_pct":40,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-09T16:05:51.762077929+01:00","battery":"ok","comfort_temp":22,"eco_temp":15},"summary":{"comfort_temp":22,"eco_temp":15,"temp_offset":0},"time":"2026-12-09T16:05:51.76838463+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(10,'01a25b56-e79c-7624-b89a-9e76fd73c682',1,'2026-12-09T15:05:51.768Z','config','device',-4,'0a010c','MEQ0000105',NULL,'{"kind":"config","device":"0a010c","serial":"MEQ0000105","source":"device","level":"debug","state":{"rf_address":"0a010c","type":"radiator_thermostat","name":"Radiator Kind 1","room_id":5,"serial":"MEQ0000105","reported":true,"state":{"mode":"manual","setpoint":18.5,"actual_temp":19.2,"valve_pct":45,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-09T16:05:51.762077929+01:00","battery":"ok","comfort_temp":22,"eco_temp":15},"summary":{"comfort_temp":22,"eco_temp":15,"temp_offset":0},"time":"2026-12-09T16:05:51.76859023+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(11,'01a25b56-e79c-7650-8a62-b967eb9aea24',1,'2026-12-09T15:05:51.768Z','config','device',-4,'0a1b2c','MEQ0000001',NULL,'{"kind":"config","device":"0a1b2c","serial":"MEQ0000001","source":"device","level":"debug","state":{"rf_address":"0a1b2c","type":"shutter_contact","name":"Fenster Kind 1","room_id":5,"serial":"MEQ0000001","reported":true,"state":{"mode":"vacation","window_open":true,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-09T16:05:51.762077929+01:00","window":{"open_since":"2026-12-09T16:05:51.762077929+01:00","warn_at":"2026-12-09T16:10:51.762077929+01:00","alert_at":"2026-12-09T16:15:51.762077929+01:00"},"battery":"ok"},"summary":{"firmware":16},"time":"2026-12-09T16:05:51.76877173+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(12,'01a25b56-e79c-7677-b255-bf9f3fe3f5a3',1,'2026-12-09T15:05:51.768Z','config','device',-4,'0a010e','MEQ0000107',NULL,'{"kind":"config","device":"0a010e","serial":"MEQ0000107","source":"device","level":"debug","state":{"rf_address":"0a010e","type":"eco_switch","name":"Eco-Taster Kind 2","room_id":4,"serial":"MEQ0000107","reported":true,"state":{"mode":"auto","battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-09T16:05:51.762077929+01:00","battery":"ok"},"summary":{"firmware":16},"time":"2026-12-09T16:05:51.76895743+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(13,'01a25b56-e79c-76a0-a3c6-e0657e61cef2',1,'2026-12-09T15:05:51.769Z','state','device',0,'0a010d','MEQ0000106',NULL,'{"kind":"state","device":"0a010d","serial":"MEQ0000106","source":"device","level":"info","state":{"rf_address":"0a010d","type":"radiator_thermostat","name":"Radiator Schlafzimmer","room_id":6,"serial":"MEQ0000106","reported":true,"state":{"mode":"auto","setpoint":21,"actual_temp":21.3,"valve_pct":20,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-09T16:05:51.762077929+01:00","battery":"ok","comfort_temp":21.5,"eco_temp":16.5},"time":"2026-12-09T16:05:51.76914243+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(14,'01a25b56-e79c-76c7-b3a9-ec24c9ea9b37',1,'2026-12-09T15:05:51.769Z','state','device',0,'0a0108','MEQ0000103',NULL,'{"kind":"state","device":"0a0108","serial":"MEQ0000103","source":"device","level":"info","state":{"rf_address":"0a0108","type":"radiator_thermostat","name":"Radiator Thermostat 1","room_id":3,"serial":"MEQ0000103","reported":true,"state":{"mode":"manual","setpoint":20.5,"actual_temp":19.8,"valve_pct":25,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-09T16:05:51.762077929+01:00","battery":"ok","comfort_temp":22,"eco_temp":15},"time":"2026-12-09T16:05:51.76989533+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(15,'01a25b56-e79c-76ed-8c14-6f71b0cbeccb',1,'2026-12-09T15:05:51.770Z','state','device',0,'0a0109','MEQ0000102',NULL,'{"kind":"state","device":"0a0109","serial":"MEQ0000102","source":"device","level":"info","state":{"rf_address":"0a0109","type":"radiator_thermostat","name":"Radiator Büro","room_id":2,"serial":"MEQ0000102","reported":true,"state":{"mode":"auto","setpoint":20,"actual_temp":22.4,"valve_pct":30,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-09T16:05:51.762077929+01:00","battery":"ok","comfort_temp":22,"eco_temp":15},"time":"2026-12-09T16:05:51.77010323+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(16,'01a25b56-e79c-7718-a030-d5fa6e466afb',1,'2026-12-09T15:05:51.770Z','state','device',0,'0a010b','MEQ0000104',NULL,'{"kind":"state","device":"0a010b","serial":"MEQ0000104","source":"device","level":"info","state":{"rf_address":"0a010b","type":"radiator_thermostat","name":"Radiator Kind 2","room_id":4,"serial":"MEQ0000104","reported":true,"state":{"mode":"manual","setpoint":19.5,"actual_temp":20.5,"valve_pct":35,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-09T16:05:51.762077929+01:00","battery":"ok","comfort_temp":22,"eco_temp":15},"time":"2026-12-09T16:05:51.77032673+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(17,'01a25b56-e79c-7740-8c8d-a98768aacf68',1,'2026-12-09T15:05:51.770Z','state','device',0,'0a010a','MEQ0000101',NULL,'{"kind":"state","device":"0a010a","serial":"MEQ0000101","source":"device","level":"info","state":{"rf_address":"0a010a","type":"radiator_thermostat","name":"Radiator Wohnzimmer","room_id":1,"serial":"MEQ0000101","reported":true,"state":{"mode":"auto","setpoint":19,"actual_temp":18.7,"valve_pct":40,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-09T16:05:51.762077929+01:00","battery":"ok","comfort_temp":22,"eco_temp":15},"time":"2026-12-09T16:05:51.77056103+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(18,'01a25b56-e79c-7767-a64a-edb6332849f6',1,'2026-12-09T15:05:51.770Z','state','device',0,'0a010c','MEQ0000105',NULL,'{"kind":"state","device":"0a010c","serial":"MEQ0000105","source":"device","level":"info","state":{"rf_address":"0a010c","type":"radiator_thermostat","name":"Radiator Kind 1","room_id":5,"serial":"MEQ0000105","reported":true,"state":{"mode":"manual","setpoint":18.5,"actual_temp":19.2,"valve_pct":45,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-09T16:05:51.762077929+01:00","battery":"ok","comfort_temp":22,"eco_temp":15},"time":"2026-12-09T16:05:51.77074583+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(19,'01a25b56-e79c-778f-8dc5-f0a87fe84406',1,'2026-12-09T15:05:51.771Z','state','device',0,'0a1b2c','MEQ0000001',NULL,'{"kind":"state","device":"0a1b2c","serial":"MEQ0000001","source":"device","level":"info","state":{"rf_address":"0a1b2c","type":"shutter_contact","name":"Fenster Kind 1","room_id":5,"serial":"MEQ0000001","reported":true,"state":{"mode":"vacation","window_open":true,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-09T16:05:51.762077929+01:00","window":{"open_since":"2026-12-09T16:05:51.762077929+01:00","warn_at":"2026-12-09T16:10:51.762077929+01:00","alert_at":"2026-12-09T16:15:51.762077929+01:00"},"battery":"ok"},"time":"2026-12-09T16:05:51.77101853+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(20,'01a25b56-e79c-77b6-abee-11e0f9f7da63',1,'2026-12-09T15:05:51.771Z','state','device',0,'0a010e','MEQ0000107',NULL,'{"kind":"state","device":"0a010e","serial":"MEQ0000107","source":"device","level":"info","state":{"rf_address":"0a010e","type":"eco_switch","name":"Eco-Taster Kind 2","room_id":4,"serial":"MEQ0000107","reported":true,"state":{"mode":"auto","battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-09T16:05:51.762077929+01:00","battery":"ok"},"time":"2026-12-09T16:05:51.77128593+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(21,'01a25b56-e79c-77dd-a36c-f0322b0c971b',1,'2026-12-09T15:05:51.771Z','connected','cube',0,'','',NULL,'{"kind":"connected","source":"cube","level":"info","summary":{"cause":"start","devices":8,"duty_cycle_pct":0,"firmware":"1.1.3","free_memory_slots":50,"rooms":6},"time":"2026-12-09T16:05:51.77183393+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(22,'01a25b56-eadb-7326-aa1f-5f10deda8310',NULL,'2026-12-09T15:05:52.602Z','change','config',0,'','',NULL,'{"kind":"change","level":"info","source":"config","summary":{"action":"user.add","set":{"password":true,"role":"viewer"},"subject":{"display_name":"","id":2,"name":"anna","role":"viewer","uuid":"01a25b56-ead9-7d0f-a608-a937b6453f35"},"target":"user:anna","via":"cli"},"time":"2026-12-09T16:05:52.602892153+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(23,'01a25b56-eaff-7146-84ca-43a63cf53db6',NULL,'2026-12-09T15:05:52.638Z','change','config',0,'','',NULL,'{"kind":"change","level":"info","source":"config","summary":{"action":"token.add","set":{"label":"fixture","user":"anna"},"target":"token:2","via":"cli"},"time":"2026-12-09T16:05:52.638764254+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(24,'01a25b56-ebcf-7e25-abdf-c2657747589d',NULL,'2026-12-09T15:05:51.844Z','change','config',0,'','',1,'{"kind":"change","source":"config","level":"info","summary":{"action":"settings.update","changes":{"stale_after":{"from":null,"to":"36h"}},"set":{"stale_after":"36h"}},"time":"2026-12-09T16:05:51.844190432+01:00","command":1}',1,'read',1);
INSERT INTO log VALUES(25,'01a25b56-ebd0-70a6-aa64-0ea22b0d27b6',1,'2026-12-09T15:05:51.861Z','command','queue',-4,'','',NULL,'{"kind":"command","source":"queue","level":"debug","summary":{"key":"setpoint:room:1","lines":1,"radio":1,"state":"queued","step":3},"time":"2026-12-09T16:05:51.861547232+01:00","command":2}',2,'read',NULL);
INSERT INTO log VALUES(26,'01a25b56-ebd0-70f9-9429-0586b7bd238a',1,'2026-12-09T15:05:51.861Z','command','queue',-4,'','',NULL,'{"kind":"command","source":"queue","level":"debug","summary":{"key":"setpoint:room:1","state":"sent","step":3},"time":"2026-12-09T16:05:51.861776932+01:00","command":2}',2,'read',NULL);
INSERT INTO log VALUES(27,'01a25b56-ebd0-7133-bcd2-5295baafa29e',1,'2026-12-09T15:05:51.861Z','command','queue',0,'','',NULL,'{"kind":"command","source":"queue","level":"info","summary":{"duty_pct":0,"free_slots":49,"key":"setpoint:room:1","state":"acknowledged","step":3},"time":"2026-12-09T16:05:51.861920132+01:00","command":2}',2,'read',NULL);
INSERT INTO log VALUES(28,'01a25b56-ebd0-7166-960d-a7ec91ae44d9',1,'2026-12-09T15:05:51.860Z','change','config',0,'','',1,'{"kind":"change","source":"config","level":"info","summary":{"action":"setpoint","set":{"mode":"manual","temp":21.5},"target":"room:1"},"time":"2026-12-09T16:05:51.860081332+01:00","command":2}',2,'read',1);
INSERT INTO log VALUES(29,'01a25b56-ebd0-719b-8630-09c2e91e66a7',1,'2026-12-09T15:05:51.877Z','command','queue',-4,'','',NULL,'{"kind":"command","source":"queue","level":"debug","summary":{"key":"setpoint:room:5","lines":1,"radio":1,"state":"queued","step":5},"time":"2026-12-09T16:05:51.877090033+01:00","command":4}',4,'read',NULL);
INSERT INTO log VALUES(30,'01a25b56-ebd0-71c9-8ea2-77456c509eee',1,'2026-12-09T15:05:52.063Z','command','queue',-4,'','',NULL,'{"kind":"command","source":"queue","level":"debug","summary":{"key":"setpoint:room:5","state":"sent","step":5},"time":"2026-12-09T16:05:52.063074138+01:00","command":4}',4,'read',NULL);
INSERT INTO log VALUES(31,'01a25b56-ebd0-71f6-9a01-6e0702a42cef',1,'2026-12-09T15:05:52.063Z','command','queue',0,'','',NULL,'{"kind":"command","source":"queue","level":"info","summary":{"duty_pct":0,"free_slots":49,"key":"setpoint:room:5","state":"acknowledged","step":5},"time":"2026-12-09T16:05:52.063302738+01:00","command":4}',4,'read',NULL);
INSERT INTO log VALUES(32,'01a25b56-ebd0-7221-bb7e-5b5a8bd87fc4',1,'2026-12-09T15:05:51.875Z','change','config',0,'','',1,'{"kind":"change","source":"config","level":"info","summary":{"action":"setpoint","set":{"mode":"manual","temp":20},"target":"room:5"},"time":"2026-12-09T16:05:51.875986333+01:00","command":4}',4,'read',1);
INSERT INTO log VALUES(33,'01a25b56-ebd0-7251-af36-cf6847ea2dcf',1,'2026-12-09T15:05:52.076Z','command','queue',-4,'','',NULL,'{"kind":"command","source":"queue","level":"debug","summary":{"key":"metadata","lines":1,"radio":0,"state":"queued","step":7},"time":"2026-12-09T16:05:52.076894538+01:00","command":6}',6,'read',NULL);
INSERT INTO log VALUES(34,'01a25b56-ebd0-727e-a9b8-9e34a157a220',1,'2026-12-09T15:05:52.264Z','command','queue',-4,'','',NULL,'{"kind":"command","source":"queue","level":"debug","summary":{"key":"metadata","state":"sent","step":7},"time":"2026-12-09T16:05:52.264917443+01:00","command":6}',6,'read',NULL);
INSERT INTO log VALUES(35,'01a25b56-ebd0-72f6-a118-a874d2747e40',1,'2026-12-09T15:05:52.265Z','metadata','cube',0,'','',NULL,'{"kind":"metadata","source":"cube","level":"info","list_changes":[{"what":"room_renamed","room":5,"name":"Fixture room","from":"Kind 1"}],"time":"2026-12-09T16:05:52.265195843+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(36,'01a25b56-ebd0-7332-b6ce-4719936e0d0e',1,'2026-12-09T15:05:52.265Z','command','queue',0,'','',NULL,'{"kind":"command","source":"queue","level":"info","summary":{"duty_pct":0,"free_slots":49,"key":"metadata","state":"acknowledged","step":7},"time":"2026-12-09T16:05:52.265936243+01:00","command":6}',6,'read',NULL);
INSERT INTO log VALUES(37,'01a25b56-ebd0-7366-a00f-295ccd1d72f3',1,'2026-12-09T15:05:52.075Z','change','config',0,'','',1,'{"kind":"change","source":"config","level":"info","summary":{"action":"room.rename","set":{"name":"Fixture room"},"target":"room:5"},"time":"2026-12-09T16:05:52.075769338+01:00","command":6}',6,'read',1);
INSERT INTO log VALUES(38,'01a25b56-ebd0-7396-b6b1-3b9e2f9009d2',1,'2026-12-09T15:05:52.280Z','command','queue',-4,'','',NULL,'{"kind":"command","source":"queue","level":"debug","summary":{"key":"","lines":1,"radio":0,"state":"queued","step":9},"time":"2026-12-09T16:05:52.280292644+01:00","command":8}',8,'read',NULL);
INSERT INTO log VALUES(39,'01a25b56-ebd0-73bf-a0f2-0e74bbdc9da7',1,'2026-12-09T15:05:52.466Z','command','queue',-4,'','',NULL,'{"kind":"command","source":"queue","level":"debug","summary":{"key":"","state":"sent","step":9},"time":"2026-12-09T16:05:52.466062949+01:00","command":8}',8,'read',NULL);
INSERT INTO log VALUES(40,'01a25b56-ebd0-73ec-b216-85ddd41a596a',1,'2026-12-09T15:05:52.466Z','command','queue',0,'','',NULL,'{"kind":"command","source":"queue","level":"info","summary":{"duty_pct":0,"free_slots":49,"key":"","state":"acknowledged","step":9},"time":"2026-12-09T16:05:52.466412349+01:00","command":8}',8,'read',NULL);
INSERT INTO log VALUES(41,'01a25b56-ebd0-7415-8447-7a25b3753d38',1,'2026-12-09T15:05:52.468Z','backup','system',0,'','',1,'{"kind":"backup","source":"system","level":"info","summary":{"bytes":26167,"id":1,"reason":"manual"},"time":"2026-12-09T16:05:52.468115849+01:00"}',NULL,'read',1);
INSERT INTO log VALUES(42,'01a25b56-f2ed-7486-9213-ea04885b22e7',NULL,'2026-12-09T15:05:54.668Z','server_stopping','system',0,'','',NULL,'{"kind":"server_stopping","source":"system","level":"info","summary":{"why":"stop"},"time":"2026-12-09T16:05:54.66832001+01:00"}',NULL,'read',NULL);
CREATE TABLE rooms (
    id          INTEGER PRIMARY KEY,
    uuid        TEXT    NOT NULL UNIQUE,            -- the room's uid in the API (room_uid)
    cube_id     INTEGER NOT NULL REFERENCES cubes (id) ON DELETE CASCADE,
    room_id     INTEGER NOT NULL,                   -- the Cube's room number, 1..254
    temp_method TEXT    NOT NULL DEFAULT 'median' CHECK (temp_method IN ('median', 'mean')),
    rf_address  TEXT    NOT NULL DEFAULT '',        -- the virtual wall thermostat's radio address, 6 hex digits; '' its room number
    created_at  TEXT    NOT NULL,
    updated_at  TEXT    NOT NULL,
    updated_by  INTEGER REFERENCES users (id),
    version     INTEGER NOT NULL DEFAULT 1,
    deleted_at  TEXT,
    origin      TEXT    NOT NULL DEFAULT ''
);
INSERT INTO rooms VALUES(1,'01a25b56-e794-7efe-b12c-24f3196fec0a',1,1,'median','','2026-12-09T15:05:51.764Z','2026-12-09T15:05:51.764Z',NULL,1,NULL,'01a25b56-e700-7613-8caf-3159ff41c1b5');
INSERT INTO rooms VALUES(2,'01a25b56-e795-707a-90b4-5887fdf678d6',1,3,'median','','2026-12-09T15:05:51.764Z','2026-12-09T15:05:51.764Z',NULL,1,NULL,'01a25b56-e700-7613-8caf-3159ff41c1b5');
INSERT INTO rooms VALUES(3,'01a25b56-e795-70f1-9dcc-cccfbbc39baa',1,2,'median','','2026-12-09T15:05:51.764Z','2026-12-09T15:05:51.764Z',NULL,1,NULL,'01a25b56-e700-7613-8caf-3159ff41c1b5');
INSERT INTO rooms VALUES(4,'01a25b56-e795-715a-a833-f9b8de0d94dc',1,5,'median','','2026-12-09T15:05:51.764Z','2026-12-09T15:05:51.764Z',NULL,1,NULL,'01a25b56-e700-7613-8caf-3159ff41c1b5');
INSERT INTO rooms VALUES(5,'01a25b56-e795-720f-8910-6027aa980e7a',1,4,'median','','2026-12-09T15:05:51.764Z','2026-12-09T15:05:51.764Z',NULL,1,NULL,'01a25b56-e700-7613-8caf-3159ff41c1b5');
INSERT INTO rooms VALUES(6,'01a25b56-e795-728a-97af-00247275ea0f',1,6,'median','','2026-12-09T15:05:51.764Z','2026-12-09T15:05:51.764Z',NULL,1,NULL,'01a25b56-e700-7613-8caf-3159ff41c1b5');
CREATE TABLE backup_data (
    id   INTEGER PRIMARY KEY REFERENCES backups (id) ON DELETE CASCADE,  -- the backup's
    data BLOB    NOT NULL                                                -- the backup file, gzip
);
INSERT INTO backup_data VALUES(1,X'1f8b08000000000000ffec5ddd92a24816beafa720b8da8db5ad04d45223e62251b02d0bbb51a17e26260c04045a201d7e446ba3df6ceee6c53690524194eeb67431a6f0a69a3ce93987ef4b8e7c9909fddf1b0cc317aae31ac8c69b18510a8f3d69a6da63c9c39b184e02b2f689203f81c688a83541b55925ff0388260078d4152133ec6649ae6b58085b8032512f834f9239d7a53281fd4b434499ac95eb25cc346c7f792b594aadf2efe8cbb23f51f12616e68061b8ab3a86b476d66378000020de826018ee4cc792a238aaeb8676200102dc6d6c53c3b102c9093de144992853f80d867d5f07b0bd39dec47e8ffad9debcac234bb524cf90cb32b2360ed2861b0cfb639be15846f6d4d07689ce91e349e658b5a589a92a78139b4aa6ab961246df599f89ee79f3e6edad252dcbea9f9fa8b2a236ebe0767dde9bfebeab8f27bee7217bec87d98203060505213bb5ea9bcd7b1d0786eda9ce36a9f034246b8d41871bbd39c730dc42b6a787c4826d53a0aa33455aed426118ae233ff4456d1bd074eaaaded85565642b21e8606df9be4bc0f52deb7002f4f04002d4cfc4278fc7a76ae02d852dbb0e4296bbe5779b86a16c067222ab47a4dbafc63ae7adedc0b092f0f889269d9229a7f4df7f3928d35f23c31f95f2d7fbfb2f5957331dd6331c56d20e0d5bc1c84c87930c87d59443d6587abea36221f8996ee50cb7b594dba1ac9bd2f427f851f0ed28882e51455d18b27a601c1cc46eebda5bcdd7811d4931240f39634f571d0bb99ee4ed3aed4a12b72949149eca7df0e6021b6d5d6044ec2410b2c67b7cc76a16b1032396c2eeb20aab10b2a6c8f1c69e6a851582dc8e430cc355196dda896aacdd92966357f5e6c8b0436f2415b71976dc5629c7bf183a1b47975ffc120d2f5cc35650304673d5de84ac1e315b86ed7b6b5212494d1072bd98316d5b48e6421dcfe530763d1e5c5165c994c751e1c05dc9f39df0dfe91e6fa58420f7c0887b2640dc756479ab385187c469abea6c3c7790e648568297a8ba4519fd1e6bc5127db6a08671ef4afb16dff68cf50803b52605f084f97be9a7bc924486d7bb26553dc96b56ae443dbc013877ae44a309ce9f2b5949e71a3bfa23fe4ddcf355b720f45cb95e01a181aad805a5e7cbf50a28f574df29183d5bae57c0e8d4310a3ecf95eb15f0b9bd3b3b0ba377974009340a467f8551ff7cf7b9059fb9f079b3dffa7d27733dc9539392d3428a1acdebd9be64c665565c548284729464cf97ccad1a6d94eb299115a92b32a1fb24cf539dd5d84441722a6d6d551d073907da4dc39e8d13c69bf8d9edcf3a1c9c9879f75c00993117b03f33b49d04208b49800f3e094066169cca890507649406b2499ce6352bd7cb0aeb8f08d20962f523c2f4eb02f023a2f4aba22a232ea89d7a1bb4fb5d3be0b571f2cd5536f264cec8ffbafc29b03f1bf6bf28540ae4df81fccd7eeb4f490ac9f7d0514171544e9064b972444e50e00ae484f47e394164c88983abd75b4d41e4a729a8a4062c54c575aa8a13ab43d63406099ac405a631f2bf733ab35629a0cf510115e0e7a7ab0aec73516b05f2392e565d64f991204e46e91a1780fe4118ddecb7be5701118da30a88a897ef8e28a0ca3528a0c9fb1550254301a576b26ed54f253ff553aca85c85f6c9ae3697596e3e756e286bb9f9224be32475895cf3dc5659109a37a167df5659509a37a5e7de5659309a37a3e7dd5659f099379fe756aa974089cc1fa5b32ad57f0c4637fbadefdffe473432b6ffeded0d4cacd75dc3f63ff9fd6ab5fa23b57af021c06aa1563fb85a25e350bfd976bf5ea7ef3ac8fe4dbcc49c3079f2a6ebfcd6ea0af0735dad2be0cf73bdae403fbf15bb02fb2b5db33b592f12f50caf17797428d40ec5a3601f07f99bfdd633a8b67af6435be411d556b906d5a6bc5fb5d53254db91b7d06cb55bed4cda8d485010576fb5721e7b2d133aa99070dbcfb14b3aeb97fcf4d91d2aa34e1097a8942471ea4e8c0c002e2adf0ae073936e05f479c9b602f97c245b817b5e72ad403e1fb156e0feff966a590fc31147651a4994a923328dbc86ada06a5aa68522c70d0c4fd633d5d95d5a9d3132fa34925c4f7dcf1ed05fa02017d08809796045d2d5fd3097b18c6c4f92b3742d38f4f420abda3bd84e5a8ccc806d21c99267201b3f2c1df126e639be7a715cb7ef81350d3bf61658fc7373f716e952f4c2e8122008aa04de3e25a2224f4900e41200258a2c11129800aa445014550251b7cd3b9ab966e88328895ab703f9f9d384d47dd532bdc9a3b86a694c0f062f0fc1ddf29bd4117a90d75ab4f0d05e7cbe5fb434e69ee6971de94907cad3bdd9fd7cbf9890a007f980a167de7c62f11aa721ba153c7302d947930e6bc5fcf65b90e941deec0f4426e0da30e04670d536eff5978ea92b9dc6aacb4471609803afc7fbbdb262ac1f3b402f4ff7de84ea83e7275ee3788e6e69ccc3481007ebfe6d26e8c3c6f0f971307f7e1a2c64837e901eabb36ebbcb401ed16d86608551d80f2eb9b6f055b0d899f4c88209d5d586a4e9bfb4e092e6c31c88780e643287fe37a9b3d45fecf97cf24898b2f61ce6d08be7c00dfaf11c1238439eef7556cb9dff365cb6672fe6c4ee8397a7781e2107d5781e142388df262b42787e4af45dd190f96dc371abf93648ee7844d3011cc169e321e62480d0853403779fafb7c73f41b22f3fcde84bea40f90c6b0fab86f7fca4f92f4f8cc7adaab39711aa70adc637e5f1de846db898741a0b89120398e78751fa2284b0a5c176747c3f0a8f61005b10c22f0cfc6d1f50a5043444b779a6c3f4e8c4e8e8ad98468b979fe12be46e0328ccdaa3fa90ef8a5d5ad0d82114bb8ca00d8634bbfd4b0ff9fed7e53dd4dfecf49e9d1134f61e825b66d6dad8d93dfb60784571d260d5d760b520d3de03ebf581aef82d5eee4560d18cc80e5e077d5da80ae9e4a2bf0341fcdc674876641eb60bda80a90a8f60f42c7e110fdb8734333207931fc4f922b2dee5e3a4c16a4460f14c6b0fac55122c180c19da15f860d96d331a3784cb94f336dde53bcb417b636f33a924b82ff4a0f56d67e7d28c071596e9edec87e2b43581473bfb89717e783e69b026115801c3ec8105f647d69015ba47998c18ef8abc9e610f19d7850933e2c4c1e028e34376e00eb8a5c866c5e92c995756102e1a270d961481a531f41e58cb07bad288833532879d1f80f545ecbe6482c5f597421d08bd2cc62976f43a888f9cf4c892c5af7d363e722e12270d961c1578c8b07b6011a99ac5e89ac89b596009c30e2db68ed61a41e35c9a01acf035e324560133e245be9e01d6031cf469b1fd9a01d639e2ec8115dee397181e4d1e209f04ab0d977ba8aa6147baad09fbd7ebe6ff1fc01f9aad20fc619d0d3b34ff27ec0b303c6ec1d9b03398cd21f71c1dafed1504bfc0e838980d3b43ce861c888eb5d9b0d3d22cf8e0ae8fdbe1f787c0841c84b416a63a1b76b4e71ee42bf78caefd160ae03f6ebeff2f0000ffff4d03395f37660000');
CREATE TABLE IF NOT EXISTS "integrations" (
    id                 INTEGER PRIMARY KEY,
    uuid               TEXT    NOT NULL UNIQUE,         -- its users' names begin with it
    kind               TEXT    NOT NULL CHECK (kind IN ('homeassistant')),
    name               TEXT    NOT NULL DEFAULT '',     -- the installation's name as reported (Home Assistant's location_name)
    instance_id        TEXT    NOT NULL DEFAULT '',     -- the installation id as accepted by the owner (32 hex)
    pending_instance   TEXT    NOT NULL DEFAULT '',     -- an installation id seen and not accepted yet
    url                TEXT    NOT NULL DEFAULT '',     -- the installation's address, for display
    app_version        TEXT    NOT NULL DEFAULT '',     -- the installation's version, for display
    max_caps           TEXT    NOT NULL DEFAULT '[]',   -- JSON list: the key's maximum, within the role integration
    state              TEXT    NOT NULL DEFAULT 'pending' CHECK (state IN ('pending', 'active', 'disabled', 'refused')),
    request_code       TEXT    NOT NULL DEFAULT '',     -- the short code both sides show while pending
    request_expires_at TEXT,                            -- a pending request's end
    request_remote     TEXT    NOT NULL DEFAULT '',     -- the address the request came from
    key_issued_at      TEXT,                            -- when its key was handed out
    merged_into        INTEGER REFERENCES integrations (id),  -- a request the owner attached to an integration it was before
    created_at         TEXT    NOT NULL,
    updated_at         TEXT    NOT NULL,
    updated_by         INTEGER REFERENCES users (id),
    version            INTEGER NOT NULL DEFAULT 1,
    deleted_at         TEXT,
    origin             TEXT    NOT NULL DEFAULT ''
, key_from TEXT);
CREATE TABLE IF NOT EXISTS "user_identities" (
    id                INTEGER PRIMARY KEY,
    uuid              TEXT    NOT NULL UNIQUE,
    effective_user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,  -- the user it acts as: its own, or the one it is linked to
    provider_id       INTEGER REFERENCES auth_providers (id) ON DELETE CASCADE,
    integration_id    INTEGER REFERENCES integrations (id) ON DELETE CASCADE,
    subject           TEXT,                             -- the provider's sub, the integration's user id, or system; NULL until a sign-in binds an e-mail
    email             TEXT    NOT NULL DEFAULT '',      -- lower case: the e-mail assigned, or the one of the sign-in that bound it
    created_at        TEXT    NOT NULL,
    created_by        INTEGER REFERENCES users (id),
    bound_at          TEXT,
    last_used_at      TEXT,
    name              TEXT    NOT NULL DEFAULT '',
    username          TEXT    NOT NULL DEFAULT '',
    groups            TEXT    NOT NULL DEFAULT '[]',
    real_user_id      INTEGER REFERENCES users (id),   -- an integration's: the user made at its first call, kept when linked
    system_generated  INTEGER NOT NULL DEFAULT 0,      -- an integration's own system user (Home Assistant's Supervisor, Cloud, …)
    last_level        TEXT    NOT NULL DEFAULT '' CHECK (last_level IN ('', 'view', 'control', 'admin')),  -- the level of its last call, for display
    updated_at        TEXT    NOT NULL,
    version           INTEGER NOT NULL DEFAULT 1,
    deleted_at        TEXT,
    origin            TEXT    NOT NULL DEFAULT '',
    CHECK ((provider_id IS NULL) <> (integration_id IS NULL))
);
CREATE TABLE IF NOT EXISTS "users" (
    id             INTEGER PRIMARY KEY,
    uuid           TEXT    NOT NULL UNIQUE,
    name           TEXT    NOT NULL,              -- the login name, lower case; an integration's users: <integrations.uuid>:[<subject>]
    display_name   TEXT    NOT NULL DEFAULT '',
    password_hash  TEXT    NOT NULL DEFAULT '',   -- argon2id in PHC string form; '' = no password login (keys only)
    opaque_record  BLOB,                          -- the OPAQUE registration record (auth_version 2)
    opaque_ksf     TEXT    NOT NULL DEFAULT '',   -- its key stretching
    auth_version   INTEGER NOT NULL DEFAULT 1,    -- 1: the server hashes the password; 2: OPAQUE
    role_id        INTEGER NOT NULL REFERENCES roles (id),
    integration_id INTEGER REFERENCES integrations (id),  -- the integration it is a user of; NULL for every other user
    disabled       INTEGER NOT NULL DEFAULT 0,
    expires_at     TEXT,                          -- guests: disabled from this time on
    invited_by     INTEGER REFERENCES users (id),
    created_at     TEXT    NOT NULL,
    updated_at     TEXT    NOT NULL,
    updated_by     INTEGER REFERENCES users (id),
    last_login_at  TEXT,
    version        INTEGER NOT NULL DEFAULT 1,
    deleted_at     TEXT,
    origin         TEXT    NOT NULL DEFAULT ''
);
INSERT INTO users VALUES(1,'01a25b56-e782-70ea-9378-e0627fd34491','owner','','',NULL,'',1,1,NULL,0,NULL,NULL,'2026-12-09T15:05:51.746Z','2026-12-09T15:05:51.746Z',NULL,NULL,1,NULL,'01a25b56-e700-7613-8caf-3159ff41c1b5');
INSERT INTO users VALUES(2,'01a25b56-ead9-7d0f-a608-a937b6453f35','anna','','',X'8c140256b1a9a01290121665946e3fa55d384f8c18a1bcf9391a5e9ab728e814ec4c3d1a7a1837834da32676562e206abc4b39189367b8409d2cbd696adab84c3b0610e7efdaa2d0cee103c8bdcb1db750ab12534453b602213e9df1ff80038d2a0c1ef7e3feb9019301ba1f41592d30eafe01eca2bdb7d699849f0876bc977af06c9864925401c10f900e5d8828ab35c88ec0f04c7e13592886a445b6112b82c94c14feb6e5bf063deeb639bd3af43306fbbd83963deef1de1c72047a7182bf','m=19456,t=2,p=1',2,5,NULL,0,NULL,NULL,'2026-12-09T15:05:52.601Z','2026-12-09T15:05:52.601Z',NULL,NULL,1,NULL,'01a25b56-e700-7613-8caf-3159ff41c1b5');
CREATE TABLE IF NOT EXISTS "roles" (
    id         INTEGER PRIMARY KEY,
    uuid       TEXT    NOT NULL UNIQUE,
    key        TEXT    NOT NULL,              -- 'owner', 'manager', 'operator', 'guest', 'viewer', 'integration', or the key of a created role
    name       TEXT    NOT NULL DEFAULT '',   -- display name; '' shows the key's translated default
    builtin    INTEGER NOT NULL DEFAULT 0,    -- 1: seeded; owner is builtin and immutable
    disabled   INTEGER NOT NULL DEFAULT 0,
    created_at TEXT    NOT NULL,
    updated_at TEXT    NOT NULL,
    updated_by INTEGER REFERENCES users (id),
    created_by INTEGER REFERENCES users (id),
    version    INTEGER NOT NULL DEFAULT 1,    -- a role replicates with its set; a change of the set bumps it
    deleted_at TEXT,
    origin     TEXT    NOT NULL DEFAULT ''    -- node.id of the node that made the last change
);
INSERT INTO roles VALUES(1,'01a25b56-e767-7072-871d-ae06baa09f30','owner','',1,0,'2026-12-09T15:05:51.616Z','2026-12-09T15:05:51.616Z',NULL,NULL,1,NULL,'01a25b56-e700-7613-8caf-3159ff41c1b5');
INSERT INTO roles VALUES(2,'01a25b56-e767-70f8-8c68-dd592a0198df','manager','',1,0,'2026-12-09T15:05:51.616Z','2026-12-09T15:05:51.616Z',NULL,NULL,1,NULL,'01a25b56-e700-7613-8caf-3159ff41c1b5');
INSERT INTO roles VALUES(3,'01a25b56-e767-713e-89ff-32bbfff26460','operator','',1,0,'2026-12-09T15:05:51.616Z','2026-12-09T15:05:51.616Z',NULL,NULL,1,NULL,'01a25b56-e700-7613-8caf-3159ff41c1b5');
INSERT INTO roles VALUES(4,'01a25b56-e767-7177-bead-32bae7a0c113','guest','',1,0,'2026-12-09T15:05:51.616Z','2026-12-09T15:05:51.616Z',NULL,NULL,1,NULL,'01a25b56-e700-7613-8caf-3159ff41c1b5');
INSERT INTO roles VALUES(5,'01a25b56-e767-71ae-bef2-286fabf75119','viewer','',1,0,'2026-12-09T15:05:51.616Z','2026-12-09T15:05:51.616Z',NULL,NULL,1,NULL,'01a25b56-e700-7613-8caf-3159ff41c1b5');
INSERT INTO roles VALUES(6,'01a25b56-e767-71e3-835e-559f2803f538','integration','',1,0,'2026-12-09T15:05:51.616Z','2026-12-09T15:05:51.648Z',NULL,NULL,2,NULL,'01a25b56-e700-7613-8caf-3159ff41c1b5');
CREATE TABLE IF NOT EXISTS "cubes" (
    id                 INTEGER PRIMARY KEY,
    uuid               TEXT    NOT NULL UNIQUE,
    serial             TEXT    NOT NULL,              -- upper case, as printed on the Cube
    configured         INTEGER NOT NULL DEFAULT 1,    -- 0: found by discovery, or removed; not served
    name               TEXT    NOT NULL DEFAULT '',
    address            TEXT    NOT NULL DEFAULT '',   -- host[:port]; '' with follow_discovery: from discovery
    follow_discovery   INTEGER NOT NULL DEFAULT 0,    -- the address follows the Cube's discovery answers
    proxy_address      TEXT    NOT NULL DEFAULT '',   -- the server's listener for this Cube, host[:port]; '' = :62910 with a single Cube, none with several
    proxy_serial       TEXT    NOT NULL DEFAULT '',   -- the serial used in discovery replies; '' = the Cube's
    proxy_virtual      INTEGER NOT NULL DEFAULT 0,    -- the proxy shows the rooms' virtual wall thermostats (docs/proxy.md)
    hidden             TEXT    NOT NULL DEFAULT '[]', -- JSON list of radio addresses, as _IGNORE
    source             TEXT    NOT NULL DEFAULT 'env' CHECK (source IN ('env', 'ui', 'discovery', 'flag')),
    -- what discovery reported last, for GET /api/v1/cubes
    mac                TEXT    NOT NULL DEFAULT '',
    rf_address         TEXT    NOT NULL DEFAULT '',
    firmware           TEXT    NOT NULL DEFAULT '',
    discovered_address TEXT    NOT NULL DEFAULT '',
    first_seen         TEXT,
    last_seen          TEXT,
    created_at         TEXT    NOT NULL,
    updated_at         TEXT    NOT NULL,
    updated_by         INTEGER REFERENCES users (id),
    version            INTEGER NOT NULL DEFAULT 1,
    deleted_at         TEXT,
    origin             TEXT    NOT NULL DEFAULT ''
);
INSERT INTO cubes VALUES(1,'01a25b56-e781-71e7-89d3-5a75c83f3aa3','KEQ0000100',1,'Fake Cube','127.0.0.1:40525',0,'','',0,'[]','env','','','','',NULL,NULL,'2026-12-09T15:05:51.745Z','2026-12-09T15:05:51.745Z',NULL,1,NULL,'01a25b56-e700-7613-8caf-3159ff41c1b5');
CREATE TABLE IF NOT EXISTS "auth_providers" (
    id             INTEGER PRIMARY KEY,
    uuid           TEXT    NOT NULL UNIQUE,
    key            TEXT    NOT NULL,                -- in the routes, as a role's key
    name           TEXT    NOT NULL DEFAULT '',     -- on the sign-in button; '' shows the key
    issuer         TEXT    NOT NULL,                -- https://…, its discovery under /.well-known/openid-configuration
    client_id      TEXT    NOT NULL,
    client_secret  TEXT    NOT NULL DEFAULT '',
    scopes         TEXT    NOT NULL DEFAULT 'openid email profile',
    auto_create    INTEGER NOT NULL DEFAULT 0,      -- 1: a sign-in without an identity creates the user
    auto_role_id   INTEGER REFERENCES roles (id),   -- the role of a user created so; NULL: viewer
    auto_domains   TEXT    NOT NULL DEFAULT '[]',   -- JSON list: the e-mail domains it creates users for; []: any
    groups_claim   TEXT    NOT NULL DEFAULT 'groups',
    allowed_groups TEXT    NOT NULL DEFAULT '[]',
    enabled        INTEGER NOT NULL DEFAULT 1,
    created_at     TEXT    NOT NULL,
    updated_at     TEXT    NOT NULL,
    updated_by     INTEGER REFERENCES users (id),
    version        INTEGER NOT NULL DEFAULT 1,
    deleted_at     TEXT,
    origin         TEXT    NOT NULL DEFAULT ''
);
CREATE TABLE backup_pending (
    cube_id      INTEGER PRIMARY KEY REFERENCES cubes (id) ON DELETE CASCADE,
    ref          TEXT    NOT NULL,   -- backup.ConfigHash of the reference the windows count against
    hash         TEXT    NOT NULL,   -- backup.ConfigHash of the configuration at the last look
    first_change TEXT    NOT NULL,   -- the first change against ref: backups.auto_max counts from it
    last_change  TEXT    NOT NULL    -- the last change seen: backups.auto_min counts from it
);
CREATE TABLE server_backup_keys (
    id           INTEGER PRIMARY KEY,
    uuid         TEXT    NOT NULL UNIQUE,
    label        TEXT    NOT NULL DEFAULT '',       -- the owner's name for it, in plain in every manifest
    recipient    TEXT    NOT NULL,                  -- the public key: age1pq1…, age1… or ssh-ed25519 …
    fingerprint  TEXT    NOT NULL UNIQUE,           -- SHA256:… (serverbackup.ParseRecipient)
    kind         TEXT    NOT NULL CHECK (kind IN ('pq', 'x25519', 'ssh-ed25519')),
    confirm_hash TEXT    NOT NULL DEFAULT '',       -- a key made and not confirmed: the hash of its identity's last six characters; '' a key
    created_at   TEXT    NOT NULL,
    created_by   INTEGER REFERENCES users (id) ON DELETE SET NULL
);
CREATE TABLE server_backup_targets (
    id         INTEGER PRIMARY KEY,
    uuid       TEXT    NOT NULL UNIQUE,
    name       TEXT    NOT NULL,                     -- the owner's, unique without regard to case; store push names it
    kind       TEXT    NOT NULL,                     -- serverbackup.Kind's name: local, webdav, sftp, smb, s3
    config     TEXT    NOT NULL DEFAULT '{}',        -- JSON object: the kind's fields but its secret
    secret     TEXT    NOT NULL DEFAULT '',          -- the kind's secret field, sealed with the uuid as additional data
    takes      TEXT    NOT NULL DEFAULT 'every' CHECK (takes IN ('every', 'daily', 'weekly', 'monthly')),
    retention  TEXT    NOT NULL DEFAULT '{}',        -- JSON: serverbackup.Policy, the last N and the newest of D days, W weeks, M months, Y years
    enabled    INTEGER NOT NULL DEFAULT 1,
    created_at TEXT    NOT NULL,
    updated_at TEXT    NOT NULL,
    updated_by INTEGER REFERENCES users (id) ON DELETE SET NULL
);
CREATE TABLE server_backups (
    id           INTEGER PRIMARY KEY,
    uuid         TEXT    NOT NULL UNIQUE,            -- the manifest's uuid
    time         TEXT    NOT NULL,                   -- the manifest's created; a failed one's last try
    trigger      TEXT    NOT NULL CHECK (trigger IN ('scheduled', 'manual', 'before-update', 'before-restore', 'uploaded')),
    user_id      INTEGER REFERENCES users (id) ON DELETE SET NULL,  -- who asked; NULL: the schedule, a scan, the server
    state        TEXT    NOT NULL DEFAULT 'made' CHECK (state IN ('made', 'failed')),
    size         INTEGER NOT NULL DEFAULT 0,         -- the file's bytes
    sha256       TEXT    NOT NULL DEFAULT '',        -- the file's, hex
    manifest     TEXT    NOT NULL DEFAULT '',        -- manifest.json as signed; '' for a failed one
    signature    TEXT    NOT NULL DEFAULT '',        -- manifest.sig, its signature in base64, as the file holds it
    pinned_until TEXT,                               -- kept by every retention until then; NULL: not pinned
    error        TEXT    NOT NULL DEFAULT '',        -- a failed one's last error
    tries        INTEGER NOT NULL DEFAULT 0,         -- a failed one's tries
    next_try     TEXT                                -- a failed one's next retry; NULL: none (made, or the retries spent)
, error_code TEXT NOT NULL DEFAULT '', error_params TEXT NOT NULL DEFAULT '{}');
CREATE TABLE server_backup_copies (
    backup_id  INTEGER NOT NULL REFERENCES server_backups (id) ON DELETE CASCADE,
    target_id  INTEGER NOT NULL REFERENCES server_backup_targets (id) ON DELETE CASCADE,
    path       TEXT    NOT NULL DEFAULT '',          -- the file's name on the target
    state      TEXT    NOT NULL CHECK (state IN ('there', 'failed', 'missing')),
    pulled     INTEGER NOT NULL DEFAULT 0,           -- 1: pulled to this target by hand, kept until deleted (D12-A)
    pushed_at  TEXT,                                 -- when it was put there; NULL: never
    checked_at TEXT,                                 -- when its size and hash were last read back
    error      TEXT    NOT NULL DEFAULT '',
    tries      INTEGER NOT NULL DEFAULT 0,           -- a failed copy's tries
    next_try   TEXT, error_code TEXT NOT NULL DEFAULT '', error_params TEXT NOT NULL DEFAULT '{}',                                 -- a failed copy's next retry; NULL: none
    PRIMARY KEY (backup_id, target_id)
);
DELETE FROM sqlite_sequence;
INSERT INTO sqlite_sequence VALUES('backups',1);
INSERT INTO sqlite_sequence VALUES('commands',9);
CREATE INDEX tokens_user ON tokens (user_id);
CREATE INDEX audit_time ON audit (time);
CREATE INDEX push_subscriptions_user ON push_subscriptions (user_id);
CREATE INDEX push_subscriptions_token ON push_subscriptions (token_id);
CREATE INDEX backups_cube_time ON backups (cube_id, taken_at);
CREATE INDEX commands_key ON commands (user_id, idempotency_key);
CREATE INDEX commands_parent ON commands (parent_id);
CREATE INDEX commands_pending ON commands (state, created_at) WHERE state IN ('queued', 'sent');
CREATE INDEX audit_command ON audit (command_id) WHERE command_id IS NOT NULL;
CREATE INDEX log_cube ON log (cube_id);
CREATE INDEX log_cube_time ON log (cube_id, time);
CREATE INDEX log_cube_kind ON log (cube_id, kind);
CREATE INDEX log_cube_source ON log (cube_id, source);
CREATE INDEX log_cube_serial ON log (cube_id, serial);
CREATE INDEX log_cube_warn ON log (cube_id) WHERE level >= 4;
CREATE INDEX log_user ON log (effective_user_id) WHERE effective_user_id IS NOT NULL;
CREATE INDEX log_command ON log (command_id) WHERE command_id IS NOT NULL;
CREATE UNIQUE INDEX rooms_room ON rooms (cube_id, room_id) WHERE deleted_at IS NULL;
CREATE INDEX log_real_user ON log (real_user_id) WHERE real_user_id IS NOT NULL;
CREATE INDEX audit_user ON audit (effective_user_id, time) WHERE effective_user_id IS NOT NULL;
CREATE INDEX audit_real_user ON audit (real_user_id, time) WHERE real_user_id IS NOT NULL;
CREATE UNIQUE INDEX user_identities_email ON user_identities (provider_id, email) WHERE subject IS NULL AND provider_id IS NOT NULL AND deleted_at IS NULL;
CREATE UNIQUE INDEX user_identities_subject ON user_identities (provider_id, subject) WHERE subject IS NOT NULL AND provider_id IS NOT NULL AND deleted_at IS NULL;
CREATE UNIQUE INDEX user_identities_integration ON user_identities (integration_id, subject) WHERE integration_id IS NOT NULL AND deleted_at IS NULL;
CREATE INDEX user_identities_user ON user_identities (effective_user_id);
CREATE INDEX user_identities_real_user ON user_identities (real_user_id) WHERE real_user_id IS NOT NULL;
CREATE UNIQUE INDEX users_name ON users (name) WHERE deleted_at IS NULL;
CREATE INDEX users_integration ON users (integration_id) WHERE integration_id IS NOT NULL;
CREATE UNIQUE INDEX roles_key ON roles (key) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX cubes_serial ON cubes (serial) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX auth_providers_key ON auth_providers (key) WHERE deleted_at IS NULL;
CREATE INDEX tokens_parent ON tokens (parent_id) WHERE parent_id IS NOT NULL;
CREATE UNIQUE INDEX tokens_revoke ON tokens (revoke_hash) WHERE revoke_hash IS NOT NULL;
CREATE INDEX tokens_made_by ON tokens (made_by) WHERE made_by IS NOT NULL;
CREATE UNIQUE INDEX server_backup_targets_name ON server_backup_targets (name COLLATE NOCASE);
CREATE INDEX server_backups_time ON server_backups (time);
CREATE INDEX server_backup_copies_target ON server_backup_copies (target_id);
CREATE INDEX push_subscriptions_identity ON push_subscriptions (identity_id);
COMMIT;
