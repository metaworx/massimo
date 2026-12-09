-- The store that massimo v0.17.0-alpha.1 (e1897af9) wrote against the fake Cube,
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
INSERT INTO schema_version VALUES(1,1,'2026-12-09T00:55:07.469Z','massimo v0.17.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(2,1,'2026-12-09T00:55:07.476Z','massimo v0.17.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(3,1,'2026-12-09T00:55:07.476Z','massimo v0.17.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(4,1,'2026-12-09T00:55:07.477Z','massimo v0.17.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(5,1,'2026-12-09T00:55:07.480Z','massimo v0.17.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(6,1,'2026-12-09T00:55:07.481Z','massimo v0.17.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(7,1,'2026-12-09T00:55:07.483Z','massimo v0.17.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(8,1,'2026-12-09T00:55:07.483Z','massimo v0.17.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(9,1,'2026-12-09T00:55:07.486Z','massimo v0.17.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(10,1,'2026-12-09T00:55:07.487Z','massimo v0.17.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(11,1,'2026-12-09T00:55:07.488Z','massimo v0.17.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(12,1,'2026-12-09T00:55:07.488Z','massimo v0.17.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(13,1,'2026-12-09T00:55:07.491Z','massimo v0.17.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(14,1,'2026-12-09T00:55:07.495Z','massimo v0.17.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(15,1,'2026-12-09T00:55:07.496Z','massimo v0.17.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(16,1,'2026-12-09T00:55:07.496Z','massimo v0.17.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(17,1,'2026-12-09T00:55:07.497Z','massimo v0.17.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(18,1,'2026-12-09T00:55:07.497Z','massimo v0.17.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(19,1,'2026-12-09T00:55:07.500Z','massimo v0.17.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(20,1,'2026-12-09T00:55:07.502Z','massimo v0.17.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(21,1,'2026-12-09T00:55:07.507Z','massimo v0.17.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(22,1,'2026-12-09T00:55:07.508Z','massimo v0.17.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(23,1,'2026-12-09T00:55:07.509Z','massimo v0.17.0-alpha.1 (go1.26.8, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(24,24,'2026-12-09T00:55:07.590Z','massimo v0.17.0-alpha.1 (go1.26.8, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0024_raise.sql (AP StoreRaise v1.2, Block 3, D1-D;\n-- docs/store.md section 5, "Migrations"): massimo store downgrade runs\n-- it, with foreign keys off and checked before the commit, to take a file\n-- back to schema 23, which a binary built for any earlier version opens\n-- again. Every table has the text of schema 23 again, as\n-- migrations/store.sql held it, and every row a binary for 23 wrote comes\n-- back as it was; what the raised schema added is lost, and so is what\n-- schema 23 cannot hold. A table is made again by copying it to a TEMP\n-- table, dropping it and creating it under its own name and text, so that\n-- sqlite_master is that of schema 23 to the byte.\n--\n-- The losses, which downgrade_test.go (TestRaiseDownLosses) and\n-- docs/store.md ("Migrations") name by their numbers:\n--\n-- L1. log.real_user_id and audit.real_user_id go: who made a row where\n--     an integration acted for a linked user. An audit row keeps the\n--     integration and its user in detail (via, for).\n-- L2. user_identities: a removed identity (deleted_at) is deleted;\n--     updated_at, version and origin go.\n-- L3. An integration''s users are named <key>, <key>.system and\n--     <key>.<the subject''s first 8 characters> again, the whole subject\n--     where another of its users has those 8.\n-- L4. integrations.key is made from the name again, as the approval made\n--     it: where the name changed after the approval, or a -2 told it from\n--     another integration''s, it may differ; where a user that is no\n--     integration''s has that name, -<id> is added.\n-- L5. A removed user is named <name>-del-YYYYMMDD-HHNN of its removal\n--     again, -<id> added where another user removed in that minute, or\n--     one not removed, had that name first.\n-- L6. roles.uuid goes. Of several rows of one key (a role added again\n--     after its removal), the one not removed stays, else the newest\n--     removed; the others go with their capabilities.\n-- L7. cubes.proxy_virtual goes back into cube_options: a row for each\n--     Cube row with the option on, its updated_at and updated_by the\n--     Cube''s; a row with the option off is not made again.\n--\n-- Not lost (D15-C): of several rows of one serial (a Cube added again\n-- after its removal), the one not removed keeps the serial, else the\n-- newest removed; each other, removed, is named <serial>~<its id> in\n-- cubes.serial alone, so that schema 23''s UNIQUE (serial) holds, and\n-- keeps its log, backups, rooms, commands and audit rows. log.serial and\n-- the serials in JSON (log.data, audit.detail) are history and stay as\n-- written. A binary for 23 reads the Cubes not removed alone, and 0024\n-- takes the ~<id> off again.\n-- L8. tokens.revoked_at is deleted_at again, and the old deleted_at,\n--     which no release wrote, is NULL; commands.deleted_at, never\n--     written either, is NULL.\n--\n-- Without loss: the view events and its triggers, the backups'' files\n-- (x'''' for a tombstone), auth_providers.auto_domains comma-separated,\n-- the indexes of schema 23, and the sequences of backups and commands.\n-- What the up part did to the rows of schema 23 stays: the sources its\n-- fill gave rows of a binary before 0009, and the '''' it made of a\n-- last_level outside '''', view, control and admin.\n\n-- What the tables made again need, kept while they are dropped: the\n-- integrations'' keys, the names of the users, the role rows that go, the\n-- Cube rows renamed, and the sequences.\nCREATE TEMP TABLE down_keys (integration_id INTEGER PRIMARY KEY, key TEXT NOT NULL);\nWITH RECURSIVE\n    walk(id, rest, out) AS (\n        SELECT g.id, lower(g.name), '''' FROM integrations g\n        WHERE EXISTS (SELECT 1 FROM users u WHERE u.integration_id = g.id AND u.name = g.uuid || '':'')\n        UNION ALL\n        SELECT id, substr(rest, 2),\n               CASE WHEN substr(rest, 1, 1) BETWEEN ''a'' AND ''z'' OR substr(rest, 1, 1) BETWEEN ''0'' AND ''9'' THEN out || substr(rest, 1, 1)\n                    WHEN out <> '''' AND substr(out, -1) <> ''-'' THEN out || ''-''\n                    ELSE out END\n        FROM walk WHERE rest <> ''''),\n    base(id, key) AS (\n        SELECT id, CASE WHEN length(trim(out, ''-'')) > 40 THEN trim(substr(trim(out, ''-''), 1, 40), ''-'') ELSE trim(out, ''-'') END\n        FROM walk WHERE rest = ''''),\n    ranked(id, key, n) AS (\n        SELECT id, key, row_number() OVER (PARTITION BY key ORDER BY id)\n        FROM (SELECT id, CASE key WHEN '''' THEN ''integration'' ELSE key END AS key FROM base))\nINSERT INTO temp.down_keys (integration_id, key)\nSELECT id, CASE WHEN n = 1 THEN key ELSE key || ''-'' || n END FROM ranked;\nUPDATE temp.down_keys SET key = key || ''-'' || integration_id\nWHERE integration_id > (SELECT min(k.integration_id) FROM temp.down_keys k WHERE k.key = down_keys.key)\n   OR EXISTS (SELECT 1 FROM users u WHERE u.integration_id IS NULL AND u.name IN (down_keys.key, down_keys.key || ''.system''));\nINSERT INTO temp.down_keys (integration_id, key)\nSELECT id, ''request-'' || uuid FROM integrations WHERE id NOT IN (SELECT integration_id FROM temp.down_keys);\n\nCREATE TEMP TABLE down_users (user_id INTEGER PRIMARY KEY, integration_id INTEGER NOT NULL, kind TEXT NOT NULL, name TEXT NOT NULL);\nINSERT OR IGNORE INTO temp.down_users (user_id, integration_id, kind, name)\nSELECT u.id, g.id, ''own'', k.key FROM users u JOIN integrations g ON g.id = u.integration_id JOIN temp.down_keys k ON k.integration_id = g.id\nWHERE u.name = g.uuid || '':'';\nINSERT OR IGNORE INTO temp.down_users (user_id, integration_id, kind, name)\nSELECT u.id, g.id, ''system'', k.key || ''.system'' FROM users u JOIN integrations g ON g.id = u.integration_id JOIN temp.down_keys k ON k.integration_id = g.id\nWHERE u.name = g.uuid || '':system'';\nWITH ranked(user_id, integration_id, key, subject, n) AS (\n    SELECT i.real_user_id, i.integration_id, k.key, lower(i.subject),\n           row_number() OVER (PARTITION BY i.integration_id, substr(lower(i.subject), 1, 8) ORDER BY i.id)\n    FROM user_identities i JOIN temp.down_keys k ON k.integration_id = i.integration_id\n    WHERE i.real_user_id IS NOT NULL AND i.subject IS NOT NULL AND i.subject <> ''system'')\nINSERT OR IGNORE INTO temp.down_users (user_id, integration_id, kind, name)\nSELECT user_id, integration_id, ''user'', key || ''.'' || CASE WHEN n = 1 THEN substr(subject, 1, 8) ELSE subject END FROM ranked;\n\nCREATE TEMP TABLE down_names (user_id INTEGER PRIMARY KEY, name TEXT NOT NULL);\nINSERT INTO temp.down_names (user_id, name)\nSELECT u.id, coalesce(n.name, u.name) || CASE WHEN u.deleted_at IS NULL THEN '''' ELSE ''-del-'' || strftime(''%Y%m%d-%H%M'', u.deleted_at) END\nFROM users u LEFT JOIN temp.down_users n ON n.user_id = u.id;\nUPDATE temp.down_names SET name = name || ''-'' || user_id\nWHERE user_id IN (SELECT user_id FROM (\n    SELECT d.user_id, row_number() OVER (PARTITION BY d.name ORDER BY u.deleted_at IS NOT NULL, u.deleted_at, u.id) AS n\n    FROM temp.down_names d JOIN users u ON u.id = d.user_id) WHERE n > 1);\n\nCREATE TEMP TABLE down_roles (id INTEGER PRIMARY KEY, keep INTEGER NOT NULL);\nINSERT INTO temp.down_roles (id, keep)\nSELECT r.id, (SELECT k.id FROM roles k WHERE k.key = r.key ORDER BY k.deleted_at IS NOT NULL, k.deleted_at DESC, k.id DESC LIMIT 1) FROM roles r;\nDELETE FROM temp.down_roles WHERE id = keep;\n\nCREATE TEMP TABLE down_cubes (id INTEGER PRIMARY KEY);\nINSERT INTO temp.down_cubes (id)\nSELECT c.id FROM cubes c\nWHERE c.id <> (SELECT k.id FROM cubes k WHERE k.serial = c.serial ORDER BY k.deleted_at IS NOT NULL, k.deleted_at DESC, k.id DESC LIMIT 1);\n\nCREATE TEMP TABLE down_sequence AS SELECT name, seq FROM sqlite_sequence WHERE name IN (''backups'', ''commands'');\n\n-- D15-C: the other rows of a serial named <serial>~<id>, cubes.serial alone.\nUPDATE cubes SET serial = serial || ''~'' || id WHERE id IN (SELECT id FROM temp.down_cubes);\n\n-- L6: what the role rows that go leave.\nUPDATE users SET role_id = (SELECT keep FROM temp.down_roles WHERE id = users.role_id) WHERE role_id IN (SELECT id FROM temp.down_roles);\nUPDATE auth_providers SET auto_role_id = (SELECT keep FROM temp.down_roles WHERE id = auth_providers.auto_role_id)\nWHERE auto_role_id IN (SELECT id FROM temp.down_roles);\nDELETE FROM role_capabilities WHERE role_id IN (SELECT id FROM temp.down_roles);\n\n-- 12. auth_providers and commands (L8).\nCREATE TEMP TABLE down_rows AS SELECT * FROM auth_providers;\nDROP TABLE auth_providers;\nCREATE TABLE auth_providers (\n    id            INTEGER PRIMARY KEY,\n    uuid          TEXT    NOT NULL UNIQUE,\n    key           TEXT    NOT NULL,                -- in the routes, as a role''s key\n    name          TEXT    NOT NULL DEFAULT '''',     -- on the sign-in button; '''' shows the key\n    issuer        TEXT    NOT NULL,                -- https://…, its discovery under /.well-known/openid-configuration\n    client_id     TEXT    NOT NULL,\n    client_secret TEXT    NOT NULL DEFAULT '''',\n    scopes        TEXT    NOT NULL DEFAULT ''openid email profile'',\n    auto_create   INTEGER NOT NULL DEFAULT 0,      -- 1: a sign-in without an identity creates the user\n    auto_role_id  INTEGER REFERENCES roles (id),   -- the role of a user created so; NULL: viewer\n    auto_domains  TEXT    NOT NULL DEFAULT '''',     -- the e-mail domains it creates users for, comma-separated; '''': any\n    enabled       INTEGER NOT NULL DEFAULT 1,\n    created_at    TEXT    NOT NULL,\n    updated_at    TEXT    NOT NULL,\n    updated_by    INTEGER REFERENCES users (id),\n    version       INTEGER NOT NULL DEFAULT 1,\n    deleted_at    TEXT,\n    origin        TEXT    NOT NULL DEFAULT ''''\n, groups_claim TEXT NOT NULL DEFAULT ''groups'', allowed_groups TEXT NOT NULL DEFAULT ''[]'');\nINSERT INTO auth_providers (id, uuid, key, name, issuer, client_id, client_secret, scopes, auto_create, auto_role_id, auto_domains, enabled,\n                            created_at, updated_at, updated_by, version, deleted_at, origin, groups_claim, allowed_groups)\nSELECT p.id, p.uuid, p.key, p.name, p.issuer, p.client_id, p.client_secret, p.scopes, p.auto_create, p.auto_role_id,\n       (SELECT coalesce(group_concat(value, '',''), '''') FROM json_each(p.auto_domains)), p.enabled,\n       p.created_at, p.updated_at, p.updated_by, p.version, p.deleted_at, p.origin, p.groups_claim, p.allowed_groups\nFROM temp.down_rows p;\nDROP TABLE temp.down_rows;\nCREATE UNIQUE INDEX auth_providers_key ON auth_providers (key) WHERE deleted_at IS NULL;\n\nCREATE TEMP TABLE down_rows AS SELECT * FROM commands;\nDROP TABLE commands;\nCREATE TABLE "commands" (\n    id              INTEGER PRIMARY KEY AUTOINCREMENT,  -- never given out twice\n    uuid            TEXT    NOT NULL UNIQUE,\n    parent_id       INTEGER REFERENCES commands (id) ON DELETE CASCADE,  -- a step''s request\n    cube_id         INTEGER REFERENCES cubes (id),\n    user_id         INTEGER REFERENCES users (id),                       -- NULL: no authentication, or the server itself\n    token_id        INTEGER REFERENCES tokens (id),\n    idempotency_key TEXT    NOT NULL DEFAULT '''',   -- the client''s Idempotency-Key; '''' after 24 hours\n    action          TEXT    NOT NULL,              -- as audit.action; ''step'' for a step\n    target          TEXT    NOT NULL DEFAULT '''',   -- ''device:0abc12'', ''room:3'', ''user:anna''\n    request         TEXT    NOT NULL DEFAULT ''{}'', -- JSON: the method, the path, the body (secrets removed) and its hash; a step: its key and lines\n    state           TEXT    NOT NULL CHECK (state IN (''queued'', ''sent'', ''acknowledged'', ''failed'', ''dropped'')),\n    status          INTEGER NOT NULL DEFAULT 0,    -- the HTTP status answered; 0 while running, and for a step\n    result          TEXT    NOT NULL DEFAULT ''{}'', -- JSON: the response body; a step: discarded, the budget, the error\n    created_at      TEXT    NOT NULL,\n    updated_at      TEXT    NOT NULL,\n    finished_at     TEXT,\n    version         INTEGER NOT NULL DEFAULT 1,\n    deleted_at      TEXT,\n    origin          TEXT    NOT NULL DEFAULT ''''\n);\nINSERT INTO commands (id, uuid, parent_id, cube_id, user_id, token_id, idempotency_key, action, target, request, state, status, result,\n                      created_at, updated_at, finished_at, version, deleted_at, origin)\nSELECT id, uuid, parent_id, cube_id, user_id, token_id, idempotency_key, action, target, request, state, status, result,\n       created_at, updated_at, finished_at, version, NULL, origin\nFROM temp.down_rows;\nDROP TABLE temp.down_rows;\nCREATE INDEX commands_cube_time ON commands (cube_id, created_at);\nCREATE INDEX commands_key ON commands (user_id, idempotency_key);\nCREATE INDEX commands_parent ON commands (parent_id);\nCREATE INDEX commands_pending ON commands (state, created_at) WHERE state IN (''queued'', ''sent'');\n\n-- 11. tokens (L8).\nCREATE TEMP TABLE down_rows AS SELECT * FROM tokens;\nDROP TABLE tokens;\nCREATE TABLE tokens (\n    id             INTEGER PRIMARY KEY,\n    uuid           TEXT    NOT NULL UNIQUE,\n    user_id        INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,\n    kind           TEXT    NOT NULL CHECK (kind IN (''session'', ''api'')),\n    hash           TEXT    NOT NULL UNIQUE,      -- SHA-256 of the token, hex; the token itself is never stored\n    label          TEXT    NOT NULL DEFAULT '''',  -- ''MASSIMO_API_TOKEN'', ''Loxone'', ''Firefox on the laptop''\n    created_at     TEXT    NOT NULL,\n    expires_at     TEXT,                         -- NULL: never (API keys); sessions: moved on every use\n    last_used_at   TEXT,\n    last_used_from TEXT    NOT NULL DEFAULT '''',  -- the client''s address\n    revoked_at     TEXT,\n    version        INTEGER NOT NULL DEFAULT 1,\n    deleted_at     TEXT,\n    origin         TEXT    NOT NULL DEFAULT ''''\n);\nINSERT INTO tokens (id, uuid, user_id, kind, hash, label, created_at, expires_at, last_used_at, last_used_from, revoked_at, version, deleted_at, origin)\nSELECT id, uuid, user_id, kind, hash, label, created_at, expires_at, last_used_at, last_used_from, deleted_at, version, NULL, origin\nFROM temp.down_rows;\nDROP TABLE temp.down_rows;\nCREATE INDEX tokens_user ON tokens (user_id);\n\n-- 10. cubes and cube_options (L7).\nCREATE TABLE cube_options (\n    cube_id       INTEGER PRIMARY KEY REFERENCES cubes (id) ON DELETE CASCADE,\n    proxy_virtual INTEGER NOT NULL DEFAULT 0,\n    updated_at    TEXT    NOT NULL,\n    updated_by    INTEGER REFERENCES users (id)\n);\nINSERT INTO cube_options (cube_id, proxy_virtual, updated_at, updated_by)\nSELECT id, 1, updated_at, updated_by FROM cubes WHERE proxy_virtual = 1;\nCREATE TEMP TABLE down_rows AS SELECT * FROM cubes;\nDROP TABLE cubes;\nCREATE TABLE cubes (\n    id                 INTEGER PRIMARY KEY,\n    uuid               TEXT    NOT NULL UNIQUE,\n    serial             TEXT    NOT NULL,              -- upper case, as printed on the Cube\n    configured         INTEGER NOT NULL DEFAULT 1,    -- 0: found by discovery, or removed; not served\n    name               TEXT    NOT NULL DEFAULT '''',\n    address            TEXT    NOT NULL DEFAULT '''',   -- host[:port]; '''' with follow_discovery: from discovery\n    follow_discovery   INTEGER NOT NULL DEFAULT 0,    -- the address follows the Cube''s discovery answers\n    proxy_address      TEXT    NOT NULL DEFAULT '''',   -- the server''s listener for this Cube, host[:port]; '''' = :62910 with a single Cube, none with several\n    proxy_serial       TEXT    NOT NULL DEFAULT '''',   -- the serial used in discovery replies; '''' = the Cube''s\n    hidden             TEXT    NOT NULL DEFAULT ''[]'', -- JSON list of radio addresses, as _IGNORE\n    source             TEXT    NOT NULL DEFAULT ''env'' CHECK (source IN (''env'', ''ui'', ''discovery'', ''flag'')),\n    -- what discovery reported last, for GET /api/v1/cubes\n    mac                TEXT    NOT NULL DEFAULT '''',\n    rf_address         TEXT    NOT NULL DEFAULT '''',\n    firmware           TEXT    NOT NULL DEFAULT '''',\n    discovered_address TEXT    NOT NULL DEFAULT '''',\n    first_seen         TEXT,\n    last_seen          TEXT,\n    created_at         TEXT    NOT NULL,\n    updated_at         TEXT    NOT NULL,\n    updated_by         INTEGER REFERENCES users (id),\n    version            INTEGER NOT NULL DEFAULT 1,\n    deleted_at         TEXT,\n    origin             TEXT    NOT NULL DEFAULT '''',\n    UNIQUE (serial)\n);\nINSERT INTO cubes (id, uuid, serial, configured, name, address, follow_discovery, proxy_address, proxy_serial, hidden, source,\n                   mac, rf_address, firmware, discovered_address, first_seen, last_seen, created_at, updated_at, updated_by, version, deleted_at, origin)\nSELECT id, uuid, serial, configured, name, address, follow_discovery, proxy_address, proxy_serial, hidden, source,\n       mac, rf_address, firmware, discovered_address, first_seen, last_seen, created_at, updated_at, updated_by, version, deleted_at, origin\nFROM temp.down_rows;\nDROP TABLE temp.down_rows;\n\n-- 9. roles (L6).\nCREATE TEMP TABLE down_rows AS SELECT * FROM roles WHERE id NOT IN (SELECT id FROM temp.down_roles);\nDROP TABLE roles;\nCREATE TABLE roles (\n    id         INTEGER PRIMARY KEY,\n    key        TEXT    NOT NULL,              -- ''owner'', ''manager'', ''operator'', ''guest'', ''viewer'', ''integration'', or the key of a created role\n    name       TEXT    NOT NULL DEFAULT '''',   -- display name; '''' shows the key''s translated default\n    builtin    INTEGER NOT NULL DEFAULT 0,    -- 1: seeded; owner is builtin and immutable\n    disabled   INTEGER NOT NULL DEFAULT 0,\n    created_at TEXT    NOT NULL,\n    updated_at TEXT    NOT NULL,\n    updated_by INTEGER REFERENCES users (id),\n    created_by INTEGER REFERENCES users (id),\n    version    INTEGER NOT NULL DEFAULT 1,    -- a role replicates with its set; a change of the set bumps it\n    deleted_at TEXT,\n    origin     TEXT    NOT NULL DEFAULT '''',   -- node.id of the node that made the last change\n    UNIQUE (key)\n);\nINSERT INTO roles (id, key, name, builtin, disabled, created_at, updated_at, updated_by, created_by, version, deleted_at, origin)\nSELECT id, key, name, builtin, disabled, created_at, updated_at, updated_by, created_by, version, deleted_at, origin FROM temp.down_rows;\nDROP TABLE temp.down_rows;\n\n-- 8. users (L3, L5).\nCREATE TEMP TABLE down_rows AS SELECT * FROM users;\nDROP TABLE users;\nCREATE TABLE users (\n    id            INTEGER PRIMARY KEY,\n    uuid          TEXT    NOT NULL UNIQUE,\n    name          TEXT    NOT NULL,              -- the login name, lower case\n    display_name  TEXT    NOT NULL DEFAULT '''',\n    password_hash TEXT    NOT NULL DEFAULT '''',   -- argon2id in PHC string form; '''' = no password login (keys only)\n    role_id       INTEGER NOT NULL REFERENCES roles (id),\n    disabled      INTEGER NOT NULL DEFAULT 0,\n    expires_at    TEXT,                          -- guests: disabled from this time on\n    invited_by    INTEGER REFERENCES users (id),\n    created_at    TEXT    NOT NULL,\n    updated_at    TEXT    NOT NULL,\n    updated_by    INTEGER REFERENCES users (id),\n    last_login_at TEXT,\n    version       INTEGER NOT NULL DEFAULT 1,\n    deleted_at    TEXT,\n    origin        TEXT    NOT NULL DEFAULT '''', auth_version INTEGER NOT NULL DEFAULT 1, opaque_record BLOB, opaque_ksf TEXT NOT NULL DEFAULT '''',\n    UNIQUE (name)\n);\nINSERT INTO users (id, uuid, name, display_name, password_hash, role_id, disabled, expires_at, invited_by, created_at, updated_at, updated_by,\n                   last_login_at, version, deleted_at, origin, auth_version, opaque_record, opaque_ksf)\nSELECT u.id, u.uuid, n.name, u.display_name, u.password_hash, u.role_id, u.disabled, u.expires_at, u.invited_by, u.created_at, u.updated_at, u.updated_by,\n       u.last_login_at, u.version, u.deleted_at, u.origin, u.auth_version, u.opaque_record, u.opaque_ksf\nFROM temp.down_rows u JOIN temp.down_names n ON n.user_id = u.id;\nDROP TABLE temp.down_rows;\n\n-- 7. user_identities (L2).\nCREATE TEMP TABLE down_rows AS SELECT * FROM user_identities WHERE deleted_at IS NULL;\nDROP TABLE user_identities;\nCREATE TABLE "user_identities" (\n    id               INTEGER PRIMARY KEY,\n    uuid             TEXT    NOT NULL UNIQUE,\n    user_id          INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,\n    provider_id      INTEGER REFERENCES auth_providers (id) ON DELETE CASCADE,\n    integration_id   INTEGER REFERENCES integrations (id) ON DELETE CASCADE,\n    subject          TEXT,                             -- the provider''s sub, the integration''s user id, or system; NULL until a sign-in binds an e-mail\n    email            TEXT    NOT NULL DEFAULT '''',      -- lower case: the e-mail assigned, or the one of the sign-in that bound it\n    created_at       TEXT    NOT NULL,\n    created_by       INTEGER REFERENCES users (id),\n    bound_at         TEXT,\n    last_used_at     TEXT,\n    name             TEXT    NOT NULL DEFAULT '''',\n    username         TEXT    NOT NULL DEFAULT '''',\n    groups           TEXT    NOT NULL DEFAULT ''[]'',\n    own_user_id      INTEGER REFERENCES users (id),   -- an integration''s: the user made at its first call, kept when linked\n    system_generated INTEGER NOT NULL DEFAULT 0,      -- an integration''s own system user (Home Assistant''s Supervisor, Cloud, …)\n    last_level       TEXT    NOT NULL DEFAULT '''',     -- the level of its last call, for display\n    CHECK ((provider_id IS NULL) <> (integration_id IS NULL))\n);\nINSERT INTO user_identities (id, uuid, user_id, provider_id, integration_id, subject, email, created_at, created_by, bound_at, last_used_at,\n                             name, username, groups, own_user_id, system_generated, last_level)\nSELECT id, uuid, effective_user_id, provider_id, integration_id, subject, email, created_at, created_by, bound_at, last_used_at,\n       name, username, groups, real_user_id, system_generated, last_level\nFROM temp.down_rows;\nDROP TABLE temp.down_rows;\nCREATE UNIQUE INDEX user_identities_email ON user_identities (provider_id, email) WHERE subject IS NULL AND provider_id IS NOT NULL;\nCREATE UNIQUE INDEX user_identities_subject ON user_identities (provider_id, subject) WHERE subject IS NOT NULL AND provider_id IS NOT NULL;\nCREATE UNIQUE INDEX user_identities_integration ON user_identities (integration_id, subject) WHERE integration_id IS NOT NULL;\nCREATE INDEX user_identities_user ON user_identities (user_id);\n\n-- 6. integrations (L4).\nCREATE TEMP TABLE down_rows AS SELECT * FROM integrations;\nDROP TABLE integrations;\nCREATE TABLE integrations (\n    id               INTEGER PRIMARY KEY,\n    uuid             TEXT    NOT NULL UNIQUE,\n    kind             TEXT    NOT NULL CHECK (kind IN (''homeassistant'')),\n    key              TEXT    NOT NULL,                -- in user names and routes: lower case, from the name\n    name             TEXT    NOT NULL DEFAULT '''',     -- the installation''s name (Home Assistant''s location_name)\n    instance_id      TEXT    NOT NULL DEFAULT '''',     -- the installation id as accepted by the owner (32 hex)\n    pending_instance TEXT    NOT NULL DEFAULT '''',     -- an installation id seen and not accepted yet\n    url              TEXT    NOT NULL DEFAULT '''',     -- the installation''s address, for display\n    app_version      TEXT    NOT NULL DEFAULT '''',     -- the installation''s version, for display\n    max_caps         TEXT    NOT NULL DEFAULT ''[]'',   -- JSON list: the key''s maximum, within the role integration\n    user_id          INTEGER REFERENCES users (id),   -- the integration''s own user, holding its key\n    system_user_id   INTEGER REFERENCES users (id),   -- the user "system": calls no user started\n    state            TEXT    NOT NULL DEFAULT ''pending'' CHECK (state IN (''pending'', ''active'', ''disabled'', ''refused'')),\n    request_code     TEXT    NOT NULL DEFAULT '''',     -- the short code both sides show while pending\n    request_expires  TEXT,                            -- a pending request''s end\n    request_remote   TEXT    NOT NULL DEFAULT '''',     -- the address the request came from\n    key_issued_at    TEXT,                            -- when its key was handed out\n    merged_into      INTEGER REFERENCES integrations (id),  -- a request the owner attached to an integration it was before\n    created_at       TEXT    NOT NULL,\n    updated_at       TEXT    NOT NULL,\n    updated_by       INTEGER REFERENCES users (id),\n    version          INTEGER NOT NULL DEFAULT 1,\n    deleted_at       TEXT,\n    origin           TEXT    NOT NULL DEFAULT ''''\n);\nINSERT INTO integrations (id, uuid, kind, key, name, instance_id, pending_instance, url, app_version, max_caps, user_id, system_user_id, state,\n                          request_code, request_expires, request_remote, key_issued_at, merged_into, created_at, updated_at, updated_by, version, deleted_at, origin)\nSELECT g.id, g.uuid, g.kind, k.key, g.name, g.instance_id, g.pending_instance, g.url, g.app_version, g.max_caps,\n       (SELECT u.user_id FROM temp.down_users u WHERE u.integration_id = g.id AND u.kind = ''own''),\n       (SELECT u.user_id FROM temp.down_users u WHERE u.integration_id = g.id AND u.kind = ''system''), g.state,\n       g.request_code, g.request_expires_at, g.request_remote, g.key_issued_at, g.merged_into, g.created_at, g.updated_at, g.updated_by, g.version, g.deleted_at, g.origin\nFROM temp.down_rows g JOIN temp.down_keys k ON k.integration_id = g.id;\nDROP TABLE temp.down_rows;\nCREATE UNIQUE INDEX integrations_key ON integrations (key) WHERE deleted_at IS NULL;\n\n-- 4. The log and the audit (L1).\nDROP INDEX log_real_user;\nALTER TABLE log DROP COLUMN real_user_id;\nALTER TABLE log RENAME COLUMN effective_user_id TO user_id;\nDROP INDEX audit_real_user;\nDROP INDEX audit_user;\nALTER TABLE audit DROP COLUMN real_user_id;\nALTER TABLE audit RENAME COLUMN effective_user_id TO user_id;\nCREATE INDEX audit_user ON audit (user_id, time);\n\n-- 3. backups.\nCREATE TEMP TABLE down_rows AS SELECT b.*, d.data AS data FROM backups b LEFT JOIN backup_data d ON d.id = b.id;\nDROP TABLE backup_data;\nDROP TABLE backups;\nCREATE TABLE "backups" (\n    id         INTEGER PRIMARY KEY AUTOINCREMENT,  -- never given out twice\n    uuid       TEXT    NOT NULL UNIQUE,\n    cube_id    INTEGER NOT NULL REFERENCES cubes (id) ON DELETE CASCADE,\n    taken_at   TEXT    NOT NULL,\n    reason     TEXT    NOT NULL CHECK (reason IN (''auto'', ''manual'', ''before_restore'', ''upload'')),\n    format     TEXT    NOT NULL CHECK (format IN (''json'', ''yaml'')),\n    tool       TEXT    NOT NULL DEFAULT '''',      -- backup.File.Tool, the version that took it\n    size       INTEGER NOT NULL,                 -- bytes before compression\n    sha256     TEXT    NOT NULL,                 -- of the file before compression\n    body       BLOB    NOT NULL,                 -- the backup file, gzip; empty in a tombstone\n    user_id    INTEGER REFERENCES users (id),    -- who asked, for manual, before_restore and upload\n    note       TEXT    NOT NULL DEFAULT '''',\n    version    INTEGER NOT NULL DEFAULT 1,\n    deleted_at TEXT,\n    origin     TEXT    NOT NULL DEFAULT ''''\n);\nINSERT INTO backups (id, uuid, cube_id, taken_at, reason, format, tool, size, sha256, body, user_id, note, version, deleted_at, origin)\nSELECT id, uuid, cube_id, taken_at, reason, format, tool, size, sha256, coalesce(data, x''''), user_id, note, version, deleted_at, origin\nFROM temp.down_rows;\nDROP TABLE temp.down_rows;\nCREATE INDEX backups_cube_time ON backups (cube_id, taken_at);\n\n-- The sequences, which the tables made again start at their highest id.\nDELETE FROM sqlite_sequence WHERE name IN (''backups'', ''commands'');\nINSERT INTO sqlite_sequence (name, seq) SELECT name, seq FROM temp.down_sequence;\n\n-- 1. The view and its triggers, as 0014 made them.\nCREATE VIEW events AS\nSELECT id, uuid, cube_id, time, kind, source, level, device, serial, user_id, data FROM log;\nCREATE TRIGGER events_insert INSTEAD OF INSERT ON events\nBEGIN\n    INSERT INTO log (id, uuid, cube_id, time, kind, source, level, device, serial, user_id, data)\n    VALUES (NEW.id, NEW.uuid, NEW.cube_id, NEW.time, NEW.kind, coalesce(NEW.source, ''''), coalesce(NEW.level, 0),\n            coalesce(NEW.device, ''''), coalesce(NEW.serial, ''''), NEW.user_id, NEW.data);\nEND;\nCREATE TRIGGER events_update INSTEAD OF UPDATE ON events\nBEGIN\n    UPDATE log SET uuid = NEW.uuid, cube_id = NEW.cube_id, time = NEW.time, kind = NEW.kind, source = NEW.source,\n                   level = NEW.level, device = NEW.device, serial = NEW.serial, user_id = NEW.user_id, data = NEW.data\n    WHERE id = OLD.id;\nEND;\nCREATE TRIGGER events_delete INSTEAD OF DELETE ON events\nBEGIN\n    DELETE FROM log WHERE id = OLD.id;\nEND;\n\nDROP TABLE temp.down_keys;\nDROP TABLE temp.down_users;\nDROP TABLE temp.down_names;\nDROP TABLE temp.down_roles;\nDROP TABLE temp.down_cubes;\nDROP TABLE temp.down_sequence;\n','\n',char(10)));
INSERT INTO schema_version VALUES(25,24,'2026-12-09T00:55:07.596Z','massimo v0.17.0-alpha.1 (go1.26.8, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0025_token_parent.sql (AP MobileApp v1.1, Block 8;\n-- docs/store.md section 5, "Migrations"): massimo store downgrade runs\n-- it to take a file back to schema 24. It loses what 0025 added, and\n-- only that: which key made a session. A session made from a key lives\n-- on as a session of a sign-in does, and revoking its key no longer ends\n-- it; it is listed and revoked under its user''s tokens.\nDROP INDEX tokens_parent;\nALTER TABLE tokens DROP COLUMN parent_id;\n','\n',char(10)));
INSERT INTO schema_version VALUES(26,24,'2026-12-09T00:55:07.597Z','massimo v0.17.0-alpha.1 (go1.26.8, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0026_backup_pending.sql (AP BackupWatch v1.0, Block\n-- 1; docs/store.md section 5, "Migrations"): massimo store downgrade\n-- runs it to take a file back to schema 25. It loses what 0026 added,\n-- and only that: the windows of a Cube''s pending automatic backup. The\n-- binary of 25 starts them again at its first look, as every start did\n-- before 0026.\nDROP TABLE backup_pending;\n','\n',char(10)));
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
, parent_id INTEGER);
INSERT INTO tokens VALUES(1,'01a2584c-0852-7614-b859-7821331aced7',1,'api','3dbd5e608845edf5f2de485da50c0a11655a49b1b5a2188168036453ab3f1b64','MASSIMO_API_TOKEN','2026-12-09T00:55:07.602Z',NULL,'2026-12-09T00:55:07.670Z','127.0.0.1',NULL,1,'01a2584c-07cd-721f-9789-2cf6fd34b469',NULL);
INSERT INTO tokens VALUES(2,'01a2584c-0bc7-722d-aa00-e662cb65bf26',2,'api','8838537fcf45629ae55b6465f9be5286802caa4e8b87ce7f4bbf69682fd9174c','fixture','2026-12-09T00:55:08.487Z',NULL,'2026-12-09T00:55:08.513Z','127.0.0.1',NULL,1,'01a2584c-07cd-721f-9789-2cf6fd34b469',NULL);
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
INSERT INTO settings VALUES('node.id','"01a2584c-07cd-721f-9789-2cf6fd34b469"','2026-12-09T00:55:07.469Z',NULL,1,NULL,'01a2584c-07cd-721f-9789-2cf6fd34b469');
INSERT INTO settings VALUES('tenant.id','"01a2584c-07cd-7229-ac78-4646c706084f"','2026-12-09T00:55:07.469Z',NULL,1,NULL,'01a2584c-07cd-721f-9789-2cf6fd34b469');
INSERT INTO settings VALUES('log.server_version','"v0.17.0-alpha.1"','2026-12-09T00:55:07.616Z',NULL,1,NULL,'01a2584c-07cd-721f-9789-2cf6fd34b469');
INSERT INTO settings VALUES('stale_after','"36h"','2026-12-09T00:55:07.715Z',1,1,NULL,'01a2584c-07cd-721f-9789-2cf6fd34b469');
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
INSERT INTO audit VALUES(1,'01a2584c-08c4-7719-96f9-e829109ab3db','2026-12-09T00:55:07.714Z',1,1,'127.0.0.1','settings.update',NULL,'','{"body":{"stale_after":"36h"},"bytes":22,"method":"PUT","ms":2,"path":"/api/v1/settings","status":200}','ok',1,1);
INSERT INTO audit VALUES(2,'01a2584c-08d5-7e14-9e59-7e4377e237f1','2026-12-09T00:55:07.732Z',1,1,'127.0.0.1','setpoint',1,'room:1','{"body":{"mode":"manual","temp":21.5},"bytes":32,"method":"PUT","ms":1,"path":"/api/v1/cubes/KEQ0000100/devices/000001/setpoint","status":200}','ok',2,1);
INSERT INTO audit VALUES(3,'01a2584c-09a0-70a4-8241-c367c94a9be9','2026-12-09T00:55:07.748Z',1,1,'127.0.0.1','setpoint',1,'room:5','{"body":{"mode":"manual","temp":20},"bytes":30,"method":"PUT","ms":186,"path":"/api/v1/cubes/KEQ0000100/rooms/5/setpoint","status":200}','ok',4,1);
INSERT INTO audit VALUES(4,'01a2584c-0a6e-7ad6-af0e-6418bb01ad43','2026-12-09T00:55:07.949Z',1,1,'127.0.0.1','room.rename',1,'room:5','{"body":{"name":"Fixture room"},"bytes":24,"method":"PUT","ms":188,"path":"/api/v1/cubes/KEQ0000100/rooms/5","status":200}','ok',6,1);
INSERT INTO audit VALUES(5,'01a2584c-0b38-7487-9366-4f6ebdebc730','2026-12-09T00:55:08.160Z',1,1,'127.0.0.1','backup.take',1,'cube:KEQ0000100','{"body":{},"bytes":2,"method":"POST","ms":184,"path":"/api/v1/cubes/KEQ0000100/backups","status":201}','ok',8,1);
INSERT INTO audit VALUES(6,'01a2584c-0ba7-79f0-b537-e23b41428984','2026-12-09T00:55:08.455Z',NULL,NULL,'cli','user.add',NULL,'user:anna','{"password":true,"role":"viewer"}','ok',NULL,NULL);
INSERT INTO audit VALUES(7,'01a2584c-0bcc-71c4-80f7-4ac6e8ba1e76','2026-12-09T00:55:08.492Z',NULL,NULL,'cli','token.add',NULL,'token:2','{"label":"fixture","user":"anna"}','ok',NULL,NULL);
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
);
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
INSERT INTO backups VALUES(1,'01a2584c-0b37-7055-9b95-554a8509d180',1,'2026-12-09T00:55:08.342Z','manual','json','massimo v0.17.0-alpha.1 (go1.26.8, linux/amd64)',26167,'cd3d934d719dda187c8be084a8a3d54f833cd8dac7f1ba805f33dbc5c0d2d648',1,'',1,NULL,'01a2584c-07cd-721f-9789-2cf6fd34b469');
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
INSERT INTO commands VALUES(1,'01a2584c-08c2-73ee-884e-eca43a55b158',NULL,NULL,1,1,'','settings.update','','{"hash":"a1a56e0ab8f245f264cab562d3430faa07b670437af7d261b6497c8824be7018","method":"PUT","path":"/api/v1/settings","query":""}','acknowledged',200,replace('{\n  "announce": {\n    "value": "auto",\n    "default": "auto",\n    "set": false,\n    "in_effect": "off",\n    "applies": "restart"\n  },\n  "audit.keep_days": {\n    "value": "365",\n    "default": "365",\n    "set": false,\n    "in_effect": "365",\n    "applies": "now"\n  },\n  "auth.keep_open": {\n    "value": "false",\n    "default": "false",\n    "set": false,\n    "in_effect": "false",\n    "applies": "now"\n  },\n  "auth.password_login": {\n    "value": "true",\n    "default": "true",\n    "set": false,\n    "in_effect": "true",\n    "applies": "now"\n  },\n  "auth.password_reveal": {\n    "value": "true",\n    "default": "true",\n    "set": false,\n    "in_effect": "true",\n    "applies": "now"\n  },\n  "backups.auto_max": {\n    "value": "120",\n    "default": "120",\n    "set": false,\n    "in_effect": "120",\n    "applies": "now"\n  },\n  "backups.auto_min": {\n    "value": "60",\n    "default": "60",\n    "set": false,\n    "in_effect": "60",\n    "applies": "now"\n  },\n  "backups.keep_days_auto": {\n    "value": "90",\n    "default": "90",\n    "set": false,\n    "in_effect": "90",\n    "applies": "now"\n  },\n  "backups.keep_days_manual": {\n    "value": "365",\n    "default": "365",\n    "set": false,\n    "in_effect": "365",\n    "applies": "now"\n  },\n  "backups.keep_newest": {\n    "value": "10",\n    "default": "10",\n    "set": false,\n    "in_effect": "10",\n    "applies": "now"\n  },\n  "commands.keep_days": {\n    "value": "0",\n    "default": "0",\n    "set": false,\n    "in_effect": "0",\n    "applies": "now"\n  },\n  "discover_interval": {\n    "value": "30m",\n    "default": "30m",\n    "set": false,\n    "in_effect": "30m",\n    "applies": "restart"\n  },\n  "duty_wait": {\n    "value": "10m",\n    "default": "10m",\n    "set": false,\n    "in_effect": "10m",\n    "applies": "restart"\n  },\n  "integrations.requests": {\n    "value": "true",\n    "default": "true",\n    "set": false,\n    "in_effect": "true",\n    "applies": "now"\n  },\n  "log.keep_days": {\n    "value": "30",\n    "default": "30",\n    "set": false,\n    "in_effect": "30",\n    "applies": "now"\n  },\n  "node.id": {\n    "value": "01a2584c-07cd-721f-9789-2cf6fd34b469",\n    "set": true,\n    "read_only": true\n  },\n  "poll_interval": {\n    "value": "10s",\n    "default": "10s",\n    "set": false,\n    "in_effect": "10s",\n    "applies": "restart"\n  },\n  "refresh_interval": {\n    "value": "6h",\n    "default": "6h",\n    "set": false,\n    "in_effect": "6h",\n    "applies": "restart"\n  },\n  "stale_after": {\n    "value": "36h",\n    "default": "50h",\n    "set": true,\n    "in_effect": "36h",\n    "applies": "now"\n  },\n  "stale_after_wall": {\n    "value": "24h",\n    "default": "24h",\n    "set": false,\n    "in_effect": "24h",\n    "applies": "now"\n  },\n  "tenant.id": {\n    "value": "01a2584c-07cd-7229-ac78-4646c706084f",\n    "set": true,\n    "read_only": true\n  },\n  "update.auto": {\n    "value": "off",\n    "default": "off",\n    "set": false,\n    "in_effect": "off",\n    "applies": "now"\n  },\n  "update.auto_window": {\n    "value": "03:00-05:00",\n    "default": "03:00-05:00",\n    "set": false,\n    "in_effect": "03:00-05:00",\n    "applies": "now"\n  },\n  "update.channel": {\n    "value": "alpha",\n    "default": "alpha",\n    "set": false,\n    "in_effect": "alpha",\n    "applies": "now"\n  },\n  "window_alert_after": {\n    "value": "10m",\n    "default": "10m",\n    "set": false,\n    "in_effect": "10m",\n    "applies": "now"\n  },\n  "window_warn_after": {\n    "value": "5m",\n    "default": "5m",\n    "set": false,\n    "in_effect": "5m",\n    "applies": "now"\n  }\n}\n','\n',char(10)),'2026-12-09T00:55:07.714Z','2026-12-09T00:55:07.716Z','2026-12-09T00:55:07.716Z',2,'01a2584c-07cd-721f-9789-2cf6fd34b469');
INSERT INTO commands VALUES(2,'01a2584c-08d4-73d8-a16a-795aa7161c66',NULL,1,1,1,'','setpoint','room:1','{"hash":"5f293fe771d4140c4d78bd5ca35c947081e85a71e01c32ef3516aa9c167b428a","method":"PUT","path":"/api/v1/cubes/KEQ0000100/devices/000001/setpoint","query":""}','acknowledged',200,replace('{\n  "budget": {\n    "duty_cycle_pct": 0,\n    "free_memory_slots": 49,\n    "updated_at": "2026-12-09T01:55:07.733483929+01:00",\n    "max_memory_slots": 50\n  },\n  "confirmation": "pending",\n  "discarded": false,\n  "ok": true\n}\n','\n',char(10)),'2026-12-09T00:55:07.732Z','2026-12-09T00:55:07.734Z','2026-12-09T00:55:07.734Z',3,'01a2584c-07cd-721f-9789-2cf6fd34b469');
INSERT INTO commands VALUES(3,'01a2584c-08d5-7367-8b37-f6c2c5132a74',2,1,1,1,'','step','','{"key":"setpoint:room:1","lines":1,"priority":2,"radio":1,"reconnect":false,"room":0,"wakeup":false}','acknowledged',0,'{"answers":["S:00,0,31"],"budget":{"duty_cycle_pct":0,"free_memory_slots":49,"updated_at":"2026-12-09T01:55:07.733483929+01:00","max_memory_slots":50},"discarded":false}','2026-12-09T00:55:07.733Z','2026-12-09T00:55:07.733Z','2026-12-09T00:55:07.733Z',3,'01a2584c-07cd-721f-9789-2cf6fd34b469');
INSERT INTO commands VALUES(4,'01a2584c-08e5-733e-975f-ad85111c399e',NULL,1,1,1,'','setpoint','room:5','{"hash":"a9a58674ca9751b99aedd555853431c98e615da74c321f416726add642100bb3","method":"PUT","path":"/api/v1/cubes/KEQ0000100/rooms/5/setpoint","query":""}','acknowledged',200,replace('{\n  "budget": {\n    "duty_cycle_pct": 0,\n    "free_memory_slots": 49,\n    "updated_at": "2026-12-09T01:55:07.935397239+01:00",\n    "max_memory_slots": 50\n  },\n  "confirmation": "pending",\n  "discarded": false,\n  "ok": true\n}\n','\n',char(10)),'2026-12-09T00:55:07.749Z','2026-12-09T00:55:07.936Z','2026-12-09T00:55:07.936Z',3,'01a2584c-07cd-721f-9789-2cf6fd34b469');
INSERT INTO commands VALUES(5,'01a2584c-08e6-7360-a10c-e825a27c9411',4,1,1,1,'','step','','{"key":"setpoint:room:5","lines":1,"priority":2,"radio":1,"reconnect":false,"room":0,"wakeup":false}','acknowledged',0,'{"answers":["S:00,0,31"],"budget":{"duty_cycle_pct":0,"free_memory_slots":49,"updated_at":"2026-12-09T01:55:07.935397239+01:00","max_memory_slots":50},"discarded":false}','2026-12-09T00:55:07.750Z','2026-12-09T00:55:07.935Z','2026-12-09T00:55:07.935Z',3,'01a2584c-07cd-721f-9789-2cf6fd34b469');
INSERT INTO commands VALUES(6,'01a2584c-09ae-7303-92cb-883010723ccf',NULL,1,1,1,'','room.rename','room:5','{"hash":"7d19666eb667d8055bcb96ccb00bb6094c6e85e3933dcb23c7b62574be0875e0","method":"PUT","path":"/api/v1/cubes/KEQ0000100/rooms/5","query":""}','acknowledged',200,replace('{\n  "ok": true\n}\n','\n',char(10)),'2026-12-09T00:55:07.950Z','2026-12-09T00:55:08.143Z','2026-12-09T00:55:08.143Z',3,'01a2584c-07cd-721f-9789-2cf6fd34b469');
INSERT INTO commands VALUES(7,'01a2584c-09af-7140-81cf-3316d54410bd',6,1,1,1,'','step','','{"key":"metadata","lines":1,"priority":2,"radio":0,"reconnect":false,"room":0,"wakeup":false}','acknowledged',0,'{"answers":["A:"],"budget":{"duty_cycle_pct":0,"free_memory_slots":49,"updated_at":"2026-12-09T01:55:07.935397239+01:00","max_memory_slots":50},"discarded":false}','2026-12-09T00:55:07.951Z','2026-12-09T00:55:08.138Z','2026-12-09T00:55:08.138Z',3,'01a2584c-07cd-721f-9789-2cf6fd34b469');
INSERT INTO commands VALUES(8,'01a2584c-0a80-73c6-b019-757635116bf3',NULL,1,1,1,'','backup.take','cube:KEQ0000100','{"hash":"100f64b5013f924491098335cbb093208b009a8b0461887abc12f9c6cdb591d1","method":"POST","path":"/api/v1/cubes/KEQ0000100/backups","query":""}','acknowledged',201,replace('{\n  "id": 1,\n  "taken_at": "2026-12-09T00:55:08.342Z",\n  "reason": "manual",\n  "format": "json",\n  "tool": "massimo v0.17.0-alpha.1 (go1.26.8, linux/amd64)",\n  "size": 26167,\n  "sha256": "cd3d934d719dda187c8be084a8a3d54f833cd8dac7f1ba805f33dbc5c0d2d648",\n  "user": "owner"\n}\n','\n',char(10)),'2026-12-09T00:55:08.160Z','2026-12-09T00:55:08.344Z','2026-12-09T00:55:08.344Z',3,'01a2584c-07cd-721f-9789-2cf6fd34b469');
INSERT INTO commands VALUES(9,'01a2584c-0a80-7d7e-93ca-2f2b7aa4c7d3',8,1,1,1,'','step','','{"key":"","lines":1,"priority":2,"radio":0,"reconnect":false,"room":0,"wakeup":false}','acknowledged',0,'{"answers":["F:ntp.homematic.com,ntp.homematic.com"],"budget":{"duty_cycle_pct":0,"free_memory_slots":49,"updated_at":"2026-12-09T01:55:07.935397239+01:00","max_memory_slots":50},"discarded":false}','2026-12-09T00:55:08.160Z','2026-12-09T00:55:08.340Z','2026-12-09T00:55:08.340Z',3,'01a2584c-07cd-721f-9789-2cf6fd34b469');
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
INSERT INTO log VALUES(1,'01a2584c-086c-7b32-abff-6b53ba2ceaa6',NULL,'2026-12-09T00:55:07.616Z','server_started','system',0,'','',NULL,'{"kind":"server_started","source":"system","level":"info","summary":{"version":"v0.17.0-alpha.1"},"time":"2026-12-09T01:55:07.616975823+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(2,'01a2584c-086c-7c16-8514-b6c9b749fd28',1,'2026-12-09T00:55:07.619Z','hello','cube',-4,'','',NULL,'{"kind":"hello","source":"cube","level":"debug","summary":{"duty_cycle_pct":0,"firmware":"1.1.3","free_memory_slots":50},"time":"2026-12-09T01:55:07.619749723+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(3,'01a2584c-086c-7c72-8482-4dbdc714cf33',1,'2026-12-09T00:55:07.620Z','metadata','cube',-4,'','',NULL,'{"kind":"metadata","source":"cube","level":"debug","summary":{"devices":8,"rooms":6},"time":"2026-12-09T01:55:07.620354223+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(4,'01a2584c-086c-7ca6-9cd9-3377439aec66',1,'2026-12-09T00:55:07.621Z','config','cube',-4,'0a0107','KEQ0000100',NULL,'{"kind":"config","device":"0a0107","serial":"KEQ0000100","source":"cube","level":"debug","summary":{"portal_enabled":false,"tz_summer":"BST","tz_winter":"GMT"},"time":"2026-12-09T01:55:07.621107423+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(5,'01a2584c-086c-7cce-adca-221861f58d17',1,'2026-12-09T00:55:07.622Z','config','device',-4,'0a010d','MEQ0000106',NULL,'{"kind":"config","device":"0a010d","serial":"MEQ0000106","source":"device","level":"debug","state":{"rf_address":"0a010d","type":"radiator_thermostat","name":"Radiator Schlafzimmer","room_id":6,"serial":"MEQ0000106","reported":true,"state":{"mode":"auto","setpoint":21,"actual_temp":21.3,"valve_pct":20,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-09T01:55:07.618149323+01:00","battery":"ok","comfort_temp":21.5,"eco_temp":16.5},"summary":{"comfort_temp":21.5,"eco_temp":16.5,"temp_offset":0},"time":"2026-12-09T01:55:07.622083423+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(6,'01a2584c-086c-7cf9-bcd0-87ea5ebc67ea',1,'2026-12-09T00:55:07.623Z','config','device',-4,'0a0108','MEQ0000103',NULL,'{"kind":"config","device":"0a0108","serial":"MEQ0000103","source":"device","level":"debug","state":{"rf_address":"0a0108","type":"radiator_thermostat","name":"Radiator Thermostat 1","room_id":3,"serial":"MEQ0000103","reported":true,"state":{"mode":"manual","setpoint":20.5,"actual_temp":19.8,"valve_pct":25,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-09T01:55:07.618149323+01:00","battery":"ok","comfort_temp":22,"eco_temp":15},"summary":{"comfort_temp":22,"eco_temp":15,"temp_offset":0},"time":"2026-12-09T01:55:07.623188223+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(7,'01a2584c-086c-7d1d-9c99-80e47abf6604',1,'2026-12-09T00:55:07.623Z','config','device',-4,'0a0109','MEQ0000102',NULL,'{"kind":"config","device":"0a0109","serial":"MEQ0000102","source":"device","level":"debug","state":{"rf_address":"0a0109","type":"radiator_thermostat","name":"Radiator Büro","room_id":2,"serial":"MEQ0000102","reported":true,"state":{"mode":"auto","setpoint":20,"actual_temp":22.4,"valve_pct":30,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-09T01:55:07.618149323+01:00","battery":"ok","comfort_temp":22,"eco_temp":15},"summary":{"comfort_temp":22,"eco_temp":15,"temp_offset":0},"time":"2026-12-09T01:55:07.623406423+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(8,'01a2584c-086c-7d42-b6a6-089b1650d561',1,'2026-12-09T00:55:07.623Z','config','device',-4,'0a010b','MEQ0000104',NULL,'{"kind":"config","device":"0a010b","serial":"MEQ0000104","source":"device","level":"debug","state":{"rf_address":"0a010b","type":"radiator_thermostat","name":"Radiator Kind 2","room_id":4,"serial":"MEQ0000104","reported":true,"state":{"mode":"manual","setpoint":19.5,"actual_temp":20.5,"valve_pct":35,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-09T01:55:07.618149323+01:00","battery":"ok","comfort_temp":22,"eco_temp":15},"summary":{"comfort_temp":22,"eco_temp":15,"temp_offset":0},"time":"2026-12-09T01:55:07.623582223+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(9,'01a2584c-086c-7d66-94d3-09d6408cc39c',1,'2026-12-09T00:55:07.623Z','config','device',-4,'0a010a','MEQ0000101',NULL,'{"kind":"config","device":"0a010a","serial":"MEQ0000101","source":"device","level":"debug","state":{"rf_address":"0a010a","type":"radiator_thermostat","name":"Radiator Wohnzimmer","room_id":1,"serial":"MEQ0000101","reported":true,"state":{"mode":"auto","setpoint":19,"actual_temp":18.7,"valve_pct":40,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-09T01:55:07.618149323+01:00","battery":"ok","comfort_temp":22,"eco_temp":15},"summary":{"comfort_temp":22,"eco_temp":15,"temp_offset":0},"time":"2026-12-09T01:55:07.623832423+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(10,'01a2584c-086c-7da8-8a42-a84142b60557',1,'2026-12-09T00:55:07.624Z','config','device',-4,'0a010c','MEQ0000105',NULL,'{"kind":"config","device":"0a010c","serial":"MEQ0000105","source":"device","level":"debug","state":{"rf_address":"0a010c","type":"radiator_thermostat","name":"Radiator Kind 1","room_id":5,"serial":"MEQ0000105","reported":true,"state":{"mode":"manual","setpoint":18.5,"actual_temp":19.2,"valve_pct":45,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-09T01:55:07.618149323+01:00","battery":"ok","comfort_temp":22,"eco_temp":15},"summary":{"comfort_temp":22,"eco_temp":15,"temp_offset":0},"time":"2026-12-09T01:55:07.624035223+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(11,'01a2584c-086c-7dcf-b413-8c6a7fff776d',1,'2026-12-09T00:55:07.624Z','config','device',-4,'0a1b2c','MEQ0000001',NULL,'{"kind":"config","device":"0a1b2c","serial":"MEQ0000001","source":"device","level":"debug","state":{"rf_address":"0a1b2c","type":"shutter_contact","name":"Fenster Kind 1","room_id":5,"serial":"MEQ0000001","reported":true,"state":{"mode":"vacation","window_open":true,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-09T01:55:07.618149323+01:00","window":{"open_since":"2026-12-09T01:55:07.618149323+01:00","warn_at":"2026-12-09T02:00:07.618149323+01:00","alert_at":"2026-12-09T02:05:07.618149323+01:00"},"battery":"ok"},"summary":{"firmware":16},"time":"2026-12-09T01:55:07.624264523+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(12,'01a2584c-086c-7df5-9325-628a169581ff',1,'2026-12-09T00:55:07.624Z','config','device',-4,'0a010e','MEQ0000107',NULL,'{"kind":"config","device":"0a010e","serial":"MEQ0000107","source":"device","level":"debug","state":{"rf_address":"0a010e","type":"eco_switch","name":"Eco-Taster Kind 2","room_id":4,"serial":"MEQ0000107","reported":true,"state":{"mode":"auto","battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-09T01:55:07.618149323+01:00","battery":"ok"},"summary":{"firmware":16},"time":"2026-12-09T01:55:07.624512923+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(13,'01a2584c-086c-7e1c-b707-b83075fe5202',1,'2026-12-09T00:55:07.624Z','state','device',0,'0a010d','MEQ0000106',NULL,'{"kind":"state","device":"0a010d","serial":"MEQ0000106","source":"device","level":"info","state":{"rf_address":"0a010d","type":"radiator_thermostat","name":"Radiator Schlafzimmer","room_id":6,"serial":"MEQ0000106","reported":true,"state":{"mode":"auto","setpoint":21,"actual_temp":21.3,"valve_pct":20,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-09T01:55:07.618149323+01:00","battery":"ok","comfort_temp":21.5,"eco_temp":16.5},"time":"2026-12-09T01:55:07.624750923+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(14,'01a2584c-086c-7e43-a02d-805a6deeef6e',1,'2026-12-09T00:55:07.625Z','state','device',0,'0a0108','MEQ0000103',NULL,'{"kind":"state","device":"0a0108","serial":"MEQ0000103","source":"device","level":"info","state":{"rf_address":"0a0108","type":"radiator_thermostat","name":"Radiator Thermostat 1","room_id":3,"serial":"MEQ0000103","reported":true,"state":{"mode":"manual","setpoint":20.5,"actual_temp":19.8,"valve_pct":25,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-09T01:55:07.618149323+01:00","battery":"ok","comfort_temp":22,"eco_temp":15},"time":"2026-12-09T01:55:07.625793724+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(15,'01a2584c-086c-7e66-bfe1-ac3dcc87cd4d',1,'2026-12-09T00:55:07.626Z','state','device',0,'0a0109','MEQ0000102',NULL,'{"kind":"state","device":"0a0109","serial":"MEQ0000102","source":"device","level":"info","state":{"rf_address":"0a0109","type":"radiator_thermostat","name":"Radiator Büro","room_id":2,"serial":"MEQ0000102","reported":true,"state":{"mode":"auto","setpoint":20,"actual_temp":22.4,"valve_pct":30,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-09T01:55:07.618149323+01:00","battery":"ok","comfort_temp":22,"eco_temp":15},"time":"2026-12-09T01:55:07.626087824+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(16,'01a2584c-086c-7e8f-9421-51f3fb0ec46b',1,'2026-12-09T00:55:07.626Z','state','device',0,'0a010b','MEQ0000104',NULL,'{"kind":"state","device":"0a010b","serial":"MEQ0000104","source":"device","level":"info","state":{"rf_address":"0a010b","type":"radiator_thermostat","name":"Radiator Kind 2","room_id":4,"serial":"MEQ0000104","reported":true,"state":{"mode":"manual","setpoint":19.5,"actual_temp":20.5,"valve_pct":35,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-09T01:55:07.618149323+01:00","battery":"ok","comfort_temp":22,"eco_temp":15},"time":"2026-12-09T01:55:07.626325824+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(17,'01a2584c-086c-7eb8-a230-be3962baa075',1,'2026-12-09T00:55:07.626Z','state','device',0,'0a010a','MEQ0000101',NULL,'{"kind":"state","device":"0a010a","serial":"MEQ0000101","source":"device","level":"info","state":{"rf_address":"0a010a","type":"radiator_thermostat","name":"Radiator Wohnzimmer","room_id":1,"serial":"MEQ0000101","reported":true,"state":{"mode":"auto","setpoint":19,"actual_temp":18.7,"valve_pct":40,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-09T01:55:07.618149323+01:00","battery":"ok","comfort_temp":22,"eco_temp":15},"time":"2026-12-09T01:55:07.626610824+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(18,'01a2584c-086c-7edb-a1ef-bb8eab0304b4',1,'2026-12-09T00:55:07.626Z','state','device',0,'0a010c','MEQ0000105',NULL,'{"kind":"state","device":"0a010c","serial":"MEQ0000105","source":"device","level":"info","state":{"rf_address":"0a010c","type":"radiator_thermostat","name":"Radiator Kind 1","room_id":5,"serial":"MEQ0000105","reported":true,"state":{"mode":"manual","setpoint":18.5,"actual_temp":19.2,"valve_pct":45,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-09T01:55:07.618149323+01:00","battery":"ok","comfort_temp":22,"eco_temp":15},"time":"2026-12-09T01:55:07.626862324+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(19,'01a2584c-086c-7f03-a2ef-a1d580748cb6',1,'2026-12-09T00:55:07.627Z','state','device',0,'0a1b2c','MEQ0000001',NULL,'{"kind":"state","device":"0a1b2c","serial":"MEQ0000001","source":"device","level":"info","state":{"rf_address":"0a1b2c","type":"shutter_contact","name":"Fenster Kind 1","room_id":5,"serial":"MEQ0000001","reported":true,"state":{"mode":"vacation","window_open":true,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-09T01:55:07.618149323+01:00","window":{"open_since":"2026-12-09T01:55:07.618149323+01:00","warn_at":"2026-12-09T02:00:07.618149323+01:00","alert_at":"2026-12-09T02:05:07.618149323+01:00"},"battery":"ok"},"time":"2026-12-09T01:55:07.627221624+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(20,'01a2584c-086c-7f2f-a7a1-fb450215d3d3',1,'2026-12-09T00:55:07.627Z','state','device',0,'0a010e','MEQ0000107',NULL,'{"kind":"state","device":"0a010e","serial":"MEQ0000107","source":"device","level":"info","state":{"rf_address":"0a010e","type":"eco_switch","name":"Eco-Taster Kind 2","room_id":4,"serial":"MEQ0000107","reported":true,"state":{"mode":"auto","battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-09T01:55:07.618149323+01:00","battery":"ok"},"time":"2026-12-09T01:55:07.627560524+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(21,'01a2584c-086d-7013-ad84-fce3e6a9e752',1,'2026-12-09T00:55:07.628Z','connected','cube',0,'','',NULL,'{"kind":"connected","source":"cube","level":"info","summary":{"cause":"start","devices":8,"duty_cycle_pct":0,"firmware":"1.1.3","free_memory_slots":50,"rooms":6},"time":"2026-12-09T01:55:07.628227324+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(22,'01a2584c-0ba8-77b1-b6d1-423d0adc76c2',NULL,'2026-12-09T00:55:08.456Z','change','config',0,'','',NULL,'{"kind":"change","level":"info","source":"config","summary":{"action":"user.add","set":{"password":true,"role":"viewer"},"subject":{"display_name":"","id":2,"name":"anna","role":"viewer","uuid":"01a2584c-0ba6-7ba9-b49d-7cf0d1c27c1e"},"target":"user:anna","via":"cli"},"time":"2026-12-09T01:55:08.456145765+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(23,'01a2584c-0bcc-7a0f-94bb-ef1679f2c591',NULL,'2026-12-09T00:55:08.492Z','change','config',0,'','',NULL,'{"kind":"change","level":"info","source":"config","summary":{"action":"token.add","set":{"label":"fixture","user":"anna"},"target":"token:2","via":"cli"},"time":"2026-12-09T01:55:08.492346267+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(24,'01a2584c-0cae-7b84-a625-4bd531378a96',NULL,'2026-12-09T00:55:07.714Z','change','config',0,'','',1,'{"kind":"change","source":"config","level":"info","summary":{"action":"settings.update","changes":{"stale_after":{"from":null,"to":"36h"}},"set":{"stale_after":"36h"}},"time":"2026-12-09T01:55:07.714077928+01:00","command":1}',1,'read',1);
INSERT INTO log VALUES(25,'01a2584c-0cae-7cd9-8820-1fa348c13bd3',1,'2026-12-09T00:55:07.733Z','command','queue',-4,'','',NULL,'{"kind":"command","source":"queue","level":"debug","summary":{"key":"setpoint:room:1","lines":1,"radio":1,"state":"queued","step":3},"time":"2026-12-09T01:55:07.733488229+01:00","command":2}',2,'read',NULL);
INSERT INTO log VALUES(26,'01a2584c-0cae-7d3e-89b3-16ae783add36',1,'2026-12-09T00:55:07.733Z','command','queue',-4,'','',NULL,'{"kind":"command","source":"queue","level":"debug","summary":{"key":"setpoint:room:1","state":"sent","step":3},"time":"2026-12-09T01:55:07.733720229+01:00","command":2}',2,'read',NULL);
INSERT INTO log VALUES(27,'01a2584c-0cae-7d7c-8f61-fd69443aafc4',1,'2026-12-09T00:55:07.733Z','command','queue',0,'','',NULL,'{"kind":"command","source":"queue","level":"info","summary":{"duty_pct":0,"free_slots":49,"key":"setpoint:room:1","state":"acknowledged","step":3},"time":"2026-12-09T01:55:07.733864929+01:00","command":2}',2,'read',NULL);
INSERT INTO log VALUES(28,'01a2584c-0cae-7db2-8152-254d1fb4f6c1',1,'2026-12-09T00:55:07.732Z','change','config',0,'','',1,'{"kind":"change","source":"config","level":"info","summary":{"action":"setpoint","set":{"mode":"manual","temp":21.5},"target":"room:1"},"time":"2026-12-09T01:55:07.732021829+01:00","command":2}',2,'read',1);
INSERT INTO log VALUES(29,'01a2584c-0cae-7de8-89b3-e349f571c852',1,'2026-12-09T00:55:07.750Z','command','queue',-4,'','',NULL,'{"kind":"command","source":"queue","level":"debug","summary":{"key":"setpoint:room:5","lines":1,"radio":1,"state":"queued","step":5},"time":"2026-12-09T01:55:07.75045633+01:00","command":4}',4,'read',NULL);
INSERT INTO log VALUES(30,'01a2584c-0cae-7e18-8f02-b99ba73b44d4',1,'2026-12-09T00:55:07.935Z','command','queue',-4,'','',NULL,'{"kind":"command","source":"queue","level":"debug","summary":{"key":"setpoint:room:5","state":"sent","step":5},"time":"2026-12-09T01:55:07.935237439+01:00","command":4}',4,'read',NULL);
INSERT INTO log VALUES(31,'01a2584c-0cae-7e45-a8f5-026e2b91b393',1,'2026-12-09T00:55:07.935Z','command','queue',0,'','',NULL,'{"kind":"command","source":"queue","level":"info","summary":{"duty_pct":0,"free_slots":49,"key":"setpoint:room:5","state":"acknowledged","step":5},"time":"2026-12-09T01:55:07.935907939+01:00","command":4}',4,'read',NULL);
INSERT INTO log VALUES(32,'01a2584c-0cae-7e72-b58b-0516c46663f5',1,'2026-12-09T00:55:07.748Z','change','config',0,'','',1,'{"kind":"change","source":"config","level":"info","summary":{"action":"setpoint","set":{"mode":"manual","temp":20},"target":"room:5"},"time":"2026-12-09T01:55:07.74897303+01:00","command":4}',4,'read',1);
INSERT INTO log VALUES(33,'01a2584c-0caf-7028-a678-da94bbcc1926',1,'2026-12-09T00:55:07.951Z','command','queue',-4,'','',NULL,'{"kind":"command","source":"queue","level":"debug","summary":{"key":"metadata","lines":1,"radio":0,"state":"queued","step":7},"time":"2026-12-09T01:55:07.95146044+01:00","command":6}',6,'read',NULL);
INSERT INTO log VALUES(34,'01a2584c-0caf-7085-aff1-8fe86d5bfaa5',1,'2026-12-09T00:55:08.138Z','command','queue',-4,'','',NULL,'{"kind":"command","source":"queue","level":"debug","summary":{"key":"metadata","state":"sent","step":7},"time":"2026-12-09T01:55:08.138207849+01:00","command":6}',6,'read',NULL);
INSERT INTO log VALUES(35,'01a2584c-0caf-70e9-a37c-1179584384eb',1,'2026-12-09T00:55:08.142Z','command','queue',0,'','',NULL,'{"kind":"command","source":"queue","level":"info","summary":{"duty_pct":0,"free_slots":49,"key":"metadata","state":"acknowledged","step":7},"time":"2026-12-09T01:55:08.14254655+01:00","command":6}',6,'read',NULL);
INSERT INTO log VALUES(36,'01a2584c-0caf-718b-9c86-07eed3dec778',1,'2026-12-09T00:55:08.143Z','metadata','cube',0,'','',NULL,'{"kind":"metadata","source":"cube","level":"info","list_changes":[{"what":"room_renamed","room":5,"name":"Fixture room","from":"Kind 1"}],"time":"2026-12-09T01:55:08.14313145+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(37,'01a2584c-0caf-71dc-8716-16eeebd3f287',1,'2026-12-09T00:55:07.949Z','change','config',0,'','',1,'{"kind":"change","source":"config","level":"info","summary":{"action":"room.rename","set":{"name":"Fixture room"},"target":"room:5"},"time":"2026-12-09T01:55:07.94995614+01:00","command":6}',6,'read',1);
INSERT INTO log VALUES(38,'01a2584c-0caf-7232-b02c-9fedf4f307ed',1,'2026-12-09T00:55:08.161Z','command','queue',-4,'','',NULL,'{"kind":"command","source":"queue","level":"debug","summary":{"key":"","lines":1,"radio":0,"state":"queued","step":9},"time":"2026-12-09T01:55:08.161114551+01:00","command":8}',8,'read',NULL);
INSERT INTO log VALUES(39,'01a2584c-0caf-727b-b322-0b3a9adb52c3',1,'2026-12-09T00:55:08.340Z','command','queue',-4,'','',NULL,'{"kind":"command","source":"queue","level":"debug","summary":{"key":"","state":"sent","step":9},"time":"2026-12-09T01:55:08.34000826+01:00","command":8}',8,'read',NULL);
INSERT INTO log VALUES(40,'01a2584c-0caf-72c3-97e7-404e2fbe3818',1,'2026-12-09T00:55:08.340Z','command','queue',0,'','',NULL,'{"kind":"command","source":"queue","level":"info","summary":{"duty_pct":0,"free_slots":49,"key":"","state":"acknowledged","step":9},"time":"2026-12-09T01:55:08.34025536+01:00","command":8}',8,'read',NULL);
INSERT INTO log VALUES(41,'01a2584c-0caf-730a-94fc-0b698bed5e8d',1,'2026-12-09T00:55:08.343Z','backup','system',0,'','',1,'{"kind":"backup","source":"system","level":"info","summary":{"bytes":26167,"id":1,"reason":"manual"},"time":"2026-12-09T01:55:08.34348536+01:00"}',NULL,'read',1);
INSERT INTO log VALUES(42,'01a2584c-13bf-7520-b455-8ef03aec2632',NULL,'2026-12-09T00:55:10.526Z','server_stopping','system',0,'','',NULL,'{"kind":"server_stopping","source":"system","level":"info","summary":{"why":"stop"},"time":"2026-12-09T01:55:10.52623887+01:00"}',NULL,'read',NULL);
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
INSERT INTO rooms VALUES(1,'01a2584c-0863-7e16-9010-b9718502da30',1,1,'median','','2026-12-09T00:55:07.619Z','2026-12-09T00:55:07.619Z',NULL,1,NULL,'01a2584c-07cd-721f-9789-2cf6fd34b469');
INSERT INTO rooms VALUES(2,'01a2584c-0863-7ee2-a6b4-392df3cc4730',1,3,'median','','2026-12-09T00:55:07.619Z','2026-12-09T00:55:07.619Z',NULL,1,NULL,'01a2584c-07cd-721f-9789-2cf6fd34b469');
INSERT INTO rooms VALUES(3,'01a2584c-0864-7030-8588-0c8a05c880b8',1,2,'median','','2026-12-09T00:55:07.619Z','2026-12-09T00:55:07.619Z',NULL,1,NULL,'01a2584c-07cd-721f-9789-2cf6fd34b469');
INSERT INTO rooms VALUES(4,'01a2584c-0864-70dd-b41e-5a828d49803e',1,5,'median','','2026-12-09T00:55:07.619Z','2026-12-09T00:55:07.619Z',NULL,1,NULL,'01a2584c-07cd-721f-9789-2cf6fd34b469');
INSERT INTO rooms VALUES(5,'01a2584c-0864-7157-a3e1-6fe1f5f2ab2e',1,4,'median','','2026-12-09T00:55:07.619Z','2026-12-09T00:55:07.619Z',NULL,1,NULL,'01a2584c-07cd-721f-9789-2cf6fd34b469');
INSERT INTO rooms VALUES(6,'01a2584c-0864-71f7-a945-ca68847bfb42',1,6,'median','','2026-12-09T00:55:07.619Z','2026-12-09T00:55:07.619Z',NULL,1,NULL,'01a2584c-07cd-721f-9789-2cf6fd34b469');
CREATE TABLE backup_data (
    id   INTEGER PRIMARY KEY REFERENCES backups (id) ON DELETE CASCADE,  -- the backup's
    data BLOB    NOT NULL                                                -- the backup file, gzip
);
INSERT INTO backup_data VALUES(1,X'1f8b08000000000000ffec5ddd92a24816beafa720b8da8db5ad04b44a8d988b44c1b614bb51a17e26260c04045a201d7e446ba3df6ceee6c53690524194eeb67431a6f0a69a3ce93987ef4b8e7c9909fddf1b0cc317aae31ac8c61b18510a8f3d69a6da63c9c31b184e02f2ee13417e02f511201ad56a03d4fe0388060078d4152133ec6649ae6b58085b8032715f069f2473ae4b6502fb978688327957ae9530d3b0fde5ad642977957f475f96fd898a37b030070cc35dd531a4b5b32ec3030000f11604c370673a9614c5515d37b4030910e07e639b1a8e15484ee80927ca4499c26f30ecfb3a80edcdf106f67bd4cff6e6651d59aa2579865c9691b5719036dc60d81fdb0cc732b2a786b64b748e1c4f32c7aa2d4d4c55c11bd854325db59430facefa4c74cf9b376e6f2d695956fffc449515b55103b7ebf3def4f75d7d3cf13d0fd9633fcc161c30282808d9b9abbed9bcd77160d89eea6c930a4f43b2d618b4b9d19b730cc32d647b7a482cd83605aa3a53a4d52e1486e13af2435fd4b6014da7aeea8d5d5546b612820ed696efbb045cdfb20e27400f0f2440fd4c7cf2787cea0ebca5b065d741c872b7fc6ed33094cd404e64f58874fbd558e7bcb51d1856121e3fd1a45332e594fefb2f0765faab67f8a352feba7fff25eb6aa6c35a86c34adaa1612b1899e97092e1b09a72c81a4bcf77542c043fd3ad9ce1f62ee57628eba634fd097e147c3b0aa24b54511786ac1e180707b1dbbaf656f3756047520cc943ced8d355c742ae2779bb4ebb92c46d4a1285a7721fbcb9c0465b1718113b0984acf11edfb19a45ecc088a5b0bbacc22a84ac2972bcb1a75a618520b7e310c37055469b76a21a6bb7a4e5d855bd3932ecd01b49c56d861db755caf12f86cec6d1e517bf44c30bd7b015148cd15cb53721ab47cc9661fbde9a94445213845c2f664cdb1692b950c773398c5d8b0757545932e57154387057f27c27fc77bac75b2921c83d30e29e0910771d59de2a4ed42171daaa3a1bcf1da4399295e025aa6e5146bfc75ab1449f2da861dcfbd2bec5b73d633dc2c05d830278c2fcbdf4535e4922c3eb7d83aa9ee4352b57a216de009c3b57a2de00e7cf95aca4738d1dfd11ff26eef9aa5b107aae5caf80d04055ec82d2f3e57a05947abaef148c9e2dd72b6074ea18059fe7caf50af8dcde9d9d85d1fb4ba004ea05a3bfc2a87fbefbdc82cf5cf8bcd96ffdbe93b99ee4a949c96921458de6f56c5f32e3322b2e2a4142394ab2e74be6568dd6cbb594c88ad41599d07d92e7a9ce6a6ca2203995b6b6aa8e839c03eda661cfc609e34dfcecf6671d0e4eccbc7b2e80cc980bd89f19da4e0290c524c0079f0420330b4ee5c48203324a03d9204ef39a95eb6585f54704e904b1fa1161fa7501f81151fa5551951117dc9d7a1bb4fb5d3be0b57ef2cd5536f264cec8ffbafc29b03f1bf6bf28540ae4df81fccd7eeb4f490ac9f7d0514171544e9064b972444e50e00ae484f47e394164c88983abd75b4d41e4a729a8a4062c54c575aa8a13ab43d63406091ac405a631f2bf733ab35629a0cf510115e0e7a7ab0aec73516b05f2392e565d64f991204e46e91a1780fe4118ddecb7be570111f5a30a88a895ef8f28a0ca3528a0c9fb1550254301a576b26ed54f253ff553aca85c85f6c9ae3697596e3e756e286bb9f9224be32475895cf3dc5659109a37a167df5659509a37a5e7de5659309a37a3e7dd5659f099379fe756aa974089cc1fa5b32ad57f0c4637fbadefdffe47d433b6ffeded0d4cacd75dc3f63ff9fd6ab5fa23b57af021c06aa1563fb85a25e350bfd976bf5ea7ef3ac8fe4dbcc49c3079f2a6ebfcd6ea0af0735dad2be0cf73bdae403fbf15bb02fb2b5db33b592f12b50caf17797428d40ec5a3601f07f99bfdd633a8b65af6435be411d556b906d5a6bc5fb5dd65a8b6236fa1d96ab7bb3369372241415cbddd95f3d86b99d0498584db7e8e5dd259bfe4a7cfee50197582b844a5248953776264007051f956009f9b742ba0cf4bb615c8e723d90adcf3926b05f2f988b502f7ffb754cb7a188e382ad348a24c1d9169e4356c0555d3322d14396e6078b29ea9ceeed3ea8c91d1a791e47aea7bf680fe0205b980464cc8032b92aeee87b98c65647b929ca56bc1a1a70759d5dec176d26264066c0b49963c03d9f861e9883730cff1d58be3ba7d0fac69d8b1b7c0e29f1bbbb74897a217469700415025f0f6291115794a022097002851648990c004502582a2a81288ba6dded1cc35421f4449d43a6dc8cf9f26a4eeab96e94d1ec5555363ba3078e905f7cb6f525be8425e6bd242afb5f8fcb0686acc03cd2fdbd2930e94a707b3f3f96131214117f20143cfbcf9c4e2354e43743378e604b28f266dd68af9ed3721d385bcd91f884cc0b560c08de0aa653ee82f6d5357daf5558789e2c030075e8ff77b65c5583f76805e9e1ebc09d507cf4fbcc6f11cddd498de481007ebfe2d26e8c3faf0f971307f7e1a2c6483ee498fd559a7d561208fe81643b0c228ec07975c4bf82a58ec4c7a64c184ea6843d2f45f9a7049f3610e443c07329943ff9bd45eea2ff67c3e79244c597b0e73e8c673e006fd780e099c21cf77dbabe5ce7f0b2e5bb3177362f7c1cb533c8f90836a3c0f8a11c46f9315213c3f25faae68c8fcb6e1b8d9781b24f73ca2e9008ee0b4de8b3909207421cdc0dde7ebedf14f90eccb4f33fa923a503ec3bbdeaaee3d3f69fecb13e371abeaec65842a5cb3fe4d797c30610b2e26edfa42a2c400e6f96194be08216c6ab0151d3f8cc26318c02684f00b037fdb075429010dd12d9e69335d3a313aba2ba6dee4e567f80ab9db000ab3d6a836e43b628716347608c50e23688321cd6effd243beff75f900f5373bbd6767048d7d80e0969935377676cf3e185e519c3458b535584dc8b4f6c07aedd115bfc9cbdd082c9a11d9c1eba0af0b55219d5cf47720889ffb0cc98eccc376411b3055e1118c9ec52fe261fb906646e660f283385f44d6bb7c9c3458f5082c9e69ee81b54a8205832143bb021f2c3b2d46e386709972dea23b7c7b39686dec2d269504f7851e34bfedec5c9af1a0c232dd9dfd509c9626f068673f31ce0fcf270dd624022b60983db0c0fec81ab242e7289311e31d91d733ec21e3ba3061469c38181c657cc80edc01b714d9ac38ed25f3ca0ac245e3a4c19222b03486de036bd9a32bf538582373d8fe01585fc4ce4b26585c7f29d480d0cd629c6247af83f8c8498f2c59fcda67e323e72271d260c95181870cbb071691aa598cae89bc990596306cd362f368ad1134cea519c00a5f334e621530235ee46b1960f5e0a04f8badd70cb0ce11670facf01ebfc4f068d2837c12ac165ceea1aa861de99626ec5faf9bff7f00ef359a41f8c33a1bb669fe4fd8176078dc84b3617b309b43ee393a5edb2b087e81d171301bb6879c0d39101d6bb361bba959b0e7ae8f5be1f787c0841c84b416a63a1bb6b5e72ee42b0f8caefd160ae03f6ebeff2f0000ffff9511108b37660000');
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
);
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
INSERT INTO users VALUES(1,'01a2584c-0852-7552-a546-94f1438a5597','owner','','',NULL,'',1,1,NULL,0,NULL,NULL,'2026-12-09T00:55:07.602Z','2026-12-09T00:55:07.602Z',NULL,NULL,1,NULL,'01a2584c-07cd-721f-9789-2cf6fd34b469');
INSERT INTO users VALUES(2,'01a2584c-0ba6-7ba9-b49d-7cf0d1c27c1e','anna','','',X'2462cb5e5c28fb0e4b5f3816ea9c05a6d258171c30402e391289a055ef72a17978a28ba445c79d9d3213d016a4f54c588b52a711558072527e580e414b72189ec4476e92de23822f95190be303c1db412946d76ae0ad800b260e443d09c1aade2179c9ad9263671a15db932b050ede56ca56abdee632437404a8525cb7b8bfcb9569ae97256f2809cd2d80c15d9db0ff3b92a3bdee81ffbf5226a2be6174baa18214193c21176c825e35191b27239c5e55796155296c20c5116db63b1f137ea0','m=19456,t=2,p=1',2,5,NULL,0,NULL,NULL,'2026-12-09T00:55:08.454Z','2026-12-09T00:55:08.454Z',NULL,NULL,1,NULL,'01a2584c-07cd-721f-9789-2cf6fd34b469');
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
INSERT INTO roles VALUES(1,'01a2584c-0846-7c69-ba52-8c4a5ea127d8','owner','',1,0,'2026-12-09T00:55:07.468Z','2026-12-09T00:55:07.468Z',NULL,NULL,1,NULL,'01a2584c-07cd-721f-9789-2cf6fd34b469');
INSERT INTO roles VALUES(2,'01a2584c-0846-7cfe-8155-a5c7661fed38','manager','',1,0,'2026-12-09T00:55:07.468Z','2026-12-09T00:55:07.468Z',NULL,NULL,1,NULL,'01a2584c-07cd-721f-9789-2cf6fd34b469');
INSERT INTO roles VALUES(3,'01a2584c-0846-7d47-acff-5464ff6acc37','operator','',1,0,'2026-12-09T00:55:07.468Z','2026-12-09T00:55:07.468Z',NULL,NULL,1,NULL,'01a2584c-07cd-721f-9789-2cf6fd34b469');
INSERT INTO roles VALUES(4,'01a2584c-0846-7d84-b794-541d4eaa0221','guest','',1,0,'2026-12-09T00:55:07.468Z','2026-12-09T00:55:07.468Z',NULL,NULL,1,NULL,'01a2584c-07cd-721f-9789-2cf6fd34b469');
INSERT INTO roles VALUES(5,'01a2584c-0846-7dc0-ad15-4c2f73c29b34','viewer','',1,0,'2026-12-09T00:55:07.468Z','2026-12-09T00:55:07.468Z',NULL,NULL,1,NULL,'01a2584c-07cd-721f-9789-2cf6fd34b469');
INSERT INTO roles VALUES(6,'01a2584c-0846-7df9-a3f2-e219f6b854f6','integration','',1,0,'2026-12-09T00:55:07.468Z','2026-12-09T00:55:07.507Z',NULL,NULL,2,NULL,'01a2584c-07cd-721f-9789-2cf6fd34b469');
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
INSERT INTO cubes VALUES(1,'01a2584c-0851-76a6-8417-4a5060c8c650','KEQ0000100',1,'Fake Cube','127.0.0.1:36243',0,'','',0,'[]','env','','','','',NULL,NULL,'2026-12-09T00:55:07.601Z','2026-12-09T00:55:07.601Z',NULL,1,NULL,'01a2584c-07cd-721f-9789-2cf6fd34b469');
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
COMMIT;
