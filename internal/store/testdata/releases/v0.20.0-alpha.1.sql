-- The store that massimo v0.20.0-alpha.1 (ab06e21c9) wrote against the fake Cube,
-- made by tools/store-fixture/make.sh on 2026-12-25: a text dump
-- (sqlite3 .dump) that TestMigratesReleasedStores loads and migrates.
PRAGMA foreign_keys=OFF;
BEGIN TRANSACTION;
CREATE TABLE schema_version (
    version    INTEGER NOT NULL,   -- the migration applied
    min_reader INTEGER NOT NULL,   -- the oldest schema version a binary may be built for and still open this file
    applied_at TEXT    NOT NULL,
    applied_by TEXT    NOT NULL    -- the massimo version string
, down_sql TEXT);
INSERT INTO schema_version VALUES(1,1,'2026-12-25T07:55:40.262Z','massimo v0.20.0-alpha.1 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(2,1,'2026-12-25T07:55:40.279Z','massimo v0.20.0-alpha.1 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(3,1,'2026-12-25T07:55:40.280Z','massimo v0.20.0-alpha.1 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(4,1,'2026-12-25T07:55:40.281Z','massimo v0.20.0-alpha.1 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(5,1,'2026-12-25T07:55:40.289Z','massimo v0.20.0-alpha.1 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(6,1,'2026-12-25T07:55:40.289Z','massimo v0.20.0-alpha.1 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(7,1,'2026-12-25T07:55:40.292Z','massimo v0.20.0-alpha.1 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(8,1,'2026-12-25T07:55:40.292Z','massimo v0.20.0-alpha.1 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(9,1,'2026-12-25T07:55:40.302Z','massimo v0.20.0-alpha.1 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(10,1,'2026-12-25T07:55:40.303Z','massimo v0.20.0-alpha.1 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(11,1,'2026-12-25T07:55:40.304Z','massimo v0.20.0-alpha.1 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(12,1,'2026-12-25T07:55:40.304Z','massimo v0.20.0-alpha.1 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(13,1,'2026-12-25T07:55:40.308Z','massimo v0.20.0-alpha.1 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(14,1,'2026-12-25T07:55:40.319Z','massimo v0.20.0-alpha.1 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(15,1,'2026-12-25T07:55:40.319Z','massimo v0.20.0-alpha.1 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(16,1,'2026-12-25T07:55:40.321Z','massimo v0.20.0-alpha.1 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(17,1,'2026-12-25T07:55:40.322Z','massimo v0.20.0-alpha.1 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(18,1,'2026-12-25T07:55:40.322Z','massimo v0.20.0-alpha.1 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(19,1,'2026-12-25T07:55:40.327Z','massimo v0.20.0-alpha.1 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(20,1,'2026-12-25T07:55:40.331Z','massimo v0.20.0-alpha.1 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(21,1,'2026-12-25T07:55:40.340Z','massimo v0.20.0-alpha.1 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(22,1,'2026-12-25T07:55:40.340Z','massimo v0.20.0-alpha.1 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(23,1,'2026-12-25T07:55:40.344Z','massimo v0.20.0-alpha.1 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(24,24,'2026-12-25T07:55:40.520Z','massimo v0.20.0-alpha.1 (go1.26.12, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0024_raise.sql (AP StoreRaise v1.2, Block 3, D1-D;\n-- docs/store.md section 5, "Migrations"): massimo store downgrade runs\n-- it, with foreign keys off and checked before the commit, to take a file\n-- back to schema 23, which a binary built for any earlier version opens\n-- again. Every table has the text of schema 23 again, as\n-- migrations/store.sql held it, and every row a binary for 23 wrote comes\n-- back as it was; what the raised schema added is lost, and so is what\n-- schema 23 cannot hold. A table is made again by copying it to a TEMP\n-- table, dropping it and creating it under its own name and text, so that\n-- sqlite_master is that of schema 23 to the byte.\n--\n-- The losses, which downgrade_test.go (TestRaiseDownLosses) and\n-- docs/store.md ("Migrations") name by their numbers:\n--\n-- L1. log.real_user_id and audit.real_user_id go: who made a row where\n--     an integration acted for a linked user. An audit row keeps the\n--     integration and its user in detail (via, for).\n-- L2. user_identities: a removed identity (deleted_at) is deleted;\n--     updated_at, version and origin go.\n-- L3. An integration''s users are named <key>, <key>.system and\n--     <key>.<the subject''s first 8 characters> again, the whole subject\n--     where another of its users has those 8.\n-- L4. integrations.key is made from the name again, as the approval made\n--     it: where the name changed after the approval, or a -2 told it from\n--     another integration''s, it may differ; where a user that is no\n--     integration''s has that name, -<id> is added.\n-- L5. A removed user is named <name>-del-YYYYMMDD-HHNN of its removal\n--     again, -<id> added where another user removed in that minute, or\n--     one not removed, had that name first.\n-- L6. roles.uuid goes. Of several rows of one key (a role added again\n--     after its removal), the one not removed stays, else the newest\n--     removed; the others go with their capabilities.\n-- L7. cubes.proxy_virtual goes back into cube_options: a row for each\n--     Cube row with the option on, its updated_at and updated_by the\n--     Cube''s; a row with the option off is not made again.\n--\n-- Not lost (D15-C): of several rows of one serial (a Cube added again\n-- after its removal), the one not removed keeps the serial, else the\n-- newest removed; each other, removed, is named <serial>~<its id> in\n-- cubes.serial alone, so that schema 23''s UNIQUE (serial) holds, and\n-- keeps its log, backups, rooms, commands and audit rows. log.serial and\n-- the serials in JSON (log.data, audit.detail) are history and stay as\n-- written. A binary for 23 reads the Cubes not removed alone, and 0024\n-- takes the ~<id> off again.\n-- L8. tokens.revoked_at is deleted_at again, and the old deleted_at,\n--     which no release wrote, is NULL; commands.deleted_at, never\n--     written either, is NULL.\n--\n-- Without loss: the view events and its triggers, the backups'' files\n-- (x'''' for a tombstone), auth_providers.auto_domains comma-separated,\n-- the indexes of schema 23, and the sequences of backups and commands.\n-- What the up part did to the rows of schema 23 stays: the sources its\n-- fill gave rows of a binary before 0009, and the '''' it made of a\n-- last_level outside '''', view, control and admin.\n\n-- What the tables made again need, kept while they are dropped: the\n-- integrations'' keys, the names of the users, the role rows that go, the\n-- Cube rows renamed, and the sequences.\nCREATE TEMP TABLE down_keys (integration_id INTEGER PRIMARY KEY, key TEXT NOT NULL);\nWITH RECURSIVE\n    walk(id, rest, out) AS (\n        SELECT g.id, lower(g.name), '''' FROM integrations g\n        WHERE EXISTS (SELECT 1 FROM users u WHERE u.integration_id = g.id AND u.name = g.uuid || '':'')\n        UNION ALL\n        SELECT id, substr(rest, 2),\n               CASE WHEN substr(rest, 1, 1) BETWEEN ''a'' AND ''z'' OR substr(rest, 1, 1) BETWEEN ''0'' AND ''9'' THEN out || substr(rest, 1, 1)\n                    WHEN out <> '''' AND substr(out, -1) <> ''-'' THEN out || ''-''\n                    ELSE out END\n        FROM walk WHERE rest <> ''''),\n    base(id, key) AS (\n        SELECT id, CASE WHEN length(trim(out, ''-'')) > 40 THEN trim(substr(trim(out, ''-''), 1, 40), ''-'') ELSE trim(out, ''-'') END\n        FROM walk WHERE rest = ''''),\n    ranked(id, key, n) AS (\n        SELECT id, key, row_number() OVER (PARTITION BY key ORDER BY id)\n        FROM (SELECT id, CASE key WHEN '''' THEN ''integration'' ELSE key END AS key FROM base))\nINSERT INTO temp.down_keys (integration_id, key)\nSELECT id, CASE WHEN n = 1 THEN key ELSE key || ''-'' || n END FROM ranked;\nUPDATE temp.down_keys SET key = key || ''-'' || integration_id\nWHERE integration_id > (SELECT min(k.integration_id) FROM temp.down_keys k WHERE k.key = down_keys.key)\n   OR EXISTS (SELECT 1 FROM users u WHERE u.integration_id IS NULL AND u.name IN (down_keys.key, down_keys.key || ''.system''));\nINSERT INTO temp.down_keys (integration_id, key)\nSELECT id, ''request-'' || uuid FROM integrations WHERE id NOT IN (SELECT integration_id FROM temp.down_keys);\n\nCREATE TEMP TABLE down_users (user_id INTEGER PRIMARY KEY, integration_id INTEGER NOT NULL, kind TEXT NOT NULL, name TEXT NOT NULL);\nINSERT OR IGNORE INTO temp.down_users (user_id, integration_id, kind, name)\nSELECT u.id, g.id, ''own'', k.key FROM users u JOIN integrations g ON g.id = u.integration_id JOIN temp.down_keys k ON k.integration_id = g.id\nWHERE u.name = g.uuid || '':'';\nINSERT OR IGNORE INTO temp.down_users (user_id, integration_id, kind, name)\nSELECT u.id, g.id, ''system'', k.key || ''.system'' FROM users u JOIN integrations g ON g.id = u.integration_id JOIN temp.down_keys k ON k.integration_id = g.id\nWHERE u.name = g.uuid || '':system'';\nWITH ranked(user_id, integration_id, key, subject, n) AS (\n    SELECT i.real_user_id, i.integration_id, k.key, lower(i.subject),\n           row_number() OVER (PARTITION BY i.integration_id, substr(lower(i.subject), 1, 8) ORDER BY i.id)\n    FROM user_identities i JOIN temp.down_keys k ON k.integration_id = i.integration_id\n    WHERE i.real_user_id IS NOT NULL AND i.subject IS NOT NULL AND i.subject <> ''system'')\nINSERT OR IGNORE INTO temp.down_users (user_id, integration_id, kind, name)\nSELECT user_id, integration_id, ''user'', key || ''.'' || CASE WHEN n = 1 THEN substr(subject, 1, 8) ELSE subject END FROM ranked;\n\nCREATE TEMP TABLE down_names (user_id INTEGER PRIMARY KEY, name TEXT NOT NULL);\nINSERT INTO temp.down_names (user_id, name)\nSELECT u.id, coalesce(n.name, u.name) || CASE WHEN u.deleted_at IS NULL THEN '''' ELSE ''-del-'' || strftime(''%Y%m%d-%H%M'', u.deleted_at) END\nFROM users u LEFT JOIN temp.down_users n ON n.user_id = u.id;\nUPDATE temp.down_names SET name = name || ''-'' || user_id\nWHERE user_id IN (SELECT user_id FROM (\n    SELECT d.user_id, row_number() OVER (PARTITION BY d.name ORDER BY u.deleted_at IS NOT NULL, u.deleted_at, u.id) AS n\n    FROM temp.down_names d JOIN users u ON u.id = d.user_id) WHERE n > 1);\n\nCREATE TEMP TABLE down_roles (id INTEGER PRIMARY KEY, keep INTEGER NOT NULL);\nINSERT INTO temp.down_roles (id, keep)\nSELECT r.id, (SELECT k.id FROM roles k WHERE k.key = r.key ORDER BY k.deleted_at IS NOT NULL, k.deleted_at DESC, k.id DESC LIMIT 1) FROM roles r;\nDELETE FROM temp.down_roles WHERE id = keep;\n\nCREATE TEMP TABLE down_cubes (id INTEGER PRIMARY KEY);\nINSERT INTO temp.down_cubes (id)\nSELECT c.id FROM cubes c\nWHERE c.id <> (SELECT k.id FROM cubes k WHERE k.serial = c.serial ORDER BY k.deleted_at IS NOT NULL, k.deleted_at DESC, k.id DESC LIMIT 1);\n\nCREATE TEMP TABLE down_sequence AS SELECT name, seq FROM sqlite_sequence WHERE name IN (''backups'', ''commands'');\n\n-- D15-C: the other rows of a serial named <serial>~<id>, cubes.serial alone.\nUPDATE cubes SET serial = serial || ''~'' || id WHERE id IN (SELECT id FROM temp.down_cubes);\n\n-- L6: what the role rows that go leave.\nUPDATE users SET role_id = (SELECT keep FROM temp.down_roles WHERE id = users.role_id) WHERE role_id IN (SELECT id FROM temp.down_roles);\nUPDATE auth_providers SET auto_role_id = (SELECT keep FROM temp.down_roles WHERE id = auth_providers.auto_role_id)\nWHERE auto_role_id IN (SELECT id FROM temp.down_roles);\nDELETE FROM role_capabilities WHERE role_id IN (SELECT id FROM temp.down_roles);\n\n-- 12. auth_providers and commands (L8).\nCREATE TEMP TABLE down_rows AS SELECT * FROM auth_providers;\nDROP TABLE auth_providers;\nCREATE TABLE auth_providers (\n    id            INTEGER PRIMARY KEY,\n    uuid          TEXT    NOT NULL UNIQUE,\n    key           TEXT    NOT NULL,                -- in the routes, as a role''s key\n    name          TEXT    NOT NULL DEFAULT '''',     -- on the sign-in button; '''' shows the key\n    issuer        TEXT    NOT NULL,                -- https://…, its discovery under /.well-known/openid-configuration\n    client_id     TEXT    NOT NULL,\n    client_secret TEXT    NOT NULL DEFAULT '''',\n    scopes        TEXT    NOT NULL DEFAULT ''openid email profile'',\n    auto_create   INTEGER NOT NULL DEFAULT 0,      -- 1: a sign-in without an identity creates the user\n    auto_role_id  INTEGER REFERENCES roles (id),   -- the role of a user created so; NULL: viewer\n    auto_domains  TEXT    NOT NULL DEFAULT '''',     -- the e-mail domains it creates users for, comma-separated; '''': any\n    enabled       INTEGER NOT NULL DEFAULT 1,\n    created_at    TEXT    NOT NULL,\n    updated_at    TEXT    NOT NULL,\n    updated_by    INTEGER REFERENCES users (id),\n    version       INTEGER NOT NULL DEFAULT 1,\n    deleted_at    TEXT,\n    origin        TEXT    NOT NULL DEFAULT ''''\n, groups_claim TEXT NOT NULL DEFAULT ''groups'', allowed_groups TEXT NOT NULL DEFAULT ''[]'');\nINSERT INTO auth_providers (id, uuid, key, name, issuer, client_id, client_secret, scopes, auto_create, auto_role_id, auto_domains, enabled,\n                            created_at, updated_at, updated_by, version, deleted_at, origin, groups_claim, allowed_groups)\nSELECT p.id, p.uuid, p.key, p.name, p.issuer, p.client_id, p.client_secret, p.scopes, p.auto_create, p.auto_role_id,\n       (SELECT coalesce(group_concat(value, '',''), '''') FROM json_each(p.auto_domains)), p.enabled,\n       p.created_at, p.updated_at, p.updated_by, p.version, p.deleted_at, p.origin, p.groups_claim, p.allowed_groups\nFROM temp.down_rows p;\nDROP TABLE temp.down_rows;\nCREATE UNIQUE INDEX auth_providers_key ON auth_providers (key) WHERE deleted_at IS NULL;\n\nCREATE TEMP TABLE down_rows AS SELECT * FROM commands;\nDROP TABLE commands;\nCREATE TABLE "commands" (\n    id              INTEGER PRIMARY KEY AUTOINCREMENT,  -- never given out twice\n    uuid            TEXT    NOT NULL UNIQUE,\n    parent_id       INTEGER REFERENCES commands (id) ON DELETE CASCADE,  -- a step''s request\n    cube_id         INTEGER REFERENCES cubes (id),\n    user_id         INTEGER REFERENCES users (id),                       -- NULL: no authentication, or the server itself\n    token_id        INTEGER REFERENCES tokens (id),\n    idempotency_key TEXT    NOT NULL DEFAULT '''',   -- the client''s Idempotency-Key; '''' after 24 hours\n    action          TEXT    NOT NULL,              -- as audit.action; ''step'' for a step\n    target          TEXT    NOT NULL DEFAULT '''',   -- ''device:0abc12'', ''room:3'', ''user:anna''\n    request         TEXT    NOT NULL DEFAULT ''{}'', -- JSON: the method, the path, the body (secrets removed) and its hash; a step: its key and lines\n    state           TEXT    NOT NULL CHECK (state IN (''queued'', ''sent'', ''acknowledged'', ''failed'', ''dropped'')),\n    status          INTEGER NOT NULL DEFAULT 0,    -- the HTTP status answered; 0 while running, and for a step\n    result          TEXT    NOT NULL DEFAULT ''{}'', -- JSON: the response body; a step: discarded, the budget, the error\n    created_at      TEXT    NOT NULL,\n    updated_at      TEXT    NOT NULL,\n    finished_at     TEXT,\n    version         INTEGER NOT NULL DEFAULT 1,\n    deleted_at      TEXT,\n    origin          TEXT    NOT NULL DEFAULT ''''\n);\nINSERT INTO commands (id, uuid, parent_id, cube_id, user_id, token_id, idempotency_key, action, target, request, state, status, result,\n                      created_at, updated_at, finished_at, version, deleted_at, origin)\nSELECT id, uuid, parent_id, cube_id, user_id, token_id, idempotency_key, action, target, request, state, status, result,\n       created_at, updated_at, finished_at, version, NULL, origin\nFROM temp.down_rows;\nDROP TABLE temp.down_rows;\nCREATE INDEX commands_cube_time ON commands (cube_id, created_at);\nCREATE INDEX commands_key ON commands (user_id, idempotency_key);\nCREATE INDEX commands_parent ON commands (parent_id);\nCREATE INDEX commands_pending ON commands (state, created_at) WHERE state IN (''queued'', ''sent'');\n\n-- 11. tokens (L8).\nCREATE TEMP TABLE down_rows AS SELECT * FROM tokens;\nDROP TABLE tokens;\nCREATE TABLE tokens (\n    id             INTEGER PRIMARY KEY,\n    uuid           TEXT    NOT NULL UNIQUE,\n    user_id        INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,\n    kind           TEXT    NOT NULL CHECK (kind IN (''session'', ''api'')),\n    hash           TEXT    NOT NULL UNIQUE,      -- SHA-256 of the token, hex; the token itself is never stored\n    label          TEXT    NOT NULL DEFAULT '''',  -- ''MASSIMO_API_TOKEN'', ''Loxone'', ''Firefox on the laptop''\n    created_at     TEXT    NOT NULL,\n    expires_at     TEXT,                         -- NULL: never (API keys); sessions: moved on every use\n    last_used_at   TEXT,\n    last_used_from TEXT    NOT NULL DEFAULT '''',  -- the client''s address\n    revoked_at     TEXT,\n    version        INTEGER NOT NULL DEFAULT 1,\n    deleted_at     TEXT,\n    origin         TEXT    NOT NULL DEFAULT ''''\n);\nINSERT INTO tokens (id, uuid, user_id, kind, hash, label, created_at, expires_at, last_used_at, last_used_from, revoked_at, version, deleted_at, origin)\nSELECT id, uuid, user_id, kind, hash, label, created_at, expires_at, last_used_at, last_used_from, deleted_at, version, NULL, origin\nFROM temp.down_rows;\nDROP TABLE temp.down_rows;\nCREATE INDEX tokens_user ON tokens (user_id);\n\n-- 10. cubes and cube_options (L7).\nCREATE TABLE cube_options (\n    cube_id       INTEGER PRIMARY KEY REFERENCES cubes (id) ON DELETE CASCADE,\n    proxy_virtual INTEGER NOT NULL DEFAULT 0,\n    updated_at    TEXT    NOT NULL,\n    updated_by    INTEGER REFERENCES users (id)\n);\nINSERT INTO cube_options (cube_id, proxy_virtual, updated_at, updated_by)\nSELECT id, 1, updated_at, updated_by FROM cubes WHERE proxy_virtual = 1;\nCREATE TEMP TABLE down_rows AS SELECT * FROM cubes;\nDROP TABLE cubes;\nCREATE TABLE cubes (\n    id                 INTEGER PRIMARY KEY,\n    uuid               TEXT    NOT NULL UNIQUE,\n    serial             TEXT    NOT NULL,              -- upper case, as printed on the Cube\n    configured         INTEGER NOT NULL DEFAULT 1,    -- 0: found by discovery, or removed; not served\n    name               TEXT    NOT NULL DEFAULT '''',\n    address            TEXT    NOT NULL DEFAULT '''',   -- host[:port]; '''' with follow_discovery: from discovery\n    follow_discovery   INTEGER NOT NULL DEFAULT 0,    -- the address follows the Cube''s discovery answers\n    proxy_address      TEXT    NOT NULL DEFAULT '''',   -- the server''s listener for this Cube, host[:port]; '''' = :62910 with a single Cube, none with several\n    proxy_serial       TEXT    NOT NULL DEFAULT '''',   -- the serial used in discovery replies; '''' = the Cube''s\n    hidden             TEXT    NOT NULL DEFAULT ''[]'', -- JSON list of radio addresses, as _IGNORE\n    source             TEXT    NOT NULL DEFAULT ''env'' CHECK (source IN (''env'', ''ui'', ''discovery'', ''flag'')),\n    -- what discovery reported last, for GET /api/v1/cubes\n    mac                TEXT    NOT NULL DEFAULT '''',\n    rf_address         TEXT    NOT NULL DEFAULT '''',\n    firmware           TEXT    NOT NULL DEFAULT '''',\n    discovered_address TEXT    NOT NULL DEFAULT '''',\n    first_seen         TEXT,\n    last_seen          TEXT,\n    created_at         TEXT    NOT NULL,\n    updated_at         TEXT    NOT NULL,\n    updated_by         INTEGER REFERENCES users (id),\n    version            INTEGER NOT NULL DEFAULT 1,\n    deleted_at         TEXT,\n    origin             TEXT    NOT NULL DEFAULT '''',\n    UNIQUE (serial)\n);\nINSERT INTO cubes (id, uuid, serial, configured, name, address, follow_discovery, proxy_address, proxy_serial, hidden, source,\n                   mac, rf_address, firmware, discovered_address, first_seen, last_seen, created_at, updated_at, updated_by, version, deleted_at, origin)\nSELECT id, uuid, serial, configured, name, address, follow_discovery, proxy_address, proxy_serial, hidden, source,\n       mac, rf_address, firmware, discovered_address, first_seen, last_seen, created_at, updated_at, updated_by, version, deleted_at, origin\nFROM temp.down_rows;\nDROP TABLE temp.down_rows;\n\n-- 9. roles (L6).\nCREATE TEMP TABLE down_rows AS SELECT * FROM roles WHERE id NOT IN (SELECT id FROM temp.down_roles);\nDROP TABLE roles;\nCREATE TABLE roles (\n    id         INTEGER PRIMARY KEY,\n    key        TEXT    NOT NULL,              -- ''owner'', ''manager'', ''operator'', ''guest'', ''viewer'', ''integration'', or the key of a created role\n    name       TEXT    NOT NULL DEFAULT '''',   -- display name; '''' shows the key''s translated default\n    builtin    INTEGER NOT NULL DEFAULT 0,    -- 1: seeded; owner is builtin and immutable\n    disabled   INTEGER NOT NULL DEFAULT 0,\n    created_at TEXT    NOT NULL,\n    updated_at TEXT    NOT NULL,\n    updated_by INTEGER REFERENCES users (id),\n    created_by INTEGER REFERENCES users (id),\n    version    INTEGER NOT NULL DEFAULT 1,    -- a role replicates with its set; a change of the set bumps it\n    deleted_at TEXT,\n    origin     TEXT    NOT NULL DEFAULT '''',   -- node.id of the node that made the last change\n    UNIQUE (key)\n);\nINSERT INTO roles (id, key, name, builtin, disabled, created_at, updated_at, updated_by, created_by, version, deleted_at, origin)\nSELECT id, key, name, builtin, disabled, created_at, updated_at, updated_by, created_by, version, deleted_at, origin FROM temp.down_rows;\nDROP TABLE temp.down_rows;\n\n-- 8. users (L3, L5).\nCREATE TEMP TABLE down_rows AS SELECT * FROM users;\nDROP TABLE users;\nCREATE TABLE users (\n    id            INTEGER PRIMARY KEY,\n    uuid          TEXT    NOT NULL UNIQUE,\n    name          TEXT    NOT NULL,              -- the login name, lower case\n    display_name  TEXT    NOT NULL DEFAULT '''',\n    password_hash TEXT    NOT NULL DEFAULT '''',   -- argon2id in PHC string form; '''' = no password login (keys only)\n    role_id       INTEGER NOT NULL REFERENCES roles (id),\n    disabled      INTEGER NOT NULL DEFAULT 0,\n    expires_at    TEXT,                          -- guests: disabled from this time on\n    invited_by    INTEGER REFERENCES users (id),\n    created_at    TEXT    NOT NULL,\n    updated_at    TEXT    NOT NULL,\n    updated_by    INTEGER REFERENCES users (id),\n    last_login_at TEXT,\n    version       INTEGER NOT NULL DEFAULT 1,\n    deleted_at    TEXT,\n    origin        TEXT    NOT NULL DEFAULT '''', auth_version INTEGER NOT NULL DEFAULT 1, opaque_record BLOB, opaque_ksf TEXT NOT NULL DEFAULT '''',\n    UNIQUE (name)\n);\nINSERT INTO users (id, uuid, name, display_name, password_hash, role_id, disabled, expires_at, invited_by, created_at, updated_at, updated_by,\n                   last_login_at, version, deleted_at, origin, auth_version, opaque_record, opaque_ksf)\nSELECT u.id, u.uuid, n.name, u.display_name, u.password_hash, u.role_id, u.disabled, u.expires_at, u.invited_by, u.created_at, u.updated_at, u.updated_by,\n       u.last_login_at, u.version, u.deleted_at, u.origin, u.auth_version, u.opaque_record, u.opaque_ksf\nFROM temp.down_rows u JOIN temp.down_names n ON n.user_id = u.id;\nDROP TABLE temp.down_rows;\n\n-- 7. user_identities (L2).\nCREATE TEMP TABLE down_rows AS SELECT * FROM user_identities WHERE deleted_at IS NULL;\nDROP TABLE user_identities;\nCREATE TABLE "user_identities" (\n    id               INTEGER PRIMARY KEY,\n    uuid             TEXT    NOT NULL UNIQUE,\n    user_id          INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,\n    provider_id      INTEGER REFERENCES auth_providers (id) ON DELETE CASCADE,\n    integration_id   INTEGER REFERENCES integrations (id) ON DELETE CASCADE,\n    subject          TEXT,                             -- the provider''s sub, the integration''s user id, or system; NULL until a sign-in binds an e-mail\n    email            TEXT    NOT NULL DEFAULT '''',      -- lower case: the e-mail assigned, or the one of the sign-in that bound it\n    created_at       TEXT    NOT NULL,\n    created_by       INTEGER REFERENCES users (id),\n    bound_at         TEXT,\n    last_used_at     TEXT,\n    name             TEXT    NOT NULL DEFAULT '''',\n    username         TEXT    NOT NULL DEFAULT '''',\n    groups           TEXT    NOT NULL DEFAULT ''[]'',\n    own_user_id      INTEGER REFERENCES users (id),   -- an integration''s: the user made at its first call, kept when linked\n    system_generated INTEGER NOT NULL DEFAULT 0,      -- an integration''s own system user (Home Assistant''s Supervisor, Cloud, …)\n    last_level       TEXT    NOT NULL DEFAULT '''',     -- the level of its last call, for display\n    CHECK ((provider_id IS NULL) <> (integration_id IS NULL))\n);\nINSERT INTO user_identities (id, uuid, user_id, provider_id, integration_id, subject, email, created_at, created_by, bound_at, last_used_at,\n                             name, username, groups, own_user_id, system_generated, last_level)\nSELECT id, uuid, effective_user_id, provider_id, integration_id, subject, email, created_at, created_by, bound_at, last_used_at,\n       name, username, groups, real_user_id, system_generated, last_level\nFROM temp.down_rows;\nDROP TABLE temp.down_rows;\nCREATE UNIQUE INDEX user_identities_email ON user_identities (provider_id, email) WHERE subject IS NULL AND provider_id IS NOT NULL;\nCREATE UNIQUE INDEX user_identities_subject ON user_identities (provider_id, subject) WHERE subject IS NOT NULL AND provider_id IS NOT NULL;\nCREATE UNIQUE INDEX user_identities_integration ON user_identities (integration_id, subject) WHERE integration_id IS NOT NULL;\nCREATE INDEX user_identities_user ON user_identities (user_id);\n\n-- 6. integrations (L4).\nCREATE TEMP TABLE down_rows AS SELECT * FROM integrations;\nDROP TABLE integrations;\nCREATE TABLE integrations (\n    id               INTEGER PRIMARY KEY,\n    uuid             TEXT    NOT NULL UNIQUE,\n    kind             TEXT    NOT NULL CHECK (kind IN (''homeassistant'')),\n    key              TEXT    NOT NULL,                -- in user names and routes: lower case, from the name\n    name             TEXT    NOT NULL DEFAULT '''',     -- the installation''s name (Home Assistant''s location_name)\n    instance_id      TEXT    NOT NULL DEFAULT '''',     -- the installation id as accepted by the owner (32 hex)\n    pending_instance TEXT    NOT NULL DEFAULT '''',     -- an installation id seen and not accepted yet\n    url              TEXT    NOT NULL DEFAULT '''',     -- the installation''s address, for display\n    app_version      TEXT    NOT NULL DEFAULT '''',     -- the installation''s version, for display\n    max_caps         TEXT    NOT NULL DEFAULT ''[]'',   -- JSON list: the key''s maximum, within the role integration\n    user_id          INTEGER REFERENCES users (id),   -- the integration''s own user, holding its key\n    system_user_id   INTEGER REFERENCES users (id),   -- the user "system": calls no user started\n    state            TEXT    NOT NULL DEFAULT ''pending'' CHECK (state IN (''pending'', ''active'', ''disabled'', ''refused'')),\n    request_code     TEXT    NOT NULL DEFAULT '''',     -- the short code both sides show while pending\n    request_expires  TEXT,                            -- a pending request''s end\n    request_remote   TEXT    NOT NULL DEFAULT '''',     -- the address the request came from\n    key_issued_at    TEXT,                            -- when its key was handed out\n    merged_into      INTEGER REFERENCES integrations (id),  -- a request the owner attached to an integration it was before\n    created_at       TEXT    NOT NULL,\n    updated_at       TEXT    NOT NULL,\n    updated_by       INTEGER REFERENCES users (id),\n    version          INTEGER NOT NULL DEFAULT 1,\n    deleted_at       TEXT,\n    origin           TEXT    NOT NULL DEFAULT ''''\n);\nINSERT INTO integrations (id, uuid, kind, key, name, instance_id, pending_instance, url, app_version, max_caps, user_id, system_user_id, state,\n                          request_code, request_expires, request_remote, key_issued_at, merged_into, created_at, updated_at, updated_by, version, deleted_at, origin)\nSELECT g.id, g.uuid, g.kind, k.key, g.name, g.instance_id, g.pending_instance, g.url, g.app_version, g.max_caps,\n       (SELECT u.user_id FROM temp.down_users u WHERE u.integration_id = g.id AND u.kind = ''own''),\n       (SELECT u.user_id FROM temp.down_users u WHERE u.integration_id = g.id AND u.kind = ''system''), g.state,\n       g.request_code, g.request_expires_at, g.request_remote, g.key_issued_at, g.merged_into, g.created_at, g.updated_at, g.updated_by, g.version, g.deleted_at, g.origin\nFROM temp.down_rows g JOIN temp.down_keys k ON k.integration_id = g.id;\nDROP TABLE temp.down_rows;\nCREATE UNIQUE INDEX integrations_key ON integrations (key) WHERE deleted_at IS NULL;\n\n-- 4. The log and the audit (L1).\nDROP INDEX log_real_user;\nALTER TABLE log DROP COLUMN real_user_id;\nALTER TABLE log RENAME COLUMN effective_user_id TO user_id;\nDROP INDEX audit_real_user;\nDROP INDEX audit_user;\nALTER TABLE audit DROP COLUMN real_user_id;\nALTER TABLE audit RENAME COLUMN effective_user_id TO user_id;\nCREATE INDEX audit_user ON audit (user_id, time);\n\n-- 3. backups.\nCREATE TEMP TABLE down_rows AS SELECT b.*, d.data AS data FROM backups b LEFT JOIN backup_data d ON d.id = b.id;\nDROP TABLE backup_data;\nDROP TABLE backups;\nCREATE TABLE "backups" (\n    id         INTEGER PRIMARY KEY AUTOINCREMENT,  -- never given out twice\n    uuid       TEXT    NOT NULL UNIQUE,\n    cube_id    INTEGER NOT NULL REFERENCES cubes (id) ON DELETE CASCADE,\n    taken_at   TEXT    NOT NULL,\n    reason     TEXT    NOT NULL CHECK (reason IN (''auto'', ''manual'', ''before_restore'', ''upload'')),\n    format     TEXT    NOT NULL CHECK (format IN (''json'', ''yaml'')),\n    tool       TEXT    NOT NULL DEFAULT '''',      -- backup.File.Tool, the version that took it\n    size       INTEGER NOT NULL,                 -- bytes before compression\n    sha256     TEXT    NOT NULL,                 -- of the file before compression\n    body       BLOB    NOT NULL,                 -- the backup file, gzip; empty in a tombstone\n    user_id    INTEGER REFERENCES users (id),    -- who asked, for manual, before_restore and upload\n    note       TEXT    NOT NULL DEFAULT '''',\n    version    INTEGER NOT NULL DEFAULT 1,\n    deleted_at TEXT,\n    origin     TEXT    NOT NULL DEFAULT ''''\n);\nINSERT INTO backups (id, uuid, cube_id, taken_at, reason, format, tool, size, sha256, body, user_id, note, version, deleted_at, origin)\nSELECT id, uuid, cube_id, taken_at, reason, format, tool, size, sha256, coalesce(data, x''''), user_id, note, version, deleted_at, origin\nFROM temp.down_rows;\nDROP TABLE temp.down_rows;\nCREATE INDEX backups_cube_time ON backups (cube_id, taken_at);\n\n-- The sequences, which the tables made again start at their highest id.\nDELETE FROM sqlite_sequence WHERE name IN (''backups'', ''commands'');\nINSERT INTO sqlite_sequence (name, seq) SELECT name, seq FROM temp.down_sequence;\n\n-- 1. The view and its triggers, as 0014 made them.\nCREATE VIEW events AS\nSELECT id, uuid, cube_id, time, kind, source, level, device, serial, user_id, data FROM log;\nCREATE TRIGGER events_insert INSTEAD OF INSERT ON events\nBEGIN\n    INSERT INTO log (id, uuid, cube_id, time, kind, source, level, device, serial, user_id, data)\n    VALUES (NEW.id, NEW.uuid, NEW.cube_id, NEW.time, NEW.kind, coalesce(NEW.source, ''''), coalesce(NEW.level, 0),\n            coalesce(NEW.device, ''''), coalesce(NEW.serial, ''''), NEW.user_id, NEW.data);\nEND;\nCREATE TRIGGER events_update INSTEAD OF UPDATE ON events\nBEGIN\n    UPDATE log SET uuid = NEW.uuid, cube_id = NEW.cube_id, time = NEW.time, kind = NEW.kind, source = NEW.source,\n                   level = NEW.level, device = NEW.device, serial = NEW.serial, user_id = NEW.user_id, data = NEW.data\n    WHERE id = OLD.id;\nEND;\nCREATE TRIGGER events_delete INSTEAD OF DELETE ON events\nBEGIN\n    DELETE FROM log WHERE id = OLD.id;\nEND;\n\nDROP TABLE temp.down_keys;\nDROP TABLE temp.down_users;\nDROP TABLE temp.down_names;\nDROP TABLE temp.down_roles;\nDROP TABLE temp.down_cubes;\nDROP TABLE temp.down_sequence;\n','\n',char(10)));
INSERT INTO schema_version VALUES(25,24,'2026-12-25T07:55:40.530Z','massimo v0.20.0-alpha.1 (go1.26.12, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0025_token_parent.sql (AP MobileApp v1.1, Block 8;\n-- docs/store.md section 5, "Migrations"): massimo store downgrade runs\n-- it to take a file back to schema 24. It loses what 0025 added, and\n-- only that: which key made a session. A session made from a key lives\n-- on as a session of a sign-in does, and revoking its key no longer ends\n-- it; it is listed and revoked under its user''s tokens.\nDROP INDEX tokens_parent;\nALTER TABLE tokens DROP COLUMN parent_id;\n','\n',char(10)));
INSERT INTO schema_version VALUES(26,24,'2026-12-25T07:55:40.531Z','massimo v0.20.0-alpha.1 (go1.26.12, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0026_backup_pending.sql (AP BackupWatch v1.0, Block\n-- 1; docs/store.md section 5, "Migrations"): massimo store downgrade\n-- runs it to take a file back to schema 25. It loses what 0026 added,\n-- and only that: the windows of a Cube''s pending automatic backup. The\n-- binary of 25 starts them again at its first look, as every start did\n-- before 0026.\nDROP TABLE backup_pending;\n','\n',char(10)));
INSERT INTO schema_version VALUES(100,24,'2026-12-25T07:55:40.533Z','massimo v0.20.0-alpha.1 (go1.26.12, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0100_token_revoke.sql (AP MobileApp v1.6, Block 21;\n-- docs/store.md section 5, "Migrations"): massimo store downgrade runs\n-- it to take a file back to schema 26. It loses what 0100 added, and\n-- only that: each token''s revoke code. A code a client still posts then\n-- ends nothing, and the client falls back to ending its token at its\n-- next sign-in.\nDROP INDEX tokens_revoke;\nALTER TABLE tokens DROP COLUMN revoke_hash;\n','\n',char(10)));
INSERT INTO schema_version VALUES(101,24,'2026-12-25T07:55:40.535Z','massimo v0.20.0-alpha.1 (go1.26.12, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0101_token_maker.sql (AP KeyLife v1.0, Block 2;\n-- docs/store.md section 5, "Migrations"): massimo store downgrade runs\n-- it to take a file back to schema 100. It loses what 0101 added, and\n-- only that: which key made a key. A key made by a key lives on as one\n-- made by a session does, and revoking its maker no longer revokes it;\n-- it is listed and revoked under its user''s tokens.\nDROP INDEX tokens_made_by;\nALTER TABLE tokens DROP COLUMN made_by;\n','\n',char(10)));
INSERT INTO schema_version VALUES(102,24,'2026-12-25T07:55:40.537Z','massimo v0.20.0-alpha.1 (go1.26.12, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0102_token_idle.sql (AP KeyLife v1.0, Block 3;\n-- docs/store.md section 5, "Migrations"): massimo store downgrade runs\n-- it to take a file back to schema 101. It loses what 0102 added, and\n-- only that: which keys were kept from the idle limit. A binary of 101\n-- knows no idle limit, so no key ends by it there; a binary of 102 or\n-- later that opens the file again holds every key to the limit.\nALTER TABLE tokens DROP COLUMN idle_exempt;\n','\n',char(10)));
INSERT INTO schema_version VALUES(103,24,'2026-12-25T07:55:40.539Z','massimo v0.20.0-alpha.1 (go1.26.12, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0103_server_backups.sql (AP ServerBackup v1.0, Block\n-- 2; docs/store.md section 5, "Migrations"): massimo store downgrade\n-- runs it to take a file back to schema 102. It loses what 0103 added,\n-- and only that: the catalogue of the server''s backups, their keys and\n-- targets, and the capabilities backup.server and backup.retry of every\n-- role. The backups'' files stay where they are, and a later 0103 finds\n-- them again by a scan of the target added anew.\nDROP TABLE server_backup_copies;\nDROP TABLE server_backups;\nDROP TABLE server_backup_targets;\nDROP TABLE server_backup_keys;\nDELETE FROM role_capabilities WHERE capability IN (''backup.server'', ''backup.retry'');\n','\n',char(10)));
INSERT INTO schema_version VALUES(104,24,'2026-12-25T07:55:40.544Z','massimo v0.20.0-alpha.1 (go1.26.12, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0104_push_identity.sql (AP IntegrationLeftovers v1.0,\n-- Block 1; docs/store.md section 5, "Migrations"): massimo store\n-- downgrade runs it to take a file back to schema 103. It loses what\n-- 0104 added, and only that: which identity and which installation made\n-- a push subscription through an integration. The row stays, and a\n-- binary of 103 sends to it by its own rule, as before 0104; the rows\n-- 0104 removed stay removed.\nDROP INDEX push_subscriptions_identity;\nALTER TABLE push_subscriptions DROP COLUMN instance_id;\nALTER TABLE push_subscriptions DROP COLUMN identity_id;\n','\n',char(10)));
INSERT INTO schema_version VALUES(105,24,'2026-12-25T07:55:40.545Z','massimo v0.20.0-alpha.1 (go1.26.12, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0105_notifications_capability.sql (AP\n-- IntegrationLeftovers v1.1, Block 4; docs/store.md section 5,\n-- "Migrations"): massimo store downgrade runs it to take a file back to\n-- schema 104. It removes notifications from every role''s set, from every\n-- integration''s maximum, the list''s other entries kept in their order,\n-- and from the capabilities disabled for every role; it loses which\n-- roles, maxima and switch-offs held it, and only that. A binary of 104\n-- notifies by preferences, as before 0105.\nDELETE FROM role_capabilities WHERE capability = ''notifications'';\nUPDATE integrations SET max_caps = (\n    SELECT json_group_array(value ORDER BY key) FROM json_each(integrations.max_caps) WHERE value <> ''notifications'')\nWHERE EXISTS (SELECT 1 FROM json_each(integrations.max_caps) WHERE value = ''notifications'');\nDELETE FROM capabilities_disabled WHERE capability = ''notifications'';\n','\n',char(10)));
INSERT INTO schema_version VALUES(106,24,'2026-12-25T07:55:40.549Z','massimo v0.20.0-alpha.1 (go1.26.12, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0106_token_secret_at.sql (AP KeyLife v1.2, Block 8;\n-- docs/store.md section 5, "Migrations"): massimo store downgrade runs\n-- it to take a file back to schema 105. It loses what 0106 added, and\n-- only that: when each key last took a new secret. A binary of 105\n-- counts the idle clock from a key''s last use or its making alone.\nALTER TABLE tokens DROP COLUMN secret_at;\n','\n',char(10)));
INSERT INTO schema_version VALUES(107,24,'2026-12-25T07:55:40.556Z','massimo v0.20.0-alpha.1 (go1.26.12, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0107_server_backup_errors.sql (AP ErrorCauses v1.0,\n-- Block 3; docs/store.md section 5, "Migrations"): massimo store\n-- downgrade runs it to take a file back to schema 106. It loses what\n-- 0107 added, and only that: the codes and the params of the server\n-- backups'' and their copies'' errors. The errors'' texts stay, which a\n-- binary of 106 shows, and a binary of 107 that opens the file again\n-- shows them alone.\nALTER TABLE server_backups DROP COLUMN error_code;\nALTER TABLE server_backups DROP COLUMN error_params;\nALTER TABLE server_backup_copies DROP COLUMN error_code;\nALTER TABLE server_backup_copies DROP COLUMN error_params;\n','\n',char(10)));
INSERT INTO schema_version VALUES(108,24,'2026-12-25T07:55:40.563Z','massimo v0.20.0-alpha.1 (go1.26.12, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0108_token_from.sql (AP KeyLife v1.3, Block 11;\n-- docs/store.md section 5, "Migrations"): massimo store downgrade runs\n-- it to take a file back to schema 107. It loses what 0108 added, and\n-- only that: each key''s list of addresses and each integration''s list\n-- for its key, so every key is let in from anywhere again.\nALTER TABLE tokens DROP COLUMN allowed_from;\nALTER TABLE integrations DROP COLUMN key_from;\n','\n',char(10)));
INSERT INTO schema_version VALUES(109,24,'2026-12-25T07:55:40.566Z','massimo v0.20.0-alpha.1 (go1.26.12, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0109_token_manages.sql (AP KeyLife v1.3, Block 12;\n-- docs/store.md section 5, "Migrations"): massimo store downgrade runs\n-- it to take a file back to schema 108. It loses what 0109 added, and\n-- only that: which keys manage other users without the password.\nALTER TABLE tokens DROP COLUMN manages_users;\n','\n',char(10)));
INSERT INTO schema_version VALUES(200,24,'2026-12-25T07:55:40.571Z','massimo v0.20.0-alpha.1 (go1.26.12, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0200_token_bind.sql (AP MobileApp v1.7, Block 22;\n-- docs/store.md section 5, "Migrations"): massimo store downgrade runs\n-- it to take a file back to schema 109. It loses what 0200 added, and\n-- only that: each key''s public key of its phone, so that every key is a\n-- bearer again, and the last refusal of each key.\nALTER TABLE tokens DROP COLUMN bind_key;\nALTER TABLE tokens DROP COLUMN refused_from;\nALTER TABLE tokens DROP COLUMN refused_at;\n','\n',char(10)));
INSERT INTO schema_version VALUES(201,201,'2026-12-25T07:55:40.640Z','massimo v0.20.0-alpha.1 (go1.26.12, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0201_second_factor.sql (AP SecondFactor v1.1, Block 1;\n-- docs/store.md section 5, "Migrations"): massimo store downgrade runs it\n-- to take a file back to schema 200. It loses what 0201 added, and only\n-- that: every user''s second factor with its recovery codes, which roles\n-- require one, and which tokens passed one. A user who had a factor then\n-- signs in with the password alone.\nDROP TABLE recovery_codes;\nDROP TABLE user_factors;\nALTER TABLE roles DROP COLUMN second_factor;\nALTER TABLE tokens DROP COLUMN factor;\n','\n',char(10)));
INSERT INTO schema_version VALUES(202,202,'2026-12-25T07:55:40.719Z','massimo v0.20.0-alpha.1 (go1.26.12, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0202_second_factor_marks.sql (AP SecondFactor v1.12,\n-- Block 13; docs/store.md section 5, "Migrations"): massimo store\n-- downgrade runs it to take a file back to schema 201. It must not ask\n-- less than 202 did: every role, the integration''s left out, that holds a\n-- marked capability, or one that includes a marked one (the server''s\n-- includes, written out below), requires the factor in their place, and\n-- so does the owner''s where anything is marked.\n--\n-- Lost: which capabilities were marked, a role requiring the factor in\n-- their place; the one-time codes, so that a user a reset locked to a\n-- code signs in with the password alone unless their role requires a\n-- factor, and a user with a code in place of a password cannot sign in\n-- until a password is set; and who had the sign-in through a provider ask\n-- the second factor.\nALTER TABLE roles ADD COLUMN second_factor INTEGER NOT NULL DEFAULT 0;\nUPDATE roles SET second_factor = 1\n    WHERE key <> ''integration'' AND id IN (SELECT role_id FROM role_capabilities\n        WHERE capability IN (SELECT capability FROM capabilities_second_factor)\n            OR capability IN (''update'', ''reboot'') AND EXISTS (SELECT 1 FROM capabilities_second_factor WHERE capability = ''restart'')\n            OR capability = ''backup.server'' AND EXISTS (SELECT 1 FROM capabilities_second_factor WHERE capability = ''backup.retry''));\nUPDATE roles SET second_factor = 1\n    WHERE key = ''owner'' AND EXISTS (SELECT 1 FROM capabilities_second_factor);\nALTER TABLE users DROP COLUMN factor_begun;\nALTER TABLE users DROP COLUMN provider_2fa;\nDROP TABLE setup_codes;\nDROP TABLE capabilities_second_factor;\n','\n',char(10)));
INSERT INTO schema_version VALUES(203,202,'2026-12-25T07:55:40.735Z','massimo v0.20.0-alpha.1 (go1.26.12, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0203_password_changed_at.sql (AP UiCleanup v1.0, Block\n-- 1; docs/store.md section 5, "Migrations"): massimo store downgrade runs\n-- it to take a file back to schema 202.\n--\n-- Lost: when each password was last set, and only that.\nALTER TABLE users DROP COLUMN password_changed_at;\n','\n',char(10)));
INSERT INTO schema_version VALUES(204,202,'2026-12-25T07:55:40.746Z','massimo v0.20.0-alpha.1 (go1.26.12, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0204_session_handover.sql (AP ServerTrust, Block 14;\n-- docs/store.md section 5, "Migrations"): massimo store downgrade runs it\n-- to take a file back to schema 203.\n--\n-- Lost: the handover tokens held, so that a browser takes its session home\n-- again only after a sign-in, and which sessions were moved home.\nDROP INDEX tokens_handover_hash;\nALTER TABLE tokens DROP COLUMN handover_hash;\nALTER TABLE tokens DROP COLUMN handover_expires_at;\nALTER TABLE tokens DROP COLUMN handed_over;\n','\n',char(10)));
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
, parent_id INTEGER, revoke_hash TEXT, made_by INTEGER, idle_exempt INTEGER NOT NULL DEFAULT 0, secret_at TEXT, allowed_from TEXT, manages_users INTEGER NOT NULL DEFAULT 0, bind_key TEXT, refused_from TEXT, refused_at TEXT, factor INTEGER NOT NULL DEFAULT 0, handover_hash TEXT, handover_expires_at TEXT, handed_over INTEGER NOT NULL DEFAULT 0);
INSERT INTO tokens VALUES(1,'01a2ac32-cf8a-7ee1-ba83-294fbc29dac8',1,'api','3dbd5e608845edf5f2de485da50c0a11655a49b1b5a2188168036453ab3f1b64','MASSIMO_API_TOKEN','2026-12-25T07:55:40.810Z',NULL,'2026-12-25T07:55:40.915Z','127.0.0.1',NULL,1,'01a2ac32-cd66-78ad-9881-b28c2ae54c8a',NULL,NULL,NULL,0,NULL,NULL,0,NULL,NULL,NULL,1,NULL,NULL,0);
INSERT INTO tokens VALUES(2,'01a2ac32-d393-7025-ac55-20c23b85f7b0',2,'api','177540293bcbd60e0fbe86a746528ad03dcf99a58ec65009a01f8c2cb668a787','fixture','2026-12-25T07:55:41.843Z',NULL,'2026-12-25T07:55:41.890Z','127.0.0.1',NULL,1,'01a2ac32-cd66-78ad-9881-b28c2ae54c8a',NULL,'0567f7ed07560a53e5d19ba04cc52ddd742380090f17bb813b04905b90fcc885',NULL,0,NULL,NULL,0,NULL,NULL,NULL,1,NULL,NULL,0);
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
INSERT INTO settings VALUES('node.id','"01a2ac32-cd66-78ad-9881-b28c2ae54c8a"','2026-12-25T07:55:40.262Z',NULL,1,NULL,'01a2ac32-cd66-78ad-9881-b28c2ae54c8a');
INSERT INTO settings VALUES('tenant.id','"01a2ac32-cd66-78c1-a56a-f2cee5639f79"','2026-12-25T07:55:40.262Z',NULL,1,NULL,'01a2ac32-cd66-78ad-9881-b28c2ae54c8a');
INSERT INTO settings VALUES('keys.record','{"version":1,"ca":"SHA256:rAbXC4zull+CJITPVxcHqILxqQSW40Hep1gFDX9/Bm0","signing":"SHA256:ljTaN0gCH1wnUa/nLlz9cLLoQZiVJdymNPQFGnxakeA","opaque":"SHA256:2ABWbcQWHh9yMHGEzBxhOef8Fh+MUMcgP+6FEin6oVE","key_in_backups":false}','2026-12-25T07:55:40.770Z',NULL,1,NULL,'01a2ac32-cd66-78ad-9881-b28c2ae54c8a');
INSERT INTO settings VALUES('log.server_version','"v0.20.0-alpha.1"','2026-12-25T07:55:40.838Z',NULL,1,NULL,'01a2ac32-cd66-78ad-9881-b28c2ae54c8a');
INSERT INTO settings VALUES('stale_after','"36h"','2026-12-25T07:55:40.990Z',1,1,NULL,'01a2ac32-cd66-78ad-9881-b28c2ae54c8a');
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
INSERT INTO audit VALUES(1,'01a2ac32-d041-7734-aef6-7bd77e0e7e5f','2026-12-25T07:55:40.987Z',1,1,'127.0.0.1','settings.update',NULL,'','{"body":{"stale_after":"36h"},"bytes":22,"method":"PUT","ms":6,"path":"/api/v1/settings","status":200}','ok',1,1);
INSERT INTO audit VALUES(2,'01a2ac32-d06a-78fb-b6ca-b46b8ba340ef','2026-12-25T07:55:41.027Z',1,1,'127.0.0.1','setpoint',1,'room:1','{"body":{"mode":"manual","temp":21.5},"bytes":32,"method":"PUT","ms":6,"path":"/api/v1/cubes/KEQ0000100/devices/000001/setpoint","status":200}','ok',2,1);
INSERT INTO audit VALUES(3,'01a2ac32-d134-75d6-b44f-0a7e5c0027b2','2026-12-25T07:55:41.066Z',1,1,'127.0.0.1','setpoint',1,'room:5','{"body":{"mode":"manual","temp":20},"bytes":30,"method":"PUT","ms":169,"path":"/api/v1/cubes/KEQ0000100/rooms/5/setpoint","status":200}','ok',4,1);
INSERT INTO audit VALUES(4,'01a2ac32-d1fe-74e4-937f-9cad85c3af2f','2026-12-25T07:55:41.258Z',1,1,'127.0.0.1','room.rename',1,'room:5','{"body":{"name":"Fixture room"},"bytes":24,"method":"PUT","ms":178,"path":"/api/v1/cubes/KEQ0000100/rooms/5","status":200}','ok',6,1);
INSERT INTO audit VALUES(5,'01a2ac32-d2ce-79ba-9aa6-8d71375d1644','2026-12-25T07:55:41.462Z',1,1,'127.0.0.1','backup.take',1,'cube:KEQ0000100','{"body":{},"bytes":2,"method":"POST","ms":184,"path":"/api/v1/cubes/KEQ0000100/backups","status":201}','ok',8,1);
INSERT INTO audit VALUES(6,'01a2ac32-d362-750c-8e53-659fa89b449c','2026-12-25T07:55:41.794Z',NULL,NULL,'cli','user.add',NULL,'user:anna','{"password":true,"role":"viewer"}','ok',NULL,NULL);
INSERT INTO audit VALUES(7,'01a2ac32-d39f-7117-81ce-049c6eec6193','2026-12-25T07:55:41.855Z',NULL,NULL,'cli','token.add',NULL,'token:2','{"label":"fixture","user":"anna"}','ok',NULL,NULL);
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
INSERT INTO backups VALUES(1,'01a2ac32-d2cc-701d-b473-b274cf50454e',1,'2026-12-25T07:55:41.643Z','manual','json','massimo v0.20.0-alpha.1 (go1.26.12, linux/amd64)',26168,'632a251d9dc181d3a35688b355590cef60282fb4dbe1f27fd473232daa46b720',1,'',1,NULL,'01a2ac32-cd66-78ad-9881-b28c2ae54c8a');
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
INSERT INTO commands VALUES(1,'01a2ac32-d03d-7619-8a8e-37f2f277c709',NULL,NULL,1,1,'','settings.update','','{"hash":"a1a56e0ab8f245f264cab562d3430faa07b670437af7d261b6497c8824be7018","method":"PUT","path":"/api/v1/settings","query":""}','acknowledged',200,replace('{\n  "announce": {\n    "value": "auto",\n    "default": "auto",\n    "set": false,\n    "in_effect": "off",\n    "applies": "restart"\n  },\n  "audit.keep_days": {\n    "value": "365",\n    "default": "365",\n    "set": false,\n    "in_effect": "365",\n    "applies": "now"\n  },\n  "auth.keep_open": {\n    "value": "false",\n    "default": "false",\n    "set": false,\n    "in_effect": "false",\n    "applies": "now"\n  },\n  "auth.key_idle_days": {\n    "value": "0",\n    "default": "0",\n    "set": false,\n    "in_effect": "0",\n    "applies": "now"\n  },\n  "auth.password_login": {\n    "value": "true",\n    "default": "true",\n    "set": false,\n    "in_effect": "true",\n    "applies": "now"\n  },\n  "auth.password_reveal": {\n    "value": "true",\n    "default": "true",\n    "set": false,\n    "in_effect": "true",\n    "applies": "now"\n  },\n  "auth.reset_settle_by_other": {\n    "value": "true",\n    "default": "true",\n    "set": false,\n    "in_effect": "true",\n    "applies": "now"\n  },\n  "backups.auto_max": {\n    "value": "120",\n    "default": "120",\n    "set": false,\n    "in_effect": "120",\n    "applies": "now"\n  },\n  "backups.auto_min": {\n    "value": "60",\n    "default": "60",\n    "set": false,\n    "in_effect": "60",\n    "applies": "now"\n  },\n  "backups.keep_days_auto": {\n    "value": "90",\n    "default": "90",\n    "set": false,\n    "in_effect": "90",\n    "applies": "now"\n  },\n  "backups.keep_days_manual": {\n    "value": "365",\n    "default": "365",\n    "set": false,\n    "in_effect": "365",\n    "applies": "now"\n  },\n  "backups.keep_newest": {\n    "value": "10",\n    "default": "10",\n    "set": false,\n    "in_effect": "10",\n    "applies": "now"\n  },\n  "clock_error": {\n    "value": "30m",\n    "default": "30m",\n    "set": false,\n    "in_effect": "30m",\n    "applies": "now"\n  },\n  "clock_warn": {\n    "value": "15m",\n    "default": "15m",\n    "set": false,\n    "in_effect": "15m",\n    "applies": "now"\n  },\n  "commands.keep_days": {\n    "value": "0",\n    "default": "0",\n    "set": false,\n    "in_effect": "0",\n    "applies": "now"\n  },\n  "discover_interval": {\n    "value": "30m",\n    "default": "30m",\n    "set": false,\n    "in_effect": "0",\n    "applies": "restart",\n    "fixed_by": "-discover-interval"\n  },\n  "duty_wait": {\n    "value": "10m",\n    "default": "10m",\n    "set": false,\n    "in_effect": "10m",\n    "applies": "restart"\n  },\n  "integrations.requests": {\n    "value": "true",\n    "default": "true",\n    "set": false,\n    "in_effect": "true",\n    "applies": "now"\n  },\n  "log.keep_days": {\n    "value": "30",\n    "default": "30",\n    "set": false,\n    "in_effect": "30",\n    "applies": "now"\n  },\n  "node.id": {\n    "value": "01a2ac32-cd66-78ad-9881-b28c2ae54c8a",\n    "set": true,\n    "read_only": true\n  },\n  "poll_interval": {\n    "value": "10s",\n    "default": "10s",\n    "set": false,\n    "in_effect": "10s",\n    "applies": "restart"\n  },\n  "refresh_interval": {\n    "value": "6h",\n    "default": "6h",\n    "set": false,\n    "in_effect": "6h",\n    "applies": "restart"\n  },\n  "serverbackup.time": {\n    "value": "03:30",\n    "default": "03:30",\n    "set": false,\n    "in_effect": "03:30",\n    "applies": "now"\n  },\n  "stale_after": {\n    "value": "36h",\n    "default": "50h",\n    "set": true,\n    "in_effect": "36h",\n    "applies": "now"\n  },\n  "stale_after_wall": {\n    "value": "24h",\n    "default": "24h",\n    "set": false,\n    "in_effect": "24h",\n    "applies": "now"\n  },\n  "tenant.id": {\n    "value": "01a2ac32-cd66-78c1-a56a-f2cee5639f79",\n    "set": true,\n    "read_only": true\n  },\n  "update.auto": {\n    "value": "off",\n    "default": "off",\n    "set": false,\n    "in_effect": "off",\n    "applies": "now"\n  },\n  "update.auto_window": {\n    "value": "03:00-05:00",\n    "default": "03:00-05:00",\n    "set": false,\n    "in_effect": "03:00-05:00",\n    "applies": "now"\n  },\n  "update.channel": {\n    "value": "alpha",\n    "default": "alpha",\n    "set": false,\n    "in_effect": "alpha",\n    "applies": "now"\n  },\n  "window_alert_after": {\n    "value": "10m",\n    "default": "10m",\n    "set": false,\n    "in_effect": "10m",\n    "applies": "now"\n  },\n  "window_warn_after": {\n    "value": "5m",\n    "default": "5m",\n    "set": false,\n    "in_effect": "5m",\n    "applies": "now"\n  }\n}\n','\n',char(10)),'2026-12-25T07:55:40.989Z','2026-12-25T07:55:40.994Z','2026-12-25T07:55:40.994Z',2,'01a2ac32-cd66-78ad-9881-b28c2ae54c8a');
INSERT INTO commands VALUES(2,'01a2ac32-d066-776b-8200-c9d65d244573',NULL,1,1,1,'','setpoint','room:1','{"hash":"5f293fe771d4140c4d78bd5ca35c947081e85a71e01c32ef3516aa9c167b428a","method":"PUT","path":"/api/v1/cubes/KEQ0000100/devices/000001/setpoint","query":""}','acknowledged',200,replace('{\n  "budget": {\n    "duty_cycle_pct": 0,\n    "free_memory_slots": 49,\n    "updated_at": "2026-12-25T08:55:41.033487553+01:00",\n    "max_memory_slots": 50\n  },\n  "confirmation": "pending",\n  "discarded": false,\n  "ok": true\n}\n','\n',char(10)),'2026-12-25T07:55:41.030Z','2026-12-25T07:55:41.034Z','2026-12-25T07:55:41.034Z',3,'01a2ac32-cd66-78ad-9881-b28c2ae54c8a');
INSERT INTO commands VALUES(3,'01a2ac32-d067-7c89-9685-dcff50b8188e',2,1,1,1,'','step','','{"key":"setpoint:room:1","lines":1,"priority":2,"radio":1,"reconnect":false,"room":0,"wakeup":false}','acknowledged',0,'{"answers":["S:00,0,31"],"budget":{"duty_cycle_pct":0,"free_memory_slots":49,"updated_at":"2026-12-25T08:55:41.033487553+01:00","max_memory_slots":50},"discarded":false}','2026-12-25T07:55:41.031Z','2026-12-25T07:55:41.034Z','2026-12-25T07:55:41.034Z',3,'01a2ac32-cd66-78ad-9881-b28c2ae54c8a');
INSERT INTO commands VALUES(4,'01a2ac32-d08c-783a-9a82-3ea0886e7509',NULL,1,1,1,'','setpoint','room:5','{"hash":"a9a58674ca9751b99aedd555853431c98e615da74c321f416726add642100bb3","method":"PUT","path":"/api/v1/cubes/KEQ0000100/rooms/5/setpoint","query":""}','acknowledged',200,replace('{\n  "budget": {\n    "duty_cycle_pct": 0,\n    "free_memory_slots": 49,\n    "updated_at": "2026-12-25T08:55:41.235434752+01:00",\n    "max_memory_slots": 50\n  },\n  "confirmation": "pending",\n  "discarded": false,\n  "ok": true\n}\n','\n',char(10)),'2026-12-25T07:55:41.068Z','2026-12-25T07:55:41.236Z','2026-12-25T07:55:41.236Z',3,'01a2ac32-cd66-78ad-9881-b28c2ae54c8a');
INSERT INTO commands VALUES(5,'01a2ac32-d08d-79a3-b834-bd6b167ca487',4,1,1,1,'','step','','{"key":"setpoint:room:5","lines":1,"priority":2,"radio":1,"reconnect":false,"room":0,"wakeup":false}','acknowledged',0,'{"answers":["S:00,0,31"],"budget":{"duty_cycle_pct":0,"free_memory_slots":49,"updated_at":"2026-12-25T08:55:41.235434752+01:00","max_memory_slots":50},"discarded":false}','2026-12-25T07:55:41.069Z','2026-12-25T07:55:41.236Z','2026-12-25T07:55:41.236Z',3,'01a2ac32-cd66-78ad-9881-b28c2ae54c8a');
INSERT INTO commands VALUES(6,'01a2ac32-d14d-7198-8376-adef902639fa',NULL,1,1,1,'','room.rename','room:5','{"hash":"7d19666eb667d8055bcb96ccb00bb6094c6e85e3933dcb23c7b62574be0875e0","method":"PUT","path":"/api/v1/cubes/KEQ0000100/rooms/5","query":""}','acknowledged',200,replace('{\n  "ok": true\n}\n','\n',char(10)),'2026-12-25T07:55:41.261Z','2026-12-25T07:55:41.438Z','2026-12-25T07:55:41.438Z',3,'01a2ac32-cd66-78ad-9881-b28c2ae54c8a');
INSERT INTO commands VALUES(7,'01a2ac32-d14e-7598-aec8-b0975ecef8d8',6,1,1,1,'','step','','{"key":"metadata","lines":1,"priority":2,"radio":0,"reconnect":false,"room":0,"wakeup":false}','acknowledged',0,'{"answers":["A:"],"budget":{"duty_cycle_pct":0,"free_memory_slots":49,"updated_at":"2026-12-25T08:55:41.235434752+01:00","max_memory_slots":50},"discarded":false}','2026-12-25T07:55:41.262Z','2026-12-25T07:55:41.437Z','2026-12-25T07:55:41.437Z',3,'01a2ac32-cd66-78ad-9881-b28c2ae54c8a');
INSERT INTO commands VALUES(8,'01a2ac32-d218-7b4a-96f6-5fe4f80ec1cc',NULL,1,1,1,'','backup.take','cube:KEQ0000100','{"hash":"100f64b5013f924491098335cbb093208b009a8b0461887abc12f9c6cdb591d1","method":"POST","path":"/api/v1/cubes/KEQ0000100/backups","query":""}','acknowledged',201,replace('{\n  "id": 1,\n  "taken_at": "2026-12-25T07:55:41.643Z",\n  "reason": "manual",\n  "format": "json",\n  "tool": "massimo v0.20.0-alpha.1 (go1.26.12, linux/amd64)",\n  "size": 26168,\n  "sha256": "632a251d9dc181d3a35688b355590cef60282fb4dbe1f27fd473232daa46b720",\n  "user": "owner"\n}\n','\n',char(10)),'2026-12-25T07:55:41.464Z','2026-12-25T07:55:41.647Z','2026-12-25T07:55:41.647Z',3,'01a2ac32-cd66-78ad-9881-b28c2ae54c8a');
INSERT INTO commands VALUES(9,'01a2ac32-d219-7c1c-bec3-e9c0f054d565',8,1,1,1,'','step','','{"key":"","lines":1,"priority":2,"radio":0,"reconnect":false,"room":0,"wakeup":false}','acknowledged',0,'{"answers":["F:ntp.homematic.com,ntp.homematic.com"],"budget":{"duty_cycle_pct":0,"free_memory_slots":49,"updated_at":"2026-12-25T08:55:41.235434752+01:00","max_memory_slots":50},"discarded":false}','2026-12-25T07:55:41.465Z','2026-12-25T07:55:41.638Z','2026-12-25T07:55:41.638Z',3,'01a2ac32-cd66-78ad-9881-b28c2ae54c8a');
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
INSERT INTO log VALUES(1,'01a2ac32-cfbf-7230-ac49-9b2536deb394',NULL,'2026-12-25T07:55:40.838Z','server_started','system',0,'','',NULL,'{"kind":"server_started","source":"system","level":"info","summary":{"version":"v0.20.0-alpha.1"},"time":"2026-12-25T08:55:40.838545455+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(2,'01a2ac32-cfbf-7313-a449-2d10886becc6',1,'2026-12-25T07:55:40.844Z','hello','cube',-4,'','',NULL,'{"kind":"hello","source":"cube","level":"debug","summary":{"duty_cycle_pct":0,"firmware":"1.1.3","free_memory_slots":50},"time":"2026-12-25T08:55:40.844657055+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(3,'01a2ac32-cfbf-7373-b472-462e1d1185a3',1,'2026-12-25T07:55:40.847Z','metadata','cube',-4,'','',NULL,'{"kind":"metadata","source":"cube","level":"debug","summary":{"devices":8,"rooms":6},"time":"2026-12-25T08:55:40.847843855+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(4,'01a2ac32-cfbf-73c6-8d70-cee30cc1b9ac',1,'2026-12-25T07:55:40.850Z','config','cube',-4,'0a0107','KEQ0000100',NULL,'{"kind":"config","device":"0a0107","serial":"KEQ0000100","source":"cube","level":"debug","summary":{"portal_enabled":false,"tz_summer":"BST","tz_winter":"GMT"},"time":"2026-12-25T08:55:40.850125755+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(5,'01a2ac32-cfbf-7406-8d40-488364ac8b08',1,'2026-12-25T07:55:40.850Z','config','device',-4,'0a010d','MEQ0000106',NULL,'{"kind":"config","device":"0a010d","serial":"MEQ0000106","source":"device","level":"debug","state":{"rf_address":"0a010d","type":"radiator_thermostat","name":"Radiator Schlafzimmer","room_id":6,"serial":"MEQ0000106","reported":true,"state":{"mode":"auto","setpoint":21,"actual_temp":21.3,"valve_pct":20,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-25T08:55:40.841475955+01:00","battery":"ok","clock":{"level":"unknown","why":"waiting"},"comfort_temp":21.5,"eco_temp":16.5},"summary":{"comfort_temp":21.5,"eco_temp":16.5,"temp_offset":0},"time":"2026-12-25T08:55:40.850618355+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(6,'01a2ac32-cfbf-7453-a34c-1f641a7799fb',1,'2026-12-25T07:55:40.851Z','config','device',-4,'0a0108','MEQ0000103',NULL,'{"kind":"config","device":"0a0108","serial":"MEQ0000103","source":"device","level":"debug","state":{"rf_address":"0a0108","type":"radiator_thermostat","name":"Radiator Thermostat 1","room_id":3,"serial":"MEQ0000103","reported":true,"state":{"mode":"manual","setpoint":20.5,"actual_temp":19.8,"valve_pct":25,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-25T08:55:40.841475955+01:00","battery":"ok","clock":{"level":"unknown","why":"not_auto"},"comfort_temp":22,"eco_temp":15},"summary":{"comfort_temp":22,"eco_temp":15,"temp_offset":0},"time":"2026-12-25T08:55:40.851088855+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(7,'01a2ac32-cfbf-74fe-9520-ca9a90e5d279',1,'2026-12-25T07:55:40.851Z','config','device',-4,'0a0109','MEQ0000102',NULL,'{"kind":"config","device":"0a0109","serial":"MEQ0000102","source":"device","level":"debug","state":{"rf_address":"0a0109","type":"radiator_thermostat","name":"Radiator Büro","room_id":2,"serial":"MEQ0000102","reported":true,"state":{"mode":"auto","setpoint":20,"actual_temp":22.4,"valve_pct":30,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-25T08:55:40.841475955+01:00","battery":"ok","clock":{"level":"unknown","why":"waiting"},"comfort_temp":22,"eco_temp":15},"summary":{"comfort_temp":22,"eco_temp":15,"temp_offset":0},"time":"2026-12-25T08:55:40.851540355+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(8,'01a2ac32-cfbf-7578-b73a-41590e3b08f1',1,'2026-12-25T07:55:40.851Z','config','device',-4,'0a010b','MEQ0000104',NULL,'{"kind":"config","device":"0a010b","serial":"MEQ0000104","source":"device","level":"debug","state":{"rf_address":"0a010b","type":"radiator_thermostat","name":"Radiator Kind 2","room_id":4,"serial":"MEQ0000104","reported":true,"state":{"mode":"manual","setpoint":19.5,"actual_temp":20.5,"valve_pct":35,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-25T08:55:40.841475955+01:00","battery":"ok","clock":{"level":"unknown","why":"not_auto"},"comfort_temp":22,"eco_temp":15},"summary":{"comfort_temp":22,"eco_temp":15,"temp_offset":0},"time":"2026-12-25T08:55:40.851873955+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(9,'01a2ac32-cfbf-75c9-b59e-e0b2e6cb3264',1,'2026-12-25T07:55:40.852Z','config','device',-4,'0a010a','MEQ0000101',NULL,'{"kind":"config","device":"0a010a","serial":"MEQ0000101","source":"device","level":"debug","state":{"rf_address":"0a010a","type":"radiator_thermostat","name":"Radiator Wohnzimmer","room_id":1,"serial":"MEQ0000101","reported":true,"state":{"mode":"auto","setpoint":19,"actual_temp":18.7,"valve_pct":40,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-25T08:55:40.841475955+01:00","battery":"ok","clock":{"level":"unknown","why":"waiting"},"comfort_temp":22,"eco_temp":15},"summary":{"comfort_temp":22,"eco_temp":15,"temp_offset":0},"time":"2026-12-25T08:55:40.852443955+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(10,'01a2ac32-cfbf-7636-bf97-79a9d1bbacce',1,'2026-12-25T07:55:40.856Z','config','device',-4,'0a010c','MEQ0000105',NULL,'{"kind":"config","device":"0a010c","serial":"MEQ0000105","source":"device","level":"debug","state":{"rf_address":"0a010c","type":"radiator_thermostat","name":"Radiator Kind 1","room_id":5,"serial":"MEQ0000105","reported":true,"state":{"mode":"manual","setpoint":18.5,"actual_temp":19.2,"valve_pct":45,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-25T08:55:40.841475955+01:00","battery":"ok","clock":{"level":"unknown","why":"not_auto"},"comfort_temp":22,"eco_temp":15},"summary":{"comfort_temp":22,"eco_temp":15,"temp_offset":0},"time":"2026-12-25T08:55:40.856167255+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(11,'01a2ac32-cfbf-7683-8e74-37513811d4cd',1,'2026-12-25T07:55:40.856Z','config','device',-4,'0a1b2c','MEQ0000001',NULL,'{"kind":"config","device":"0a1b2c","serial":"MEQ0000001","source":"device","level":"debug","state":{"rf_address":"0a1b2c","type":"shutter_contact","name":"Fenster Kind 1","room_id":5,"serial":"MEQ0000001","reported":true,"state":{"mode":"vacation","window_open":true,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-25T08:55:40.841475955+01:00","window":{"open_since":"2026-12-25T08:55:40.841475955+01:00","warn_at":"2026-12-25T09:00:40.841475955+01:00","alert_at":"2026-12-25T09:05:40.841475955+01:00"},"battery":"ok"},"summary":{"firmware":16},"time":"2026-12-25T08:55:40.856771355+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(12,'01a2ac32-cfbf-76dc-8f31-be02785dacb6',1,'2026-12-25T07:55:40.857Z','config','device',-4,'0a010e','MEQ0000107',NULL,'{"kind":"config","device":"0a010e","serial":"MEQ0000107","source":"device","level":"debug","state":{"rf_address":"0a010e","type":"eco_switch","name":"Eco-Taster Kind 2","room_id":4,"serial":"MEQ0000107","reported":true,"state":{"mode":"auto","battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-25T08:55:40.841475955+01:00","battery":"ok"},"summary":{"firmware":16},"time":"2026-12-25T08:55:40.857032055+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(13,'01a2ac32-cfbf-772c-8c0e-b7d61670647a',1,'2026-12-25T07:55:40.857Z','state','device',0,'0a010d','MEQ0000106',NULL,'{"kind":"state","device":"0a010d","serial":"MEQ0000106","source":"device","level":"info","state":{"rf_address":"0a010d","type":"radiator_thermostat","name":"Radiator Schlafzimmer","room_id":6,"serial":"MEQ0000106","reported":true,"state":{"mode":"auto","setpoint":21,"actual_temp":21.3,"valve_pct":20,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-25T08:55:40.841475955+01:00","battery":"ok","clock":{"level":"unknown","why":"waiting"},"comfort_temp":21.5,"eco_temp":16.5},"time":"2026-12-25T08:55:40.857241155+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(14,'01a2ac32-cfbf-777a-845a-73141958eca0',1,'2026-12-25T07:55:40.859Z','state','device',0,'0a0108','MEQ0000103',NULL,'{"kind":"state","device":"0a0108","serial":"MEQ0000103","source":"device","level":"info","state":{"rf_address":"0a0108","type":"radiator_thermostat","name":"Radiator Thermostat 1","room_id":3,"serial":"MEQ0000103","reported":true,"state":{"mode":"manual","setpoint":20.5,"actual_temp":19.8,"valve_pct":25,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-25T08:55:40.841475955+01:00","battery":"ok","clock":{"level":"unknown","why":"not_auto"},"comfort_temp":22,"eco_temp":15},"time":"2026-12-25T08:55:40.859086655+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(15,'01a2ac32-cfbf-77c4-ba6f-6bacb162ca7b',1,'2026-12-25T07:55:40.859Z','state','device',0,'0a0109','MEQ0000102',NULL,'{"kind":"state","device":"0a0109","serial":"MEQ0000102","source":"device","level":"info","state":{"rf_address":"0a0109","type":"radiator_thermostat","name":"Radiator Büro","room_id":2,"serial":"MEQ0000102","reported":true,"state":{"mode":"auto","setpoint":20,"actual_temp":22.4,"valve_pct":30,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-25T08:55:40.841475955+01:00","battery":"ok","clock":{"level":"unknown","why":"waiting"},"comfort_temp":22,"eco_temp":15},"time":"2026-12-25T08:55:40.859520555+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(16,'01a2ac32-cfbf-7817-a2d3-177b9271eaee',1,'2026-12-25T07:55:40.859Z','state','device',0,'0a010b','MEQ0000104',NULL,'{"kind":"state","device":"0a010b","serial":"MEQ0000104","source":"device","level":"info","state":{"rf_address":"0a010b","type":"radiator_thermostat","name":"Radiator Kind 2","room_id":4,"serial":"MEQ0000104","reported":true,"state":{"mode":"manual","setpoint":19.5,"actual_temp":20.5,"valve_pct":35,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-25T08:55:40.841475955+01:00","battery":"ok","clock":{"level":"unknown","why":"not_auto"},"comfort_temp":22,"eco_temp":15},"time":"2026-12-25T08:55:40.859866855+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(17,'01a2ac32-cfbf-7861-a5ca-2092526069de',1,'2026-12-25T07:55:40.860Z','state','device',0,'0a010a','MEQ0000101',NULL,'{"kind":"state","device":"0a010a","serial":"MEQ0000101","source":"device","level":"info","state":{"rf_address":"0a010a","type":"radiator_thermostat","name":"Radiator Wohnzimmer","room_id":1,"serial":"MEQ0000101","reported":true,"state":{"mode":"auto","setpoint":19,"actual_temp":18.7,"valve_pct":40,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-25T08:55:40.841475955+01:00","battery":"ok","clock":{"level":"unknown","why":"waiting"},"comfort_temp":22,"eco_temp":15},"time":"2026-12-25T08:55:40.860233855+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(18,'01a2ac32-cfbf-78ac-a6fc-6e59b708b3fe',1,'2026-12-25T07:55:40.860Z','state','device',0,'0a010c','MEQ0000105',NULL,'{"kind":"state","device":"0a010c","serial":"MEQ0000105","source":"device","level":"info","state":{"rf_address":"0a010c","type":"radiator_thermostat","name":"Radiator Kind 1","room_id":5,"serial":"MEQ0000105","reported":true,"state":{"mode":"manual","setpoint":18.5,"actual_temp":19.2,"valve_pct":45,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-25T08:55:40.841475955+01:00","battery":"ok","clock":{"level":"unknown","why":"not_auto"},"comfort_temp":22,"eco_temp":15},"time":"2026-12-25T08:55:40.860554555+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(19,'01a2ac32-cfbf-78fd-a20a-a12031b301fc',1,'2026-12-25T07:55:40.860Z','state','device',0,'0a1b2c','MEQ0000001',NULL,'{"kind":"state","device":"0a1b2c","serial":"MEQ0000001","source":"device","level":"info","state":{"rf_address":"0a1b2c","type":"shutter_contact","name":"Fenster Kind 1","room_id":5,"serial":"MEQ0000001","reported":true,"state":{"mode":"vacation","window_open":true,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-25T08:55:40.841475955+01:00","window":{"open_since":"2026-12-25T08:55:40.841475955+01:00","warn_at":"2026-12-25T09:00:40.841475955+01:00","alert_at":"2026-12-25T09:05:40.841475955+01:00"},"battery":"ok"},"time":"2026-12-25T08:55:40.860876355+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(20,'01a2ac32-cfbf-7949-a7fa-0a52e60f7632',1,'2026-12-25T07:55:40.861Z','state','device',0,'0a010e','MEQ0000107',NULL,'{"kind":"state","device":"0a010e","serial":"MEQ0000107","source":"device","level":"info","state":{"rf_address":"0a010e","type":"eco_switch","name":"Eco-Taster Kind 2","room_id":4,"serial":"MEQ0000107","reported":true,"state":{"mode":"auto","battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-25T08:55:40.841475955+01:00","battery":"ok"},"time":"2026-12-25T08:55:40.861191755+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(21,'01a2ac32-cfbf-7999-82e9-8ae64f73361c',1,'2026-12-25T07:55:40.862Z','connected','cube',0,'','',NULL,'{"kind":"connected","source":"cube","level":"info","summary":{"cause":"start","devices":8,"duty_cycle_pct":0,"firmware":"1.1.3","free_memory_slots":50,"rooms":6},"time":"2026-12-25T08:55:40.862571255+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(22,'01a2ac32-cfc5-7598-a65c-ab6830038f14',1,'2026-12-25T07:55:40.865Z','cube_clock','cube',4,'','',NULL,'{"kind":"cube_clock","source":"cube","level":"warn","summary":{"cube_time":"2026-11-03 19:51","offset_s":-4449851,"server_time":"2026-12-25 07:55:40","since":"2026-12-25T07:55:40Z","state":"off"},"time":"2026-12-25T08:55:40.865315055+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(23,'01a2ac32-d363-70cf-9868-03fd9e34d504',NULL,'2026-12-25T07:55:41.794Z','change','config',0,'','',NULL,'{"kind":"change","level":"info","source":"config","summary":{"action":"user.add","set":{"password":true,"role":"viewer"},"subject":{"display_name":"","id":2,"name":"anna","role":"viewer","uuid":"01a2ac32-d361-71d1-a059-39d1a43fe035"},"target":"user:anna","via":"cli"},"time":"2026-12-25T08:55:41.794757447+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(24,'01a2ac32-d39f-7b44-b6d7-cec801ddbd68',NULL,'2026-12-25T07:55:41.855Z','change','config',0,'','',NULL,'{"kind":"change","level":"info","source":"config","summary":{"action":"token.add","set":{"label":"fixture","user":"anna"},"target":"token:2","via":"cli"},"time":"2026-12-25T08:55:41.855394446+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(25,'01a2ac32-d42c-742e-a7e1-a4285ea12576',NULL,'2026-12-25T07:55:40.987Z','change','config',0,'','',1,'{"kind":"change","source":"config","level":"info","summary":{"action":"settings.update","changes":{"stale_after":{"from":null,"to":"36h"}},"set":{"stale_after":"36h"}},"time":"2026-12-25T08:55:40.987295054+01:00","command":1}',1,'read',1);
INSERT INTO log VALUES(26,'01a2ac32-d42c-7628-b348-07f9d7b92b03',1,'2026-12-25T07:55:41.032Z','command','queue',-4,'','',NULL,'{"kind":"command","source":"queue","level":"debug","summary":{"key":"setpoint:room:1","lines":1,"radio":1,"state":"queued","step":3},"time":"2026-12-25T08:55:41.032294853+01:00","command":2}',2,'read',NULL);
INSERT INTO log VALUES(27,'01a2ac32-d42c-76bc-85f6-d662ea67ae0f',1,'2026-12-25T07:55:41.032Z','command','queue',-4,'','',NULL,'{"kind":"command","source":"queue","level":"debug","summary":{"key":"setpoint:room:1","state":"sent","step":3},"time":"2026-12-25T08:55:41.032783153+01:00","command":2}',2,'read',NULL);
INSERT INTO log VALUES(28,'01a2ac32-d42c-772a-a265-3ab9ddcba478',1,'2026-12-25T07:55:41.034Z','command','queue',0,'','',NULL,'{"kind":"command","source":"queue","level":"info","summary":{"duty_pct":0,"free_slots":49,"key":"setpoint:room:1","state":"acknowledged","step":3},"time":"2026-12-25T08:55:41.034455453+01:00","command":2}',2,'read',NULL);
INSERT INTO log VALUES(29,'01a2ac32-d42c-7790-bdd4-a29f4958b524',1,'2026-12-25T07:55:41.027Z','change','config',0,'','',1,'{"kind":"change","source":"config","level":"info","summary":{"action":"setpoint","set":{"mode":"manual","temp":21.5},"target":"room:1"},"time":"2026-12-25T08:55:41.027821453+01:00","command":2}',2,'read',1);
INSERT INTO log VALUES(30,'01a2ac32-d42c-794e-8fc9-dddd032633b2',1,'2026-12-25T07:55:41.070Z','command','queue',-4,'','',NULL,'{"kind":"command","source":"queue","level":"debug","summary":{"key":"setpoint:room:5","lines":1,"radio":1,"state":"queued","step":5},"time":"2026-12-25T08:55:41.070168753+01:00","command":4}',4,'read',NULL);
INSERT INTO log VALUES(31,'01a2ac32-d42c-79af-80db-838dde04b7a2',1,'2026-12-25T07:55:41.235Z','command','queue',-4,'','',NULL,'{"kind":"command","source":"queue","level":"debug","summary":{"key":"setpoint:room:5","state":"sent","step":5},"time":"2026-12-25T08:55:41.235921152+01:00","command":4}',4,'read',NULL);
INSERT INTO log VALUES(32,'01a2ac32-d42c-7a0a-b230-0591e0b77d7f',1,'2026-12-25T07:55:41.236Z','command','queue',0,'','',NULL,'{"kind":"command","source":"queue","level":"info","summary":{"duty_pct":0,"free_slots":49,"key":"setpoint:room:5","state":"acknowledged","step":5},"time":"2026-12-25T08:55:41.236270852+01:00","command":4}',4,'read',NULL);
INSERT INTO log VALUES(33,'01a2ac32-d42c-7a5c-8526-51cd2fb9ecd9',1,'2026-12-25T07:55:41.066Z','change','config',0,'','',1,'{"kind":"change","source":"config","level":"info","summary":{"action":"setpoint","set":{"mode":"manual","temp":20},"target":"room:5"},"time":"2026-12-25T08:55:41.066446153+01:00","command":4}',4,'read',1);
INSERT INTO log VALUES(34,'01a2ac32-d42c-7abd-a503-0feb4f9ab1c1',1,'2026-12-25T07:55:41.262Z','command','queue',-4,'','',NULL,'{"kind":"command","source":"queue","level":"debug","summary":{"key":"metadata","lines":1,"radio":0,"state":"queued","step":7},"time":"2026-12-25T08:55:41.262827551+01:00","command":6}',6,'read',NULL);
INSERT INTO log VALUES(35,'01a2ac32-d42c-7b1f-a204-0eedc5f578ca',1,'2026-12-25T07:55:41.437Z','command','queue',-4,'','',NULL,'{"kind":"command","source":"queue","level":"debug","summary":{"key":"metadata","state":"sent","step":7},"time":"2026-12-25T08:55:41.43713415+01:00","command":6}',6,'read',NULL);
INSERT INTO log VALUES(36,'01a2ac32-d42c-7b68-b3fc-371dce12636a',1,'2026-12-25T07:55:41.437Z','metadata','cube',0,'','',NULL,'{"kind":"metadata","source":"cube","level":"info","list_changes":[{"what":"room_renamed","room":5,"name":"Fixture room","from":"Kind 1"}],"time":"2026-12-25T08:55:41.43770595+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(37,'01a2ac32-d42c-7ba7-bad8-bfe1ac511273',1,'2026-12-25T07:55:41.438Z','command','queue',0,'','',NULL,'{"kind":"command","source":"queue","level":"info","summary":{"duty_pct":0,"free_slots":49,"key":"metadata","state":"acknowledged","step":7},"time":"2026-12-25T08:55:41.43819135+01:00","command":6}',6,'read',NULL);
INSERT INTO log VALUES(38,'01a2ac32-d42c-7c05-8f72-ecd9c4074133',1,'2026-12-25T07:55:41.258Z','change','config',0,'','',1,'{"kind":"change","source":"config","level":"info","summary":{"action":"room.rename","set":{"name":"Fixture room"},"target":"room:5"},"time":"2026-12-25T08:55:41.258810951+01:00","command":6}',6,'read',1);
INSERT INTO log VALUES(39,'01a2ac32-d42c-7c62-8840-f75425361655',1,'2026-12-25T07:55:41.466Z','command','queue',-4,'','',NULL,'{"kind":"command","source":"queue","level":"debug","summary":{"key":"","lines":1,"radio":0,"state":"queued","step":9},"time":"2026-12-25T08:55:41.46613715+01:00","command":8}',8,'read',NULL);
INSERT INTO log VALUES(40,'01a2ac32-d42c-7cb8-aaeb-d88673262e7b',1,'2026-12-25T07:55:41.638Z','command','queue',-4,'','',NULL,'{"kind":"command","source":"queue","level":"debug","summary":{"key":"","state":"sent","step":9},"time":"2026-12-25T08:55:41.638535548+01:00","command":8}',8,'read',NULL);
INSERT INTO log VALUES(41,'01a2ac32-d42c-7d13-b85f-d3eded5e97b9',1,'2026-12-25T07:55:41.638Z','command','queue',0,'','',NULL,'{"kind":"command","source":"queue","level":"info","summary":{"duty_pct":0,"free_slots":49,"key":"","state":"acknowledged","step":9},"time":"2026-12-25T08:55:41.638887748+01:00","command":8}',8,'read',NULL);
INSERT INTO log VALUES(42,'01a2ac32-d42c-7d7e-9770-4c7e23b0b65b',1,'2026-12-25T07:55:41.645Z','backup','system',0,'','',1,'{"kind":"backup","source":"system","level":"info","summary":{"bytes":26168,"id":1,"reason":"manual"},"time":"2026-12-25T08:55:41.645505948+01:00"}',NULL,'read',1);
INSERT INTO log VALUES(43,'01a2ac32-dba7-7e2e-84a9-95cc1bcc9f0b',NULL,'2026-12-25T07:55:43.910Z','server_stopping','system',0,'','',NULL,'{"kind":"server_stopping","source":"system","level":"info","summary":{"why":"stop"},"time":"2026-12-25T08:55:43.910265928+01:00"}',NULL,'read',NULL);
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
INSERT INTO rooms VALUES(1,'01a2ac32-cfad-714d-9669-12731234e3c4',1,1,'median','','2026-12-25T07:55:40.845Z','2026-12-25T07:55:40.845Z',NULL,1,NULL,'01a2ac32-cd66-78ad-9881-b28c2ae54c8a');
INSERT INTO rooms VALUES(2,'01a2ac32-cfad-7530-b073-7a1f219c64c0',1,3,'median','','2026-12-25T07:55:40.845Z','2026-12-25T07:55:40.845Z',NULL,1,NULL,'01a2ac32-cd66-78ad-9881-b28c2ae54c8a');
INSERT INTO rooms VALUES(3,'01a2ac32-cfae-7a2f-a3fe-d974163ee4f7',1,2,'median','','2026-12-25T07:55:40.845Z','2026-12-25T07:55:40.845Z',NULL,1,NULL,'01a2ac32-cd66-78ad-9881-b28c2ae54c8a');
INSERT INTO rooms VALUES(4,'01a2ac32-cfae-7b66-8d75-5d00ffeb1f57',1,5,'median','','2026-12-25T07:55:40.845Z','2026-12-25T07:55:40.845Z',NULL,1,NULL,'01a2ac32-cd66-78ad-9881-b28c2ae54c8a');
INSERT INTO rooms VALUES(5,'01a2ac32-cfae-7c22-bb36-b57b1eb1455a',1,4,'median','','2026-12-25T07:55:40.845Z','2026-12-25T07:55:40.845Z',NULL,1,NULL,'01a2ac32-cd66-78ad-9881-b28c2ae54c8a');
INSERT INTO rooms VALUES(6,'01a2ac32-cfaf-7429-aa08-a038e5fafc1f',1,6,'median','','2026-12-25T07:55:40.845Z','2026-12-25T07:55:40.845Z',NULL,1,NULL,'01a2ac32-cd66-78ad-9881-b28c2ae54c8a');
CREATE TABLE backup_data (
    id   INTEGER PRIMARY KEY REFERENCES backups (id) ON DELETE CASCADE,  -- the backup's
    data BLOB    NOT NULL                                                -- the backup file, gzip
);
INSERT INTO backup_data VALUES(1,X'1f8b08000000000000ffec5ddd92a24816beafa720b8da8db5ad04b44a8d988b44c1b614bb51a17e26260c04045a201d7e446ba3df6ceee6c53690524194eeb67431a6f0a69a3ce93987ef4b8e7c9909fddf1b0cc317aae31ac8c61b18510a8f3d69a6da63c9c31b184e02f2ee13417e22ab23506b54ab8d0af11f403400c0a3ae089961374b725dc342d802944950069f2473ae4b6502fb97868832795726c812661ab6bfbc952ce5aef2efe8dbb23f51f10616268161b8ab3a86b4f6d66578000020dea26018ee4cc792a238aaeb8676200102dc6f6c53c3b102c9093de144992853f80d867d5f07b0bd39dec07e8ffad9debcac234bb524cf90cb32b2360ed2861b0cfb639be15846f6d4d07689ce91e349e658b5a589a92a78039b4aa6ab961246df599f89ee79f3c6edad252dcbea9f9fa8b2a2366ae0767dde9bfebeab8f27bee7217bec87d98203060505213d77d5379bf73a0e0cdb539d6d52e16948d61a8336377a738e61b8856c4f0f9905dba64055678ab4da85c2305c477ee88bda36a0e9d455bdb1abcac85642d0c1daf27d9780eb5bd6e104e8e18104a89f894f1e8f4fdd81b714b6ec3a0859ee96df6d1a86b219c989ac1e916ebf1aeb9cb7b603c34ac2e3279a744aa69cd27fffe5a04c7ff50c7f54ca5ff7efbf645dcd7458cb7058493b346c0523331d4e321c56530e5963e9f98e8a85e067ba9533dcdea5dc0e65dd94a63fc18f826f474174892aeac290d503e3e020765bd7de6abe0eec488a2179c8197bbaea58c8f5246fd7695792b84d49a2f054ee833717d868eb02236227819035dee33b56b3881d18b11476975558859035458e37f6542bac10e4761c6218aeca68d34e5463ed96b41cbbaa3747861d7a23a9b8cdb0e3b64a39fec5d0d938bafce2976878e11ab68282319aabf62664f588d9326cdf5b9392486a8290ebc58c69db423217ea782e87b16bf1e08a2a4ba63c8e0a07ee4a9eef84ff4ef7782b2504b90746dc3301e2ae23cb5bc5893a244e5b5567e3b9833447b212bc44d52dcae8f7582b96e8b305358c7b5fdab7f8b667ac4718b86b50004f98bf977eca2b496478bd6f50d593bc66e54ad4c23b8073e74ad41be0fcb9929574aeb1a33fe2dfc43d5f750b42cf95eb15101aa88a5d507abe5caf80524ff79d82d1b3e57a058c4e1da3e0f35cb95e019fdbbbb3b3307a7f099440bd60f45718f5cf779f5bf0990b9f37fbaddf7732d7933c3529392da4a8d1c49eed4b665c66c5452548284749f67cc9dcaad17ab996125991ba2213ba4ff23cd5598d4d1424a7d2d656d5719073a0dd34ecd93861bc899fddfeacc3c1899977cf0590197301fb3343db4900b29804f8e093006466c1a99c5870404669201bc4695eb372bdacb0fe88209d20563f224cbf2e003f224abf2aaa32e282bb536f8376bf6b07bcd64fbeb9ca469ecc19f95f973f05f667c3fe17854a81fc3b90bfd96ffd294921f91e3a2a288eca09922c578ec8090a5c819c90de2f27880c397170f57aab2988fc340595d48085aab84e55716275c89ac6204183b8c03446fe774e67d62a05f4392aa002fcfc7455817d2e6aad403ec7c5aa8b2c3f12c4c9285de302d03f08a39bfdd6f72a20a27e540111b5f2fd110554b906053479bf02aa6428a0d44ed6adfaa9e4a77e8a1595abd03ed9d5e632cbcda7ce0d652d375f64699ca42e916b9edb2a0b42f326f4ecdb2a0b4af3a6f4dcdb2a0b46f366f4bcdb2a0b3ef3e6f3dc4af5122891f9a37456a5fa8fc1e866bff5fddbff887ac6f6bfbdbd8189f5ba6bd8fe27bf5fad567fa4560f3e04582dd4ea0757ab641cea37dbeed7ebf45d07d9bf89979813264fde749ddf5a5d017eaeab7505fc79aed715e8e7b76257607fa56b7627eb45a296e1f5228f0e85daa17814ece3207fb3df7a06d556cb7e688b3ca2da2ad7a0da94f7abb6bb0cd576e42d345bed767726ed46242888abb7bb721e7b2d133aa99070dbcfb14b3aeb97fcf4d91d2aa34e1097a8942471ea4e8c0c002e2adf0ae073936e05f479c9b602f97c245b817b5e72ad403e1fb156e0feff966a590fc31147651a4994a923328dbc86ada06a5aa68522c70d0c4fd633d5d97d5a9d3132fa34925c4f7dcf1ed05fa02017d08809796045d2d5fd3097b18c6c4f92b3742d38f4f420abda3bd84e5a8ccc806d21c99267201b3f2c1df106e639be7a715cb7ef81350d3bf61658fc7363f716e952f4c2e8122008aa04de3e25a2224f4900e41200258a2c11129800aa445014550251b7cd3b9ab946e88328895aa70df9f9d384d47dd532bdc9a3b86a6a4c17062fbde07ef94d6a0b5dc86b4d5ae8b5169f1f164d8d79a0f9655b7ad281f2f460763e3f2c2624e8423e60e899379f58bcc669886e06cf9c40f6d1a4cd5a31bffd2664ba9037fb039109b8160cb8115cb5cc07fda56dea4abbbeea30511c18e6c0ebf17eafac18ebc70ed0cbd38337a1fae0f989d7389ea39b1ad31b09e260ddbfc5047d581f3e3f0ee6cf4f83856cd03de9b13aebb43a0ce411dd6208561885fde0926b095f058b9d498f2c98501d6d489afe4b132e693ecc8188e7402673e87f93da4bfdc59ecf278f84296bcf610edd780edca01fcf218133e4f96e7bb5dcf96fc1656bf6624eec3e78798ae71172508de7413182f86db22284e7a744df150d99df361c371b6f83e49e47341dc0119cd67b312701842ea419b8fb7cbd3dfe09927df969465f5207ca6778d75bd5bde727cd7f79623c6e559dbd8c50856bd6bf298f0f266cc1c5a45d5f489418c03c3f8cd21721844d0db6a2e38751780c03d884107e61e06ffb802a25a021bac5336da64b27464777c5d49bbcfc0c5f21771b4061d61ad5867c47ecd082c60ea1d861046d30a4d9ed5f7ac8f7bf2e1fa0fe66a7f7ec8ca0b10f10dc32b3e6c6ceeed907c32b8a9306abb606ab0999d61e58af3dbae23779b91b814533223b781df475a12aa4938bfe0e04f1739f21d99179d82e6803a62a3c82d1b3f8453c6c1fd2ccc81c4c7e10e78bc87a978f9306ab1e81c533cd3db05649b06030646857e08365a7c568dc102e53ce5b74876f2f07ad8dbdc5a492e0bed083e6b79d9d4b331e5458a6bbb31f8ad3d2041eedec27c6f9e1f9a4c19a4460050cb30716d81f594356e81c653262bc23f27a863d645c1726cc88130783a38c0fd9813be096229b15a7bd645e5941b8689c3458520496c6d07b602d7b74a51e076b640edb3f00eb8bd879c9048beb2f851a10ba598c53ece875101f39e991258b5ffb6c7ce45c244e1a2c392af09061f7c02252358bd1359137b3c012866d5a6c1ead3582c6b9340358e16bc649ac0266c48b7c2d03ac1e1cf469b1f59a01d639e2ec8115dee397181e4d7a904f82d582cb3d54d5b023ddd284fdeb75f3ff0fe0bd4633087f5867c336cdff09fb020c8f9b70366c0f6673c83d47c76b7b05c12f303a0e66c3f690b32107a2636d366c37350bf6dcf5712bfcfe1098908390d6c25467c3b6f6dc857ce581d1b5df4201fcc7cdf7ff050000ffffbe1a384538660000');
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
, provider_2fa INTEGER NOT NULL DEFAULT 0, factor_begun INTEGER NOT NULL DEFAULT 0, password_changed_at TEXT);
INSERT INTO users VALUES(1,'01a2ac32-cf8a-7d3e-81b4-acf198633f73','owner','','',NULL,'',1,1,NULL,0,NULL,NULL,'2026-12-25T07:55:40.810Z','2026-12-25T07:55:40.810Z',NULL,NULL,1,NULL,'01a2ac32-cd66-78ad-9881-b28c2ae54c8a',0,0,NULL);
INSERT INTO users VALUES(2,'01a2ac32-d361-71d1-a059-39d1a43fe035','anna','','',X'5e61f671a077f429173e999d1e9df846a82d4396d4f326566fbeb48aca63d95385c760b27983d8956ac789bef395f1b86556a33ae6ec74a5ea8b8d453bd6cdadcec8daed46ad84179448f9122e6d269293d87a0b6dbac0ad8c9cf35f8bde7d32023e305aaab4a280c1647c8ca3edd16079196d0dbc04bd309c449415b71c418b4c8a91b8250a4c0f3e8267996b2558451ac1c06bb1ed8cee50fcbdec216a7797215e514e587cbd7949263654b42c6fc6cc5efe7a15ce066353243147e0d6c616','m=19456,t=2,p=1',2,5,NULL,0,NULL,NULL,'2026-12-25T07:55:41.793Z','2026-12-25T07:55:41.793Z',NULL,NULL,1,NULL,'01a2ac32-cd66-78ad-9881-b28c2ae54c8a',0,0,'2026-12-25T07:55:41.793Z');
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
INSERT INTO roles VALUES(1,'01a2ac32-ce67-7af8-ac11-bafd79e70b09','owner','',1,0,'2026-12-25T07:55:40.262Z','2026-12-25T07:55:40.262Z',NULL,NULL,1,NULL,'01a2ac32-cd66-78ad-9881-b28c2ae54c8a');
INSERT INTO roles VALUES(2,'01a2ac32-ce67-7c85-93ed-7114748d61ac','manager','',1,0,'2026-12-25T07:55:40.262Z','2026-12-25T07:55:40.262Z',NULL,NULL,1,NULL,'01a2ac32-cd66-78ad-9881-b28c2ae54c8a');
INSERT INTO roles VALUES(3,'01a2ac32-ce67-7d17-9c76-bc1f15f841af','operator','',1,0,'2026-12-25T07:55:40.262Z','2026-12-25T07:55:40.262Z',NULL,NULL,1,NULL,'01a2ac32-cd66-78ad-9881-b28c2ae54c8a');
INSERT INTO roles VALUES(4,'01a2ac32-ce67-7d88-9232-46325895b99a','guest','',1,0,'2026-12-25T07:55:40.262Z','2026-12-25T07:55:40.262Z',NULL,NULL,1,NULL,'01a2ac32-cd66-78ad-9881-b28c2ae54c8a');
INSERT INTO roles VALUES(5,'01a2ac32-ce67-7df8-8bd2-3896f9edf90b','viewer','',1,0,'2026-12-25T07:55:40.262Z','2026-12-25T07:55:40.262Z',NULL,NULL,1,NULL,'01a2ac32-cd66-78ad-9881-b28c2ae54c8a');
INSERT INTO roles VALUES(6,'01a2ac32-ce67-7ee9-b4b4-c4f4654e0c39','integration','',1,0,'2026-12-25T07:55:40.262Z','2026-12-25T07:55:40.339Z',NULL,NULL,2,NULL,'01a2ac32-cd66-78ad-9881-b28c2ae54c8a');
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
INSERT INTO cubes VALUES(1,'01a2ac32-cf84-7a7a-b64c-70ca919fc0a7','KEQ0000100',1,'Fake Cube','127.0.0.1:37069',0,'','',0,'[]','env','','','','',NULL,NULL,'2026-12-25T07:55:40.804Z','2026-12-25T07:55:40.804Z',NULL,1,NULL,'01a2ac32-cd66-78ad-9881-b28c2ae54c8a');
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
CREATE TABLE user_factors (
    id           INTEGER PRIMARY KEY,
    uuid         TEXT    NOT NULL UNIQUE,
    user_id      INTEGER NOT NULL UNIQUE REFERENCES users (id) ON DELETE CASCADE,
    kind         TEXT    NOT NULL CHECK (kind IN ('totp')),
    secret       TEXT    NOT NULL,            -- sealed, the row's uuid its additional data
    recovery_key TEXT    NOT NULL,            -- sealed, as secret
    last_step    INTEGER NOT NULL DEFAULT 0,  -- the newest time step taken
    failures     INTEGER NOT NULL DEFAULT 0,  -- wrong codes in a row
    created_at   TEXT    NOT NULL,
    version      INTEGER NOT NULL DEFAULT 1,
    origin       TEXT    NOT NULL DEFAULT ''
);
CREATE TABLE recovery_codes (
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    mac     TEXT    NOT NULL,                 -- HMAC-SHA-256 of the code under the factor's recovery_key, hex
    used_at TEXT,                             -- NULL until the code is taken
    PRIMARY KEY (user_id, mac)
);
CREATE TABLE capabilities_second_factor (
    capability TEXT    NOT NULL,
    set_at     TEXT    NOT NULL,
    set_by     INTEGER REFERENCES users (id),
    PRIMARY KEY (capability)
);
CREATE TABLE setup_codes (
    user_id           INTEGER PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    uuid              TEXT    NOT NULL UNIQUE,
    key               TEXT    NOT NULL,            -- sealed, the row's uuid its additional data
    mac               TEXT    NOT NULL,            -- HMAC-SHA-256 of the code under key, hex
    expires_at        TEXT    NOT NULL,
    failures          INTEGER NOT NULL DEFAULT 0,  -- wrong codes in a row
    at_sign_in        INTEGER NOT NULL DEFAULT 0,  -- 1: the password signs in only with it
    replaces_password INTEGER NOT NULL DEFAULT 0,  -- 1: it stands in place of the password
    created_at        TEXT    NOT NULL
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
CREATE UNIQUE INDEX tokens_handover_hash ON tokens (handover_hash) WHERE handover_hash IS NOT NULL;
COMMIT;
