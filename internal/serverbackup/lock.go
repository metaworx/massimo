// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package serverbackup

// The lock of the catalogue's jobs, shared by serve and massimo store:
// one job at a time on a data directory, so that a command run beside a
// serve it did not reach never makes, copies or prunes while serve's
// schedule does. A safefile lock on a lock file in the data directory.

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"

	"go.metaworx.ch/massimo/internal/safefile"
)

// JobLockName is the lock file of the jobs in the data directory.
const JobLockName = ".serverbackup.lock"

// ErrJobRunning is a lock that another job holds.
var ErrJobRunning = errors.New("serverbackup: another job of the server's backups runs on this data directory (serve's schedule, or a command)")

// LockJobs takes the lock of the jobs in the data directory dir,
// waiting while another holds it until ctx ends, then ErrJobRunning; the
// function returned releases it.
func LockJobs(ctx context.Context, dir string) (func(), error) {
	unlock, err := safefile.Lock(ctx, filepath.Join(dir, JobLockName), 0o600)
	switch {
	case errors.Is(err, safefile.ErrLocked):
		return nil, fmt.Errorf("%w: %w", ErrJobRunning, ctx.Err())
	case err != nil:
		return nil, fmt.Errorf("serverbackup: the jobs' lock: %w", err)
	}
	return unlock, nil
}
