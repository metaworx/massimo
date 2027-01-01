// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The codes of the server's own backups, their targets and keys, a
// server's restore, a new box started from a backup and the backup an
// update takes first (AP ErrorCodes, Block 7; AP ServerBackup),
// declared as errcodes.go declares its own. An error of the catalogue
// passed on keeps its own words as the English text (sbFail,
// restoreFail), with the code of its kind (sbCodes); where a site's
// words name a uuid, the code names none, and the site says its words
// by refuseSaying.

import (
	"context"
	"net/http"

	"go.metaworx.ch/massimo/internal/serverbackup"
	"go.metaworx.ch/massimo/internal/store"
)

// The catalogue's and the store's errors of the server's backups, as
// sbCodes maps them: a backup, a target or a key that is none, and a
// target without the copy a check names; what a job cannot do now; a file that is no backup, or one of a newer format
// or changed, or a copy or an upload that is not the backup's file (its
// codes errcodes_sbresults.go's, with their params); a key's last six characters that are not its; a job
// whose time ran out; and any other error of a job, its reason.
var (
	codeServerBackupNotFound        = errorCode("server_backup_not_found", "no such server backup")
	codeBackupTargetNotFound        = errorCode("backup_target_not_found", "no such target, or it is switched off")
	codeBackupTargetNoCopy          = errorCode("backup_target_no_copy", "the target holds no copy of this backup")
	codeServerBackupKeyNotFound     = errorCode("server_backup_key_not_found", "no such server backup key")
	codeServerBackupNoKey           = errorCode("server_backup_no_key", "no key is set; backups are made once the owner has given one")
	codeServerBackupNoCopy          = errorCode("server_backup_no_copy", "no target holds a copy of this backup")
	codeServerBackupPullLocal       = errorCode("server_backup_pull_local", "a copy is pulled from another target than the local one")
	codeServerBackupKeyKinds        = errorCode("server_backup_key_mixed_kinds", "post-quantum and classic recipients do not go into one file; keep the recipients of one kind")
	codeServerBackupNotRetried      = errorCode("server_backup_not_retried", "a backup made by hand that failed is made again by hand, not retried")
	codeServerBackupHasCopies       = errorCode("server_backup_has_copies", "a target holds a copy of this backup; delete its copies")
	codeServerBackupKeyStaysLocal   = errorCode("server_backup_key_stays_local", "this backup holds the box's key file and stays on the box: it is not copied to a target that is not local")
	codeServerBackupJobRunning      = errorCode("server_backup_job_running", "another job of the server's backups runs on this data directory (serve's schedule, or a command)")
	codeBackupTargetKeepsFile       = errorCode("backup_target_keeps_file", "the target keeps the file")
	codeBackupTargetExists          = errorCode("backup_target_exists", "a server backup target of that name exists")
	codeServerBackupKeyExists       = errorCode("server_backup_key_exists", "that key is a server backup key already")
	codeServerBackupNotABackup      = errorCode("server_backup_not_a_backup", "not a server backup")
	codeServerBackupNewerFormat     = errorCode("server_backup_newer_format", "the backup is of a newer format than this Massimo reads; update first")
	codeServerBackupBadSignature    = errorCode("server_backup_bad_signature", "the manifest's signature does not verify; the file was changed")
	codeServerBackupPayloadChanged  = errorCode("server_backup_payload_changed", "payload.age is not the one the manifest names; the file was changed or cut short")
	codeServerBackupKeyConfirmWrong = errorCode("server_backup_key_confirm_wrong", "those are not the key's last six characters")
	codeServerBackupTimedOut        = errorCode("server_backup_timed_out", "the job ended before it was done: its time ran out, or its client went away")
	codeServerBackupFailed          = errorCode("server_backup_failed", "the job of the server's backups failed: %s", "reason")
)

