// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The codes of the errors the server's backups keep with a result (AP
// ErrorCauses v1.0, Block 3, D3-A): the catalogue's own errors
// (internal/serverbackup, faults.go) as a backup's or a copy's row, a
// job's step, a target's test and its scan, a restore's plan and a
// restore say them, beside the refusals of errcodes_backups.go and the
// causes of errcodes_causes.go. sbResult finds an error's, and the
// catalogue keeps it with a row's error (ServerBackupFailure,
// serverbackup.Catalogue.Failure).

import (
	"context"
	"errors"
	"net/http"

	"go.metaworx.ch/massimo/internal/cause"
	"go.metaworx.ch/massimo/internal/serverbackup"
	"go.metaworx.ch/massimo/internal/store"
)

// The errors a backup's or a copy's row keeps in the catalogue's own
// words: a backup broken off before a target had it; a copy the target
// does not hold at its scan, and at its check; and a copy a check finds
// not to be the backup's.
var (
	codeServerBackupBrokenOff    = errorCode("server_backup_copies_broken_off", "not on a target yet: its copies were broken off")
	codeBackupCopyMissingAtScan  = errorCode("backup_copy_missing_at_scan", "not on the target at its scan")
	codeBackupCopyMissingAtCheck = errorCode("backup_copy_missing_at_check", "not on the target at its check")
	codeBackupCopyWrongSize      = errorCode("backup_copy_wrong_size", "%s on %s has %d bytes, not %d", "path", "target", "size", "want")
	codeBackupCopyOtherBackup    = errorCode("backup_copy_other_backup", "%s on %s is the backup %s", "path", "target", "backup")
	codeBackupCopyChanged        = errorCode("backup_copy_changed", "%s on %s is not the file it was", "path", "target")
)

// A target that does not open, or does not let the server in: its
// secret lost; an SFTP host's key not confirmed, or not the one
// confirmed (serverbackup.HostKeyError), and a host that refused the
// target's own.
var (
	codeBackupTargetSecretLost         = errorCode("backup_target_secret_lost", "target %s: its secret does not open (identity.key changed); enter it again", "target")
	codeBackupTargetHostKeyUnconfirmed = errorCode("backup_target_host_key_unconfirmed",
		"the host's %s key is %s, not confirmed yet: compare it with ssh-keygen -lf of the host's key (/etc/ssh/ssh_host_*_key.pub) and confirm it as host_key", "key_type", "key")
	codeBackupTargetHostKeyChanged = errorCode("backup_target_host_key_changed",
		"the host's %s key %s is not the one confirmed, %s: refused; where the host's key was changed on purpose, confirm the new one as host_key", "key_type", "key", "pinned")
	codeBackupTargetKeyRefused = errorCode("backup_target_key_refused", "the host refused the target's key; put its public key into %s's authorized_keys (%s)", "user", "detail")
)

// A restore of users and sign-in that finds no key file (the backup
// holds none, this box's is not the one its record names, and none was
// named), one whose key the box's record lists as replaced on purpose,
// and one whose named key file is not the one the backup's record names
// (AP ServerTrust v1.1, Block 2).
var (
	codeServerRestoreNoIdentityKey = errorCode("server_restore_no_identity_key",
		"the backup holds no key file, and this box's key file is not the one the backup's record names: give the key file of the box it is of (identity_key)")
	codeServerRestoreKeyReplaced = errorCode("server_restore_key_replaced",
		"the key of this backup was replaced by a new one on this box on purpose, and does not come back with a restore")
	codeServerRestoreKeyWrong = errorCode("server_restore_key_wrong",
		"the key file given is not the one the backup's record of its keys names")
	codeServerRestoreKeyWaits = errorCode("server_restore_key_waits",
		"a restore before this one replaced the server's key and the server has not restarted since: restart it, then restore")
	codeServerIdentityKeyBad = errorCode("server_identity_key_bad", "identity_key does not read as a key file: give the text of identity.key")
)

// A restore of a restricted backup, one from before the box's key
// (serverbackup, restricted.go): users and sign-in or integrations not
// confirmed, another
// list confirmed than what would come back, accounts for a server without
// a user, and its env file, TLS files or identity asked (the owner's
// decisions of 2026-12-16, D47-B and D50-A).
var (
	codeServerRestoreAccountsUnconfirmed = errorCode("server_restore_accounts_unconfirmed",
		"this backup is from before this box's key: users, sign-in and integrations come back from it only without anything to sign in with, once you confirm the list of what comes back")
	codeServerRestoreAccountsChanged = errorCode("server_restore_accounts_changed", "what would come back is not the list you confirmed; read it again")
	codeServerRestoreAccountsNoUsers = errorCode("server_restore_accounts_no_users",
		"the accounts would come back without a password, and this server has no user: it would ask for a sign-in that nobody has; add its owner first")
	codeServerRestoreAccountsRole = errorCode("server_restore_accounts_role",
		"a role in this backup is one this box has under another role key: its accounts would change that role, so users and sign-in do not come back from it")
	codeServerRestoreRestricted = errorCode("server_restore_restricted",
		"this backup is from before this box's key, so nothing of it that lets someone in is restored: its env file, its TLS files and its identity stay out")
	codeServerRestoreUnitsOnly = errorCode("server_restore_units_only",
		"this backup is from before this box's key, so its heating units are not restored: each integration sends its own again; nothing else is asked for and nothing is changed")
)

