-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- min_reader: 405
--
-- When a user last asked a manager to reset its second factor (AP Mail
-- v1.0, Block 8; docs/store.md section 6): the limit of one request a day,
-- which a restart keeps. Additive, NULL where not written, so min_reader
-- stays 405: a binary for 405 reads the file and writes users without it.
--
-- And the factor a request to a manager in the outbox asks to reset, its
-- uuid: NULL in every other mail's row.
ALTER TABLE users ADD COLUMN factor_asked_at TEXT;
ALTER TABLE mail_outbox ADD COLUMN asked_factor TEXT;
