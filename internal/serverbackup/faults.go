// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package serverbackup

// The errors of the catalogue's own that a page says in its language (AP
// ErrorCauses v1.0, Block 3, D3-A): a sentinel each, and a Fault where
// the error's text names values. internal/server gives each its code
// (errcodes_sbresults.go); the catalogue keeps the code and the params
// of a backup's or a copy's error beside its text (Catalogue.Failure),
// and gives an error from outside its own code those of its cause
// (internal/cause).

import (
	"errors"
	"fmt"

	"go.metaworx.ch/massimo/internal/cause"
)

// The errors a backup's or a copy's row keeps in words of the
// catalogue's own: a backup whose file is made and not on a target yet,
// which a stop or a crash in the middle of its copies leaves; a copy the
// target does not hold at its scan, and at its check.
var (
	ErrCopiesBrokenOff = errors.New("not on a target yet: its copies were broken off")
	ErrMissingAtScan   = errors.New("not on the target at its scan")
	ErrMissingAtCheck  = errors.New("not on the target at its check")
)

// What a check finds a copy to be that is not the backup's, each a
// Fault: path, the copy's file, and target, the target's name; size and
// want, the file's bytes and the backup's; backup, the uuid the file is
// of.
var (
	ErrCopySize    = errors.New("serverbackup: the copy has another size than the backup")
	ErrCopyOther   = errors.New("serverbackup: the copy is another backup")
	ErrCopyChanged = errors.New("serverbackup: the copy is not the file it was")
)

// Why a target does not open (Catalogue.Open), each a Fault: target, its
// name; kind, its kind; reason, why its settings are not taken. And
// ErrKeyRefused, an SFTP host that refused the target's key, a Fault:
// user, whose authorized_keys take the key.
var (
	ErrKindUnknown    = errors.New("serverbackup: a kind of target this Massimo does not know")
	ErrSecretLost     = errors.New("serverbackup: a target's secret does not open")
	ErrTargetSettings = errors.New("serverbackup: a target's settings are not taken")
	ErrKeyRefused     = errors.New("serverbackup: the host refused the target's key")
)

// Why a restore cannot put a file of the backup in place, or did not:
// ErrNoTLSPlace a Fault with file, the file in the backup, and role;
// ErrUnwritable one with path, the place, and reason, the error that
// says why it cannot be written; ErrFilesNotPlaced, a failure after the
// store's commit, one with reason, the files' errors.
var (
	ErrNoNodeKey      = errors.New("serverbackup: the backup holds no node.key to take")
	ErrNoEnvFile      = errors.New("serverbackup: the backup holds no env file")
	ErrNoEnvPlace     = errors.New("serverbackup: this server reads no env file to restore it into; start it with one (MASSIMO_ENV_FILE)")
	ErrNoTLSFiles     = errors.New("serverbackup: the backup holds no TLS files")
	ErrNoTLSPlace     = errors.New("serverbackup: this server has no place for a TLS file")
	ErrUnwritable     = errors.New("serverbackup: this server cannot write a place of the restore")
	ErrFilesNotPlaced = errors.New("serverbackup: the store is restored, but not every file")
)

// Fault is an error whose text names values: errors.Is finds its Kind,
// one of the sentinels above or the system's error it stands for, and
// what its text wraps; Values are the values by name, an error among
// them as itself.
type Fault struct {
	Kind   error
	Values map[string]any
	err    error
}

// fault is a Fault of kind with values, its text as fmt.Errorf formats
// it.
func fault(kind error, values map[string]any, format string, args ...any) error {
	return &Fault{Kind: kind, Values: values, err: fmt.Errorf(format, args...)}
}

// Error is the text of the site that made the fault.
func (f *Fault) Error() string { return f.err.Error() }

// Unwrap is the fault's kind, and its text with what that wraps.
func (f *Fault) Unwrap() []error { return []error{f.Kind, f.err} }

// timeoutError is an error of a call to a target that was given up
// because nothing moved or no answer came in time: a time run out, as a
// net.Error's Timeout says it (cause.TimedOut).
type timeoutError struct{ err error }

func (e timeoutError) Error() string { return e.err.Error() }

func (e timeoutError) Unwrap() error { return e.err }

// Timeout reports true, as a net.Error of a time run out does.
func (e timeoutError) Timeout() bool { return true }

// errorOf is err as a backup's or a copy's row keeps it: its text, and
// the code and the params it has beside it (Failure, or without one its
// cause's); nothing for nil.
func (c *Catalogue) errorOf(err error) (text, code string, params map[string]any) {
	if err == nil {
		return "", "", nil
	}
	if c.Failure != nil {
		code, params = c.Failure(err)
	} else if k, ok := cause.Of(err); ok {
		code, params = k.Code, k.Params
	}
	return err.Error(), code, params
}
