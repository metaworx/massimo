-- The store that massimo v0.18.0-alpha.4 (f5e1810a) wrote against the fake Cube,
-- made by tools/store-fixture/make.sh on 2026-12-18: a text dump
-- (sqlite3 .dump) that TestMigratesReleasedStores loads and migrates.
PRAGMA foreign_keys=OFF;
BEGIN TRANSACTION;
CREATE TABLE schema_version (
    version    INTEGER NOT NULL,   -- the migration applied
    min_reader INTEGER NOT NULL,   -- the oldest schema version a binary may be built for and still open this file
    applied_at TEXT    NOT NULL,
    applied_by TEXT    NOT NULL    -- the massimo version string
, down_sql TEXT);
INSERT INTO schema_version VALUES(1,1,'2026-12-18T20:17:37.860Z','massimo v0.18.0-alpha.4 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(2,1,'2026-12-18T20:17:37.868Z','massimo v0.18.0-alpha.4 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(3,1,'2026-12-18T20:17:37.869Z','massimo v0.18.0-alpha.4 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(4,1,'2026-12-18T20:17:37.871Z','massimo v0.18.0-alpha.4 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(5,1,'2026-12-18T20:17:37.875Z','massimo v0.18.0-alpha.4 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(6,1,'2026-12-18T20:17:37.875Z','massimo v0.18.0-alpha.4 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(7,1,'2026-12-18T20:17:37.877Z','massimo v0.18.0-alpha.4 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(8,1,'2026-12-18T20:17:37.877Z','massimo v0.18.0-alpha.4 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(9,1,'2026-12-18T20:17:37.882Z','massimo v0.18.0-alpha.4 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(10,1,'2026-12-18T20:17:37.883Z','massimo v0.18.0-alpha.4 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(11,1,'2026-12-18T20:17:37.886Z','massimo v0.18.0-alpha.4 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(12,1,'2026-12-18T20:17:37.888Z','massimo v0.18.0-alpha.4 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(13,1,'2026-12-18T20:17:37.894Z','massimo v0.18.0-alpha.4 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(14,1,'2026-12-18T20:17:37.903Z','massimo v0.18.0-alpha.4 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(15,1,'2026-12-18T20:17:37.904Z','massimo v0.18.0-alpha.4 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(16,1,'2026-12-18T20:17:37.905Z','massimo v0.18.0-alpha.4 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(17,1,'2026-12-18T20:17:37.906Z','massimo v0.18.0-alpha.4 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(18,1,'2026-12-18T20:17:37.906Z','massimo v0.18.0-alpha.4 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(19,1,'2026-12-18T20:17:37.910Z','massimo v0.18.0-alpha.4 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(20,1,'2026-12-18T20:17:37.913Z','massimo v0.18.0-alpha.4 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(21,1,'2026-12-18T20:17:37.920Z','massimo v0.18.0-alpha.4 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(22,1,'2026-12-18T20:17:37.920Z','massimo v0.18.0-alpha.4 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(23,1,'2026-12-18T20:17:37.922Z','massimo v0.18.0-alpha.4 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(24,24,'2026-12-18T20:17:38.068Z','massimo v0.18.0-alpha.4 (go1.26.12, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0024_raise.sql (AP StoreRaise v1.2, Block 3, D1-D;\n-- docs/store.md section 5, "Migrations"): massimo store downgrade runs\n-- it, with foreign keys off and checked before the commit, to take a file\n-- back to schema 23, which a binary built for any earlier version opens\n-- again. Every table has the text of schema 23 again, as\n-- migrations/store.sql held it, and every row a binary for 23 wrote comes\n-- back as it was; what the raised schema added is lost, and so is what\n-- schema 23 cannot hold. A table is made again by copying it to a TEMP\n-- table, dropping it and creating it under its own name and text, so that\n-- sqlite_master is that of schema 23 to the byte.\n--\n-- The losses, which downgrade_test.go (TestRaiseDownLosses) and\n-- docs/store.md ("Migrations") name by their numbers:\n--\n-- L1. log.real_user_id and audit.real_user_id go: who made a row where\n--     an integration acted for a linked user. An audit row keeps the\n--     integration and its user in detail (via, for).\n-- L2. user_identities: a removed identity (deleted_at) is deleted;\n--     updated_at, version and origin go.\n-- L3. An integration''s users are named <key>, <key>.system and\n--     <key>.<the subject''s first 8 characters> again, the whole subject\n--     where another of its users has those 8.\n-- L4. integrations.key is made from the name again, as the approval made\n--     it: where the name changed after the approval, or a -2 told it from\n--     another integration''s, it may differ; where a user that is no\n--     integration''s has that name, -<id> is added.\n-- L5. A removed user is named <name>-del-YYYYMMDD-HHNN of its removal\n--     again, -<id> added where another user removed in that minute, or\n--     one not removed, had that name first.\n-- L6. roles.uuid goes. Of several rows of one key (a role added again\n--     after its removal), the one not removed stays, else the newest\n--     removed; the others go with their capabilities.\n-- L7. cubes.proxy_virtual goes back into cube_options: a row for each\n--     Cube row with the option on, its updated_at and updated_by the\n--     Cube''s; a row with the option off is not made again.\n--\n-- Not lost (D15-C): of several rows of one serial (a Cube added again\n-- after its removal), the one not removed keeps the serial, else the\n-- newest removed; each other, removed, is named <serial>~<its id> in\n-- cubes.serial alone, so that schema 23''s UNIQUE (serial) holds, and\n-- keeps its log, backups, rooms, commands and audit rows. log.serial and\n-- the serials in JSON (log.data, audit.detail) are history and stay as\n-- written. A binary for 23 reads the Cubes not removed alone, and 0024\n-- takes the ~<id> off again.\n-- L8. tokens.revoked_at is deleted_at again, and the old deleted_at,\n--     which no release wrote, is NULL; commands.deleted_at, never\n--     written either, is NULL.\n--\n-- Without loss: the view events and its triggers, the backups'' files\n-- (x'''' for a tombstone), auth_providers.auto_domains comma-separated,\n-- the indexes of schema 23, and the sequences of backups and commands.\n-- What the up part did to the rows of schema 23 stays: the sources its\n-- fill gave rows of a binary before 0009, and the '''' it made of a\n-- last_level outside '''', view, control and admin.\n\n-- What the tables made again need, kept while they are dropped: the\n-- integrations'' keys, the names of the users, the role rows that go, the\n-- Cube rows renamed, and the sequences.\nCREATE TEMP TABLE down_keys (integration_id INTEGER PRIMARY KEY, key TEXT NOT NULL);\nWITH RECURSIVE\n    walk(id, rest, out) AS (\n        SELECT g.id, lower(g.name), '''' FROM integrations g\n        WHERE EXISTS (SELECT 1 FROM users u WHERE u.integration_id = g.id AND u.name = g.uuid || '':'')\n        UNION ALL\n        SELECT id, substr(rest, 2),\n               CASE WHEN substr(rest, 1, 1) BETWEEN ''a'' AND ''z'' OR substr(rest, 1, 1) BETWEEN ''0'' AND ''9'' THEN out || substr(rest, 1, 1)\n                    WHEN out <> '''' AND substr(out, -1) <> ''-'' THEN out || ''-''\n                    ELSE out END\n        FROM walk WHERE rest <> ''''),\n    base(id, key) AS (\n        SELECT id, CASE WHEN length(trim(out, ''-'')) > 40 THEN trim(substr(trim(out, ''-''), 1, 40), ''-'') ELSE trim(out, ''-'') END\n        FROM walk WHERE rest = ''''),\n    ranked(id, key, n) AS (\n        SELECT id, key, row_number() OVER (PARTITION BY key ORDER BY id)\n        FROM (SELECT id, CASE key WHEN '''' THEN ''integration'' ELSE key END AS key FROM base))\nINSERT INTO temp.down_keys (integration_id, key)\nSELECT id, CASE WHEN n = 1 THEN key ELSE key || ''-'' || n END FROM ranked;\nUPDATE temp.down_keys SET key = key || ''-'' || integration_id\nWHERE integration_id > (SELECT min(k.integration_id) FROM temp.down_keys k WHERE k.key = down_keys.key)\n   OR EXISTS (SELECT 1 FROM users u WHERE u.integration_id IS NULL AND u.name IN (down_keys.key, down_keys.key || ''.system''));\nINSERT INTO temp.down_keys (integration_id, key)\nSELECT id, ''request-'' || uuid FROM integrations WHERE id NOT IN (SELECT integration_id FROM temp.down_keys);\n\nCREATE TEMP TABLE down_users (user_id INTEGER PRIMARY KEY, integration_id INTEGER NOT NULL, kind TEXT NOT NULL, name TEXT NOT NULL);\nINSERT OR IGNORE INTO temp.down_users (user_id, integration_id, kind, name)\nSELECT u.id, g.id, ''own'', k.key FROM users u JOIN integrations g ON g.id = u.integration_id JOIN temp.down_keys k ON k.integration_id = g.id\nWHERE u.name = g.uuid || '':'';\nINSERT OR IGNORE INTO temp.down_users (user_id, integration_id, kind, name)\nSELECT u.id, g.id, ''system'', k.key || ''.system'' FROM users u JOIN integrations g ON g.id = u.integration_id JOIN temp.down_keys k ON k.integration_id = g.id\nWHERE u.name = g.uuid || '':system'';\nWITH ranked(user_id, integration_id, key, subject, n) AS (\n    SELECT i.real_user_id, i.integration_id, k.key, lower(i.subject),\n           row_number() OVER (PARTITION BY i.integration_id, substr(lower(i.subject), 1, 8) ORDER BY i.id)\n    FROM user_identities i JOIN temp.down_keys k ON k.integration_id = i.integration_id\n    WHERE i.real_user_id IS NOT NULL AND i.subject IS NOT NULL AND i.subject <> ''system'')\nINSERT OR IGNORE INTO temp.down_users (user_id, integration_id, kind, name)\nSELECT user_id, integration_id, ''user'', key || ''.'' || CASE WHEN n = 1 THEN substr(subject, 1, 8) ELSE subject END FROM ranked;\n\nCREATE TEMP TABLE down_names (user_id INTEGER PRIMARY KEY, name TEXT NOT NULL);\nINSERT INTO temp.down_names (user_id, name)\nSELECT u.id, coalesce(n.name, u.name) || CASE WHEN u.deleted_at IS NULL THEN '''' ELSE ''-del-'' || strftime(''%Y%m%d-%H%M'', u.deleted_at) END\nFROM users u LEFT JOIN temp.down_users n ON n.user_id = u.id;\nUPDATE temp.down_names SET name = name || ''-'' || user_id\nWHERE user_id IN (SELECT user_id FROM (\n    SELECT d.user_id, row_number() OVER (PARTITION BY d.name ORDER BY u.deleted_at IS NOT NULL, u.deleted_at, u.id) AS n\n    FROM temp.down_names d JOIN users u ON u.id = d.user_id) WHERE n > 1);\n\nCREATE TEMP TABLE down_roles (id INTEGER PRIMARY KEY, keep INTEGER NOT NULL);\nINSERT INTO temp.down_roles (id, keep)\nSELECT r.id, (SELECT k.id FROM roles k WHERE k.key = r.key ORDER BY k.deleted_at IS NOT NULL, k.deleted_at DESC, k.id DESC LIMIT 1) FROM roles r;\nDELETE FROM temp.down_roles WHERE id = keep;\n\nCREATE TEMP TABLE down_cubes (id INTEGER PRIMARY KEY);\nINSERT INTO temp.down_cubes (id)\nSELECT c.id FROM cubes c\nWHERE c.id <> (SELECT k.id FROM cubes k WHERE k.serial = c.serial ORDER BY k.deleted_at IS NOT NULL, k.deleted_at DESC, k.id DESC LIMIT 1);\n\nCREATE TEMP TABLE down_sequence AS SELECT name, seq FROM sqlite_sequence WHERE name IN (''backups'', ''commands'');\n\n-- D15-C: the other rows of a serial named <serial>~<id>, cubes.serial alone.\nUPDATE cubes SET serial = serial || ''~'' || id WHERE id IN (SELECT id FROM temp.down_cubes);\n\n-- L6: what the role rows that go leave.\nUPDATE users SET role_id = (SELECT keep FROM temp.down_roles WHERE id = users.role_id) WHERE role_id IN (SELECT id FROM temp.down_roles);\nUPDATE auth_providers SET auto_role_id = (SELECT keep FROM temp.down_roles WHERE id = auth_providers.auto_role_id)\nWHERE auto_role_id IN (SELECT id FROM temp.down_roles);\nDELETE FROM role_capabilities WHERE role_id IN (SELECT id FROM temp.down_roles);\n\n-- 12. auth_providers and commands (L8).\nCREATE TEMP TABLE down_rows AS SELECT * FROM auth_providers;\nDROP TABLE auth_providers;\nCREATE TABLE auth_providers (\n    id            INTEGER PRIMARY KEY,\n    uuid          TEXT    NOT NULL UNIQUE,\n    key           TEXT    NOT NULL,                -- in the routes, as a role''s key\n    name          TEXT    NOT NULL DEFAULT '''',     -- on the sign-in button; '''' shows the key\n    issuer        TEXT    NOT NULL,                -- https://…, its discovery under /.well-known/openid-configuration\n    client_id     TEXT    NOT NULL,\n    client_secret TEXT    NOT NULL DEFAULT '''',\n    scopes        TEXT    NOT NULL DEFAULT ''openid email profile'',\n    auto_create   INTEGER NOT NULL DEFAULT 0,      -- 1: a sign-in without an identity creates the user\n    auto_role_id  INTEGER REFERENCES roles (id),   -- the role of a user created so; NULL: viewer\n    auto_domains  TEXT    NOT NULL DEFAULT '''',     -- the e-mail domains it creates users for, comma-separated; '''': any\n    enabled       INTEGER NOT NULL DEFAULT 1,\n    created_at    TEXT    NOT NULL,\n    updated_at    TEXT    NOT NULL,\n    updated_by    INTEGER REFERENCES users (id),\n    version       INTEGER NOT NULL DEFAULT 1,\n    deleted_at    TEXT,\n    origin        TEXT    NOT NULL DEFAULT ''''\n, groups_claim TEXT NOT NULL DEFAULT ''groups'', allowed_groups TEXT NOT NULL DEFAULT ''[]'');\nINSERT INTO auth_providers (id, uuid, key, name, issuer, client_id, client_secret, scopes, auto_create, auto_role_id, auto_domains, enabled,\n                            created_at, updated_at, updated_by, version, deleted_at, origin, groups_claim, allowed_groups)\nSELECT p.id, p.uuid, p.key, p.name, p.issuer, p.client_id, p.client_secret, p.scopes, p.auto_create, p.auto_role_id,\n       (SELECT coalesce(group_concat(value, '',''), '''') FROM json_each(p.auto_domains)), p.enabled,\n       p.created_at, p.updated_at, p.updated_by, p.version, p.deleted_at, p.origin, p.groups_claim, p.allowed_groups\nFROM temp.down_rows p;\nDROP TABLE temp.down_rows;\nCREATE UNIQUE INDEX auth_providers_key ON auth_providers (key) WHERE deleted_at IS NULL;\n\nCREATE TEMP TABLE down_rows AS SELECT * FROM commands;\nDROP TABLE commands;\nCREATE TABLE "commands" (\n    id              INTEGER PRIMARY KEY AUTOINCREMENT,  -- never given out twice\n    uuid            TEXT    NOT NULL UNIQUE,\n    parent_id       INTEGER REFERENCES commands (id) ON DELETE CASCADE,  -- a step''s request\n    cube_id         INTEGER REFERENCES cubes (id),\n    user_id         INTEGER REFERENCES users (id),                       -- NULL: no authentication, or the server itself\n    token_id        INTEGER REFERENCES tokens (id),\n    idempotency_key TEXT    NOT NULL DEFAULT '''',   -- the client''s Idempotency-Key; '''' after 24 hours\n    action          TEXT    NOT NULL,              -- as audit.action; ''step'' for a step\n    target          TEXT    NOT NULL DEFAULT '''',   -- ''device:0abc12'', ''room:3'', ''user:anna''\n    request         TEXT    NOT NULL DEFAULT ''{}'', -- JSON: the method, the path, the body (secrets removed) and its hash; a step: its key and lines\n    state           TEXT    NOT NULL CHECK (state IN (''queued'', ''sent'', ''acknowledged'', ''failed'', ''dropped'')),\n    status          INTEGER NOT NULL DEFAULT 0,    -- the HTTP status answered; 0 while running, and for a step\n    result          TEXT    NOT NULL DEFAULT ''{}'', -- JSON: the response body; a step: discarded, the budget, the error\n    created_at      TEXT    NOT NULL,\n    updated_at      TEXT    NOT NULL,\n    finished_at     TEXT,\n    version         INTEGER NOT NULL DEFAULT 1,\n    deleted_at      TEXT,\n    origin          TEXT    NOT NULL DEFAULT ''''\n);\nINSERT INTO commands (id, uuid, parent_id, cube_id, user_id, token_id, idempotency_key, action, target, request, state, status, result,\n                      created_at, updated_at, finished_at, version, deleted_at, origin)\nSELECT id, uuid, parent_id, cube_id, user_id, token_id, idempotency_key, action, target, request, state, status, result,\n       created_at, updated_at, finished_at, version, NULL, origin\nFROM temp.down_rows;\nDROP TABLE temp.down_rows;\nCREATE INDEX commands_cube_time ON commands (cube_id, created_at);\nCREATE INDEX commands_key ON commands (user_id, idempotency_key);\nCREATE INDEX commands_parent ON commands (parent_id);\nCREATE INDEX commands_pending ON commands (state, created_at) WHERE state IN (''queued'', ''sent'');\n\n-- 11. tokens (L8).\nCREATE TEMP TABLE down_rows AS SELECT * FROM tokens;\nDROP TABLE tokens;\nCREATE TABLE tokens (\n    id             INTEGER PRIMARY KEY,\n    uuid           TEXT    NOT NULL UNIQUE,\n    user_id        INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,\n    kind           TEXT    NOT NULL CHECK (kind IN (''session'', ''api'')),\n    hash           TEXT    NOT NULL UNIQUE,      -- SHA-256 of the token, hex; the token itself is never stored\n    label          TEXT    NOT NULL DEFAULT '''',  -- ''MASSIMO_API_TOKEN'', ''Loxone'', ''Firefox on the laptop''\n    created_at     TEXT    NOT NULL,\n    expires_at     TEXT,                         -- NULL: never (API keys); sessions: moved on every use\n    last_used_at   TEXT,\n    last_used_from TEXT    NOT NULL DEFAULT '''',  -- the client''s address\n    revoked_at     TEXT,\n    version        INTEGER NOT NULL DEFAULT 1,\n    deleted_at     TEXT,\n    origin         TEXT    NOT NULL DEFAULT ''''\n);\nINSERT INTO tokens (id, uuid, user_id, kind, hash, label, created_at, expires_at, last_used_at, last_used_from, revoked_at, version, deleted_at, origin)\nSELECT id, uuid, user_id, kind, hash, label, created_at, expires_at, last_used_at, last_used_from, deleted_at, version, NULL, origin\nFROM temp.down_rows;\nDROP TABLE temp.down_rows;\nCREATE INDEX tokens_user ON tokens (user_id);\n\n-- 10. cubes and cube_options (L7).\nCREATE TABLE cube_options (\n    cube_id       INTEGER PRIMARY KEY REFERENCES cubes (id) ON DELETE CASCADE,\n    proxy_virtual INTEGER NOT NULL DEFAULT 0,\n    updated_at    TEXT    NOT NULL,\n    updated_by    INTEGER REFERENCES users (id)\n);\nINSERT INTO cube_options (cube_id, proxy_virtual, updated_at, updated_by)\nSELECT id, 1, updated_at, updated_by FROM cubes WHERE proxy_virtual = 1;\nCREATE TEMP TABLE down_rows AS SELECT * FROM cubes;\nDROP TABLE cubes;\nCREATE TABLE cubes (\n    id                 INTEGER PRIMARY KEY,\n    uuid               TEXT    NOT NULL UNIQUE,\n    serial             TEXT    NOT NULL,              -- upper case, as printed on the Cube\n    configured         INTEGER NOT NULL DEFAULT 1,    -- 0: found by discovery, or removed; not served\n    name               TEXT    NOT NULL DEFAULT '''',\n    address            TEXT    NOT NULL DEFAULT '''',   -- host[:port]; '''' with follow_discovery: from discovery\n    follow_discovery   INTEGER NOT NULL DEFAULT 0,    -- the address follows the Cube''s discovery answers\n    proxy_address      TEXT    NOT NULL DEFAULT '''',   -- the server''s listener for this Cube, host[:port]; '''' = :62910 with a single Cube, none with several\n    proxy_serial       TEXT    NOT NULL DEFAULT '''',   -- the serial used in discovery replies; '''' = the Cube''s\n    hidden             TEXT    NOT NULL DEFAULT ''[]'', -- JSON list of radio addresses, as _IGNORE\n    source             TEXT    NOT NULL DEFAULT ''env'' CHECK (source IN (''env'', ''ui'', ''discovery'', ''flag'')),\n    -- what discovery reported last, for GET /api/v1/cubes\n    mac                TEXT    NOT NULL DEFAULT '''',\n    rf_address         TEXT    NOT NULL DEFAULT '''',\n    firmware           TEXT    NOT NULL DEFAULT '''',\n    discovered_address TEXT    NOT NULL DEFAULT '''',\n    first_seen         TEXT,\n    last_seen          TEXT,\n    created_at         TEXT    NOT NULL,\n    updated_at         TEXT    NOT NULL,\n    updated_by         INTEGER REFERENCES users (id),\n    version            INTEGER NOT NULL DEFAULT 1,\n    deleted_at         TEXT,\n    origin             TEXT    NOT NULL DEFAULT '''',\n    UNIQUE (serial)\n);\nINSERT INTO cubes (id, uuid, serial, configured, name, address, follow_discovery, proxy_address, proxy_serial, hidden, source,\n                   mac, rf_address, firmware, discovered_address, first_seen, last_seen, created_at, updated_at, updated_by, version, deleted_at, origin)\nSELECT id, uuid, serial, configured, name, address, follow_discovery, proxy_address, proxy_serial, hidden, source,\n       mac, rf_address, firmware, discovered_address, first_seen, last_seen, created_at, updated_at, updated_by, version, deleted_at, origin\nFROM temp.down_rows;\nDROP TABLE temp.down_rows;\n\n-- 9. roles (L6).\nCREATE TEMP TABLE down_rows AS SELECT * FROM roles WHERE id NOT IN (SELECT id FROM temp.down_roles);\nDROP TABLE roles;\nCREATE TABLE roles (\n    id         INTEGER PRIMARY KEY,\n    key        TEXT    NOT NULL,              -- ''owner'', ''manager'', ''operator'', ''guest'', ''viewer'', ''integration'', or the key of a created role\n    name       TEXT    NOT NULL DEFAULT '''',   -- display name; '''' shows the key''s translated default\n    builtin    INTEGER NOT NULL DEFAULT 0,    -- 1: seeded; owner is builtin and immutable\n    disabled   INTEGER NOT NULL DEFAULT 0,\n    created_at TEXT    NOT NULL,\n    updated_at TEXT    NOT NULL,\n    updated_by INTEGER REFERENCES users (id),\n    created_by INTEGER REFERENCES users (id),\n    version    INTEGER NOT NULL DEFAULT 1,    -- a role replicates with its set; a change of the set bumps it\n    deleted_at TEXT,\n    origin     TEXT    NOT NULL DEFAULT '''',   -- node.id of the node that made the last change\n    UNIQUE (key)\n);\nINSERT INTO roles (id, key, name, builtin, disabled, created_at, updated_at, updated_by, created_by, version, deleted_at, origin)\nSELECT id, key, name, builtin, disabled, created_at, updated_at, updated_by, created_by, version, deleted_at, origin FROM temp.down_rows;\nDROP TABLE temp.down_rows;\n\n-- 8. users (L3, L5).\nCREATE TEMP TABLE down_rows AS SELECT * FROM users;\nDROP TABLE users;\nCREATE TABLE users (\n    id            INTEGER PRIMARY KEY,\n    uuid          TEXT    NOT NULL UNIQUE,\n    name          TEXT    NOT NULL,              -- the login name, lower case\n    display_name  TEXT    NOT NULL DEFAULT '''',\n    password_hash TEXT    NOT NULL DEFAULT '''',   -- argon2id in PHC string form; '''' = no password login (keys only)\n    role_id       INTEGER NOT NULL REFERENCES roles (id),\n    disabled      INTEGER NOT NULL DEFAULT 0,\n    expires_at    TEXT,                          -- guests: disabled from this time on\n    invited_by    INTEGER REFERENCES users (id),\n    created_at    TEXT    NOT NULL,\n    updated_at    TEXT    NOT NULL,\n    updated_by    INTEGER REFERENCES users (id),\n    last_login_at TEXT,\n    version       INTEGER NOT NULL DEFAULT 1,\n    deleted_at    TEXT,\n    origin        TEXT    NOT NULL DEFAULT '''', auth_version INTEGER NOT NULL DEFAULT 1, opaque_record BLOB, opaque_ksf TEXT NOT NULL DEFAULT '''',\n    UNIQUE (name)\n);\nINSERT INTO users (id, uuid, name, display_name, password_hash, role_id, disabled, expires_at, invited_by, created_at, updated_at, updated_by,\n                   last_login_at, version, deleted_at, origin, auth_version, opaque_record, opaque_ksf)\nSELECT u.id, u.uuid, n.name, u.display_name, u.password_hash, u.role_id, u.disabled, u.expires_at, u.invited_by, u.created_at, u.updated_at, u.updated_by,\n       u.last_login_at, u.version, u.deleted_at, u.origin, u.auth_version, u.opaque_record, u.opaque_ksf\nFROM temp.down_rows u JOIN temp.down_names n ON n.user_id = u.id;\nDROP TABLE temp.down_rows;\n\n-- 7. user_identities (L2).\nCREATE TEMP TABLE down_rows AS SELECT * FROM user_identities WHERE deleted_at IS NULL;\nDROP TABLE user_identities;\nCREATE TABLE "user_identities" (\n    id               INTEGER PRIMARY KEY,\n    uuid             TEXT    NOT NULL UNIQUE,\n    user_id          INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,\n    provider_id      INTEGER REFERENCES auth_providers (id) ON DELETE CASCADE,\n    integration_id   INTEGER REFERENCES integrations (id) ON DELETE CASCADE,\n    subject          TEXT,                             -- the provider''s sub, the integration''s user id, or system; NULL until a sign-in binds an e-mail\n    email            TEXT    NOT NULL DEFAULT '''',      -- lower case: the e-mail assigned, or the one of the sign-in that bound it\n    created_at       TEXT    NOT NULL,\n    created_by       INTEGER REFERENCES users (id),\n    bound_at         TEXT,\n    last_used_at     TEXT,\n    name             TEXT    NOT NULL DEFAULT '''',\n    username         TEXT    NOT NULL DEFAULT '''',\n    groups           TEXT    NOT NULL DEFAULT ''[]'',\n    own_user_id      INTEGER REFERENCES users (id),   -- an integration''s: the user made at its first call, kept when linked\n    system_generated INTEGER NOT NULL DEFAULT 0,      -- an integration''s own system user (Home Assistant''s Supervisor, Cloud, …)\n    last_level       TEXT    NOT NULL DEFAULT '''',     -- the level of its last call, for display\n    CHECK ((provider_id IS NULL) <> (integration_id IS NULL))\n);\nINSERT INTO user_identities (id, uuid, user_id, provider_id, integration_id, subject, email, created_at, created_by, bound_at, last_used_at,\n                             name, username, groups, own_user_id, system_generated, last_level)\nSELECT id, uuid, effective_user_id, provider_id, integration_id, subject, email, created_at, created_by, bound_at, last_used_at,\n       name, username, groups, real_user_id, system_generated, last_level\nFROM temp.down_rows;\nDROP TABLE temp.down_rows;\nCREATE UNIQUE INDEX user_identities_email ON user_identities (provider_id, email) WHERE subject IS NULL AND provider_id IS NOT NULL;\nCREATE UNIQUE INDEX user_identities_subject ON user_identities (provider_id, subject) WHERE subject IS NOT NULL AND provider_id IS NOT NULL;\nCREATE UNIQUE INDEX user_identities_integration ON user_identities (integration_id, subject) WHERE integration_id IS NOT NULL;\nCREATE INDEX user_identities_user ON user_identities (user_id);\n\n-- 6. integrations (L4).\nCREATE TEMP TABLE down_rows AS SELECT * FROM integrations;\nDROP TABLE integrations;\nCREATE TABLE integrations (\n    id               INTEGER PRIMARY KEY,\n    uuid             TEXT    NOT NULL UNIQUE,\n    kind             TEXT    NOT NULL CHECK (kind IN (''homeassistant'')),\n    key              TEXT    NOT NULL,                -- in user names and routes: lower case, from the name\n    name             TEXT    NOT NULL DEFAULT '''',     -- the installation''s name (Home Assistant''s location_name)\n    instance_id      TEXT    NOT NULL DEFAULT '''',     -- the installation id as accepted by the owner (32 hex)\n    pending_instance TEXT    NOT NULL DEFAULT '''',     -- an installation id seen and not accepted yet\n    url              TEXT    NOT NULL DEFAULT '''',     -- the installation''s address, for display\n    app_version      TEXT    NOT NULL DEFAULT '''',     -- the installation''s version, for display\n    max_caps         TEXT    NOT NULL DEFAULT ''[]'',   -- JSON list: the key''s maximum, within the role integration\n    user_id          INTEGER REFERENCES users (id),   -- the integration''s own user, holding its key\n    system_user_id   INTEGER REFERENCES users (id),   -- the user "system": calls no user started\n    state            TEXT    NOT NULL DEFAULT ''pending'' CHECK (state IN (''pending'', ''active'', ''disabled'', ''refused'')),\n    request_code     TEXT    NOT NULL DEFAULT '''',     -- the short code both sides show while pending\n    request_expires  TEXT,                            -- a pending request''s end\n    request_remote   TEXT    NOT NULL DEFAULT '''',     -- the address the request came from\n    key_issued_at    TEXT,                            -- when its key was handed out\n    merged_into      INTEGER REFERENCES integrations (id),  -- a request the owner attached to an integration it was before\n    created_at       TEXT    NOT NULL,\n    updated_at       TEXT    NOT NULL,\n    updated_by       INTEGER REFERENCES users (id),\n    version          INTEGER NOT NULL DEFAULT 1,\n    deleted_at       TEXT,\n    origin           TEXT    NOT NULL DEFAULT ''''\n);\nINSERT INTO integrations (id, uuid, kind, key, name, instance_id, pending_instance, url, app_version, max_caps, user_id, system_user_id, state,\n                          request_code, request_expires, request_remote, key_issued_at, merged_into, created_at, updated_at, updated_by, version, deleted_at, origin)\nSELECT g.id, g.uuid, g.kind, k.key, g.name, g.instance_id, g.pending_instance, g.url, g.app_version, g.max_caps,\n       (SELECT u.user_id FROM temp.down_users u WHERE u.integration_id = g.id AND u.kind = ''own''),\n       (SELECT u.user_id FROM temp.down_users u WHERE u.integration_id = g.id AND u.kind = ''system''), g.state,\n       g.request_code, g.request_expires_at, g.request_remote, g.key_issued_at, g.merged_into, g.created_at, g.updated_at, g.updated_by, g.version, g.deleted_at, g.origin\nFROM temp.down_rows g JOIN temp.down_keys k ON k.integration_id = g.id;\nDROP TABLE temp.down_rows;\nCREATE UNIQUE INDEX integrations_key ON integrations (key) WHERE deleted_at IS NULL;\n\n-- 4. The log and the audit (L1).\nDROP INDEX log_real_user;\nALTER TABLE log DROP COLUMN real_user_id;\nALTER TABLE log RENAME COLUMN effective_user_id TO user_id;\nDROP INDEX audit_real_user;\nDROP INDEX audit_user;\nALTER TABLE audit DROP COLUMN real_user_id;\nALTER TABLE audit RENAME COLUMN effective_user_id TO user_id;\nCREATE INDEX audit_user ON audit (user_id, time);\n\n-- 3. backups.\nCREATE TEMP TABLE down_rows AS SELECT b.*, d.data AS data FROM backups b LEFT JOIN backup_data d ON d.id = b.id;\nDROP TABLE backup_data;\nDROP TABLE backups;\nCREATE TABLE "backups" (\n    id         INTEGER PRIMARY KEY AUTOINCREMENT,  -- never given out twice\n    uuid       TEXT    NOT NULL UNIQUE,\n    cube_id    INTEGER NOT NULL REFERENCES cubes (id) ON DELETE CASCADE,\n    taken_at   TEXT    NOT NULL,\n    reason     TEXT    NOT NULL CHECK (reason IN (''auto'', ''manual'', ''before_restore'', ''upload'')),\n    format     TEXT    NOT NULL CHECK (format IN (''json'', ''yaml'')),\n    tool       TEXT    NOT NULL DEFAULT '''',      -- backup.File.Tool, the version that took it\n    size       INTEGER NOT NULL,                 -- bytes before compression\n    sha256     TEXT    NOT NULL,                 -- of the file before compression\n    body       BLOB    NOT NULL,                 -- the backup file, gzip; empty in a tombstone\n    user_id    INTEGER REFERENCES users (id),    -- who asked, for manual, before_restore and upload\n    note       TEXT    NOT NULL DEFAULT '''',\n    version    INTEGER NOT NULL DEFAULT 1,\n    deleted_at TEXT,\n    origin     TEXT    NOT NULL DEFAULT ''''\n);\nINSERT INTO backups (id, uuid, cube_id, taken_at, reason, format, tool, size, sha256, body, user_id, note, version, deleted_at, origin)\nSELECT id, uuid, cube_id, taken_at, reason, format, tool, size, sha256, coalesce(data, x''''), user_id, note, version, deleted_at, origin\nFROM temp.down_rows;\nDROP TABLE temp.down_rows;\nCREATE INDEX backups_cube_time ON backups (cube_id, taken_at);\n\n-- The sequences, which the tables made again start at their highest id.\nDELETE FROM sqlite_sequence WHERE name IN (''backups'', ''commands'');\nINSERT INTO sqlite_sequence (name, seq) SELECT name, seq FROM temp.down_sequence;\n\n-- 1. The view and its triggers, as 0014 made them.\nCREATE VIEW events AS\nSELECT id, uuid, cube_id, time, kind, source, level, device, serial, user_id, data FROM log;\nCREATE TRIGGER events_insert INSTEAD OF INSERT ON events\nBEGIN\n    INSERT INTO log (id, uuid, cube_id, time, kind, source, level, device, serial, user_id, data)\n    VALUES (NEW.id, NEW.uuid, NEW.cube_id, NEW.time, NEW.kind, coalesce(NEW.source, ''''), coalesce(NEW.level, 0),\n            coalesce(NEW.device, ''''), coalesce(NEW.serial, ''''), NEW.user_id, NEW.data);\nEND;\nCREATE TRIGGER events_update INSTEAD OF UPDATE ON events\nBEGIN\n    UPDATE log SET uuid = NEW.uuid, cube_id = NEW.cube_id, time = NEW.time, kind = NEW.kind, source = NEW.source,\n                   level = NEW.level, device = NEW.device, serial = NEW.serial, user_id = NEW.user_id, data = NEW.data\n    WHERE id = OLD.id;\nEND;\nCREATE TRIGGER events_delete INSTEAD OF DELETE ON events\nBEGIN\n    DELETE FROM log WHERE id = OLD.id;\nEND;\n\nDROP TABLE temp.down_keys;\nDROP TABLE temp.down_users;\nDROP TABLE temp.down_names;\nDROP TABLE temp.down_roles;\nDROP TABLE temp.down_cubes;\nDROP TABLE temp.down_sequence;\n','\n',char(10)));
INSERT INTO schema_version VALUES(25,24,'2026-12-18T20:17:38.076Z','massimo v0.18.0-alpha.4 (go1.26.12, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0025_token_parent.sql (AP MobileApp v1.1, Block 8;\n-- docs/store.md section 5, "Migrations"): massimo store downgrade runs\n-- it to take a file back to schema 24. It loses what 0025 added, and\n-- only that: which key made a session. A session made from a key lives\n-- on as a session of a sign-in does, and revoking its key no longer ends\n-- it; it is listed and revoked under its user''s tokens.\nDROP INDEX tokens_parent;\nALTER TABLE tokens DROP COLUMN parent_id;\n','\n',char(10)));
INSERT INTO schema_version VALUES(26,24,'2026-12-18T20:17:38.077Z','massimo v0.18.0-alpha.4 (go1.26.12, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0026_backup_pending.sql (AP BackupWatch v1.0, Block\n-- 1; docs/store.md section 5, "Migrations"): massimo store downgrade\n-- runs it to take a file back to schema 25. It loses what 0026 added,\n-- and only that: the windows of a Cube''s pending automatic backup. The\n-- binary of 25 starts them again at its first look, as every start did\n-- before 0026.\nDROP TABLE backup_pending;\n','\n',char(10)));
INSERT INTO schema_version VALUES(100,24,'2026-12-18T20:17:38.079Z','massimo v0.18.0-alpha.4 (go1.26.12, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0100_token_revoke.sql (AP MobileApp v1.6, Block 21;\n-- docs/store.md section 5, "Migrations"): massimo store downgrade runs\n-- it to take a file back to schema 26. It loses what 0100 added, and\n-- only that: each token''s revoke code. A code a client still posts then\n-- ends nothing, and the client falls back to ending its token at its\n-- next sign-in.\nDROP INDEX tokens_revoke;\nALTER TABLE tokens DROP COLUMN revoke_hash;\n','\n',char(10)));
INSERT INTO schema_version VALUES(101,24,'2026-12-18T20:17:38.081Z','massimo v0.18.0-alpha.4 (go1.26.12, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0101_token_maker.sql (AP KeyLife v1.0, Block 2;\n-- docs/store.md section 5, "Migrations"): massimo store downgrade runs\n-- it to take a file back to schema 100. It loses what 0101 added, and\n-- only that: which key made a key. A key made by a key lives on as one\n-- made by a session does, and revoking its maker no longer revokes it;\n-- it is listed and revoked under its user''s tokens.\nDROP INDEX tokens_made_by;\nALTER TABLE tokens DROP COLUMN made_by;\n','\n',char(10)));
INSERT INTO schema_version VALUES(102,24,'2026-12-18T20:17:38.082Z','massimo v0.18.0-alpha.4 (go1.26.12, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0102_token_idle.sql (AP KeyLife v1.0, Block 3;\n-- docs/store.md section 5, "Migrations"): massimo store downgrade runs\n-- it to take a file back to schema 101. It loses what 0102 added, and\n-- only that: which keys were kept from the idle limit. A binary of 101\n-- knows no idle limit, so no key ends by it there; a binary of 102 or\n-- later that opens the file again holds every key to the limit.\nALTER TABLE tokens DROP COLUMN idle_exempt;\n','\n',char(10)));
INSERT INTO schema_version VALUES(103,24,'2026-12-18T20:17:38.084Z','massimo v0.18.0-alpha.4 (go1.26.12, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0103_server_backups.sql (AP ServerBackup v1.0, Block\n-- 2; docs/store.md section 5, "Migrations"): massimo store downgrade\n-- runs it to take a file back to schema 102. It loses what 0103 added,\n-- and only that: the catalogue of the server''s backups, their keys and\n-- targets, and the capabilities backup.server and backup.retry of every\n-- role. The backups'' files stay where they are, and a later 0103 finds\n-- them again by a scan of the target added anew.\nDROP TABLE server_backup_copies;\nDROP TABLE server_backups;\nDROP TABLE server_backup_targets;\nDROP TABLE server_backup_keys;\nDELETE FROM role_capabilities WHERE capability IN (''backup.server'', ''backup.retry'');\n','\n',char(10)));
INSERT INTO schema_version VALUES(104,24,'2026-12-18T20:17:38.088Z','massimo v0.18.0-alpha.4 (go1.26.12, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0104_push_identity.sql (AP IntegrationLeftovers v1.0,\n-- Block 1; docs/store.md section 5, "Migrations"): massimo store\n-- downgrade runs it to take a file back to schema 103. It loses what\n-- 0104 added, and only that: which identity and which installation made\n-- a push subscription through an integration. The row stays, and a\n-- binary of 103 sends to it by its own rule, as before 0104; the rows\n-- 0104 removed stay removed.\nDROP INDEX push_subscriptions_identity;\nALTER TABLE push_subscriptions DROP COLUMN instance_id;\nALTER TABLE push_subscriptions DROP COLUMN identity_id;\n','\n',char(10)));
INSERT INTO schema_version VALUES(105,24,'2026-12-18T20:17:38.088Z','massimo v0.18.0-alpha.4 (go1.26.12, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0105_notifications_capability.sql (AP\n-- IntegrationLeftovers v1.1, Block 4; docs/store.md section 5,\n-- "Migrations"): massimo store downgrade runs it to take a file back to\n-- schema 104. It removes notifications from every role''s set, from every\n-- integration''s maximum, the list''s other entries kept in their order,\n-- and from the capabilities disabled for every role; it loses which\n-- roles, maxima and switch-offs held it, and only that. A binary of 104\n-- notifies by preferences, as before 0105.\nDELETE FROM role_capabilities WHERE capability = ''notifications'';\nUPDATE integrations SET max_caps = (\n    SELECT json_group_array(value ORDER BY key) FROM json_each(integrations.max_caps) WHERE value <> ''notifications'')\nWHERE EXISTS (SELECT 1 FROM json_each(integrations.max_caps) WHERE value = ''notifications'');\nDELETE FROM capabilities_disabled WHERE capability = ''notifications'';\n','\n',char(10)));
INSERT INTO schema_version VALUES(106,24,'2026-12-18T20:17:38.090Z','massimo v0.18.0-alpha.4 (go1.26.12, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0106_token_secret_at.sql (AP KeyLife v1.2, Block 8;\n-- docs/store.md section 5, "Migrations"): massimo store downgrade runs\n-- it to take a file back to schema 105. It loses what 0106 added, and\n-- only that: when each key last took a new secret. A binary of 105\n-- counts the idle clock from a key''s last use or its making alone.\nALTER TABLE tokens DROP COLUMN secret_at;\n','\n',char(10)));
INSERT INTO schema_version VALUES(107,24,'2026-12-18T20:17:38.097Z','massimo v0.18.0-alpha.4 (go1.26.12, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0107_server_backup_errors.sql (AP ErrorCauses v1.0,\n-- Block 3; docs/store.md section 5, "Migrations"): massimo store\n-- downgrade runs it to take a file back to schema 106. It loses what\n-- 0107 added, and only that: the codes and the params of the server\n-- backups'' and their copies'' errors. The errors'' texts stay, which a\n-- binary of 106 shows, and a binary of 107 that opens the file again\n-- shows them alone.\nALTER TABLE server_backups DROP COLUMN error_code;\nALTER TABLE server_backups DROP COLUMN error_params;\nALTER TABLE server_backup_copies DROP COLUMN error_code;\nALTER TABLE server_backup_copies DROP COLUMN error_params;\n','\n',char(10)));
INSERT INTO schema_version VALUES(108,24,'2026-12-18T20:17:38.100Z','massimo v0.18.0-alpha.4 (go1.26.12, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0108_token_from.sql (AP KeyLife v1.3, Block 11;\n-- docs/store.md section 5, "Migrations"): massimo store downgrade runs\n-- it to take a file back to schema 107. It loses what 0108 added, and\n-- only that: each key''s list of addresses and each integration''s list\n-- for its key, so every key is let in from anywhere again.\nALTER TABLE tokens DROP COLUMN allowed_from;\nALTER TABLE integrations DROP COLUMN key_from;\n','\n',char(10)));
INSERT INTO schema_version VALUES(109,24,'2026-12-18T20:17:38.105Z','massimo v0.18.0-alpha.4 (go1.26.12, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0109_token_manages.sql (AP KeyLife v1.3, Block 12;\n-- docs/store.md section 5, "Migrations"): massimo store downgrade runs\n-- it to take a file back to schema 108. It loses what 0109 added, and\n-- only that: which keys manage other users without the password.\nALTER TABLE tokens DROP COLUMN manages_users;\n','\n',char(10)));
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
INSERT INTO tokens VALUES(1,'01a28acd-9341-79e2-96a3-0265111e1597',1,'api','3dbd5e608845edf5f2de485da50c0a11655a49b1b5a2188168036453ab3f1b64','MASSIMO_API_TOKEN','2026-12-18T20:17:38.113Z',NULL,'2026-12-18T20:17:38.284Z','127.0.0.1',NULL,1,'01a28acd-9244-77d1-a7e0-80ec29475306',NULL,NULL,NULL,0,NULL,NULL,0);
INSERT INTO tokens VALUES(2,'01a28acd-97fd-79c5-8a67-a6e733132320',2,'api','cc32693e214c09874de9a7fcb7540cd8efc994b25cfe1d05e5e842d1d4050878','fixture','2026-12-18T20:17:39.325Z',NULL,'2026-12-18T20:17:39.386Z','127.0.0.1',NULL,1,'01a28acd-9244-77d1-a7e0-80ec29475306',NULL,'7fdc1218119bae5ef90c56ecdf04ce473c1853518918c0c15daa18a27588cce9',NULL,0,NULL,NULL,0);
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
INSERT INTO settings VALUES('node.id','"01a28acd-9244-77d1-a7e0-80ec29475306"','2026-12-18T20:17:37.860Z',NULL,1,NULL,'01a28acd-9244-77d1-a7e0-80ec29475306');
INSERT INTO settings VALUES('tenant.id','"01a28acd-9244-77dc-8013-e405692569d0"','2026-12-18T20:17:37.860Z',NULL,1,NULL,'01a28acd-9244-77d1-a7e0-80ec29475306');
INSERT INTO settings VALUES('log.server_version','"v0.18.0-alpha.4"','2026-12-18T20:17:38.140Z',NULL,1,NULL,'01a28acd-9244-77d1-a7e0-80ec29475306');
INSERT INTO settings VALUES('stale_after','"36h"','2026-12-18T20:17:38.372Z',1,1,NULL,'01a28acd-9244-77d1-a7e0-80ec29475306');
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
INSERT INTO audit VALUES(1,'01a28acd-9447-7380-971c-08788d59c110','2026-12-18T20:17:38.365Z',1,1,'127.0.0.1','settings.update',NULL,'','{"body":{"stale_after":"36h"},"bytes":22,"method":"PUT","ms":9,"path":"/api/v1/settings","status":200}','ok',1,1);
INSERT INTO audit VALUES(2,'01a28acd-947e-7802-9f64-a08bea5958ea','2026-12-18T20:17:38.427Z',1,1,'127.0.0.1','setpoint',1,'room:1','{"body":{"mode":"manual","temp":21.5},"bytes":32,"method":"PUT","ms":2,"path":"/api/v1/cubes/KEQ0000100/devices/000001/setpoint","status":200}','ok',2,1);
INSERT INTO audit VALUES(3,'01a28acd-9547-764b-b4a3-f107c27f7d35','2026-12-18T20:17:38.490Z',1,1,'127.0.0.1','setpoint',1,'room:5','{"body":{"mode":"manual","temp":20},"bytes":30,"method":"PUT","ms":140,"path":"/api/v1/cubes/KEQ0000100/rooms/5/setpoint","status":200}','ok',4,1);
INSERT INTO audit VALUES(4,'01a28acd-961c-79f6-90ef-a640fa5a1a92','2026-12-18T20:17:38.653Z',1,1,'127.0.0.1','room.rename',1,'room:5','{"body":{"name":"Fixture room"},"bytes":24,"method":"PUT","ms":187,"path":"/api/v1/cubes/KEQ0000100/rooms/5","status":200}','ok',6,1);
INSERT INTO audit VALUES(5,'01a28acd-96eb-729f-9fce-9a2f6db59b1b','2026-12-18T20:17:38.885Z',1,1,'127.0.0.1','backup.take',1,'cube:KEQ0000100','{"body":{},"bytes":2,"method":"POST","ms":165,"path":"/api/v1/cubes/KEQ0000100/backups","status":201}','ok',8,1);
INSERT INTO audit VALUES(6,'01a28acd-97c9-7a1a-bc2e-9bb58cbdac16','2026-12-18T20:17:39.273Z',NULL,NULL,'cli','user.add',NULL,'user:anna','{"password":true,"role":"viewer"}','ok',NULL,NULL);
INSERT INTO audit VALUES(7,'01a28acd-9809-7778-b22f-a9378391e984','2026-12-18T20:17:39.337Z',NULL,NULL,'cli','token.add',NULL,'token:2','{"label":"fixture","user":"anna"}','ok',NULL,NULL);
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
INSERT INTO backups VALUES(1,'01a28acd-96e6-72ac-a4bb-4047ff73d3a8',1,'2026-12-18T20:17:39.045Z','manual','json','massimo v0.18.0-alpha.4 (go1.26.12, linux/amd64)',26168,'f4d9f27b2e97a6690287e2b2a83d62a0588a715bc1965f1e0ceeb5633c4e4709',1,'',1,NULL,'01a28acd-9244-77d1-a7e0-80ec29475306');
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
INSERT INTO commands VALUES(1,'01a28acd-943d-76f9-9d79-d7d6106c204f',NULL,NULL,1,1,'','settings.update','','{"hash":"a1a56e0ab8f245f264cab562d3430faa07b670437af7d261b6497c8824be7018","method":"PUT","path":"/api/v1/settings","query":""}','acknowledged',200,replace('{\n  "announce": {\n    "value": "auto",\n    "default": "auto",\n    "set": false,\n    "in_effect": "off",\n    "applies": "restart"\n  },\n  "audit.keep_days": {\n    "value": "365",\n    "default": "365",\n    "set": false,\n    "in_effect": "365",\n    "applies": "now"\n  },\n  "auth.keep_open": {\n    "value": "false",\n    "default": "false",\n    "set": false,\n    "in_effect": "false",\n    "applies": "now"\n  },\n  "auth.key_idle_days": {\n    "value": "0",\n    "default": "0",\n    "set": false,\n    "in_effect": "0",\n    "applies": "now"\n  },\n  "auth.password_login": {\n    "value": "true",\n    "default": "true",\n    "set": false,\n    "in_effect": "true",\n    "applies": "now"\n  },\n  "auth.password_reveal": {\n    "value": "true",\n    "default": "true",\n    "set": false,\n    "in_effect": "true",\n    "applies": "now"\n  },\n  "backups.auto_max": {\n    "value": "120",\n    "default": "120",\n    "set": false,\n    "in_effect": "120",\n    "applies": "now"\n  },\n  "backups.auto_min": {\n    "value": "60",\n    "default": "60",\n    "set": false,\n    "in_effect": "60",\n    "applies": "now"\n  },\n  "backups.keep_days_auto": {\n    "value": "90",\n    "default": "90",\n    "set": false,\n    "in_effect": "90",\n    "applies": "now"\n  },\n  "backups.keep_days_manual": {\n    "value": "365",\n    "default": "365",\n    "set": false,\n    "in_effect": "365",\n    "applies": "now"\n  },\n  "backups.keep_newest": {\n    "value": "10",\n    "default": "10",\n    "set": false,\n    "in_effect": "10",\n    "applies": "now"\n  },\n  "commands.keep_days": {\n    "value": "0",\n    "default": "0",\n    "set": false,\n    "in_effect": "0",\n    "applies": "now"\n  },\n  "discover_interval": {\n    "value": "30m",\n    "default": "30m",\n    "set": false,\n    "in_effect": "0",\n    "applies": "restart",\n    "fixed_by": "-discover-interval"\n  },\n  "duty_wait": {\n    "value": "10m",\n    "default": "10m",\n    "set": false,\n    "in_effect": "10m",\n    "applies": "restart"\n  },\n  "integrations.requests": {\n    "value": "true",\n    "default": "true",\n    "set": false,\n    "in_effect": "true",\n    "applies": "now"\n  },\n  "log.keep_days": {\n    "value": "30",\n    "default": "30",\n    "set": false,\n    "in_effect": "30",\n    "applies": "now"\n  },\n  "node.id": {\n    "value": "01a28acd-9244-77d1-a7e0-80ec29475306",\n    "set": true,\n    "read_only": true\n  },\n  "poll_interval": {\n    "value": "10s",\n    "default": "10s",\n    "set": false,\n    "in_effect": "10s",\n    "applies": "restart"\n  },\n  "refresh_interval": {\n    "value": "6h",\n    "default": "6h",\n    "set": false,\n    "in_effect": "6h",\n    "applies": "restart"\n  },\n  "serverbackup.time": {\n    "value": "03:30",\n    "default": "03:30",\n    "set": false,\n    "in_effect": "03:30",\n    "applies": "now"\n  },\n  "stale_after": {\n    "value": "36h",\n    "default": "50h",\n    "set": true,\n    "in_effect": "36h",\n    "applies": "now"\n  },\n  "stale_after_wall": {\n    "value": "24h",\n    "default": "24h",\n    "set": false,\n    "in_effect": "24h",\n    "applies": "now"\n  },\n  "tenant.id": {\n    "value": "01a28acd-9244-77dc-8013-e405692569d0",\n    "set": true,\n    "read_only": true\n  },\n  "update.auto": {\n    "value": "off",\n    "default": "off",\n    "set": false,\n    "in_effect": "off",\n    "applies": "now"\n  },\n  "update.auto_window": {\n    "value": "03:00-05:00",\n    "default": "03:00-05:00",\n    "set": false,\n    "in_effect": "03:00-05:00",\n    "applies": "now"\n  },\n  "update.channel": {\n    "value": "alpha",\n    "default": "alpha",\n    "set": false,\n    "in_effect": "alpha",\n    "applies": "now"\n  },\n  "window_alert_after": {\n    "value": "10m",\n    "default": "10m",\n    "set": false,\n    "in_effect": "10m",\n    "applies": "now"\n  },\n  "window_warn_after": {\n    "value": "5m",\n    "default": "5m",\n    "set": false,\n    "in_effect": "5m",\n    "applies": "now"\n  }\n}\n','\n',char(10)),'2026-12-18T20:17:38.365Z','2026-12-18T20:17:38.375Z','2026-12-18T20:17:38.375Z',2,'01a28acd-9244-77d1-a7e0-80ec29475306');
INSERT INTO commands VALUES(2,'01a28acd-947b-7d73-a2b4-485704245902',NULL,1,1,1,'','setpoint','room:1','{"hash":"5f293fe771d4140c4d78bd5ca35c947081e85a71e01c32ef3516aa9c167b428a","method":"PUT","path":"/api/v1/cubes/KEQ0000100/devices/000001/setpoint","query":""}','acknowledged',200,replace('{\n  "budget": {\n    "duty_cycle_pct": 0,\n    "free_memory_slots": 49,\n    "updated_at": "2026-12-18T21:17:38.429469917+01:00",\n    "max_memory_slots": 50\n  },\n  "confirmation": "pending",\n  "discarded": false,\n  "ok": true\n}\n','\n',char(10)),'2026-12-18T20:17:38.427Z','2026-12-18T20:17:38.430Z','2026-12-18T20:17:38.430Z',3,'01a28acd-9244-77d1-a7e0-80ec29475306');
INSERT INTO commands VALUES(3,'01a28acd-947d-714e-992d-08a0e35cd20e',2,1,1,1,'','step','','{"key":"setpoint:room:1","lines":1,"priority":2,"radio":1,"reconnect":false,"room":0,"wakeup":false}','acknowledged',0,'{"answers":["S:00,0,31"],"budget":{"duty_cycle_pct":0,"free_memory_slots":49,"updated_at":"2026-12-18T21:17:38.429469917+01:00","max_memory_slots":50},"discarded":false}','2026-12-18T20:17:38.429Z','2026-12-18T20:17:38.430Z','2026-12-18T20:17:38.430Z',3,'01a28acd-9244-77d1-a7e0-80ec29475306');
INSERT INTO commands VALUES(4,'01a28acd-94ba-75d7-a3f8-8c0271f93628',NULL,1,1,1,'','setpoint','room:5','{"hash":"a9a58674ca9751b99aedd555853431c98e615da74c321f416726add642100bb3","method":"PUT","path":"/api/v1/cubes/KEQ0000100/rooms/5/setpoint","query":""}','acknowledged',200,replace('{\n  "budget": {\n    "duty_cycle_pct": 0,\n    "free_memory_slots": 49,\n    "updated_at": "2026-12-18T21:17:38.630653216+01:00",\n    "max_memory_slots": 50\n  },\n  "confirmation": "pending",\n  "discarded": false,\n  "ok": true\n}\n','\n',char(10)),'2026-12-18T20:17:38.490Z','2026-12-18T20:17:38.631Z','2026-12-18T20:17:38.631Z',3,'01a28acd-9244-77d1-a7e0-80ec29475306');
INSERT INTO commands VALUES(5,'01a28acd-94c0-74a4-8c5d-538bf4b47008',4,1,1,1,'','step','','{"key":"setpoint:room:5","lines":1,"priority":2,"radio":1,"reconnect":false,"room":0,"wakeup":false}','acknowledged',0,'{"answers":["S:00,0,31"],"budget":{"duty_cycle_pct":0,"free_memory_slots":49,"updated_at":"2026-12-18T21:17:38.630653216+01:00","max_memory_slots":50},"discarded":false}','2026-12-18T20:17:38.496Z','2026-12-18T20:17:38.630Z','2026-12-18T20:17:38.630Z',3,'01a28acd-9244-77d1-a7e0-80ec29475306');
INSERT INTO commands VALUES(6,'01a28acd-955d-77d8-ac24-9e7caf1f3a56',NULL,1,1,1,'','room.rename','room:5','{"hash":"7d19666eb667d8055bcb96ccb00bb6094c6e85e3933dcb23c7b62574be0875e0","method":"PUT","path":"/api/v1/cubes/KEQ0000100/rooms/5","query":""}','acknowledged',200,replace('{\n  "ok": true\n}\n','\n',char(10)),'2026-12-18T20:17:38.653Z','2026-12-18T20:17:38.845Z','2026-12-18T20:17:38.845Z',3,'01a28acd-9244-77d1-a7e0-80ec29475306');
INSERT INTO commands VALUES(7,'01a28acd-955e-76c4-a9bb-87e36190fe73',6,1,1,1,'','step','','{"key":"metadata","lines":1,"priority":2,"radio":0,"reconnect":false,"room":0,"wakeup":false}','acknowledged',0,'{"answers":["A:"],"budget":{"duty_cycle_pct":0,"free_memory_slots":49,"updated_at":"2026-12-18T21:17:38.630653216+01:00","max_memory_slots":50},"discarded":false}','2026-12-18T20:17:38.654Z','2026-12-18T20:17:38.840Z','2026-12-18T20:17:38.840Z',3,'01a28acd-9244-77d1-a7e0-80ec29475306');
INSERT INTO commands VALUES(8,'01a28acd-9646-739f-afac-0d30918bed72',NULL,1,1,1,'','backup.take','cube:KEQ0000100','{"hash":"100f64b5013f924491098335cbb093208b009a8b0461887abc12f9c6cdb591d1","method":"POST","path":"/api/v1/cubes/KEQ0000100/backups","query":""}','acknowledged',201,replace('{\n  "id": 1,\n  "taken_at": "2026-12-18T20:17:39.045Z",\n  "reason": "manual",\n  "format": "json",\n  "tool": "massimo v0.18.0-alpha.4 (go1.26.12, linux/amd64)",\n  "size": 26168,\n  "sha256": "f4d9f27b2e97a6690287e2b2a83d62a0588a715bc1965f1e0ceeb5633c4e4709",\n  "user": "owner"\n}\n','\n',char(10)),'2026-12-18T20:17:38.886Z','2026-12-18T20:17:39.051Z','2026-12-18T20:17:39.051Z',3,'01a28acd-9244-77d1-a7e0-80ec29475306');
INSERT INTO commands VALUES(9,'01a28acd-9647-70f3-a4d2-28fd8c1e541c',8,1,1,1,'','step','','{"key":"","lines":1,"priority":2,"radio":0,"reconnect":false,"room":0,"wakeup":false}','acknowledged',0,'{"answers":["F:ntp.homematic.com,ntp.homematic.com"],"budget":{"duty_cycle_pct":0,"free_memory_slots":49,"updated_at":"2026-12-18T21:17:38.630653216+01:00","max_memory_slots":50},"discarded":false}','2026-12-18T20:17:38.887Z','2026-12-18T20:17:39.047Z','2026-12-18T20:17:39.047Z',3,'01a28acd-9244-77d1-a7e0-80ec29475306');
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
INSERT INTO log VALUES(1,'01a28acd-9380-76d7-ab73-ba2c1f36a533',NULL,'2026-12-18T20:17:38.141Z','server_started','system',0,'','',NULL,'{"kind":"server_started","source":"system","level":"info","summary":{"version":"v0.18.0-alpha.4"},"time":"2026-12-18T21:17:38.141024417+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(2,'01a28acd-9380-7852-a59f-9640f6ad0f93',1,'2026-12-18T20:17:38.153Z','hello','cube',-4,'','',NULL,'{"kind":"hello","source":"cube","level":"debug","summary":{"duty_cycle_pct":0,"firmware":"1.1.3","free_memory_slots":50},"time":"2026-12-18T21:17:38.153498617+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(3,'01a28acd-9380-78c3-a249-67ed7e7706bf',1,'2026-12-18T20:17:38.154Z','metadata','cube',-4,'','',NULL,'{"kind":"metadata","source":"cube","level":"debug","summary":{"devices":8,"rooms":6},"time":"2026-12-18T21:17:38.154991717+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(4,'01a28acd-9380-7905-a365-26b1838e4ee9',1,'2026-12-18T20:17:38.156Z','config','cube',-4,'0a0107','KEQ0000100',NULL,'{"kind":"config","device":"0a0107","serial":"KEQ0000100","source":"cube","level":"debug","summary":{"portal_enabled":false,"tz_summer":"BST","tz_winter":"GMT"},"time":"2026-12-18T21:17:38.156594517+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(5,'01a28acd-9380-795a-b691-5d2d001436bc',1,'2026-12-18T20:17:38.156Z','config','device',-4,'0a010d','MEQ0000106',NULL,'{"kind":"config","device":"0a010d","serial":"MEQ0000106","source":"device","level":"debug","state":{"rf_address":"0a010d","type":"radiator_thermostat","name":"Radiator Schlafzimmer","room_id":6,"serial":"MEQ0000106","reported":true,"state":{"mode":"auto","setpoint":21,"actual_temp":21.3,"valve_pct":20,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-18T21:17:38.144429917+01:00","battery":"ok","comfort_temp":21.5,"eco_temp":16.5},"summary":{"comfort_temp":21.5,"eco_temp":16.5,"temp_offset":0},"time":"2026-12-18T21:17:38.156961417+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(6,'01a28acd-9380-79a4-bac7-6b9421bec1d7',1,'2026-12-18T20:17:38.157Z','config','device',-4,'0a0108','MEQ0000103',NULL,'{"kind":"config","device":"0a0108","serial":"MEQ0000103","source":"device","level":"debug","state":{"rf_address":"0a0108","type":"radiator_thermostat","name":"Radiator Thermostat 1","room_id":3,"serial":"MEQ0000103","reported":true,"state":{"mode":"manual","setpoint":20.5,"actual_temp":19.8,"valve_pct":25,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-18T21:17:38.144429917+01:00","battery":"ok","comfort_temp":22,"eco_temp":15},"summary":{"comfort_temp":22,"eco_temp":15,"temp_offset":0},"time":"2026-12-18T21:17:38.157324517+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(7,'01a28acd-9380-79e1-af49-9c3a67ab60c2',1,'2026-12-18T20:17:38.157Z','config','device',-4,'0a0109','MEQ0000102',NULL,'{"kind":"config","device":"0a0109","serial":"MEQ0000102","source":"device","level":"debug","state":{"rf_address":"0a0109","type":"radiator_thermostat","name":"Radiator Büro","room_id":2,"serial":"MEQ0000102","reported":true,"state":{"mode":"auto","setpoint":20,"actual_temp":22.4,"valve_pct":30,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-18T21:17:38.144429917+01:00","battery":"ok","comfort_temp":22,"eco_temp":15},"summary":{"comfort_temp":22,"eco_temp":15,"temp_offset":0},"time":"2026-12-18T21:17:38.157758017+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(8,'01a28acd-9380-7a1b-b159-40795d10ce4d',1,'2026-12-18T20:17:38.158Z','config','device',-4,'0a010b','MEQ0000104',NULL,'{"kind":"config","device":"0a010b","serial":"MEQ0000104","source":"device","level":"debug","state":{"rf_address":"0a010b","type":"radiator_thermostat","name":"Radiator Kind 2","room_id":4,"serial":"MEQ0000104","reported":true,"state":{"mode":"manual","setpoint":19.5,"actual_temp":20.5,"valve_pct":35,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-18T21:17:38.144429917+01:00","battery":"ok","comfort_temp":22,"eco_temp":15},"summary":{"comfort_temp":22,"eco_temp":15,"temp_offset":0},"time":"2026-12-18T21:17:38.158115917+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(9,'01a28acd-9380-7a5c-b764-7a5e66757c82',1,'2026-12-18T20:17:38.158Z','config','device',-4,'0a010a','MEQ0000101',NULL,'{"kind":"config","device":"0a010a","serial":"MEQ0000101","source":"device","level":"debug","state":{"rf_address":"0a010a","type":"radiator_thermostat","name":"Radiator Wohnzimmer","room_id":1,"serial":"MEQ0000101","reported":true,"state":{"mode":"auto","setpoint":19,"actual_temp":18.7,"valve_pct":40,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-18T21:17:38.144429917+01:00","battery":"ok","comfort_temp":22,"eco_temp":15},"summary":{"comfort_temp":22,"eco_temp":15,"temp_offset":0},"time":"2026-12-18T21:17:38.158502617+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(10,'01a28acd-9380-7ac1-9ec7-efc294b4731c',1,'2026-12-18T20:17:38.158Z','config','device',-4,'0a010c','MEQ0000105',NULL,'{"kind":"config","device":"0a010c","serial":"MEQ0000105","source":"device","level":"debug","state":{"rf_address":"0a010c","type":"radiator_thermostat","name":"Radiator Kind 1","room_id":5,"serial":"MEQ0000105","reported":true,"state":{"mode":"manual","setpoint":18.5,"actual_temp":19.2,"valve_pct":45,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-18T21:17:38.144429917+01:00","battery":"ok","comfort_temp":22,"eco_temp":15},"summary":{"comfort_temp":22,"eco_temp":15,"temp_offset":0},"time":"2026-12-18T21:17:38.158898017+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(11,'01a28acd-9380-7b06-8348-b3b3e8d7c265',1,'2026-12-18T20:17:38.159Z','config','device',-4,'0a1b2c','MEQ0000001',NULL,'{"kind":"config","device":"0a1b2c","serial":"MEQ0000001","source":"device","level":"debug","state":{"rf_address":"0a1b2c","type":"shutter_contact","name":"Fenster Kind 1","room_id":5,"serial":"MEQ0000001","reported":true,"state":{"mode":"vacation","window_open":true,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-18T21:17:38.144429917+01:00","window":{"open_since":"2026-12-18T21:17:38.144429917+01:00","warn_at":"2026-12-18T21:22:38.144429917+01:00","alert_at":"2026-12-18T21:27:38.144429917+01:00"},"battery":"ok"},"summary":{"firmware":16},"time":"2026-12-18T21:17:38.159476217+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(12,'01a28acd-9380-7b48-b0bc-831e3c0ea5a2',1,'2026-12-18T20:17:38.159Z','config','device',-4,'0a010e','MEQ0000107',NULL,'{"kind":"config","device":"0a010e","serial":"MEQ0000107","source":"device","level":"debug","state":{"rf_address":"0a010e","type":"eco_switch","name":"Eco-Taster Kind 2","room_id":4,"serial":"MEQ0000107","reported":true,"state":{"mode":"auto","battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-18T21:17:38.144429917+01:00","battery":"ok"},"summary":{"firmware":16},"time":"2026-12-18T21:17:38.159819717+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(13,'01a28acd-9380-7b8c-8e1d-88f3fa482683',1,'2026-12-18T20:17:38.160Z','state','device',0,'0a010d','MEQ0000106',NULL,'{"kind":"state","device":"0a010d","serial":"MEQ0000106","source":"device","level":"info","state":{"rf_address":"0a010d","type":"radiator_thermostat","name":"Radiator Schlafzimmer","room_id":6,"serial":"MEQ0000106","reported":true,"state":{"mode":"auto","setpoint":21,"actual_temp":21.3,"valve_pct":20,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-18T21:17:38.144429917+01:00","battery":"ok","comfort_temp":21.5,"eco_temp":16.5},"time":"2026-12-18T21:17:38.160128517+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(14,'01a28acd-9380-7bc8-b8eb-50a35ea4f7cd',1,'2026-12-18T20:17:38.162Z','state','device',0,'0a0108','MEQ0000103',NULL,'{"kind":"state","device":"0a0108","serial":"MEQ0000103","source":"device","level":"info","state":{"rf_address":"0a0108","type":"radiator_thermostat","name":"Radiator Thermostat 1","room_id":3,"serial":"MEQ0000103","reported":true,"state":{"mode":"manual","setpoint":20.5,"actual_temp":19.8,"valve_pct":25,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-18T21:17:38.144429917+01:00","battery":"ok","comfort_temp":22,"eco_temp":15},"time":"2026-12-18T21:17:38.162104217+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(15,'01a28acd-9380-7c07-937f-65cf5477f628',1,'2026-12-18T20:17:38.165Z','state','device',0,'0a0109','MEQ0000102',NULL,'{"kind":"state","device":"0a0109","serial":"MEQ0000102","source":"device","level":"info","state":{"rf_address":"0a0109","type":"radiator_thermostat","name":"Radiator Büro","room_id":2,"serial":"MEQ0000102","reported":true,"state":{"mode":"auto","setpoint":20,"actual_temp":22.4,"valve_pct":30,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-18T21:17:38.144429917+01:00","battery":"ok","comfort_temp":22,"eco_temp":15},"time":"2026-12-18T21:17:38.165243217+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(16,'01a28acd-9380-7c5c-891c-09b91d1de0a4',1,'2026-12-18T20:17:38.165Z','state','device',0,'0a010b','MEQ0000104',NULL,'{"kind":"state","device":"0a010b","serial":"MEQ0000104","source":"device","level":"info","state":{"rf_address":"0a010b","type":"radiator_thermostat","name":"Radiator Kind 2","room_id":4,"serial":"MEQ0000104","reported":true,"state":{"mode":"manual","setpoint":19.5,"actual_temp":20.5,"valve_pct":35,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-18T21:17:38.144429917+01:00","battery":"ok","comfort_temp":22,"eco_temp":15},"time":"2026-12-18T21:17:38.165915217+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(17,'01a28acd-9382-7b11-b6b8-122ed2da292f',1,'2026-12-18T20:17:38.166Z','state','device',0,'0a010a','MEQ0000101',NULL,'{"kind":"state","device":"0a010a","serial":"MEQ0000101","source":"device","level":"info","state":{"rf_address":"0a010a","type":"radiator_thermostat","name":"Radiator Wohnzimmer","room_id":1,"serial":"MEQ0000101","reported":true,"state":{"mode":"auto","setpoint":19,"actual_temp":18.7,"valve_pct":40,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-18T21:17:38.144429917+01:00","battery":"ok","comfort_temp":22,"eco_temp":15},"time":"2026-12-18T21:17:38.166577817+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(18,'01a28acd-9382-7d8a-af84-c70051d1e599',1,'2026-12-18T20:17:38.167Z','state','device',0,'0a010c','MEQ0000105',NULL,'{"kind":"state","device":"0a010c","serial":"MEQ0000105","source":"device","level":"info","state":{"rf_address":"0a010c","type":"radiator_thermostat","name":"Radiator Kind 1","room_id":5,"serial":"MEQ0000105","reported":true,"state":{"mode":"manual","setpoint":18.5,"actual_temp":19.2,"valve_pct":45,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-18T21:17:38.144429917+01:00","battery":"ok","comfort_temp":22,"eco_temp":15},"time":"2026-12-18T21:17:38.167996917+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(19,'01a28acd-9382-7e1d-9ff9-7aa16a434d56',1,'2026-12-18T20:17:38.171Z','state','device',0,'0a1b2c','MEQ0000001',NULL,'{"kind":"state","device":"0a1b2c","serial":"MEQ0000001","source":"device","level":"info","state":{"rf_address":"0a1b2c","type":"shutter_contact","name":"Fenster Kind 1","room_id":5,"serial":"MEQ0000001","reported":true,"state":{"mode":"vacation","window_open":true,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-18T21:17:38.144429917+01:00","window":{"open_since":"2026-12-18T21:17:38.144429917+01:00","warn_at":"2026-12-18T21:22:38.144429917+01:00","alert_at":"2026-12-18T21:27:38.144429917+01:00"},"battery":"ok"},"time":"2026-12-18T21:17:38.171461817+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(20,'01a28acd-9382-7e89-b55f-ca78b6ce9ccf',1,'2026-12-18T20:17:38.172Z','state','device',0,'0a010e','MEQ0000107',NULL,'{"kind":"state","device":"0a010e","serial":"MEQ0000107","source":"device","level":"info","state":{"rf_address":"0a010e","type":"eco_switch","name":"Eco-Taster Kind 2","room_id":4,"serial":"MEQ0000107","reported":true,"state":{"mode":"auto","battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-18T21:17:38.144429917+01:00","battery":"ok"},"time":"2026-12-18T21:17:38.172011017+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(21,'01a28acd-9382-7ee1-97e9-cd07e6b31bfc',1,'2026-12-18T20:17:38.172Z','connected','cube',0,'','',NULL,'{"kind":"connected","source":"cube","level":"info","summary":{"cause":"start","devices":8,"duty_cycle_pct":0,"firmware":"1.1.3","free_memory_slots":50,"rooms":6},"time":"2026-12-18T21:17:38.172809817+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(22,'01a28acd-97ca-75b8-bb79-1a94ef4d3e4c',NULL,'2026-12-18T20:17:39.274Z','change','config',0,'','',NULL,'{"kind":"change","level":"info","source":"config","summary":{"action":"user.add","set":{"password":true,"role":"viewer"},"subject":{"display_name":"","id":2,"name":"anna","role":"viewer","uuid":"01a28acd-97c9-705a-936e-6f46b303f612"},"target":"user:anna","via":"cli"},"time":"2026-12-18T21:17:39.274115016+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(23,'01a28acd-980a-72a4-8b5f-f121a9c433aa',NULL,'2026-12-18T20:17:39.337Z','change','config',0,'','',NULL,'{"kind":"change","level":"info","source":"config","summary":{"action":"token.add","set":{"label":"fixture","user":"anna"},"target":"token:2","via":"cli"},"time":"2026-12-18T21:17:39.337860816+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(24,'01a28acd-9834-75c8-b829-566f1081d2e1',NULL,'2026-12-18T20:17:38.365Z','change','config',0,'','',1,'{"kind":"change","source":"config","level":"info","summary":{"action":"settings.update","changes":{"stale_after":{"from":null,"to":"36h"}},"set":{"stale_after":"36h"}},"time":"2026-12-18T21:17:38.365212117+01:00","command":1}',1,'read',1);
INSERT INTO log VALUES(25,'01a28acd-9834-77f6-b74c-006681d8417c',1,'2026-12-18T20:17:38.429Z','command','queue',-4,'','',NULL,'{"kind":"command","source":"queue","level":"debug","summary":{"key":"setpoint:room:1","lines":1,"radio":1,"state":"queued","step":3},"time":"2026-12-18T21:17:38.429636617+01:00","command":2}',2,'read',NULL);
INSERT INTO log VALUES(26,'01a28acd-9834-789f-aa01-9c1767345a03',1,'2026-12-18T20:17:38.430Z','command','queue',-4,'','',NULL,'{"kind":"command","source":"queue","level":"debug","summary":{"key":"setpoint:room:1","state":"sent","step":3},"time":"2026-12-18T21:17:38.430103817+01:00","command":2}',2,'read',NULL);
INSERT INTO log VALUES(27,'01a28acd-9834-7905-a542-a767b6607fe7',1,'2026-12-18T20:17:38.430Z','command','queue',0,'','',NULL,'{"kind":"command","source":"queue","level":"info","summary":{"duty_pct":0,"free_slots":49,"key":"setpoint:room:1","state":"acknowledged","step":3},"time":"2026-12-18T21:17:38.430366817+01:00","command":2}',2,'read',NULL);
INSERT INTO log VALUES(28,'01a28acd-9834-7961-9d9e-cf678863555e',1,'2026-12-18T20:17:38.427Z','change','config',0,'','',1,'{"kind":"change","source":"config","level":"info","summary":{"action":"setpoint","set":{"mode":"manual","temp":21.5},"target":"room:1"},"time":"2026-12-18T21:17:38.427571417+01:00","command":2}',2,'read',1);
INSERT INTO log VALUES(29,'01a28acd-9834-79bd-9317-e33cedf60cac',1,'2026-12-18T20:17:38.497Z','command','queue',-4,'','',NULL,'{"kind":"command","source":"queue","level":"debug","summary":{"key":"setpoint:room:5","lines":1,"radio":1,"state":"queued","step":5},"time":"2026-12-18T21:17:38.497103717+01:00","command":4}',4,'read',NULL);
INSERT INTO log VALUES(30,'01a28acd-9834-7a0d-9dc3-96e7d09424de',1,'2026-12-18T20:17:38.630Z','command','queue',-4,'','',NULL,'{"kind":"command","source":"queue","level":"debug","summary":{"key":"setpoint:room:5","state":"sent","step":5},"time":"2026-12-18T21:17:38.630527516+01:00","command":4}',4,'read',NULL);
INSERT INTO log VALUES(31,'01a28acd-9834-7a61-a723-7c675bd49e66',1,'2026-12-18T20:17:38.631Z','command','queue',0,'','',NULL,'{"kind":"command","source":"queue","level":"info","summary":{"duty_pct":0,"free_slots":49,"key":"setpoint:room:5","state":"acknowledged","step":5},"time":"2026-12-18T21:17:38.631245916+01:00","command":4}',4,'read',NULL);
INSERT INTO log VALUES(32,'01a28acd-9834-7aaf-90a2-86ac940fc88c',1,'2026-12-18T20:17:38.490Z','change','config',0,'','',1,'{"kind":"change","source":"config","level":"info","summary":{"action":"setpoint","set":{"mode":"manual","temp":20},"target":"room:5"},"time":"2026-12-18T21:17:38.490112417+01:00","command":4}',4,'read',1);
INSERT INTO log VALUES(33,'01a28acd-9834-7b07-be08-5bbcd7996278',1,'2026-12-18T20:17:38.654Z','command','queue',-4,'','',NULL,'{"kind":"command","source":"queue","level":"debug","summary":{"key":"metadata","lines":1,"radio":0,"state":"queued","step":7},"time":"2026-12-18T21:17:38.654811016+01:00","command":6}',6,'read',NULL);
INSERT INTO log VALUES(34,'01a28acd-9834-7b5a-a67b-3e3ece1d8e2e',1,'2026-12-18T20:17:38.839Z','command','queue',-4,'','',NULL,'{"kind":"command","source":"queue","level":"debug","summary":{"key":"metadata","state":"sent","step":7},"time":"2026-12-18T21:17:38.839453016+01:00","command":6}',6,'read',NULL);
INSERT INTO log VALUES(35,'01a28acd-9834-7ba9-bbbd-8b13d3d4e107',1,'2026-12-18T20:17:38.840Z','command','queue',0,'','',NULL,'{"kind":"command","source":"queue","level":"info","summary":{"duty_pct":0,"free_slots":49,"key":"metadata","state":"acknowledged","step":7},"time":"2026-12-18T21:17:38.840486816+01:00","command":6}',6,'read',NULL);
INSERT INTO log VALUES(36,'01a28acd-9834-7c10-ac9f-7973b90636a6',1,'2026-12-18T20:17:38.843Z','metadata','cube',0,'','',NULL,'{"kind":"metadata","source":"cube","level":"info","list_changes":[{"what":"room_renamed","room":5,"name":"Fixture room","from":"Kind 1"}],"time":"2026-12-18T21:17:38.843438616+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(37,'01a28acd-9834-7c62-be4a-e1dff4cd2b8e',1,'2026-12-18T20:17:38.653Z','change','config',0,'','',1,'{"kind":"change","source":"config","level":"info","summary":{"action":"room.rename","set":{"name":"Fixture room"},"target":"room:5"},"time":"2026-12-18T21:17:38.653280216+01:00","command":6}',6,'read',1);
INSERT INTO log VALUES(38,'01a28acd-9834-7cc7-95de-417fe839da27',1,'2026-12-18T20:17:38.887Z','command','queue',-4,'','',NULL,'{"kind":"command","source":"queue","level":"debug","summary":{"key":"","lines":1,"radio":0,"state":"queued","step":9},"time":"2026-12-18T21:17:38.887504516+01:00","command":8}',8,'read',NULL);
INSERT INTO log VALUES(39,'01a28acd-9834-7d18-a4b9-099d4919474f',1,'2026-12-18T20:17:39.041Z','command','queue',-4,'','',NULL,'{"kind":"command","source":"queue","level":"debug","summary":{"key":"","state":"sent","step":9},"time":"2026-12-18T21:17:39.041228916+01:00","command":8}',8,'read',NULL);
INSERT INTO log VALUES(40,'01a28acd-9834-7d6e-b136-38f950b76a87',1,'2026-12-18T20:17:39.049Z','command','queue',0,'','',NULL,'{"kind":"command","source":"queue","level":"info","summary":{"duty_pct":0,"free_slots":49,"key":"","state":"acknowledged","step":9},"time":"2026-12-18T21:17:39.049503916+01:00","command":8}',8,'read',NULL);
INSERT INTO log VALUES(41,'01a28acd-9834-7dc0-bdc5-8699f327cb5c',1,'2026-12-18T20:17:39.047Z','backup','system',0,'','',1,'{"kind":"backup","source":"system","level":"info","summary":{"bytes":26168,"id":1,"reason":"manual"},"time":"2026-12-18T21:17:39.047715516+01:00"}',NULL,'read',1);
INSERT INTO log VALUES(42,'01a28acd-a019-759f-8e86-04056e2bdad7',NULL,'2026-12-18T20:17:41.400Z','server_stopping','system',0,'','',NULL,'{"kind":"server_stopping","source":"system","level":"info","summary":{"why":"stop"},"time":"2026-12-18T21:17:41.400101614+01:00"}',NULL,'read',NULL);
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
INSERT INTO rooms VALUES(1,'01a28acd-936a-7311-aaa7-d09a7c4267f7',1,1,'median','','2026-12-18T20:17:38.154Z','2026-12-18T20:17:38.154Z',NULL,1,NULL,'01a28acd-9244-77d1-a7e0-80ec29475306');
INSERT INTO rooms VALUES(2,'01a28acd-936a-7431-bc38-666fe5bb3c03',1,3,'median','','2026-12-18T20:17:38.154Z','2026-12-18T20:17:38.154Z',NULL,1,NULL,'01a28acd-9244-77d1-a7e0-80ec29475306');
INSERT INTO rooms VALUES(3,'01a28acd-936a-74dc-b001-506a57601951',1,2,'median','','2026-12-18T20:17:38.154Z','2026-12-18T20:17:38.154Z',NULL,1,NULL,'01a28acd-9244-77d1-a7e0-80ec29475306');
INSERT INTO rooms VALUES(4,'01a28acd-936a-7577-a576-720a2d7f292c',1,5,'median','','2026-12-18T20:17:38.154Z','2026-12-18T20:17:38.154Z',NULL,1,NULL,'01a28acd-9244-77d1-a7e0-80ec29475306');
INSERT INTO rooms VALUES(5,'01a28acd-936a-78b2-9eac-94fda70b8d02',1,4,'median','','2026-12-18T20:17:38.154Z','2026-12-18T20:17:38.154Z',NULL,1,NULL,'01a28acd-9244-77d1-a7e0-80ec29475306');
INSERT INTO rooms VALUES(6,'01a28acd-936a-79b1-9152-d1af1ae96dc6',1,6,'median','','2026-12-18T20:17:38.154Z','2026-12-18T20:17:38.154Z',NULL,1,NULL,'01a28acd-9244-77d1-a7e0-80ec29475306');
CREATE TABLE backup_data (
    id   INTEGER PRIMARY KEY REFERENCES backups (id) ON DELETE CASCADE,  -- the backup's
    data BLOB    NOT NULL                                                -- the backup file, gzip
);
INSERT INTO backup_data VALUES(1,X'1f8b08000000000000ffec5ddd72a2ca16becf53505c9d53c731dd6012b56a5f340a8e3138830af9d9b5cb4220c008b49b9fa039356fb6eff68b9d42a282283363f460ede04d865eed5a8bef6b967cdd0df3df0b82205f34d733b143360958898e7d79aa3963d9279b044901eafa13a43ec1fa88824d78d3a41bff01b009001977c5d88abad9b2e79936265e4015d6abe0936ccd0cb95a23fea56358a5aeab90aa1096e904f34bd956af6bff8ebfad04138d6c12511204417a9a6bca4b6f3d56000000f816852048f7792cabaaab795e64073280e066657b365d3b94ddc81309abb04a931704f17d19c0f1676493f83deee7f8b3aa816dcd967d53a92ad85e39c81a2e08e28f758663053bcfa6be4974865d5fb6c69a234f2c4d259bc4b36c795a25650cdce59918be3f6b5e5edaf2bcaafdf989aeaa5ab30e2e97e7bdea1f78c67812f83e76c641942dd861507118d1737df566f35fc7a1e9f89abb4e2a3a0dd95e62d0e1476fce0982b4b1e31b11b360dd146ada5495179b5004411a38887cd1eb06fcfcec69fed8d314eca811e86069f9be49c00b6c7b7702cc704702f4cfc4a7f6c7a7afc15b0a6b765d8c6d6fcdef3a0d535d8de45456f7d8705ecd65ce6bdb8e612593c9134d3ba5324e99bfff7271aebf468e3f3ae3aff7f75f8aa1e53aace738ac651d9a8e4a50b90e27390eaf320e3973ee07ae4644e0e7ba5572dc5e67dc0e15c3929f7f821f955c8f82f81255b51753d1768c839dd8ad5dfb8bd932b02baba6ec6377ec1b9a6b63cf97fd4da74d49e25725892633b90fde5c10a3b50b02264e02637bbcc577a266c10d1889143697555485b0fd8c5d7fec6b765421a8f53824085253f0aa1d5e25da6d793ef6347f864d27f246d1499be9246db56af28b91b3717cf9252fd1e8c2351d1587633cd39c55c8ab3d66db74027f494a2aa909c69e9f30666d2fb2f5a28d674a14bb9e0cae6a8a6c29e3b870909eec076ef4ef6c8fb75202a92d30929e2148ba8e2d6f1527ee903a6d4d9b8e672ed65dd94ef11257b738a3df13ad44aacf1ad428ee4d65db1238beb91c61e0ba49033265fe5ef929af14ccf17ad3a4af0ef29a972bac477700c7ce15369ae0f8b952b56cae89a33f92df24fd40f34a428f95eb19101a6aaa53527abc5ccf8052df08dc92d1a3e57a068c3ebb66c9e7b1723d033ed777674761f4e614288146c9e8af301a1cef3eb7e4b3103e2fb65bbf6f64ae2ffb5a5a72da58d5e2893d2790ada4cc4a8a4a90528eb2e207b2b556a38d6a3d23b2627545a5749fecfb9abb185b384c4fa52dad9aeb627747bb653ad371ca78913cbbed59879d1333ef9e0ba072e602b66786d69300543909f0c12701a8dc82533bb0e0809cd24035e1615ef3723dadb0fe88201d20563f224cbf2e003f224abf2aaa72e282eb436f8336bf6b3bbc360ebeb9ca479e2a18f95f973f25f647c3fe17854a89fc3b90bfd86efd294921073ede2b28f6ca098aaad6f6c8091a9c819c90df2f27608e9cd8b97abdd614b0384d41a73560a92ace53551c581df2a63128d0842798c628fecee9c85aa584be400554825f9cae2ab12f44ad95c817b8587592e547080f46e91c1780fe41185d6cb7be5701c1c65e0504ebd59b3d0aa8760e0a68f27e0554cb5140999dac6bf5532b4efd942b2a67a17df2abcd69969b0f9d1bca5b6e3ec9d238459f22d722b7559684164de8d1b7559694164de9b1b755968c16cde871b755967c16cde7b195ea2950a28a47e9a84af51f83d1c576ebfbb7ffc146cef6bfadbd81a9f5ba73d8fea7bc5fad5efd48adee7c08f0aa54ab1f5cad5249a8df6c9b5fafc3771de4ff269e624e983a78d375716b7525f885aed695f017b95e57a25fdc8a5d89fd99aed91dac17613dc7eb491e1d8ab443f928d8c741fe62bbf508aaad9effd016b547b5d5ce41b5a9ef576dd739aa6dcf5b68d6daedfa48da0da62848aab7eb6a117b2d533aa99470ebcfbe4b3aef97fcf0d91d3aa74ec053544a0a1eba1323078093cab712f8c2a45b097d51b2ad44be18c956e25e945c2b912f46ac95b8ffbfa55adec37070af4ca36095de23d3a873d80aaa65655a2472bcd0f41523579ddd64d519abe04f23d9f3b5f7ec01fd050a0a010d4ea81d2b929e1144b98c15ecf8b292a76bc1aea70739cdd9c076d062640e6c2fb222fb2676c8ddd2916c12be1b6827c775fd1e58cb74126f81253f37376f91aec42f8cae0008e90a78fb54604d79a600502a005468aa026530017405d2345d0171b7d53b9af966e4035624bddb41c2ec61421981665bfee45e5ab474b687c2a7bbf066fe4dee883d24e82d46bc6bbf7cbe7d69e9ec2d23cc3bf28301d4875babfbf9f66542811e12429699fab3892de8bc8e9956f8c88b541f4f3a9c9df0db6f21b68704ab3f90d8906fa3901fa145dbba359e3a96a1761a8b2e1bc741510e8291ecf7ca49897edc003f3ddcfa13ba0f1e1f049d1778a6a5b37723511a2cfbb7d9b08f1ac3c7fbc1ecf161f0a298cc9d7c7f35edb6bb2c1230d36621278ea27e68ceb7c5afa2cd4de57b0e4ce8ae3ea4ace0a985e68c10e500933950e91cfadfe4cedc787266b3c93db414fd31caa197cc811ff49339a4704682d0eb2ce61bff6d346f4f9fac89d3074f0fc93c220eae9279d0ac287d9b2ca0f8f890eabb6010fbdb8ae356f36d90dc089861423442cf8dbb849310210f312cda7cbe5eeeff84e9bec2734e5fca00ea67747db768f88f0f7af0f4c0fafce26afa34c235bed5f8a6dedf5aa88d5e269dc68b4c4b212af2c3aa7d0921d4d2513b3ebe1d45c728442d84d01716fdb60da85a013a66da02db617b4c6a74f4166ca325288fe815f1972112a7ed517d2874a52e23eadc10495d56d40743865bff658642ffebfc16196f7666cbce8a3a778bc0253b6dadecdc967d303ca33859b0ea4bb05a886d6f81f57ac7d48296a0f462b01856e206af83be215e89d9e4e2bf0351fadc67296e64edb68bfa80bd12efc1e851fa22edb60f1976640d263f88f345e2fcd3c7c982d588c112d8d616588b3458281cb28c270ae1bcdb66757e88e619e76da62b74e683f6cade663349f05f9841ebdbc6ce67190f6b1cdbdbd877c569eba28037f603e3fcf07cb2604d62b04296dd020b6c8fac212776f7321933de950423c71e316e881376c44b83c15ec687dcc01bf07389cb8bd399b3af9c289e344e162c39064b67992db0e6774cad91046b640d3b3f00eb8bd47dca058befcfc53a107b798cd3dce875901c39d991a5485ffb5c72e49c244e162c252ef088e5b6c082999ac51aba2458796089c30e23b5f6d61a51e73d86059cf835e72416213b1224a19e03d61d1af419a9fd9a03d631e26c8115dde35758014fee909006ab8de65ba86a5147a6ad8bdbd7ebeaff1f20ef9aad30fa619d0e3b8cf027ea8b283a6ea1e9b03398ce10ff181f2fed358cbea0f8389c0e3b43de413c888ff5e9b0d3d26d74e72d8fdbd1f787c0423c428c1ea53a1d76f4c71e126ab7aca1ff1609e03f2ebeff2f0000ffff4148f5cd38660000');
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
INSERT INTO users VALUES(1,'01a28acd-9341-789d-b6d4-dc83e8e91249','owner','','',NULL,'',1,1,NULL,0,NULL,NULL,'2026-12-18T20:17:38.113Z','2026-12-18T20:17:38.113Z',NULL,NULL,1,NULL,'01a28acd-9244-77d1-a7e0-80ec29475306');
INSERT INTO users VALUES(2,'01a28acd-97c9-705a-936e-6f46b303f612','anna','','',X'd4f92756f78d9a489c6589cf6d68a8acd2094edae0a437d35f23ce5195fe7367bfb7409ca06c98d682a1c5d08e12568e058b82cd4e993bbf748042532eaf93b362cf4f505163f6a86183f020fa3b9980ff7a77bc601c719f7b7c02a95cc2a1ba117fe271632a258406e912b69e4ec7fa8c772248babec77c2193dac128212c52aeec0777bb75febadd07d5f09bf6cad512539e42b7ae83571cc3178ba8e5890481d1c9ca08a426585d9f03f45a852f5707d051afc1edeef82d73f1772687e9ff','m=19456,t=2,p=1',2,5,NULL,0,NULL,NULL,'2026-12-18T20:17:39.273Z','2026-12-18T20:17:39.273Z',NULL,NULL,1,NULL,'01a28acd-9244-77d1-a7e0-80ec29475306');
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
INSERT INTO roles VALUES(1,'01a28acd-9314-7612-98f4-d0829ea7761b','owner','',1,0,'2026-12-18T20:17:37.860Z','2026-12-18T20:17:37.860Z',NULL,NULL,1,NULL,'01a28acd-9244-77d1-a7e0-80ec29475306');
INSERT INTO roles VALUES(2,'01a28acd-9314-76fc-b968-0074b69b5e72','manager','',1,0,'2026-12-18T20:17:37.860Z','2026-12-18T20:17:37.860Z',NULL,NULL,1,NULL,'01a28acd-9244-77d1-a7e0-80ec29475306');
INSERT INTO roles VALUES(3,'01a28acd-9314-7774-a125-0d60bb16c9b5','operator','',1,0,'2026-12-18T20:17:37.860Z','2026-12-18T20:17:37.860Z',NULL,NULL,1,NULL,'01a28acd-9244-77d1-a7e0-80ec29475306');
INSERT INTO roles VALUES(4,'01a28acd-9314-77c6-9457-9fa62f54b434','guest','',1,0,'2026-12-18T20:17:37.860Z','2026-12-18T20:17:37.860Z',NULL,NULL,1,NULL,'01a28acd-9244-77d1-a7e0-80ec29475306');
INSERT INTO roles VALUES(5,'01a28acd-9314-7898-b1cc-eb549a58c667','viewer','',1,0,'2026-12-18T20:17:37.860Z','2026-12-18T20:17:37.860Z',NULL,NULL,1,NULL,'01a28acd-9244-77d1-a7e0-80ec29475306');
INSERT INTO roles VALUES(6,'01a28acd-9314-78f5-93e3-fc5bd9db2504','integration','',1,0,'2026-12-18T20:17:37.860Z','2026-12-18T20:17:37.919Z',NULL,NULL,2,NULL,'01a28acd-9244-77d1-a7e0-80ec29475306');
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
INSERT INTO cubes VALUES(1,'01a28acd-9340-7218-a2ad-0faf518bafe4','KEQ0000100',1,'Fake Cube','127.0.0.1:54963',0,'','',0,'[]','env','','','','',NULL,NULL,'2026-12-18T20:17:38.111Z','2026-12-18T20:17:38.111Z',NULL,1,NULL,'01a28acd-9244-77d1-a7e0-80ec29475306');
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
