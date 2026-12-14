-- The store that massimo v0.18.0-alpha.3 (f26ef456) wrote against the fake Cube,
-- made by tools/store-fixture/make.sh on 2026-12-14: a text dump
-- (sqlite3 .dump) that TestMigratesReleasedStores loads and migrates.
PRAGMA foreign_keys=OFF;
BEGIN TRANSACTION;
CREATE TABLE schema_version (
    version    INTEGER NOT NULL,   -- the migration applied
    min_reader INTEGER NOT NULL,   -- the oldest schema version a binary may be built for and still open this file
    applied_at TEXT    NOT NULL,
    applied_by TEXT    NOT NULL    -- the massimo version string
, down_sql TEXT);
INSERT INTO schema_version VALUES(1,1,'2026-12-14T17:10:46.368Z','massimo v0.18.0-alpha.3 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(2,1,'2026-12-14T17:10:46.380Z','massimo v0.18.0-alpha.3 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(3,1,'2026-12-14T17:10:46.381Z','massimo v0.18.0-alpha.3 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(4,1,'2026-12-14T17:10:46.381Z','massimo v0.18.0-alpha.3 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(5,1,'2026-12-14T17:10:46.387Z','massimo v0.18.0-alpha.3 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(6,1,'2026-12-14T17:10:46.387Z','massimo v0.18.0-alpha.3 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(7,1,'2026-12-14T17:10:46.390Z','massimo v0.18.0-alpha.3 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(8,1,'2026-12-14T17:10:46.390Z','massimo v0.18.0-alpha.3 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(9,1,'2026-12-14T17:10:46.394Z','massimo v0.18.0-alpha.3 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(10,1,'2026-12-14T17:10:46.395Z','massimo v0.18.0-alpha.3 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(11,1,'2026-12-14T17:10:46.396Z','massimo v0.18.0-alpha.3 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(12,1,'2026-12-14T17:10:46.396Z','massimo v0.18.0-alpha.3 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(13,1,'2026-12-14T17:10:46.401Z','massimo v0.18.0-alpha.3 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(14,1,'2026-12-14T17:10:46.408Z','massimo v0.18.0-alpha.3 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(15,1,'2026-12-14T17:10:46.409Z','massimo v0.18.0-alpha.3 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(16,1,'2026-12-14T17:10:46.411Z','massimo v0.18.0-alpha.3 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(17,1,'2026-12-14T17:10:46.412Z','massimo v0.18.0-alpha.3 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(18,1,'2026-12-14T17:10:46.413Z','massimo v0.18.0-alpha.3 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(19,1,'2026-12-14T17:10:46.417Z','massimo v0.18.0-alpha.3 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(20,1,'2026-12-14T17:10:46.429Z','massimo v0.18.0-alpha.3 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(21,1,'2026-12-14T17:10:46.441Z','massimo v0.18.0-alpha.3 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(22,1,'2026-12-14T17:10:46.442Z','massimo v0.18.0-alpha.3 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(23,1,'2026-12-14T17:10:46.444Z','massimo v0.18.0-alpha.3 (go1.26.12, linux/amd64)',NULL);
INSERT INTO schema_version VALUES(24,24,'2026-12-14T17:10:46.600Z','massimo v0.18.0-alpha.3 (go1.26.12, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0024_raise.sql (AP StoreRaise v1.2, Block 3, D1-D;\n-- docs/store.md section 5, "Migrations"): massimo store downgrade runs\n-- it, with foreign keys off and checked before the commit, to take a file\n-- back to schema 23, which a binary built for any earlier version opens\n-- again. Every table has the text of schema 23 again, as\n-- migrations/store.sql held it, and every row a binary for 23 wrote comes\n-- back as it was; what the raised schema added is lost, and so is what\n-- schema 23 cannot hold. A table is made again by copying it to a TEMP\n-- table, dropping it and creating it under its own name and text, so that\n-- sqlite_master is that of schema 23 to the byte.\n--\n-- The losses, which downgrade_test.go (TestRaiseDownLosses) and\n-- docs/store.md ("Migrations") name by their numbers:\n--\n-- L1. log.real_user_id and audit.real_user_id go: who made a row where\n--     an integration acted for a linked user. An audit row keeps the\n--     integration and its user in detail (via, for).\n-- L2. user_identities: a removed identity (deleted_at) is deleted;\n--     updated_at, version and origin go.\n-- L3. An integration''s users are named <key>, <key>.system and\n--     <key>.<the subject''s first 8 characters> again, the whole subject\n--     where another of its users has those 8.\n-- L4. integrations.key is made from the name again, as the approval made\n--     it: where the name changed after the approval, or a -2 told it from\n--     another integration''s, it may differ; where a user that is no\n--     integration''s has that name, -<id> is added.\n-- L5. A removed user is named <name>-del-YYYYMMDD-HHNN of its removal\n--     again, -<id> added where another user removed in that minute, or\n--     one not removed, had that name first.\n-- L6. roles.uuid goes. Of several rows of one key (a role added again\n--     after its removal), the one not removed stays, else the newest\n--     removed; the others go with their capabilities.\n-- L7. cubes.proxy_virtual goes back into cube_options: a row for each\n--     Cube row with the option on, its updated_at and updated_by the\n--     Cube''s; a row with the option off is not made again.\n--\n-- Not lost (D15-C): of several rows of one serial (a Cube added again\n-- after its removal), the one not removed keeps the serial, else the\n-- newest removed; each other, removed, is named <serial>~<its id> in\n-- cubes.serial alone, so that schema 23''s UNIQUE (serial) holds, and\n-- keeps its log, backups, rooms, commands and audit rows. log.serial and\n-- the serials in JSON (log.data, audit.detail) are history and stay as\n-- written. A binary for 23 reads the Cubes not removed alone, and 0024\n-- takes the ~<id> off again.\n-- L8. tokens.revoked_at is deleted_at again, and the old deleted_at,\n--     which no release wrote, is NULL; commands.deleted_at, never\n--     written either, is NULL.\n--\n-- Without loss: the view events and its triggers, the backups'' files\n-- (x'''' for a tombstone), auth_providers.auto_domains comma-separated,\n-- the indexes of schema 23, and the sequences of backups and commands.\n-- What the up part did to the rows of schema 23 stays: the sources its\n-- fill gave rows of a binary before 0009, and the '''' it made of a\n-- last_level outside '''', view, control and admin.\n\n-- What the tables made again need, kept while they are dropped: the\n-- integrations'' keys, the names of the users, the role rows that go, the\n-- Cube rows renamed, and the sequences.\nCREATE TEMP TABLE down_keys (integration_id INTEGER PRIMARY KEY, key TEXT NOT NULL);\nWITH RECURSIVE\n    walk(id, rest, out) AS (\n        SELECT g.id, lower(g.name), '''' FROM integrations g\n        WHERE EXISTS (SELECT 1 FROM users u WHERE u.integration_id = g.id AND u.name = g.uuid || '':'')\n        UNION ALL\n        SELECT id, substr(rest, 2),\n               CASE WHEN substr(rest, 1, 1) BETWEEN ''a'' AND ''z'' OR substr(rest, 1, 1) BETWEEN ''0'' AND ''9'' THEN out || substr(rest, 1, 1)\n                    WHEN out <> '''' AND substr(out, -1) <> ''-'' THEN out || ''-''\n                    ELSE out END\n        FROM walk WHERE rest <> ''''),\n    base(id, key) AS (\n        SELECT id, CASE WHEN length(trim(out, ''-'')) > 40 THEN trim(substr(trim(out, ''-''), 1, 40), ''-'') ELSE trim(out, ''-'') END\n        FROM walk WHERE rest = ''''),\n    ranked(id, key, n) AS (\n        SELECT id, key, row_number() OVER (PARTITION BY key ORDER BY id)\n        FROM (SELECT id, CASE key WHEN '''' THEN ''integration'' ELSE key END AS key FROM base))\nINSERT INTO temp.down_keys (integration_id, key)\nSELECT id, CASE WHEN n = 1 THEN key ELSE key || ''-'' || n END FROM ranked;\nUPDATE temp.down_keys SET key = key || ''-'' || integration_id\nWHERE integration_id > (SELECT min(k.integration_id) FROM temp.down_keys k WHERE k.key = down_keys.key)\n   OR EXISTS (SELECT 1 FROM users u WHERE u.integration_id IS NULL AND u.name IN (down_keys.key, down_keys.key || ''.system''));\nINSERT INTO temp.down_keys (integration_id, key)\nSELECT id, ''request-'' || uuid FROM integrations WHERE id NOT IN (SELECT integration_id FROM temp.down_keys);\n\nCREATE TEMP TABLE down_users (user_id INTEGER PRIMARY KEY, integration_id INTEGER NOT NULL, kind TEXT NOT NULL, name TEXT NOT NULL);\nINSERT OR IGNORE INTO temp.down_users (user_id, integration_id, kind, name)\nSELECT u.id, g.id, ''own'', k.key FROM users u JOIN integrations g ON g.id = u.integration_id JOIN temp.down_keys k ON k.integration_id = g.id\nWHERE u.name = g.uuid || '':'';\nINSERT OR IGNORE INTO temp.down_users (user_id, integration_id, kind, name)\nSELECT u.id, g.id, ''system'', k.key || ''.system'' FROM users u JOIN integrations g ON g.id = u.integration_id JOIN temp.down_keys k ON k.integration_id = g.id\nWHERE u.name = g.uuid || '':system'';\nWITH ranked(user_id, integration_id, key, subject, n) AS (\n    SELECT i.real_user_id, i.integration_id, k.key, lower(i.subject),\n           row_number() OVER (PARTITION BY i.integration_id, substr(lower(i.subject), 1, 8) ORDER BY i.id)\n    FROM user_identities i JOIN temp.down_keys k ON k.integration_id = i.integration_id\n    WHERE i.real_user_id IS NOT NULL AND i.subject IS NOT NULL AND i.subject <> ''system'')\nINSERT OR IGNORE INTO temp.down_users (user_id, integration_id, kind, name)\nSELECT user_id, integration_id, ''user'', key || ''.'' || CASE WHEN n = 1 THEN substr(subject, 1, 8) ELSE subject END FROM ranked;\n\nCREATE TEMP TABLE down_names (user_id INTEGER PRIMARY KEY, name TEXT NOT NULL);\nINSERT INTO temp.down_names (user_id, name)\nSELECT u.id, coalesce(n.name, u.name) || CASE WHEN u.deleted_at IS NULL THEN '''' ELSE ''-del-'' || strftime(''%Y%m%d-%H%M'', u.deleted_at) END\nFROM users u LEFT JOIN temp.down_users n ON n.user_id = u.id;\nUPDATE temp.down_names SET name = name || ''-'' || user_id\nWHERE user_id IN (SELECT user_id FROM (\n    SELECT d.user_id, row_number() OVER (PARTITION BY d.name ORDER BY u.deleted_at IS NOT NULL, u.deleted_at, u.id) AS n\n    FROM temp.down_names d JOIN users u ON u.id = d.user_id) WHERE n > 1);\n\nCREATE TEMP TABLE down_roles (id INTEGER PRIMARY KEY, keep INTEGER NOT NULL);\nINSERT INTO temp.down_roles (id, keep)\nSELECT r.id, (SELECT k.id FROM roles k WHERE k.key = r.key ORDER BY k.deleted_at IS NOT NULL, k.deleted_at DESC, k.id DESC LIMIT 1) FROM roles r;\nDELETE FROM temp.down_roles WHERE id = keep;\n\nCREATE TEMP TABLE down_cubes (id INTEGER PRIMARY KEY);\nINSERT INTO temp.down_cubes (id)\nSELECT c.id FROM cubes c\nWHERE c.id <> (SELECT k.id FROM cubes k WHERE k.serial = c.serial ORDER BY k.deleted_at IS NOT NULL, k.deleted_at DESC, k.id DESC LIMIT 1);\n\nCREATE TEMP TABLE down_sequence AS SELECT name, seq FROM sqlite_sequence WHERE name IN (''backups'', ''commands'');\n\n-- D15-C: the other rows of a serial named <serial>~<id>, cubes.serial alone.\nUPDATE cubes SET serial = serial || ''~'' || id WHERE id IN (SELECT id FROM temp.down_cubes);\n\n-- L6: what the role rows that go leave.\nUPDATE users SET role_id = (SELECT keep FROM temp.down_roles WHERE id = users.role_id) WHERE role_id IN (SELECT id FROM temp.down_roles);\nUPDATE auth_providers SET auto_role_id = (SELECT keep FROM temp.down_roles WHERE id = auth_providers.auto_role_id)\nWHERE auto_role_id IN (SELECT id FROM temp.down_roles);\nDELETE FROM role_capabilities WHERE role_id IN (SELECT id FROM temp.down_roles);\n\n-- 12. auth_providers and commands (L8).\nCREATE TEMP TABLE down_rows AS SELECT * FROM auth_providers;\nDROP TABLE auth_providers;\nCREATE TABLE auth_providers (\n    id            INTEGER PRIMARY KEY,\n    uuid          TEXT    NOT NULL UNIQUE,\n    key           TEXT    NOT NULL,                -- in the routes, as a role''s key\n    name          TEXT    NOT NULL DEFAULT '''',     -- on the sign-in button; '''' shows the key\n    issuer        TEXT    NOT NULL,                -- https://…, its discovery under /.well-known/openid-configuration\n    client_id     TEXT    NOT NULL,\n    client_secret TEXT    NOT NULL DEFAULT '''',\n    scopes        TEXT    NOT NULL DEFAULT ''openid email profile'',\n    auto_create   INTEGER NOT NULL DEFAULT 0,      -- 1: a sign-in without an identity creates the user\n    auto_role_id  INTEGER REFERENCES roles (id),   -- the role of a user created so; NULL: viewer\n    auto_domains  TEXT    NOT NULL DEFAULT '''',     -- the e-mail domains it creates users for, comma-separated; '''': any\n    enabled       INTEGER NOT NULL DEFAULT 1,\n    created_at    TEXT    NOT NULL,\n    updated_at    TEXT    NOT NULL,\n    updated_by    INTEGER REFERENCES users (id),\n    version       INTEGER NOT NULL DEFAULT 1,\n    deleted_at    TEXT,\n    origin        TEXT    NOT NULL DEFAULT ''''\n, groups_claim TEXT NOT NULL DEFAULT ''groups'', allowed_groups TEXT NOT NULL DEFAULT ''[]'');\nINSERT INTO auth_providers (id, uuid, key, name, issuer, client_id, client_secret, scopes, auto_create, auto_role_id, auto_domains, enabled,\n                            created_at, updated_at, updated_by, version, deleted_at, origin, groups_claim, allowed_groups)\nSELECT p.id, p.uuid, p.key, p.name, p.issuer, p.client_id, p.client_secret, p.scopes, p.auto_create, p.auto_role_id,\n       (SELECT coalesce(group_concat(value, '',''), '''') FROM json_each(p.auto_domains)), p.enabled,\n       p.created_at, p.updated_at, p.updated_by, p.version, p.deleted_at, p.origin, p.groups_claim, p.allowed_groups\nFROM temp.down_rows p;\nDROP TABLE temp.down_rows;\nCREATE UNIQUE INDEX auth_providers_key ON auth_providers (key) WHERE deleted_at IS NULL;\n\nCREATE TEMP TABLE down_rows AS SELECT * FROM commands;\nDROP TABLE commands;\nCREATE TABLE "commands" (\n    id              INTEGER PRIMARY KEY AUTOINCREMENT,  -- never given out twice\n    uuid            TEXT    NOT NULL UNIQUE,\n    parent_id       INTEGER REFERENCES commands (id) ON DELETE CASCADE,  -- a step''s request\n    cube_id         INTEGER REFERENCES cubes (id),\n    user_id         INTEGER REFERENCES users (id),                       -- NULL: no authentication, or the server itself\n    token_id        INTEGER REFERENCES tokens (id),\n    idempotency_key TEXT    NOT NULL DEFAULT '''',   -- the client''s Idempotency-Key; '''' after 24 hours\n    action          TEXT    NOT NULL,              -- as audit.action; ''step'' for a step\n    target          TEXT    NOT NULL DEFAULT '''',   -- ''device:0abc12'', ''room:3'', ''user:anna''\n    request         TEXT    NOT NULL DEFAULT ''{}'', -- JSON: the method, the path, the body (secrets removed) and its hash; a step: its key and lines\n    state           TEXT    NOT NULL CHECK (state IN (''queued'', ''sent'', ''acknowledged'', ''failed'', ''dropped'')),\n    status          INTEGER NOT NULL DEFAULT 0,    -- the HTTP status answered; 0 while running, and for a step\n    result          TEXT    NOT NULL DEFAULT ''{}'', -- JSON: the response body; a step: discarded, the budget, the error\n    created_at      TEXT    NOT NULL,\n    updated_at      TEXT    NOT NULL,\n    finished_at     TEXT,\n    version         INTEGER NOT NULL DEFAULT 1,\n    deleted_at      TEXT,\n    origin          TEXT    NOT NULL DEFAULT ''''\n);\nINSERT INTO commands (id, uuid, parent_id, cube_id, user_id, token_id, idempotency_key, action, target, request, state, status, result,\n                      created_at, updated_at, finished_at, version, deleted_at, origin)\nSELECT id, uuid, parent_id, cube_id, user_id, token_id, idempotency_key, action, target, request, state, status, result,\n       created_at, updated_at, finished_at, version, NULL, origin\nFROM temp.down_rows;\nDROP TABLE temp.down_rows;\nCREATE INDEX commands_cube_time ON commands (cube_id, created_at);\nCREATE INDEX commands_key ON commands (user_id, idempotency_key);\nCREATE INDEX commands_parent ON commands (parent_id);\nCREATE INDEX commands_pending ON commands (state, created_at) WHERE state IN (''queued'', ''sent'');\n\n-- 11. tokens (L8).\nCREATE TEMP TABLE down_rows AS SELECT * FROM tokens;\nDROP TABLE tokens;\nCREATE TABLE tokens (\n    id             INTEGER PRIMARY KEY,\n    uuid           TEXT    NOT NULL UNIQUE,\n    user_id        INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,\n    kind           TEXT    NOT NULL CHECK (kind IN (''session'', ''api'')),\n    hash           TEXT    NOT NULL UNIQUE,      -- SHA-256 of the token, hex; the token itself is never stored\n    label          TEXT    NOT NULL DEFAULT '''',  -- ''MASSIMO_API_TOKEN'', ''Loxone'', ''Firefox on the laptop''\n    created_at     TEXT    NOT NULL,\n    expires_at     TEXT,                         -- NULL: never (API keys); sessions: moved on every use\n    last_used_at   TEXT,\n    last_used_from TEXT    NOT NULL DEFAULT '''',  -- the client''s address\n    revoked_at     TEXT,\n    version        INTEGER NOT NULL DEFAULT 1,\n    deleted_at     TEXT,\n    origin         TEXT    NOT NULL DEFAULT ''''\n);\nINSERT INTO tokens (id, uuid, user_id, kind, hash, label, created_at, expires_at, last_used_at, last_used_from, revoked_at, version, deleted_at, origin)\nSELECT id, uuid, user_id, kind, hash, label, created_at, expires_at, last_used_at, last_used_from, deleted_at, version, NULL, origin\nFROM temp.down_rows;\nDROP TABLE temp.down_rows;\nCREATE INDEX tokens_user ON tokens (user_id);\n\n-- 10. cubes and cube_options (L7).\nCREATE TABLE cube_options (\n    cube_id       INTEGER PRIMARY KEY REFERENCES cubes (id) ON DELETE CASCADE,\n    proxy_virtual INTEGER NOT NULL DEFAULT 0,\n    updated_at    TEXT    NOT NULL,\n    updated_by    INTEGER REFERENCES users (id)\n);\nINSERT INTO cube_options (cube_id, proxy_virtual, updated_at, updated_by)\nSELECT id, 1, updated_at, updated_by FROM cubes WHERE proxy_virtual = 1;\nCREATE TEMP TABLE down_rows AS SELECT * FROM cubes;\nDROP TABLE cubes;\nCREATE TABLE cubes (\n    id                 INTEGER PRIMARY KEY,\n    uuid               TEXT    NOT NULL UNIQUE,\n    serial             TEXT    NOT NULL,              -- upper case, as printed on the Cube\n    configured         INTEGER NOT NULL DEFAULT 1,    -- 0: found by discovery, or removed; not served\n    name               TEXT    NOT NULL DEFAULT '''',\n    address            TEXT    NOT NULL DEFAULT '''',   -- host[:port]; '''' with follow_discovery: from discovery\n    follow_discovery   INTEGER NOT NULL DEFAULT 0,    -- the address follows the Cube''s discovery answers\n    proxy_address      TEXT    NOT NULL DEFAULT '''',   -- the server''s listener for this Cube, host[:port]; '''' = :62910 with a single Cube, none with several\n    proxy_serial       TEXT    NOT NULL DEFAULT '''',   -- the serial used in discovery replies; '''' = the Cube''s\n    hidden             TEXT    NOT NULL DEFAULT ''[]'', -- JSON list of radio addresses, as _IGNORE\n    source             TEXT    NOT NULL DEFAULT ''env'' CHECK (source IN (''env'', ''ui'', ''discovery'', ''flag'')),\n    -- what discovery reported last, for GET /api/v1/cubes\n    mac                TEXT    NOT NULL DEFAULT '''',\n    rf_address         TEXT    NOT NULL DEFAULT '''',\n    firmware           TEXT    NOT NULL DEFAULT '''',\n    discovered_address TEXT    NOT NULL DEFAULT '''',\n    first_seen         TEXT,\n    last_seen          TEXT,\n    created_at         TEXT    NOT NULL,\n    updated_at         TEXT    NOT NULL,\n    updated_by         INTEGER REFERENCES users (id),\n    version            INTEGER NOT NULL DEFAULT 1,\n    deleted_at         TEXT,\n    origin             TEXT    NOT NULL DEFAULT '''',\n    UNIQUE (serial)\n);\nINSERT INTO cubes (id, uuid, serial, configured, name, address, follow_discovery, proxy_address, proxy_serial, hidden, source,\n                   mac, rf_address, firmware, discovered_address, first_seen, last_seen, created_at, updated_at, updated_by, version, deleted_at, origin)\nSELECT id, uuid, serial, configured, name, address, follow_discovery, proxy_address, proxy_serial, hidden, source,\n       mac, rf_address, firmware, discovered_address, first_seen, last_seen, created_at, updated_at, updated_by, version, deleted_at, origin\nFROM temp.down_rows;\nDROP TABLE temp.down_rows;\n\n-- 9. roles (L6).\nCREATE TEMP TABLE down_rows AS SELECT * FROM roles WHERE id NOT IN (SELECT id FROM temp.down_roles);\nDROP TABLE roles;\nCREATE TABLE roles (\n    id         INTEGER PRIMARY KEY,\n    key        TEXT    NOT NULL,              -- ''owner'', ''manager'', ''operator'', ''guest'', ''viewer'', ''integration'', or the key of a created role\n    name       TEXT    NOT NULL DEFAULT '''',   -- display name; '''' shows the key''s translated default\n    builtin    INTEGER NOT NULL DEFAULT 0,    -- 1: seeded; owner is builtin and immutable\n    disabled   INTEGER NOT NULL DEFAULT 0,\n    created_at TEXT    NOT NULL,\n    updated_at TEXT    NOT NULL,\n    updated_by INTEGER REFERENCES users (id),\n    created_by INTEGER REFERENCES users (id),\n    version    INTEGER NOT NULL DEFAULT 1,    -- a role replicates with its set; a change of the set bumps it\n    deleted_at TEXT,\n    origin     TEXT    NOT NULL DEFAULT '''',   -- node.id of the node that made the last change\n    UNIQUE (key)\n);\nINSERT INTO roles (id, key, name, builtin, disabled, created_at, updated_at, updated_by, created_by, version, deleted_at, origin)\nSELECT id, key, name, builtin, disabled, created_at, updated_at, updated_by, created_by, version, deleted_at, origin FROM temp.down_rows;\nDROP TABLE temp.down_rows;\n\n-- 8. users (L3, L5).\nCREATE TEMP TABLE down_rows AS SELECT * FROM users;\nDROP TABLE users;\nCREATE TABLE users (\n    id            INTEGER PRIMARY KEY,\n    uuid          TEXT    NOT NULL UNIQUE,\n    name          TEXT    NOT NULL,              -- the login name, lower case\n    display_name  TEXT    NOT NULL DEFAULT '''',\n    password_hash TEXT    NOT NULL DEFAULT '''',   -- argon2id in PHC string form; '''' = no password login (keys only)\n    role_id       INTEGER NOT NULL REFERENCES roles (id),\n    disabled      INTEGER NOT NULL DEFAULT 0,\n    expires_at    TEXT,                          -- guests: disabled from this time on\n    invited_by    INTEGER REFERENCES users (id),\n    created_at    TEXT    NOT NULL,\n    updated_at    TEXT    NOT NULL,\n    updated_by    INTEGER REFERENCES users (id),\n    last_login_at TEXT,\n    version       INTEGER NOT NULL DEFAULT 1,\n    deleted_at    TEXT,\n    origin        TEXT    NOT NULL DEFAULT '''', auth_version INTEGER NOT NULL DEFAULT 1, opaque_record BLOB, opaque_ksf TEXT NOT NULL DEFAULT '''',\n    UNIQUE (name)\n);\nINSERT INTO users (id, uuid, name, display_name, password_hash, role_id, disabled, expires_at, invited_by, created_at, updated_at, updated_by,\n                   last_login_at, version, deleted_at, origin, auth_version, opaque_record, opaque_ksf)\nSELECT u.id, u.uuid, n.name, u.display_name, u.password_hash, u.role_id, u.disabled, u.expires_at, u.invited_by, u.created_at, u.updated_at, u.updated_by,\n       u.last_login_at, u.version, u.deleted_at, u.origin, u.auth_version, u.opaque_record, u.opaque_ksf\nFROM temp.down_rows u JOIN temp.down_names n ON n.user_id = u.id;\nDROP TABLE temp.down_rows;\n\n-- 7. user_identities (L2).\nCREATE TEMP TABLE down_rows AS SELECT * FROM user_identities WHERE deleted_at IS NULL;\nDROP TABLE user_identities;\nCREATE TABLE "user_identities" (\n    id               INTEGER PRIMARY KEY,\n    uuid             TEXT    NOT NULL UNIQUE,\n    user_id          INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,\n    provider_id      INTEGER REFERENCES auth_providers (id) ON DELETE CASCADE,\n    integration_id   INTEGER REFERENCES integrations (id) ON DELETE CASCADE,\n    subject          TEXT,                             -- the provider''s sub, the integration''s user id, or system; NULL until a sign-in binds an e-mail\n    email            TEXT    NOT NULL DEFAULT '''',      -- lower case: the e-mail assigned, or the one of the sign-in that bound it\n    created_at       TEXT    NOT NULL,\n    created_by       INTEGER REFERENCES users (id),\n    bound_at         TEXT,\n    last_used_at     TEXT,\n    name             TEXT    NOT NULL DEFAULT '''',\n    username         TEXT    NOT NULL DEFAULT '''',\n    groups           TEXT    NOT NULL DEFAULT ''[]'',\n    own_user_id      INTEGER REFERENCES users (id),   -- an integration''s: the user made at its first call, kept when linked\n    system_generated INTEGER NOT NULL DEFAULT 0,      -- an integration''s own system user (Home Assistant''s Supervisor, Cloud, …)\n    last_level       TEXT    NOT NULL DEFAULT '''',     -- the level of its last call, for display\n    CHECK ((provider_id IS NULL) <> (integration_id IS NULL))\n);\nINSERT INTO user_identities (id, uuid, user_id, provider_id, integration_id, subject, email, created_at, created_by, bound_at, last_used_at,\n                             name, username, groups, own_user_id, system_generated, last_level)\nSELECT id, uuid, effective_user_id, provider_id, integration_id, subject, email, created_at, created_by, bound_at, last_used_at,\n       name, username, groups, real_user_id, system_generated, last_level\nFROM temp.down_rows;\nDROP TABLE temp.down_rows;\nCREATE UNIQUE INDEX user_identities_email ON user_identities (provider_id, email) WHERE subject IS NULL AND provider_id IS NOT NULL;\nCREATE UNIQUE INDEX user_identities_subject ON user_identities (provider_id, subject) WHERE subject IS NOT NULL AND provider_id IS NOT NULL;\nCREATE UNIQUE INDEX user_identities_integration ON user_identities (integration_id, subject) WHERE integration_id IS NOT NULL;\nCREATE INDEX user_identities_user ON user_identities (user_id);\n\n-- 6. integrations (L4).\nCREATE TEMP TABLE down_rows AS SELECT * FROM integrations;\nDROP TABLE integrations;\nCREATE TABLE integrations (\n    id               INTEGER PRIMARY KEY,\n    uuid             TEXT    NOT NULL UNIQUE,\n    kind             TEXT    NOT NULL CHECK (kind IN (''homeassistant'')),\n    key              TEXT    NOT NULL,                -- in user names and routes: lower case, from the name\n    name             TEXT    NOT NULL DEFAULT '''',     -- the installation''s name (Home Assistant''s location_name)\n    instance_id      TEXT    NOT NULL DEFAULT '''',     -- the installation id as accepted by the owner (32 hex)\n    pending_instance TEXT    NOT NULL DEFAULT '''',     -- an installation id seen and not accepted yet\n    url              TEXT    NOT NULL DEFAULT '''',     -- the installation''s address, for display\n    app_version      TEXT    NOT NULL DEFAULT '''',     -- the installation''s version, for display\n    max_caps         TEXT    NOT NULL DEFAULT ''[]'',   -- JSON list: the key''s maximum, within the role integration\n    user_id          INTEGER REFERENCES users (id),   -- the integration''s own user, holding its key\n    system_user_id   INTEGER REFERENCES users (id),   -- the user "system": calls no user started\n    state            TEXT    NOT NULL DEFAULT ''pending'' CHECK (state IN (''pending'', ''active'', ''disabled'', ''refused'')),\n    request_code     TEXT    NOT NULL DEFAULT '''',     -- the short code both sides show while pending\n    request_expires  TEXT,                            -- a pending request''s end\n    request_remote   TEXT    NOT NULL DEFAULT '''',     -- the address the request came from\n    key_issued_at    TEXT,                            -- when its key was handed out\n    merged_into      INTEGER REFERENCES integrations (id),  -- a request the owner attached to an integration it was before\n    created_at       TEXT    NOT NULL,\n    updated_at       TEXT    NOT NULL,\n    updated_by       INTEGER REFERENCES users (id),\n    version          INTEGER NOT NULL DEFAULT 1,\n    deleted_at       TEXT,\n    origin           TEXT    NOT NULL DEFAULT ''''\n);\nINSERT INTO integrations (id, uuid, kind, key, name, instance_id, pending_instance, url, app_version, max_caps, user_id, system_user_id, state,\n                          request_code, request_expires, request_remote, key_issued_at, merged_into, created_at, updated_at, updated_by, version, deleted_at, origin)\nSELECT g.id, g.uuid, g.kind, k.key, g.name, g.instance_id, g.pending_instance, g.url, g.app_version, g.max_caps,\n       (SELECT u.user_id FROM temp.down_users u WHERE u.integration_id = g.id AND u.kind = ''own''),\n       (SELECT u.user_id FROM temp.down_users u WHERE u.integration_id = g.id AND u.kind = ''system''), g.state,\n       g.request_code, g.request_expires_at, g.request_remote, g.key_issued_at, g.merged_into, g.created_at, g.updated_at, g.updated_by, g.version, g.deleted_at, g.origin\nFROM temp.down_rows g JOIN temp.down_keys k ON k.integration_id = g.id;\nDROP TABLE temp.down_rows;\nCREATE UNIQUE INDEX integrations_key ON integrations (key) WHERE deleted_at IS NULL;\n\n-- 4. The log and the audit (L1).\nDROP INDEX log_real_user;\nALTER TABLE log DROP COLUMN real_user_id;\nALTER TABLE log RENAME COLUMN effective_user_id TO user_id;\nDROP INDEX audit_real_user;\nDROP INDEX audit_user;\nALTER TABLE audit DROP COLUMN real_user_id;\nALTER TABLE audit RENAME COLUMN effective_user_id TO user_id;\nCREATE INDEX audit_user ON audit (user_id, time);\n\n-- 3. backups.\nCREATE TEMP TABLE down_rows AS SELECT b.*, d.data AS data FROM backups b LEFT JOIN backup_data d ON d.id = b.id;\nDROP TABLE backup_data;\nDROP TABLE backups;\nCREATE TABLE "backups" (\n    id         INTEGER PRIMARY KEY AUTOINCREMENT,  -- never given out twice\n    uuid       TEXT    NOT NULL UNIQUE,\n    cube_id    INTEGER NOT NULL REFERENCES cubes (id) ON DELETE CASCADE,\n    taken_at   TEXT    NOT NULL,\n    reason     TEXT    NOT NULL CHECK (reason IN (''auto'', ''manual'', ''before_restore'', ''upload'')),\n    format     TEXT    NOT NULL CHECK (format IN (''json'', ''yaml'')),\n    tool       TEXT    NOT NULL DEFAULT '''',      -- backup.File.Tool, the version that took it\n    size       INTEGER NOT NULL,                 -- bytes before compression\n    sha256     TEXT    NOT NULL,                 -- of the file before compression\n    body       BLOB    NOT NULL,                 -- the backup file, gzip; empty in a tombstone\n    user_id    INTEGER REFERENCES users (id),    -- who asked, for manual, before_restore and upload\n    note       TEXT    NOT NULL DEFAULT '''',\n    version    INTEGER NOT NULL DEFAULT 1,\n    deleted_at TEXT,\n    origin     TEXT    NOT NULL DEFAULT ''''\n);\nINSERT INTO backups (id, uuid, cube_id, taken_at, reason, format, tool, size, sha256, body, user_id, note, version, deleted_at, origin)\nSELECT id, uuid, cube_id, taken_at, reason, format, tool, size, sha256, coalesce(data, x''''), user_id, note, version, deleted_at, origin\nFROM temp.down_rows;\nDROP TABLE temp.down_rows;\nCREATE INDEX backups_cube_time ON backups (cube_id, taken_at);\n\n-- The sequences, which the tables made again start at their highest id.\nDELETE FROM sqlite_sequence WHERE name IN (''backups'', ''commands'');\nINSERT INTO sqlite_sequence (name, seq) SELECT name, seq FROM temp.down_sequence;\n\n-- 1. The view and its triggers, as 0014 made them.\nCREATE VIEW events AS\nSELECT id, uuid, cube_id, time, kind, source, level, device, serial, user_id, data FROM log;\nCREATE TRIGGER events_insert INSTEAD OF INSERT ON events\nBEGIN\n    INSERT INTO log (id, uuid, cube_id, time, kind, source, level, device, serial, user_id, data)\n    VALUES (NEW.id, NEW.uuid, NEW.cube_id, NEW.time, NEW.kind, coalesce(NEW.source, ''''), coalesce(NEW.level, 0),\n            coalesce(NEW.device, ''''), coalesce(NEW.serial, ''''), NEW.user_id, NEW.data);\nEND;\nCREATE TRIGGER events_update INSTEAD OF UPDATE ON events\nBEGIN\n    UPDATE log SET uuid = NEW.uuid, cube_id = NEW.cube_id, time = NEW.time, kind = NEW.kind, source = NEW.source,\n                   level = NEW.level, device = NEW.device, serial = NEW.serial, user_id = NEW.user_id, data = NEW.data\n    WHERE id = OLD.id;\nEND;\nCREATE TRIGGER events_delete INSTEAD OF DELETE ON events\nBEGIN\n    DELETE FROM log WHERE id = OLD.id;\nEND;\n\nDROP TABLE temp.down_keys;\nDROP TABLE temp.down_users;\nDROP TABLE temp.down_names;\nDROP TABLE temp.down_roles;\nDROP TABLE temp.down_cubes;\nDROP TABLE temp.down_sequence;\n','\n',char(10)));
INSERT INTO schema_version VALUES(25,24,'2026-12-14T17:10:46.613Z','massimo v0.18.0-alpha.3 (go1.26.12, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0025_token_parent.sql (AP MobileApp v1.1, Block 8;\n-- docs/store.md section 5, "Migrations"): massimo store downgrade runs\n-- it to take a file back to schema 24. It loses what 0025 added, and\n-- only that: which key made a session. A session made from a key lives\n-- on as a session of a sign-in does, and revoking its key no longer ends\n-- it; it is listed and revoked under its user''s tokens.\nDROP INDEX tokens_parent;\nALTER TABLE tokens DROP COLUMN parent_id;\n','\n',char(10)));
INSERT INTO schema_version VALUES(26,24,'2026-12-14T17:10:46.614Z','massimo v0.18.0-alpha.3 (go1.26.12, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0026_backup_pending.sql (AP BackupWatch v1.0, Block\n-- 1; docs/store.md section 5, "Migrations"): massimo store downgrade\n-- runs it to take a file back to schema 25. It loses what 0026 added,\n-- and only that: the windows of a Cube''s pending automatic backup. The\n-- binary of 25 starts them again at its first look, as every start did\n-- before 0026.\nDROP TABLE backup_pending;\n','\n',char(10)));
INSERT INTO schema_version VALUES(100,24,'2026-12-14T17:10:46.616Z','massimo v0.18.0-alpha.3 (go1.26.12, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0100_token_revoke.sql (AP MobileApp v1.6, Block 21;\n-- docs/store.md section 5, "Migrations"): massimo store downgrade runs\n-- it to take a file back to schema 26. It loses what 0100 added, and\n-- only that: each token''s revoke code. A code a client still posts then\n-- ends nothing, and the client falls back to ending its token at its\n-- next sign-in.\nDROP INDEX tokens_revoke;\nALTER TABLE tokens DROP COLUMN revoke_hash;\n','\n',char(10)));
INSERT INTO schema_version VALUES(101,24,'2026-12-14T17:10:46.618Z','massimo v0.18.0-alpha.3 (go1.26.12, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0101_token_maker.sql (AP KeyLife v1.0, Block 2;\n-- docs/store.md section 5, "Migrations"): massimo store downgrade runs\n-- it to take a file back to schema 100. It loses what 0101 added, and\n-- only that: which key made a key. A key made by a key lives on as one\n-- made by a session does, and revoking its maker no longer revokes it;\n-- it is listed and revoked under its user''s tokens.\nDROP INDEX tokens_made_by;\nALTER TABLE tokens DROP COLUMN made_by;\n','\n',char(10)));
INSERT INTO schema_version VALUES(102,24,'2026-12-14T17:10:46.620Z','massimo v0.18.0-alpha.3 (go1.26.12, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0102_token_idle.sql (AP KeyLife v1.0, Block 3;\n-- docs/store.md section 5, "Migrations"): massimo store downgrade runs\n-- it to take a file back to schema 101. It loses what 0102 added, and\n-- only that: which keys were kept from the idle limit. A binary of 101\n-- knows no idle limit, so no key ends by it there; a binary of 102 or\n-- later that opens the file again holds every key to the limit.\nALTER TABLE tokens DROP COLUMN idle_exempt;\n','\n',char(10)));
INSERT INTO schema_version VALUES(103,24,'2026-12-14T17:10:46.623Z','massimo v0.18.0-alpha.3 (go1.26.12, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0103_server_backups.sql (AP ServerBackup v1.0, Block\n-- 2; docs/store.md section 5, "Migrations"): massimo store downgrade\n-- runs it to take a file back to schema 102. It loses what 0103 added,\n-- and only that: the catalogue of the server''s backups, their keys and\n-- targets, and the capabilities backup.server and backup.retry of every\n-- role. The backups'' files stay where they are, and a later 0103 finds\n-- them again by a scan of the target added anew.\nDROP TABLE server_backup_copies;\nDROP TABLE server_backups;\nDROP TABLE server_backup_targets;\nDROP TABLE server_backup_keys;\nDELETE FROM role_capabilities WHERE capability IN (''backup.server'', ''backup.retry'');\n','\n',char(10)));
INSERT INTO schema_version VALUES(104,24,'2026-12-14T17:10:46.627Z','massimo v0.18.0-alpha.3 (go1.26.12, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0104_push_identity.sql (AP IntegrationLeftovers v1.0,\n-- Block 1; docs/store.md section 5, "Migrations"): massimo store\n-- downgrade runs it to take a file back to schema 103. It loses what\n-- 0104 added, and only that: which identity and which installation made\n-- a push subscription through an integration. The row stays, and a\n-- binary of 103 sends to it by its own rule, as before 0104; the rows\n-- 0104 removed stay removed.\nDROP INDEX push_subscriptions_identity;\nALTER TABLE push_subscriptions DROP COLUMN instance_id;\nALTER TABLE push_subscriptions DROP COLUMN identity_id;\n','\n',char(10)));
INSERT INTO schema_version VALUES(105,24,'2026-12-14T17:10:46.628Z','massimo v0.18.0-alpha.3 (go1.26.12, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0105_notifications_capability.sql (AP\n-- IntegrationLeftovers v1.1, Block 4; docs/store.md section 5,\n-- "Migrations"): massimo store downgrade runs it to take a file back to\n-- schema 104. It removes notifications from every role''s set, from every\n-- integration''s maximum, the list''s other entries kept in their order,\n-- and from the capabilities disabled for every role; it loses which\n-- roles, maxima and switch-offs held it, and only that. A binary of 104\n-- notifies by preferences, as before 0105.\nDELETE FROM role_capabilities WHERE capability = ''notifications'';\nUPDATE integrations SET max_caps = (\n    SELECT json_group_array(value ORDER BY key) FROM json_each(integrations.max_caps) WHERE value <> ''notifications'')\nWHERE EXISTS (SELECT 1 FROM json_each(integrations.max_caps) WHERE value = ''notifications'');\nDELETE FROM capabilities_disabled WHERE capability = ''notifications'';\n','\n',char(10)));
INSERT INTO schema_version VALUES(106,24,'2026-12-14T17:10:46.630Z','massimo v0.18.0-alpha.3 (go1.26.12, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0106_token_secret_at.sql (AP KeyLife v1.2, Block 8;\n-- docs/store.md section 5, "Migrations"): massimo store downgrade runs\n-- it to take a file back to schema 105. It loses what 0106 added, and\n-- only that: when each key last took a new secret. A binary of 105\n-- counts the idle clock from a key''s last use or its making alone.\nALTER TABLE tokens DROP COLUMN secret_at;\n','\n',char(10)));
INSERT INTO schema_version VALUES(107,24,'2026-12-14T17:10:46.637Z','massimo v0.18.0-alpha.3 (go1.26.12, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0107_server_backup_errors.sql (AP ErrorCauses v1.0,\n-- Block 3; docs/store.md section 5, "Migrations"): massimo store\n-- downgrade runs it to take a file back to schema 106. It loses what\n-- 0107 added, and only that: the codes and the params of the server\n-- backups'' and their copies'' errors. The errors'' texts stay, which a\n-- binary of 106 shows, and a binary of 107 that opens the file again\n-- shows them alone.\nALTER TABLE server_backups DROP COLUMN error_code;\nALTER TABLE server_backups DROP COLUMN error_params;\nALTER TABLE server_backup_copies DROP COLUMN error_code;\nALTER TABLE server_backup_copies DROP COLUMN error_params;\n','\n',char(10)));
INSERT INTO schema_version VALUES(108,24,'2026-12-14T17:10:46.641Z','massimo v0.18.0-alpha.3 (go1.26.12, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0108_token_from.sql (AP KeyLife v1.3, Block 11;\n-- docs/store.md section 5, "Migrations"): massimo store downgrade runs\n-- it to take a file back to schema 107. It loses what 0108 added, and\n-- only that: each key''s list of addresses and each integration''s list\n-- for its key, so every key is let in from anywhere again.\nALTER TABLE tokens DROP COLUMN allowed_from;\nALTER TABLE integrations DROP COLUMN key_from;\n','\n',char(10)));
INSERT INTO schema_version VALUES(109,24,'2026-12-14T17:10:46.644Z','massimo v0.18.0-alpha.3 (go1.26.12, linux/amd64)',replace('-- SPDX-License-Identifier: AGPL-3.0-or-later\n-- Copyright (C) 2026 The Massimo Authors\n--\n-- The down part of 0109_token_manages.sql (AP KeyLife v1.3, Block 12;\n-- docs/store.md section 5, "Migrations"): massimo store downgrade runs\n-- it to take a file back to schema 108. It loses what 0109 added, and\n-- only that: which keys manage other users without the password.\nALTER TABLE tokens DROP COLUMN manages_users;\n','\n',char(10)));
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
INSERT INTO tokens VALUES(1,'01a27589-107d-7b6b-b73d-c6440be7dbd4',1,'api','3dbd5e608845edf5f2de485da50c0a11655a49b1b5a2188168036453ab3f1b64','MASSIMO_API_TOKEN','2026-12-14T17:10:46.653Z',NULL,'2026-12-14T17:10:46.801Z','127.0.0.1',NULL,1,'01a27589-0f60-7368-9ecd-f63d6976e877',NULL,NULL,NULL,0,NULL,NULL,0);
INSERT INTO tokens VALUES(2,'01a27589-1533-7560-9d0b-287d1687e8f3',2,'api','06481a0f11aad3c1e4e5444741d3916029f2234ffd64cef415500fcd23a370f3','fixture','2026-12-14T17:10:47.859Z',NULL,'2026-12-14T17:10:47.905Z','127.0.0.1',NULL,1,'01a27589-0f60-7368-9ecd-f63d6976e877',NULL,'5e85cca48e5ed67ce4c69f086a4bc9f234ab54f6ee6801406bd535d5896b3f93',NULL,0,NULL,NULL,0);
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
INSERT INTO settings VALUES('node.id','"01a27589-0f60-7368-9ecd-f63d6976e877"','2026-12-14T17:10:46.368Z',NULL,1,NULL,'01a27589-0f60-7368-9ecd-f63d6976e877');
INSERT INTO settings VALUES('tenant.id','"01a27589-0f60-7383-9967-9f211324c8f1"','2026-12-14T17:10:46.368Z',NULL,1,NULL,'01a27589-0f60-7368-9ecd-f63d6976e877');
INSERT INTO settings VALUES('log.server_version','"v0.18.0-alpha.3"','2026-12-14T17:10:46.689Z',NULL,1,NULL,'01a27589-0f60-7368-9ecd-f63d6976e877');
INSERT INTO settings VALUES('stale_after','"36h"','2026-12-14T17:10:46.886Z',1,1,NULL,'01a27589-0f60-7368-9ecd-f63d6976e877');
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
INSERT INTO audit VALUES(1,'01a27589-1170-70b8-999b-7ab7dd1fb88b','2026-12-14T17:10:46.883Z',1,1,'127.0.0.1','settings.update',NULL,'','{"body":{"stale_after":"36h"},"bytes":22,"method":"PUT","ms":12,"path":"/api/v1/settings","status":200}','ok',1,1);
INSERT INTO audit VALUES(2,'01a27589-1196-762f-8ad0-7b54fc782c9d','2026-12-14T17:10:46.930Z',1,1,'127.0.0.1','setpoint',1,'room:1','{"body":{"mode":"manual","temp":21.5},"bytes":32,"method":"PUT","ms":3,"path":"/api/v1/cubes/KEQ0000100/devices/000001/setpoint","status":200}','ok',2,1);
INSERT INTO audit VALUES(3,'01a27589-125f-758f-8a97-d260b2213b5a','2026-12-14T17:10:46.982Z',1,1,'127.0.0.1','setpoint',1,'room:5','{"body":{"mode":"manual","temp":20},"bytes":30,"method":"PUT","ms":152,"path":"/api/v1/cubes/KEQ0000100/rooms/5/setpoint","status":200}','ok',4,1);
INSERT INTO audit VALUES(4,'01a27589-132a-728e-b1cb-b475dfbdcfd6','2026-12-14T17:10:47.157Z',1,1,'127.0.0.1','room.rename',1,'room:5','{"body":{"name":"Fixture room"},"bytes":24,"method":"PUT","ms":178,"path":"/api/v1/cubes/KEQ0000100/rooms/5","status":200}','ok',6,1);
INSERT INTO audit VALUES(5,'01a27589-1406-70b0-b2ed-ae407a161150','2026-12-14T17:10:47.367Z',1,1,'127.0.0.1','backup.take',1,'cube:KEQ0000100','{"body":{},"bytes":2,"method":"POST","ms":190,"path":"/api/v1/cubes/KEQ0000100/backups","status":201}','ok',8,1);
INSERT INTO audit VALUES(6,'01a27589-14f4-76bf-92e5-2e4d9fea3fd9','2026-12-14T17:10:47.796Z',NULL,NULL,'cli','user.add',NULL,'user:anna','{"password":true,"role":"viewer"}','ok',NULL,NULL);
INSERT INTO audit VALUES(7,'01a27589-153a-74fa-9a4d-3d825254d109','2026-12-14T17:10:47.866Z',NULL,NULL,'cli','token.add',NULL,'token:2','{"label":"fixture","user":"anna"}','ok',NULL,NULL);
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
INSERT INTO backups VALUES(1,'01a27589-13fd-713c-8447-6f516408ad6a',1,'2026-12-14T17:10:47.548Z','manual','json','massimo v0.18.0-alpha.3 (go1.26.12, linux/amd64)',26168,'3f8d2932d3b81a8051736780004e034fec004e0384b541d6863966e59970a438',1,'',1,NULL,'01a27589-0f60-7368-9ecd-f63d6976e877');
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
INSERT INTO commands VALUES(1,'01a27589-1164-7667-90c1-f29682dbe66f',NULL,NULL,1,1,'','settings.update','','{"hash":"a1a56e0ab8f245f264cab562d3430faa07b670437af7d261b6497c8824be7018","method":"PUT","path":"/api/v1/settings","query":""}','acknowledged',200,replace('{\n  "announce": {\n    "value": "auto",\n    "default": "auto",\n    "set": false,\n    "in_effect": "off",\n    "applies": "restart"\n  },\n  "audit.keep_days": {\n    "value": "365",\n    "default": "365",\n    "set": false,\n    "in_effect": "365",\n    "applies": "now"\n  },\n  "auth.keep_open": {\n    "value": "false",\n    "default": "false",\n    "set": false,\n    "in_effect": "false",\n    "applies": "now"\n  },\n  "auth.key_idle_days": {\n    "value": "0",\n    "default": "0",\n    "set": false,\n    "in_effect": "0",\n    "applies": "now"\n  },\n  "auth.password_login": {\n    "value": "true",\n    "default": "true",\n    "set": false,\n    "in_effect": "true",\n    "applies": "now"\n  },\n  "auth.password_reveal": {\n    "value": "true",\n    "default": "true",\n    "set": false,\n    "in_effect": "true",\n    "applies": "now"\n  },\n  "backups.auto_max": {\n    "value": "120",\n    "default": "120",\n    "set": false,\n    "in_effect": "120",\n    "applies": "now"\n  },\n  "backups.auto_min": {\n    "value": "60",\n    "default": "60",\n    "set": false,\n    "in_effect": "60",\n    "applies": "now"\n  },\n  "backups.keep_days_auto": {\n    "value": "90",\n    "default": "90",\n    "set": false,\n    "in_effect": "90",\n    "applies": "now"\n  },\n  "backups.keep_days_manual": {\n    "value": "365",\n    "default": "365",\n    "set": false,\n    "in_effect": "365",\n    "applies": "now"\n  },\n  "backups.keep_newest": {\n    "value": "10",\n    "default": "10",\n    "set": false,\n    "in_effect": "10",\n    "applies": "now"\n  },\n  "commands.keep_days": {\n    "value": "0",\n    "default": "0",\n    "set": false,\n    "in_effect": "0",\n    "applies": "now"\n  },\n  "discover_interval": {\n    "value": "30m",\n    "default": "30m",\n    "set": false,\n    "in_effect": "0",\n    "applies": "restart",\n    "fixed_by": "-discover-interval"\n  },\n  "duty_wait": {\n    "value": "10m",\n    "default": "10m",\n    "set": false,\n    "in_effect": "10m",\n    "applies": "restart"\n  },\n  "integrations.requests": {\n    "value": "true",\n    "default": "true",\n    "set": false,\n    "in_effect": "true",\n    "applies": "now"\n  },\n  "log.keep_days": {\n    "value": "30",\n    "default": "30",\n    "set": false,\n    "in_effect": "30",\n    "applies": "now"\n  },\n  "node.id": {\n    "value": "01a27589-0f60-7368-9ecd-f63d6976e877",\n    "set": true,\n    "read_only": true\n  },\n  "poll_interval": {\n    "value": "10s",\n    "default": "10s",\n    "set": false,\n    "in_effect": "10s",\n    "applies": "restart"\n  },\n  "refresh_interval": {\n    "value": "6h",\n    "default": "6h",\n    "set": false,\n    "in_effect": "6h",\n    "applies": "restart"\n  },\n  "serverbackup.time": {\n    "value": "03:30",\n    "default": "03:30",\n    "set": false,\n    "in_effect": "03:30",\n    "applies": "now"\n  },\n  "stale_after": {\n    "value": "36h",\n    "default": "50h",\n    "set": true,\n    "in_effect": "36h",\n    "applies": "now"\n  },\n  "stale_after_wall": {\n    "value": "24h",\n    "default": "24h",\n    "set": false,\n    "in_effect": "24h",\n    "applies": "now"\n  },\n  "tenant.id": {\n    "value": "01a27589-0f60-7383-9967-9f211324c8f1",\n    "set": true,\n    "read_only": true\n  },\n  "update.auto": {\n    "value": "off",\n    "default": "off",\n    "set": false,\n    "in_effect": "off",\n    "applies": "now"\n  },\n  "update.auto_window": {\n    "value": "03:00-05:00",\n    "default": "03:00-05:00",\n    "set": false,\n    "in_effect": "03:00-05:00",\n    "applies": "now"\n  },\n  "update.channel": {\n    "value": "alpha",\n    "default": "alpha",\n    "set": false,\n    "in_effect": "alpha",\n    "applies": "now"\n  },\n  "window_alert_after": {\n    "value": "10m",\n    "default": "10m",\n    "set": false,\n    "in_effect": "10m",\n    "applies": "now"\n  },\n  "window_warn_after": {\n    "value": "5m",\n    "default": "5m",\n    "set": false,\n    "in_effect": "5m",\n    "applies": "now"\n  }\n}\n','\n',char(10)),'2026-12-14T17:10:46.884Z','2026-12-14T17:10:46.896Z','2026-12-14T17:10:46.896Z',2,'01a27589-0f60-7368-9ecd-f63d6976e877');
INSERT INTO commands VALUES(2,'01a27589-1193-707f-9477-5cf10797f745',NULL,1,1,1,'','setpoint','room:1','{"hash":"5f293fe771d4140c4d78bd5ca35c947081e85a71e01c32ef3516aa9c167b428a","method":"PUT","path":"/api/v1/cubes/KEQ0000100/devices/000001/setpoint","query":""}','acknowledged',200,replace('{\n  "budget": {\n    "duty_cycle_pct": 0,\n    "free_memory_slots": 49,\n    "updated_at": "2026-12-14T18:10:46.933776249+01:00",\n    "max_memory_slots": 50\n  },\n  "confirmation": "pending",\n  "discarded": false,\n  "ok": true\n}\n','\n',char(10)),'2026-12-14T17:10:46.931Z','2026-12-14T17:10:46.934Z','2026-12-14T17:10:46.934Z',3,'01a27589-0f60-7368-9ecd-f63d6976e877');
INSERT INTO commands VALUES(3,'01a27589-1194-73c7-becf-2e5146ab0d76',2,1,1,1,'','step','','{"key":"setpoint:room:1","lines":1,"priority":2,"radio":1,"reconnect":false,"room":0,"wakeup":false}','acknowledged',0,'{"answers":["S:00,0,31"],"budget":{"duty_cycle_pct":0,"free_memory_slots":49,"updated_at":"2026-12-14T18:10:46.933776249+01:00","max_memory_slots":50},"discarded":false}','2026-12-14T17:10:46.932Z','2026-12-14T17:10:46.933Z','2026-12-14T17:10:46.933Z',3,'01a27589-0f60-7368-9ecd-f63d6976e877');
INSERT INTO commands VALUES(4,'01a27589-11c6-7b02-8ce0-43f091cb08fe',NULL,1,1,1,'','setpoint','room:5','{"hash":"a9a58674ca9751b99aedd555853431c98e615da74c321f416726add642100bb3","method":"PUT","path":"/api/v1/cubes/KEQ0000100/rooms/5/setpoint","query":""}','acknowledged',200,replace('{\n  "budget": {\n    "duty_cycle_pct": 0,\n    "free_memory_slots": 49,\n    "updated_at": "2026-12-14T18:10:47.134961449+01:00",\n    "max_memory_slots": 50\n  },\n  "confirmation": "pending",\n  "discarded": false,\n  "ok": true\n}\n','\n',char(10)),'2026-12-14T17:10:46.982Z','2026-12-14T17:10:47.135Z','2026-12-14T17:10:47.135Z',3,'01a27589-0f60-7368-9ecd-f63d6976e877');
INSERT INTO commands VALUES(5,'01a27589-11c7-7ae9-b3c4-0ff7aa383c7b',4,1,1,1,'','step','','{"key":"setpoint:room:5","lines":1,"priority":2,"radio":1,"reconnect":false,"room":0,"wakeup":false}','acknowledged',0,'{"answers":["S:00,0,31"],"budget":{"duty_cycle_pct":0,"free_memory_slots":49,"updated_at":"2026-12-14T18:10:47.134961449+01:00","max_memory_slots":50},"discarded":false}','2026-12-14T17:10:46.983Z','2026-12-14T17:10:47.135Z','2026-12-14T17:10:47.135Z',3,'01a27589-0f60-7368-9ecd-f63d6976e877');
INSERT INTO commands VALUES(6,'01a27589-1275-7ccd-b623-d5df1adea6fd',NULL,1,1,1,'','room.rename','room:5','{"hash":"7d19666eb667d8055bcb96ccb00bb6094c6e85e3933dcb23c7b62574be0875e0","method":"PUT","path":"/api/v1/cubes/KEQ0000100/rooms/5","query":""}','acknowledged',200,replace('{\n  "ok": true\n}\n','\n',char(10)),'2026-12-14T17:10:47.157Z','2026-12-14T17:10:47.338Z','2026-12-14T17:10:47.338Z',3,'01a27589-0f60-7368-9ecd-f63d6976e877');
INSERT INTO commands VALUES(7,'01a27589-127a-769e-a1b3-df3b527a7c62',6,1,1,1,'','step','','{"key":"metadata","lines":1,"priority":2,"radio":0,"reconnect":false,"room":0,"wakeup":false}','acknowledged',0,'{"answers":["A:"],"budget":{"duty_cycle_pct":0,"free_memory_slots":49,"updated_at":"2026-12-14T18:10:47.134961449+01:00","max_memory_slots":50},"discarded":false}','2026-12-14T17:10:47.162Z','2026-12-14T17:10:47.337Z','2026-12-14T17:10:47.337Z',3,'01a27589-0f60-7368-9ecd-f63d6976e877');
INSERT INTO commands VALUES(8,'01a27589-1347-7b7a-bb58-61363218ec6e',NULL,1,1,1,'','backup.take','cube:KEQ0000100','{"hash":"100f64b5013f924491098335cbb093208b009a8b0461887abc12f9c6cdb591d1","method":"POST","path":"/api/v1/cubes/KEQ0000100/backups","query":""}','acknowledged',201,replace('{\n  "id": 1,\n  "taken_at": "2026-12-14T17:10:47.548Z",\n  "reason": "manual",\n  "format": "json",\n  "tool": "massimo v0.18.0-alpha.3 (go1.26.12, linux/amd64)",\n  "size": 26168,\n  "sha256": "3f8d2932d3b81a8051736780004e034fec004e0384b541d6863966e59970a438",\n  "user": "owner"\n}\n','\n',char(10)),'2026-12-14T17:10:47.367Z','2026-12-14T17:10:47.559Z','2026-12-14T17:10:47.559Z',3,'01a27589-0f60-7368-9ecd-f63d6976e877');
INSERT INTO commands VALUES(9,'01a27589-1348-7cdd-b91e-aed3a95a02c1',8,1,1,1,'','step','','{"key":"","lines":1,"priority":2,"radio":0,"reconnect":false,"room":0,"wakeup":false}','acknowledged',0,'{"answers":["F:ntp.homematic.com,ntp.homematic.com"],"budget":{"duty_cycle_pct":0,"free_memory_slots":49,"updated_at":"2026-12-14T18:10:47.134961449+01:00","max_memory_slots":50},"discarded":false}','2026-12-14T17:10:47.368Z','2026-12-14T17:10:47.538Z','2026-12-14T17:10:47.538Z',3,'01a27589-0f60-7368-9ecd-f63d6976e877');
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
INSERT INTO log VALUES(1,'01a27589-10b7-74c5-be32-50efe604705f',NULL,'2026-12-14T17:10:46.690Z','server_started','system',0,'','',NULL,'{"kind":"server_started","source":"system","level":"info","summary":{"version":"v0.18.0-alpha.3"},"time":"2026-12-14T18:10:46.690092348+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(2,'01a27589-10b7-75dd-bd90-5050dd2c7fc5',1,'2026-12-14T17:10:46.695Z','hello','cube',-4,'','',NULL,'{"kind":"hello","source":"cube","level":"debug","summary":{"duty_cycle_pct":0,"firmware":"1.1.3","free_memory_slots":50},"time":"2026-12-14T18:10:46.695028348+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(3,'01a27589-10b7-7659-9279-9d73bbe0155c',1,'2026-12-14T17:10:46.696Z','metadata','cube',-4,'','',NULL,'{"kind":"metadata","source":"cube","level":"debug","summary":{"devices":8,"rooms":6},"time":"2026-12-14T18:10:46.696494348+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(4,'01a27589-10b7-76a9-85e1-a9f300aa8a2d',1,'2026-12-14T17:10:46.697Z','config','cube',-4,'0a0107','KEQ0000100',NULL,'{"kind":"config","device":"0a0107","serial":"KEQ0000100","source":"cube","level":"debug","summary":{"portal_enabled":false,"tz_summer":"BST","tz_winter":"GMT"},"time":"2026-12-14T18:10:46.697819648+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(5,'01a27589-10b7-76f6-8fec-2d087fcce3b2',1,'2026-12-14T17:10:46.698Z','config','device',-4,'0a010d','MEQ0000106',NULL,'{"kind":"config","device":"0a010d","serial":"MEQ0000106","source":"device","level":"debug","state":{"rf_address":"0a010d","type":"radiator_thermostat","name":"Radiator Schlafzimmer","room_id":6,"serial":"MEQ0000106","reported":true,"state":{"mode":"auto","setpoint":21,"actual_temp":21.3,"valve_pct":20,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-14T18:10:46.691481748+01:00","battery":"ok","comfort_temp":21.5,"eco_temp":16.5},"summary":{"comfort_temp":21.5,"eco_temp":16.5,"temp_offset":0},"time":"2026-12-14T18:10:46.698135148+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(6,'01a27589-10b7-77fd-a427-11f25c0457b4',1,'2026-12-14T17:10:46.699Z','config','device',-4,'0a0108','MEQ0000103',NULL,'{"kind":"config","device":"0a0108","serial":"MEQ0000103","source":"device","level":"debug","state":{"rf_address":"0a0108","type":"radiator_thermostat","name":"Radiator Thermostat 1","room_id":3,"serial":"MEQ0000103","reported":true,"state":{"mode":"manual","setpoint":20.5,"actual_temp":19.8,"valve_pct":25,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-14T18:10:46.691481748+01:00","battery":"ok","comfort_temp":22,"eco_temp":15},"summary":{"comfort_temp":22,"eco_temp":15,"temp_offset":0},"time":"2026-12-14T18:10:46.699008748+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(7,'01a27589-10b7-786f-9b56-86f36d9c5ec7',1,'2026-12-14T17:10:46.699Z','config','device',-4,'0a0109','MEQ0000102',NULL,'{"kind":"config","device":"0a0109","serial":"MEQ0000102","source":"device","level":"debug","state":{"rf_address":"0a0109","type":"radiator_thermostat","name":"Radiator Büro","room_id":2,"serial":"MEQ0000102","reported":true,"state":{"mode":"auto","setpoint":20,"actual_temp":22.4,"valve_pct":30,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-14T18:10:46.691481748+01:00","battery":"ok","comfort_temp":22,"eco_temp":15},"summary":{"comfort_temp":22,"eco_temp":15,"temp_offset":0},"time":"2026-12-14T18:10:46.699470548+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(8,'01a27589-10b7-78c6-af03-ffdfb8cd8214',1,'2026-12-14T17:10:46.699Z','config','device',-4,'0a010b','MEQ0000104',NULL,'{"kind":"config","device":"0a010b","serial":"MEQ0000104","source":"device","level":"debug","state":{"rf_address":"0a010b","type":"radiator_thermostat","name":"Radiator Kind 2","room_id":4,"serial":"MEQ0000104","reported":true,"state":{"mode":"manual","setpoint":19.5,"actual_temp":20.5,"valve_pct":35,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-14T18:10:46.691481748+01:00","battery":"ok","comfort_temp":22,"eco_temp":15},"summary":{"comfort_temp":22,"eco_temp":15,"temp_offset":0},"time":"2026-12-14T18:10:46.699978548+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(9,'01a27589-10b7-790f-9fe6-1efbb024c63c',1,'2026-12-14T17:10:46.700Z','config','device',-4,'0a010a','MEQ0000101',NULL,'{"kind":"config","device":"0a010a","serial":"MEQ0000101","source":"device","level":"debug","state":{"rf_address":"0a010a","type":"radiator_thermostat","name":"Radiator Wohnzimmer","room_id":1,"serial":"MEQ0000101","reported":true,"state":{"mode":"auto","setpoint":19,"actual_temp":18.7,"valve_pct":40,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-14T18:10:46.691481748+01:00","battery":"ok","comfort_temp":22,"eco_temp":15},"summary":{"comfort_temp":22,"eco_temp":15,"temp_offset":0},"time":"2026-12-14T18:10:46.700366948+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(10,'01a27589-10b7-7989-9edd-a8dc370a1e55',1,'2026-12-14T17:10:46.700Z','config','device',-4,'0a010c','MEQ0000105',NULL,'{"kind":"config","device":"0a010c","serial":"MEQ0000105","source":"device","level":"debug","state":{"rf_address":"0a010c","type":"radiator_thermostat","name":"Radiator Kind 1","room_id":5,"serial":"MEQ0000105","reported":true,"state":{"mode":"manual","setpoint":18.5,"actual_temp":19.2,"valve_pct":45,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-14T18:10:46.691481748+01:00","battery":"ok","comfort_temp":22,"eco_temp":15},"summary":{"comfort_temp":22,"eco_temp":15,"temp_offset":0},"time":"2026-12-14T18:10:46.700734548+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(11,'01a27589-10b7-79dd-8719-4b89f74e9b66',1,'2026-12-14T17:10:46.701Z','config','device',-4,'0a1b2c','MEQ0000001',NULL,'{"kind":"config","device":"0a1b2c","serial":"MEQ0000001","source":"device","level":"debug","state":{"rf_address":"0a1b2c","type":"shutter_contact","name":"Fenster Kind 1","room_id":5,"serial":"MEQ0000001","reported":true,"state":{"mode":"vacation","window_open":true,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-14T18:10:46.691481748+01:00","window":{"open_since":"2026-12-14T18:10:46.691481748+01:00","warn_at":"2026-12-14T18:15:46.691481748+01:00","alert_at":"2026-12-14T18:20:46.691481748+01:00"},"battery":"ok"},"summary":{"firmware":16},"time":"2026-12-14T18:10:46.701082048+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(12,'01a27589-10b7-7aa4-84bc-b570b64f4618',1,'2026-12-14T17:10:46.701Z','config','device',-4,'0a010e','MEQ0000107',NULL,'{"kind":"config","device":"0a010e","serial":"MEQ0000107","source":"device","level":"debug","state":{"rf_address":"0a010e","type":"eco_switch","name":"Eco-Taster Kind 2","room_id":4,"serial":"MEQ0000107","reported":true,"state":{"mode":"auto","battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-14T18:10:46.691481748+01:00","battery":"ok"},"summary":{"firmware":16},"time":"2026-12-14T18:10:46.701408448+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(13,'01a27589-10b7-7b0e-a91d-bc8e53cc7213',1,'2026-12-14T17:10:46.706Z','state','device',0,'0a010d','MEQ0000106',NULL,'{"kind":"state","device":"0a010d","serial":"MEQ0000106","source":"device","level":"info","state":{"rf_address":"0a010d","type":"radiator_thermostat","name":"Radiator Schlafzimmer","room_id":6,"serial":"MEQ0000106","reported":true,"state":{"mode":"auto","setpoint":21,"actual_temp":21.3,"valve_pct":20,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-14T18:10:46.691481748+01:00","battery":"ok","comfort_temp":21.5,"eco_temp":16.5},"time":"2026-12-14T18:10:46.706169548+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(14,'01a27589-10b7-7b87-9527-a6d2686559fa',1,'2026-12-14T17:10:46.707Z','state','device',0,'0a0108','MEQ0000103',NULL,'{"kind":"state","device":"0a0108","serial":"MEQ0000103","source":"device","level":"info","state":{"rf_address":"0a0108","type":"radiator_thermostat","name":"Radiator Thermostat 1","room_id":3,"serial":"MEQ0000103","reported":true,"state":{"mode":"manual","setpoint":20.5,"actual_temp":19.8,"valve_pct":25,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-14T18:10:46.691481748+01:00","battery":"ok","comfort_temp":22,"eco_temp":15},"time":"2026-12-14T18:10:46.707954048+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(15,'01a27589-10b7-7bdb-9a7f-b746b4de28e6',1,'2026-12-14T17:10:46.708Z','state','device',0,'0a0109','MEQ0000102',NULL,'{"kind":"state","device":"0a0109","serial":"MEQ0000102","source":"device","level":"info","state":{"rf_address":"0a0109","type":"radiator_thermostat","name":"Radiator Büro","room_id":2,"serial":"MEQ0000102","reported":true,"state":{"mode":"auto","setpoint":20,"actual_temp":22.4,"valve_pct":30,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-14T18:10:46.691481748+01:00","battery":"ok","comfort_temp":22,"eco_temp":15},"time":"2026-12-14T18:10:46.708206748+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(16,'01a27589-10b7-7c38-996c-e58e5b419d5e',1,'2026-12-14T17:10:46.708Z','state','device',0,'0a010b','MEQ0000104',NULL,'{"kind":"state","device":"0a010b","serial":"MEQ0000104","source":"device","level":"info","state":{"rf_address":"0a010b","type":"radiator_thermostat","name":"Radiator Kind 2","room_id":4,"serial":"MEQ0000104","reported":true,"state":{"mode":"manual","setpoint":19.5,"actual_temp":20.5,"valve_pct":35,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-14T18:10:46.691481748+01:00","battery":"ok","comfort_temp":22,"eco_temp":15},"time":"2026-12-14T18:10:46.708427848+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(17,'01a27589-10b7-7c88-9205-b6ce713f6752',1,'2026-12-14T17:10:46.708Z','state','device',0,'0a010a','MEQ0000101',NULL,'{"kind":"state","device":"0a010a","serial":"MEQ0000101","source":"device","level":"info","state":{"rf_address":"0a010a","type":"radiator_thermostat","name":"Radiator Wohnzimmer","room_id":1,"serial":"MEQ0000101","reported":true,"state":{"mode":"auto","setpoint":19,"actual_temp":18.7,"valve_pct":40,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-14T18:10:46.691481748+01:00","battery":"ok","comfort_temp":22,"eco_temp":15},"time":"2026-12-14T18:10:46.708625748+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(18,'01a27589-10b7-7cd8-8225-4a6e08bbda3d',1,'2026-12-14T17:10:46.708Z','state','device',0,'0a010c','MEQ0000105',NULL,'{"kind":"state","device":"0a010c","serial":"MEQ0000105","source":"device","level":"info","state":{"rf_address":"0a010c","type":"radiator_thermostat","name":"Radiator Kind 1","room_id":5,"serial":"MEQ0000105","reported":true,"state":{"mode":"manual","setpoint":18.5,"actual_temp":19.2,"valve_pct":45,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-14T18:10:46.691481748+01:00","battery":"ok","comfort_temp":22,"eco_temp":15},"time":"2026-12-14T18:10:46.708828948+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(19,'01a27589-10b7-7d2c-803d-cbb2581bd6a5',1,'2026-12-14T17:10:46.709Z','state','device',0,'0a1b2c','MEQ0000001',NULL,'{"kind":"state","device":"0a1b2c","serial":"MEQ0000001","source":"device","level":"info","state":{"rf_address":"0a1b2c","type":"shutter_contact","name":"Fenster Kind 1","room_id":5,"serial":"MEQ0000001","reported":true,"state":{"mode":"vacation","window_open":true,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-14T18:10:46.691481748+01:00","window":{"open_since":"2026-12-14T18:10:46.691481748+01:00","warn_at":"2026-12-14T18:15:46.691481748+01:00","alert_at":"2026-12-14T18:20:46.691481748+01:00"},"battery":"ok"},"time":"2026-12-14T18:10:46.709272248+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(20,'01a27589-10b7-7d7f-a8ff-d887c2f567fc',1,'2026-12-14T17:10:46.709Z','state','device',0,'0a010e','MEQ0000107',NULL,'{"kind":"state","device":"0a010e","serial":"MEQ0000107","source":"device","level":"info","state":{"rf_address":"0a010e","type":"eco_switch","name":"Eco-Taster Kind 2","room_id":4,"serial":"MEQ0000107","reported":true,"state":{"mode":"auto","battery_low":false,"error":false,"link_error":false},"last_seen":"2026-12-14T18:10:46.691481748+01:00","battery":"ok"},"time":"2026-12-14T18:10:46.709623948+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(21,'01a27589-10b7-7dcb-8fa7-e719a17a334f',1,'2026-12-14T17:10:46.710Z','connected','cube',0,'','',NULL,'{"kind":"connected","source":"cube","level":"info","summary":{"cause":"start","devices":8,"duty_cycle_pct":0,"firmware":"1.1.3","free_memory_slots":50,"rooms":6},"time":"2026-12-14T18:10:46.710562448+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(22,'01a27589-14f5-7568-8e36-62e0a5940c5c',NULL,'2026-12-14T17:10:47.797Z','change','config',0,'','',NULL,'{"kind":"change","level":"info","source":"config","summary":{"action":"user.add","set":{"password":true,"role":"viewer"},"subject":{"display_name":"","id":2,"name":"anna","role":"viewer","uuid":"01a27589-14f3-78fb-b63e-595077f39b06"},"target":"user:anna","via":"cli"},"time":"2026-12-14T18:10:47.797055251+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(23,'01a27589-153b-705d-be2a-be18e71f39ed',NULL,'2026-12-14T17:10:47.866Z','change','config',0,'','',NULL,'{"kind":"change","level":"info","source":"config","summary":{"action":"token.add","set":{"label":"fixture","user":"anna"},"target":"token:2","via":"cli"},"time":"2026-12-14T18:10:47.866730351+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(24,'01a27589-155a-73ce-ac53-c7060058d31b',NULL,'2026-12-14T17:10:46.883Z','change','config',0,'','',1,'{"kind":"change","source":"config","level":"info","summary":{"action":"settings.update","changes":{"stale_after":{"from":null,"to":"36h"}},"set":{"stale_after":"36h"}},"time":"2026-12-14T18:10:46.883575949+01:00","command":1}',1,'read',1);
INSERT INTO log VALUES(25,'01a27589-155a-75be-9c81-67af35e02442',1,'2026-12-14T17:10:46.932Z','command','queue',-4,'','',NULL,'{"kind":"command","source":"queue","level":"debug","summary":{"key":"setpoint:room:1","lines":1,"radio":1,"state":"queued","step":3},"time":"2026-12-14T18:10:46.932696049+01:00","command":2}',2,'read',NULL);
INSERT INTO log VALUES(26,'01a27589-155a-7659-871c-344ea3121b0c',1,'2026-12-14T17:10:46.933Z','command','queue',-4,'','',NULL,'{"kind":"command","source":"queue","level":"debug","summary":{"key":"setpoint:room:1","state":"sent","step":3},"time":"2026-12-14T18:10:46.933090149+01:00","command":2}',2,'read',NULL);
INSERT INTO log VALUES(27,'01a27589-155a-76b9-ad16-39facefd56a3',1,'2026-12-14T17:10:46.934Z','command','queue',0,'','',NULL,'{"kind":"command","source":"queue","level":"info","summary":{"duty_pct":0,"free_slots":49,"key":"setpoint:room:1","state":"acknowledged","step":3},"time":"2026-12-14T18:10:46.934314349+01:00","command":2}',2,'read',NULL);
INSERT INTO log VALUES(28,'01a27589-155a-7723-a43a-35ee672f49f8',1,'2026-12-14T17:10:46.930Z','change','config',0,'','',1,'{"kind":"change","source":"config","level":"info","summary":{"action":"setpoint","set":{"mode":"manual","temp":21.5},"target":"room:1"},"time":"2026-12-14T18:10:46.930637249+01:00","command":2}',2,'read',1);
INSERT INTO log VALUES(29,'01a27589-155a-777a-9d5d-33c21379c995',1,'2026-12-14T17:10:46.984Z','command','queue',-4,'','',NULL,'{"kind":"command","source":"queue","level":"debug","summary":{"key":"setpoint:room:5","lines":1,"radio":1,"state":"queued","step":5},"time":"2026-12-14T18:10:46.984294949+01:00","command":4}',4,'read',NULL);
INSERT INTO log VALUES(30,'01a27589-155a-77c9-8590-10cf46125138',1,'2026-12-14T17:10:47.134Z','command','queue',-4,'','',NULL,'{"kind":"command","source":"queue","level":"debug","summary":{"key":"setpoint:room:5","state":"sent","step":5},"time":"2026-12-14T18:10:47.134933349+01:00","command":4}',4,'read',NULL);
INSERT INTO log VALUES(31,'01a27589-155a-780f-bc1d-9a08cee74127',1,'2026-12-14T17:10:47.135Z','command','queue',0,'','',NULL,'{"kind":"command","source":"queue","level":"info","summary":{"duty_pct":0,"free_slots":49,"key":"setpoint:room:5","state":"acknowledged","step":5},"time":"2026-12-14T18:10:47.135276849+01:00","command":4}',4,'read',NULL);
INSERT INTO log VALUES(32,'01a27589-155a-7853-ba64-70affc1fbe33',1,'2026-12-14T17:10:46.982Z','change','config',0,'','',1,'{"kind":"change","source":"config","level":"info","summary":{"action":"setpoint","set":{"mode":"manual","temp":20},"target":"room:5"},"time":"2026-12-14T18:10:46.982398649+01:00","command":4}',4,'read',1);
INSERT INTO log VALUES(33,'01a27589-155a-78a5-8166-be119a29837f',1,'2026-12-14T17:10:47.162Z','command','queue',-4,'','',NULL,'{"kind":"command","source":"queue","level":"debug","summary":{"key":"metadata","lines":1,"radio":0,"state":"queued","step":7},"time":"2026-12-14T18:10:47.162883949+01:00","command":6}',6,'read',NULL);
INSERT INTO log VALUES(34,'01a27589-155a-78ea-a1dd-36a95085c6f8',1,'2026-12-14T17:10:47.336Z','command','queue',-4,'','',NULL,'{"kind":"command","source":"queue","level":"debug","summary":{"key":"metadata","state":"sent","step":7},"time":"2026-12-14T18:10:47.33672615+01:00","command":6}',6,'read',NULL);
INSERT INTO log VALUES(35,'01a27589-155a-7935-b3cb-c024b24c6d69',1,'2026-12-14T17:10:47.337Z','metadata','cube',0,'','',NULL,'{"kind":"metadata","source":"cube","level":"info","list_changes":[{"what":"room_renamed","room":5,"name":"Fixture room","from":"Kind 1"}],"time":"2026-12-14T18:10:47.33714585+01:00"}',NULL,'read',NULL);
INSERT INTO log VALUES(36,'01a27589-155a-798d-9769-29235e733af0',1,'2026-12-14T17:10:47.338Z','command','queue',0,'','',NULL,'{"kind":"command","source":"queue","level":"info","summary":{"duty_pct":0,"free_slots":49,"key":"metadata","state":"acknowledged","step":7},"time":"2026-12-14T18:10:47.33807505+01:00","command":6}',6,'read',NULL);
INSERT INTO log VALUES(37,'01a27589-155a-79e0-a281-a4b2acf6d9b5',1,'2026-12-14T17:10:47.157Z','change','config',0,'','',1,'{"kind":"change","source":"config","level":"info","summary":{"action":"room.rename","set":{"name":"Fixture room"},"target":"room:5"},"time":"2026-12-14T18:10:47.157571849+01:00","command":6}',6,'read',1);
INSERT INTO log VALUES(38,'01a27589-155a-7a31-93ec-1543ea930e81',1,'2026-12-14T17:10:47.369Z','command','queue',-4,'','',NULL,'{"kind":"command","source":"queue","level":"debug","summary":{"key":"","lines":1,"radio":0,"state":"queued","step":9},"time":"2026-12-14T18:10:47.36964115+01:00","command":8}',8,'read',NULL);
INSERT INTO log VALUES(39,'01a27589-155a-7a82-8ff2-d3e662af077a',1,'2026-12-14T17:10:47.537Z','command','queue',-4,'','',NULL,'{"kind":"command","source":"queue","level":"debug","summary":{"key":"","state":"sent","step":9},"time":"2026-12-14T18:10:47.53799875+01:00","command":8}',8,'read',NULL);
INSERT INTO log VALUES(40,'01a27589-155a-7ac8-932f-07dffc6c13c1',1,'2026-12-14T17:10:47.542Z','command','queue',0,'','',NULL,'{"kind":"command","source":"queue","level":"info","summary":{"duty_pct":0,"free_slots":49,"key":"","state":"acknowledged","step":9},"time":"2026-12-14T18:10:47.54209275+01:00","command":8}',8,'read',NULL);
INSERT INTO log VALUES(41,'01a27589-155a-7b0b-84a3-fdd6c7bfdef7',1,'2026-12-14T17:10:47.550Z','backup','system',0,'','',1,'{"kind":"backup","source":"system","level":"info","summary":{"bytes":26168,"id":1,"reason":"manual"},"time":"2026-12-14T18:10:47.55098465+01:00"}',NULL,'read',1);
INSERT INTO log VALUES(42,'01a27589-1d46-7978-91de-84b2be69d934',NULL,'2026-12-14T17:10:49.922Z','server_stopping','system',0,'','',NULL,'{"kind":"server_stopping","source":"system","level":"info","summary":{"why":"stop"},"time":"2026-12-14T18:10:49.922810156+01:00"}',NULL,'read',NULL);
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
INSERT INTO rooms VALUES(1,'01a27589-10a7-7c45-b363-b784fb586f8c',1,1,'median','','2026-12-14T17:10:46.695Z','2026-12-14T17:10:46.695Z',NULL,1,NULL,'01a27589-0f60-7368-9ecd-f63d6976e877');
INSERT INTO rooms VALUES(2,'01a27589-10a7-7e14-9ce3-36303f4b19cc',1,3,'median','','2026-12-14T17:10:46.695Z','2026-12-14T17:10:46.695Z',NULL,1,NULL,'01a27589-0f60-7368-9ecd-f63d6976e877');
INSERT INTO rooms VALUES(3,'01a27589-10a7-7ee2-ace6-15ef2dbc50ad',1,2,'median','','2026-12-14T17:10:46.695Z','2026-12-14T17:10:46.695Z',NULL,1,NULL,'01a27589-0f60-7368-9ecd-f63d6976e877');
INSERT INTO rooms VALUES(4,'01a27589-10a8-7040-af46-2be598371401',1,5,'median','','2026-12-14T17:10:46.695Z','2026-12-14T17:10:46.695Z',NULL,1,NULL,'01a27589-0f60-7368-9ecd-f63d6976e877');
INSERT INTO rooms VALUES(5,'01a27589-10a8-71ec-bb85-5e755aaa68fa',1,4,'median','','2026-12-14T17:10:46.695Z','2026-12-14T17:10:46.695Z',NULL,1,NULL,'01a27589-0f60-7368-9ecd-f63d6976e877');
INSERT INTO rooms VALUES(6,'01a27589-10a8-7312-8105-7513aaa6c829',1,6,'median','','2026-12-14T17:10:46.695Z','2026-12-14T17:10:46.695Z',NULL,1,NULL,'01a27589-0f60-7368-9ecd-f63d6976e877');
CREATE TABLE backup_data (
    id   INTEGER PRIMARY KEY REFERENCES backups (id) ON DELETE CASCADE,  -- the backup's
    data BLOB    NOT NULL                                                -- the backup file, gzip
);
INSERT INTO backup_data VALUES(1,X'1f8b08000000000000ffec5ddd72a2ca16becf53505c9d53c731dd6012b56a5f340a8e3138830af9d9b5cb4220c008b49b9fa039356fb6eff68b9d42a282283363f460ede04d865eed5a8bef6b967cdd0df3df0b82205f34d733b143360958898e7d79aa3963d9279b044901eafa13a43ec1da08d69b10346b37ff01b009001977c5d88abad9b2e79936265e4015d6abe0936ccd0cb94a13ffd231ac52d755485508cb7482f9a56cabd7b57fc7df568289463689280982203dcd35e5a5b71e2b0000007c8b4210a4fb3c9655d5d53c2fb203194070b3b23d9bae1dca6ee489845558a5c90b82f8be0ce0f833b249fc1ef773fc59d5c0b666cbbea954156caf1c640d1704f1c73ac3b1829d6753df243ac3ae2f5b63cd912796a6924de259b63cad923206eef24c0cdf9f352f2f6d795ed5fefc445755ad590797cbf35ef50f3c633c097c1f3be320ca16ec30a8388ce8b9be7ab3f9afe3d0747ccd5d27159d866c2f31e8f0a337e70441dad8f18d8859b06e0a356daaca8b4d2882200d1c44bee875037e7ef6347fec690a76d40874b0b47cdf24e005b6bd3b0166b82301fa67e253fbe3d3d7e02d8535bb2ec6b6b7e6779d86a9ae46722aab7b6c38afe632e7b56dc7b092c9e489a69d5219a7ccdf7fb938d75f23c71f9df1d7fbfb2fc5d0721dd6731cd6b20e4d4725a85c87931c875719879c39f703572322f073dd2a396eaf336e878a61c9cf3fc18f4aae47417c89aada8ba9683bc6c14eecd6aefdc56c19d8955553f6b13bf60dcdb5b1e7cbfea6d3a624f1ab92449399dc076f2e88d1da0501132781b13ddee23b51b3e0068c440a9bcb2aaa42d87ec6ae3ff6353baa10d47a1c1204a92978d50eaf12edb63c1f7b9a3fc3a61379a3e8a4cd7492b65a35f9c5c8d938befc92976874e19a8e8ac3319e69ce2ae4d51eb36d3a81bf242595d40463cf4f18b3b617d97ad1c633258a5d4f06573545b694715c38484ff60337fa77b6c75b2981d4161849cf10245dc796b78a1377489db6a64dc73317ebae6ca77889ab5b9cd1ef895622d5670d6a14f7a6b26d091cdf5c8e3070dda40199327faffc94570ae678bd69d2570779cdcb15d6a33b8063e70a1b4d70fc5ca95a36d7c4d11fc96f927ea07925a1c7caf50c080d35d529293d5eae6740a96f046ec9e8d1723d03469f5db3e4f358b99e019febbbb3a3307a730a9440a364f457180d8e779f5bf259089f17dbaddf3732d7977d2d2d396dac6af1c49e13c856526625452548294759f103d95aabd146b59e1159b1baa252ba4ff67dcd5d8c2d1ca6a7d29656cd75b1bba3dd329de93865bc489eddf6acc3ce899977cf0550397301db3343eb4900aa9c04f8e09300546ec1a91d5870404e69a09af030af79b99e56587f44900e10ab1f11a65f17801f11a55f15553971c1f5a1b7419bdfb51d5e1b07df5ce5234f158cfcafcb9f12fba361ff8b42a544fe1dc85f6cb7fe94a490031fef15147be50445556b7be4040dce404ec8ef971330474eec5cbd5e6b0a589ca6a0d31ab05415e7a92a0eac0e79d3181468c2134c63147fe77464ad52425fa0022ac12f4e5795d817a2d64ae40b5cac3ac9f2238407a3748e0b40ff208c2eb65bdfab806063af0282f5eacd1e05543b07053479bf02aae528a0cc4ed6b5faa915a77eca1595b3d03ef9d5e634cbcd87ce0de52d379f64699ca24f916b91db2a4b428b26f4e8db2a4b4a8ba6f4d8db2a4b468b66f4b8db2a4b3e8be6f3d84af5142851c5a37454a5fa8fc1e862bbf5fddbff602367fbdfd6dec0d47add396cff53deaf56af7ea456773e047855aad50fae56a924d46fb6cdafd7e1bb0ef27f134f31274c1dbce9bab8b5ba12fc4257eb4af88b5caf2bd12f6ec5aec4fe4cd7ec0ed68bb09ee3f5248f0e45daa17c14ece3207fb1dd7a04d556cf7f688bdaa3da6ae7a0dad4f7abb6eb1cd5b6e72d346bed767d24ed06531424d5db75b588bd96299d544ab8f567df259df74b7ef8ec0e9d5327e0292a25050fdd899103c049e55b097c61d2ad84be28d956225f8c642b712f4aae95c81723d64adcffdf522def6138b857a651b04aef9169d4396c05d5b2322d12395e68fa8a91abce6eb2ea8c55f0a791ecf9da7bf680fe020585800627d48e1549cf08a25cc60a767c59c9d3b560d7d3839ce66c603b68313207b61759917d133be46ee9483609df0db493e3ba7e0fac653a89b7c0929f9b9bb74857e217465700847405bc7d2ab0a63c53002815002a345581329800ba02699aae80b8dbea1dcd7c33f2012b92deed2061f630a18c40b32d7f722f2d5a3adb43e1d35d7833ff2677c41e12f41623deb55f3edfbeb474f69611e61df9c100eac3add5fd7cfb32a1400f0921cb4cfdd9c416745ec74c2b7ce445aa8f271dce4ef8edb710db4382d51f486cc8b751c88fd0a26ddd1a4f1dcb503b8d45978de3a02807c148f67be5a4443f6e809f1e6efd09dd078f0f82ce0b3cd3d2d9bb91280d96fddb6cd8478de1e3fd60f6f83078514ce64ebebf9a76db5d16099869b3901347513f34e7dbe257d1e6a6f23d072674571f5256f0d4427346887280c91ca8740efd6f72676e3c39b3d9e41e5a8afe18e5d04be6c00ffac91c52382341e87516f38dff369ab7a74fd6c4e983a787641e110757c93c685694be4d16507c7c48f55d3088fd6dc571abf936486e04cc30211aa1e7c65dc24988908718166d3e5f2ff77fc2745fe139a72f6500f533babe5b34fcc7073d787a607d7e71357d1ae11adf6a7c53ef6f2dd4462f934ee345a6a51015f961d5be84106ae9a81d1fdf8ea26314a21642e80b8b7edb0654ad001d336d81edb03d26353a7a0bb6d1129447f48af8cb1089d3f6a83e14ba529711756e88a42e2bea8321c3adff3243a1ff757e8b8c373bb36567459dbb45e0929db656766ecb3e189e519c2c58f525582dc4b6b7c07abd636a414b507a31580c2b7183d741df10afc46c72f1df81287deeb31437b276db457dc05e89f760f4287d9176db870c3bb206931fc4f92271fee9e364c16ac460096c6b0bac451a2c140e59c6138570de6db33a3f44f38cf336d3153af3417b656fb39924f82fcca0f56d63e7b38c87358eed6decbbe2b47551c01bfb81717e783e59b026315821cb6e8105b647d69013bb7b998c19ef4a8291638f1837c4093be2a5c1602fe3436ee00df8b9c4e5c5e9ccd9574e144f1a270b961c83a5b3cc1658f33ba6d6488235b2869d1f80f545ea3ee582c5f7e7621d88bd3cc6696ef43a488e9cecc852a4af7d2e39724e12270b96121778c4725b60c14ccd620d5d12ac3cb0c46187915a7b6b8da8f31ec3024efc9a73128b901d099250cf01eb0e0dfa8cd47ecd01eb1871b6c08aeef12bac802777484883d546f32d54b5a823d3d6c5edeb75f5ff0f9077cd5618fdb04e871d46f813f545141db7d074d8194c67887f8c8f97f61a465f507c1c4e879d21ef201ec4c7fa74d869e936baf396c7ede8fb4360211e21468f529d0e3bfa630f09b55bd6d07f8b04f01f17dfff170000ffffa092b33a38660000');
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
INSERT INTO users VALUES(1,'01a27589-107d-79b2-9f12-150f3a0088fa','owner','','',NULL,'',1,1,NULL,0,NULL,NULL,'2026-12-14T17:10:46.653Z','2026-12-14T17:10:46.653Z',NULL,NULL,1,NULL,'01a27589-0f60-7368-9ecd-f63d6976e877');
INSERT INTO users VALUES(2,'01a27589-14f3-78fb-b63e-595077f39b06','anna','','',X'bedece61f6598d4b9ab5240e5f4e9af3fadc2797ba69e0f5bd962e5686a25628fb251a4262db70f6b291108989e082caf7ea3e63c33eb18e62fd1daa1c4cfcc9161214be563c555df62c3b726e2cad583b81b3579cbe2efc6b6ec472ca793ed318f342433a1272e4e7fc5923dde7d557d57ecf4056775782a7cd9cb04e76f23dfd6f784f95ad2d1e96538f2b5d251354735161d54054d1fc6711e2de3c92b8a3f43ea9a61d7868193593485028a08c4bd5e8ded3d7f33369dfb75bf6c1fd3a65','m=19456,t=2,p=1',2,5,NULL,0,NULL,NULL,'2026-12-14T17:10:47.795Z','2026-12-14T17:10:47.795Z',NULL,NULL,1,NULL,'01a27589-0f60-7368-9ecd-f63d6976e877');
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
INSERT INTO roles VALUES(1,'01a27589-1048-737e-afb7-81d66672f768','owner','',1,0,'2026-12-14T17:10:46.367Z','2026-12-14T17:10:46.367Z',NULL,NULL,1,NULL,'01a27589-0f60-7368-9ecd-f63d6976e877');
INSERT INTO roles VALUES(2,'01a27589-1048-7501-8acf-ef56e324e5ca','manager','',1,0,'2026-12-14T17:10:46.367Z','2026-12-14T17:10:46.367Z',NULL,NULL,1,NULL,'01a27589-0f60-7368-9ecd-f63d6976e877');
INSERT INTO roles VALUES(3,'01a27589-1048-7570-aff5-69dd2da55976','operator','',1,0,'2026-12-14T17:10:46.367Z','2026-12-14T17:10:46.367Z',NULL,NULL,1,NULL,'01a27589-0f60-7368-9ecd-f63d6976e877');
INSERT INTO roles VALUES(4,'01a27589-1048-75c5-979a-ec14aa79752d','guest','',1,0,'2026-12-14T17:10:46.367Z','2026-12-14T17:10:46.367Z',NULL,NULL,1,NULL,'01a27589-0f60-7368-9ecd-f63d6976e877');
INSERT INTO roles VALUES(5,'01a27589-1048-7619-ac4f-6cc4370d0a4d','viewer','',1,0,'2026-12-14T17:10:46.367Z','2026-12-14T17:10:46.367Z',NULL,NULL,1,NULL,'01a27589-0f60-7368-9ecd-f63d6976e877');
INSERT INTO roles VALUES(6,'01a27589-1048-7669-bffa-3164071ca0af','integration','',1,0,'2026-12-14T17:10:46.367Z','2026-12-14T17:10:46.440Z',NULL,NULL,2,NULL,'01a27589-0f60-7368-9ecd-f63d6976e877');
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
INSERT INTO cubes VALUES(1,'01a27589-107c-7023-9a8d-6364b1a7bbe0','KEQ0000100',1,'Fake Cube','127.0.0.1:43351',0,'','',0,'[]','env','','','','',NULL,NULL,'2026-12-14T17:10:46.651Z','2026-12-14T17:10:46.651Z',NULL,1,NULL,'01a27589-0f60-7368-9ecd-f63d6976e877');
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