// sbCodes are the catalogue's and the store's errors of the server's
// backups a page meets, each with its status and its code, in the order
// sbFail tries them: a copy the target keeps (an S3 bucket's object
// lock) is a conflict, not a target that failed.
var sbCodes = []struct {
	sentinel error
	status   int
	code     *errCode
}{
	{store.ErrNoServerBackup, http.StatusNotFound, codeServerBackupNotFound},
	{serverbackup.ErrNoTarget, http.StatusNotFound, codeBackupTargetNotFound},
	{store.ErrNoServerBackupTarget, http.StatusNotFound, codeBackupTargetNotFound},
	{serverbackup.ErrNoCopyThere, http.StatusNotFound, codeBackupTargetNoCopy},
	{store.ErrNoServerBackupKey, http.StatusNotFound, codeServerBackupKeyNotFound},
	{serverbackup.ErrNoKey, http.StatusConflict, codeServerBackupNoKey},
	{serverbackup.ErrNoCopy, http.StatusConflict, codeServerBackupNoCopy},
	{serverbackup.ErrSameTarget, http.StatusConflict, codeServerBackupPullLocal},
	{serverbackup.ErrMixedKinds, http.StatusConflict, codeServerBackupKeyKinds},
	{serverbackup.ErrNotRetried, http.StatusConflict, codeServerBackupNotRetried},
	{serverbackup.ErrHasCopies, http.StatusConflict, codeServerBackupHasCopies},
	{serverbackup.ErrKeyStaysLocal, http.StatusConflict, codeServerBackupKeyStaysLocal},
	{serverbackup.ErrJobRunning, http.StatusConflict, codeServerBackupJobRunning},
	{serverbackup.ErrRetained, http.StatusConflict, codeBackupTargetKeepsFile},
	{store.ErrServerBackupTargetExists, http.StatusConflict, codeBackupTargetExists},
	{store.ErrServerBackupKeyExists, http.StatusConflict, codeServerBackupKeyExists},
	// a copy's error first: one that changed keeps its cause, a file no
	// backup on the target's side being no client's error
	{serverbackup.ErrCopySize, http.StatusUnprocessableEntity, codeBackupCopyWrongSize},
	{serverbackup.ErrCopyOther, http.StatusUnprocessableEntity, codeBackupCopyOtherBackup},
	{serverbackup.ErrCopyChanged, http.StatusUnprocessableEntity, codeBackupCopyChanged},
	{serverbackup.ErrNoIdentityKey, http.StatusUnprocessableEntity, codeServerRestoreNoIdentityKey},
	{serverbackup.ErrNotABackup, http.StatusBadRequest, codeServerBackupNotABackup},
	{serverbackup.ErrNewerFormat, http.StatusUnprocessableEntity, codeServerBackupNewerFormat},
	{serverbackup.ErrBadSignature, http.StatusUnprocessableEntity, codeServerBackupBadSignature},
	{serverbackup.ErrPayloadChanged, http.StatusUnprocessableEntity, codeServerBackupPayloadChanged},
	{store.ErrServerBackupKeyConfirm, http.StatusUnprocessableEntity, codeServerBackupKeyConfirmWrong},
	{context.Canceled, http.StatusServiceUnavailable, codeServerBackupTimedOut},
	{context.DeadlineExceeded, http.StatusServiceUnavailable, codeServerBackupTimedOut},
}

// The routes of the server's backups (serverbackups.go): the store
// opened read-only; a backup or a target that is none, by the path's
// uuid; a retry of nothing that failed; an upload over the limit; a
// target's name, its settings as typed, a change to them without its
// secret, and its kind unknown to this Massimo; a key's public part
// pasted, its last six characters, and a key made whose hour is over.
var (
	codeServerBackupStoreReadOnly   = errorCode("server_backup_store_read_only", "the store is open read-only")
	codeServerBackupUnknown         = errorCode("server_backup_unknown", "no server backup %q", "backup")
	codeServerBackupNothingToRetry  = errorCode("server_backup_nothing_to_retry", "the backup has nothing that failed to retry")
	codeServerBackupTooLarge        = errorCode("server_backup_too_large", "a server backup of more than %d bytes", "max")
	codeBackupTargetUnknown         = errorCode("backup_target_unknown", "no server backup target %q", "target")
	codeBackupTargetNameBad         = errorCode("backup_target_name_bad", "a target needs a name of at most %d characters, without control characters", "max")
	codeBackupTargetSettingsBad     = errorCode("backup_target_settings_bad", "the target's settings are not taken: %s", "reason")
	codeBackupTargetSecretAgain     = errorCode("backup_target_secret_again", "the target's settings say where its secret goes: send the secret again with a change to them")
	codeBackupTargetKindUnknown     = errorCode("backup_target_kind_unknown", "the target's kind %q is unknown to this Massimo", "kind")
	codeServerBackupKeyRecipientBad = errorCode("server_backup_key_recipient_bad", "not a public key the server takes: an age1…, age1pq1… or ssh-ed25519 line, never a secret key")
	codeServerBackupKeyLastSix      = errorCode("server_backup_key_last_six", "give the key's last six characters as last_six")
	codeServerBackupKeyUnknown      = errorCode("server_backup_key_unknown", "no server backup key of that uuid, or its hour is over")
)