// A restore that cannot put a file of the backup in place, or did not
// after the store's commit, and one whose restart did not start.
var (
	codeServerRestoreNoEnvFile  = errorCode("server_restore_no_env_file", "the backup holds no env file")
	codeServerRestoreNoEnvPlace = errorCode("server_restore_no_env_place", "this server reads no env file to restore it into; start it with one (MASSIMO_ENV_FILE)")
	codeServerRestoreNoTLSFiles = errorCode("server_restore_no_tls_files", "the backup holds no TLS files")
	codeServerRestoreNoTLSPlace = errorCode("server_restore_no_tls_place", "this server has no place for the TLS file %s (%s)", "file", "role")
	codeServerRestoreUnwritable = errorCode("server_restore_unwritable",
		"this server cannot write %s (%s); a service's protection keeps such a place read-only to it (the systemd unit's ProtectSystem): "+
			"put the file in place by hand, from massimo server backups decrypt", "path", "reason")
	codeServerRestoreFilesFailed   = errorCode("server_restore_files_failed", "the store is restored, but not every file: %s", "reason")
	codeServerRestoreRestartFailed = errorCode("server_restore_restart_failed", "starting the restart: %s", "reason")
)

// sbOwn is an error of the catalogue's or the store's own, a sentinel,
// and its code.
type sbOwn struct {
	sentinel error
	code     *errCode
}

// sbPlaces are why a restore cannot put a file in place, or did not: in
// a plan's refused, env_refused and tls_refused, in a restore's refusal
// (restoreFail) and in its answer's error.
var sbPlaces = []sbOwn{
	{serverbackup.ErrFilesNotPlaced, codeServerRestoreFilesFailed},
	{serverbackup.ErrNoEnvFile, codeServerRestoreNoEnvFile},
	{serverbackup.ErrNoEnvPlace, codeServerRestoreNoEnvPlace},
	{serverbackup.ErrNoTLSFiles, codeServerRestoreNoTLSFiles},
	{serverbackup.ErrNoTLSPlace, codeServerRestoreNoTLSPlace},
	{serverbackup.ErrUnwritable, codeServerRestoreUnwritable},
}

// sbResults are the other errors of the catalogue's own that a result
// keeps, and the store's refusals of a restore as a plan says them.
var sbResults = []sbOwn{
	{serverbackup.ErrCopiesBrokenOff, codeServerBackupBrokenOff},
	{serverbackup.ErrMissingAtScan, codeBackupCopyMissingAtScan},
	{serverbackup.ErrMissingAtCheck, codeBackupCopyMissingAtCheck},
	{serverbackup.ErrCopySize, codeBackupCopyWrongSize},
	{serverbackup.ErrCopyOther, codeBackupCopyOtherBackup},
	{serverbackup.ErrCopyChanged, codeBackupCopyChanged},
	{serverbackup.ErrKindUnknown, codeBackupTargetKindUnknown},
	{serverbackup.ErrSecretLost, codeBackupTargetSecretLost},
	{serverbackup.ErrTargetSettings, codeBackupTargetSettingsBad},
	{serverbackup.ErrKeyRefused, codeBackupTargetKeyRefused},
	{store.ErrRestoreMissing, codeServerRestoreMissing},
	{store.ErrRestoreNoOwner, codeServerRestoreNoOwner},
	{serverbackup.ErrNoIdentityKey, codeServerRestoreNoIdentityKey},
	{store.ErrKeyReplaced, codeServerRestoreKeyReplaced},
	{store.ErrRestoreKeyHeld, codeServerRestoreKeyWaits},
	{store.ErrKeyMismatch, codeServerRestoreKeyWrong},
	{store.ErrRestoreAccountsUnconfirmed, codeServerRestoreAccountsUnconfirmed},
	{store.ErrRestoreAccountsChanged, codeServerRestoreAccountsChanged},
	{store.ErrRestoreAccountsNoUsers, codeServerRestoreAccountsNoUsers},
	{store.ErrRestoreAccountsRole, codeServerRestoreAccountsRole},
	{serverbackup.ErrRestrictedBackup, codeServerRestoreRestricted},
	{serverbackup.ErrRestrictedUnitsOnly, codeServerRestoreUnitsOnly},
}

