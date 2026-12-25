// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

//go:build !android

package certs

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// hookRunnable says whether this system runs the hook of a DNS-01 order:
// everywhere but Android (hook_android.go).
func hookRunnable() error { return nil }

// runHook runs the hook with the verb, the record and the value, with
// the server's environment less its MASSIMO_ variables (the keys and the
// token are none of the hook's business) and a timeout, after which the
// hook and, on unix, its children are ended and its output is waited
// for hookWaitDelay at most; its output goes to the log.
func (d *DNS01) runHook(ctx context.Context, verb, record, txt string) error {
	ctx, cancel := context.WithTimeout(ctx, hookTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, d.hook, verb, record, txt)
	cmd.Env = hookEnv(os.Environ())
	cmd.WaitDelay = hookWaitDelay
	ownGroup(cmd)
	out, err := cmd.CombinedOutput()
	if s := strings.TrimSpace(string(out)); s != "" {
		d.log.Info("tls: dns hook", "verb", verb, "record", record, "output", s)
	}
	if err != nil {
		return fmt.Errorf("hook %s %s: %w", verb, record, err)
	}
	return nil
}