// A key's label (serverbackups.go, AP ServerBackup, Block 14): a key
// added, or named anew, with a label too long or holding a control or an
// invisible formatting character (serverbackup.CheckLabel), and a change
// of it without one.
var codeServerBackupKeyLabelBad = errorCode("server_backup_key_label_bad",
	"give a key's label as label, of at most %d characters and without control or invisible formatting characters", "max")

// A server's restore and a new box's (serverrestore.go, newbox.go): a
// key file that does not read, or opens no key of the backup; a backup's
// store newer than this server's; a restore that needs a restart the
// server cannot make, its reason why not (blocking.refusalBody); and
// the store's refusals of the restore, which come with its report.
var (
	codeBackupKeyFileBad          = errorCode("backup_key_file_bad", "the key file does not read as a key")
	codeServerBackupKeyWrong      = errorCode("server_backup_key_wrong", "none of the keys given opens this backup")
	codeServerBackupNewerSchema   = errorCode("server_backup_newer_schema", "the backup's store is newer than this server's; update first")
	codeServerRestoreNeedsRestart = errorCode("server_restore_needs_restart",
		"this server cannot restart itself (%s), and a restore of users and sign-in or of the identity needs it: stop the server and run massimo server restore on the box", "reason")
	codeServerRestoreMissing = errorCode("server_restore_missing", "the backup's rows name rows of other scopes that this store lacks; restore those scopes too")
	codeServerRestoreNoOwner = errorCode("server_restore_no_owner", "the backup holds no owner; restoring users and sign-in would leave this server without one")
)

// A new box started from a backup (newbox.go): the window closed, or a
// server that holds what a restore without a backup first would lose;
// no backup handed, one handed too long ago, or another handed since; a
// backup being received; a body over the limit; and a target the
// request describes that failed, holds no backup of the name, or failed
// while it was fetched.
var (
	codeNewBoxClosed          = errorCode("new_box_closed", newBoxClosed)
	codeNewBoxHolds           = errorCode("new_box_holds", "this server holds Cubes, rooms or integrations: a new box starts from a backup only while it holds none")
	codeNewBoxHasData         = errorCode("new_box_has_data", "this server holds data a restore without a backup first would lose")
	codeNewBoxNoBackup        = errorCode("new_box_no_backup", "no backup was handed to this server: upload one, or fetch one from a target")
	codeNewBoxBackupExpired   = errorCode("new_box_backup_expired", "the backup handed waited more than %d minutes: hand it again", "minutes")
	codeNewBoxBackupReplaced  = errorCode("new_box_backup_replaced", "another backup was handed since: open it with the key again")
	codeNewBoxReceiving       = errorCode("new_box_receiving", "a backup is being received already: wait for it")
	codeNewBoxBodyTooLarge    = errorCode("new_box_body_too_large", "a body of more than %d bytes", "max")
	codeBackupTargetFailed    = errorCode("backup_target_failed", "the target failed: %s", "reason")
	codeBackupTargetNoBackup  = errorCode("backup_target_no_backup", "the target holds no backup %q", "name")
	codeBackupTargetFetchFail = errorCode("backup_target_fetch_failed", "fetching %s: %s", "name", "reason")
)

// The backup an update takes first (update_backup.go): a POST
// …/update/backup for the version that runs; and a backup that failed,
// so that the update did not start, where no local target is switched on
// or for its reason.
var (
	codeUpdateBackupSameVersion = errorCode("update_backup_same_version", "%s runs already: no update to back up for", "version")
	codeUpdateBackupNoLocal     = errorCode("update_backup_no_local_target",
		"the backup of the server before the update failed, so the update did not start: no local target is switched on (Update without a backup, no_backup, starts it without one)")
	codeUpdateBackupFailed = errorCode("update_backup_failed",
		"the backup of the server before the update failed, so the update did not start: %s (Update without a backup, no_backup, starts it without one)", "reason")
)

// refusalBody is why an action is refused now as an error answer's
// body, its error, code and params: the reason of a refusal it stopped,
// as a restore that needs the restart this names.
func (b blocking) refusalBody() map[string]any {
	m := map[string]any{"error": b.Blocked}
	if b.BlockedCode != "" {
		m["code"] = b.BlockedCode
	}
	if len(b.BlockedParams) > 0 {
		m["params"] = b.BlockedParams
	}
	return m
}
