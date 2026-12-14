// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package safefile

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"
)

// ErrLocked is a lock that another holds.
var ErrLocked = errors.New("safefile: locked by another")

// lockPoll is how often Lock tries again while the lock is held.
const lockPoll = 100 * time.Millisecond

// Lock takes the exclusive advisory lock on the lock file at path, made
// where missing (see the package comment), waiting while another holds it
// until ctx ends, then ErrLocked with ctx's error; the function returned
// releases it. mode is a new lock file's: one that others may read lets
// them lock it too, since the lock is taken on a file opened to read.
// Two calls of one process exclude each other as two processes do.
func Lock(ctx context.Context, path string, mode os.FileMode) (func(), error) {
	f, err := os.OpenFile(path, os.O_RDONLY|os.O_CREATE, mode)
	if err != nil {
		return nil, fmt.Errorf("safefile: lock: %w", err)
	}
	if mode&0o044 != 0 {
		// The umask may have taken the bits; only the file's owner can
		// set them, and another finds them set.
		_ = f.Chmod(mode)
	}
	for {
		held, err := tryLock(f)
		switch {
		case err != nil:
			f.Close()
			return nil, fmt.Errorf("safefile: lock %s: %w", path, err)
		case held:
			return func() { unlock(f); f.Close() }, nil
		}
		select {
		case <-ctx.Done():
			f.Close()
			return nil, fmt.Errorf("%w: %s: %w", ErrLocked, path, ctx.Err())
		case <-time.After(lockPoll):
		}
	}
}
