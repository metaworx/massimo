-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 The Massimo Authors
--
-- min_reader: 405
-- Reset by mail after a removal of all passwords (AP IncidentTools v1.4,
-- Block 13). reset_removed_at is when the removal marked the account, NULL
-- for no mark; reset_before is the cut-off of that mark, before which the
-- address in effect must have been confirmed, NULL for no reset by mail.
-- The trigger ends the mark with every password written, by whichever binary
-- writes the file.
ALTER TABLE users ADD COLUMN reset_removed_at TEXT;
ALTER TABLE users ADD COLUMN reset_before TEXT;
CREATE TRIGGER users_password_ends_reset_mark AFTER UPDATE OF password_hash, opaque_record ON users
WHEN (NEW.password_hash <> '' OR NEW.opaque_record IS NOT NULL) AND NEW.reset_removed_at IS NOT NULL
BEGIN
    UPDATE users SET reset_removed_at = NULL, reset_before = NULL WHERE id = NEW.id;
END;
