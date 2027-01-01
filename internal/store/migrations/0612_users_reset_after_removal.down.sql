-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- The marks of a removal of all passwords are lost: an account without a
-- password gets no reset by mail.
DROP TRIGGER users_password_ends_reset_mark;
ALTER TABLE users DROP COLUMN reset_before;
ALTER TABLE users DROP COLUMN reset_removed_at;