// sbOwnCode is the code and the params of the first error of table that
// err is, nil where it is none of them, or lacks a value the code names:
// the values of its serverbackup.Fault by the code's names, an error
// among them as the nested reason (sbResult), and detail err's text.
func sbOwnCode(err error, table []sbOwn) (*errCode, map[string]any) {
	for _, m := range table {
		if !errors.Is(err, m.sentinel) {
			continue
		}
		var values map[string]any
		var f *serverbackup.Fault
		if errors.As(err, &f) && f.Kind == m.sentinel {
			values = f.Values
		}
		var params map[string]any
		for _, name := range m.code.params {
			v, ok := values[name]
			if name == "detail" {
				v, ok = err.Error(), true
			}
			if !ok {
				return nil, nil
			}
			if why, isErr := v.(error); isErr {
				reason := map[string]any{}
				sbResult(why).set(reason)
				v = reason
			}
			if params == nil {
				params = map[string]any{}
			}
			params[name] = v
		}
		return m.code, params
	}
	return nil, nil
}

// sbResult is err, an error of a job of the server's backups, of a
// target or of a restore, as a result keeps it (failure): its English
// text, and the code and params of a refusal of the server's own
// (codeOf), of the catalogue's own errors (sbPlaces, sbResults, an SFTP
// host's key), of its kind (sbCodes) or of its cause (cause.Of); a job
// broken off without any of those is server_backup_timed_out. Neither
// code nor params for an error of no kind known; nothing for nil.
func sbResult(err error) failure {
	if err == nil {
		return failure{}
	}
	f := failure{Error: err.Error()}
	if name, params := codeOf(err); name != "" {
		f.Code, f.Params = name, params
		return f
	}
	var hk *serverbackup.HostKeyError
	if errors.As(err, &hk) {
		if hk.Pinned == "" {
			f.Code, f.Params = codeBackupTargetHostKeyUnconfirmed.name, map[string]any{"key_type": hk.Type, "key": hk.Fingerprint}
		} else {
			f.Code, f.Params = codeBackupTargetHostKeyChanged.name, map[string]any{"key_type": hk.Type, "key": hk.Fingerprint, "pinned": hk.Pinned}
		}
		return f
	}
	for _, table := range [][]sbOwn{sbPlaces, sbResults} {
		if c, params := sbOwnCode(err, table); c != nil {
			f.Code, f.Params = c.name, params
			return f
		}
	}
	for _, m := range sbCodes {
		// a job's context is the last word: the cause of what it broke
		// off, as a target's time run out, says more
		if m.sentinel != context.Canceled && m.sentinel != context.DeadlineExceeded && errors.Is(err, m.sentinel) {
			f.Code = m.code.name
			return f
		}
	}
	if k, ok := cause.Of(err); ok {
		f.Code, f.Params = k.Code, k.Params
	} else if errors.Is(err, context.Canceled) {
		f.Code = codeServerBackupTimedOut.name
	}
	return f
}

// ServerBackupFailure is the code and the params of an error of a job of
// the server's backups, as the catalogue keeps them with a backup's or a
// copy's error (serverbackup.Catalogue.Failure), serve's and massimo
// store's: "" and nil for an error of no kind known.
func ServerBackupFailure(err error) (string, map[string]any) {
	f := sbResult(err)
	return f.Code, f.Params
}

// sbBeside puts the code and the params of err's result (sbResult) into
// m as <field>_code and <field>_params, beside the field that is its
// words, as a view's blocked_code is; nothing for nil or an error
// without a code.
func sbBeside(m map[string]any, field string, err error) {
	f := sbResult(err)
	if f.Code == "" {
		return
	}
	m[field+"_code"] = f.Code
	if len(f.Params) > 0 {
		m[field+"_params"] = f.Params
	}
}

// paramsWithoutDirs are an error's params with each absolute path in
// their texts cut as withoutDirs cuts it, a nested reason's among them,
// for a reader who does not see the targets' fields.
func paramsWithoutDirs(params map[string]any) map[string]any {
	if params == nil {
		return nil
	}
	out := make(map[string]any, len(params))
	for k, v := range params {
		switch v := v.(type) {
		case string:
			out[k] = withoutDirs(v)
		case map[string]any:
			out[k] = paramsWithoutDirs(v)
		default:
			out[k] = v
		}
	}
	return out
}

// restartNeededRefusal is the refusal of a restore that needs the
// restart v does not allow, why its English text (restartNeeded).
func restartNeededRefusal(why string, v restartView) error {
	return refuseSaying(http.StatusConflict, why, codeServerRestoreNeedsRestart, v.refusalBody())
}

// restartFailed is why a restore's restart did not start, for err, as
// the answer's blocked.
func restartFailed(err error) blocking {
	return blockingOf(refuseSaying(http.StatusInternalServerError, "starting the restart: "+err.Error(), codeServerRestoreRestartFailed, causeReason(err)))
}

// planRestart is the restart as a restore's plan answers it: whether the
// server can restart itself, by whom, and why not, with its code and
// params.
func planRestart(v restartView) map[string]any {
	m := map[string]any{"available": v.Available, "by": v.By, "blocked": v.Blocked}
	if v.BlockedCode != "" {
		m["blocked_code"] = v.BlockedCode
	}
	if len(v.BlockedParams) > 0 {
		m["blocked_params"] = v.BlockedParams
	}
	return m
}
