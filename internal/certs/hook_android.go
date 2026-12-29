// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

//go:build android

package certs

import (
	"context"
	"errors"
)

// errHookAndroid is a DNS-01 hook on Android, which runs none. An app
// there runs under a filter on system calls, and Go's start of a program
// probes pidfd_send_signal first, which the filter does not allow before
// Android 12 (API 31): the first start ends the app on Android 8 to 11,
// as a library built for an app, as the core is, has no handler for the
// signal that ends it (golang/go issue 70508; read from AOSP's policy and
// Go's sources, not run on a phone). The core has no way to ask for the
// challenge (it never sets -tls acme), so this keeps a later change from
// making one.
var errHookAndroid = errors.New("tls: a DNS-01 hook is not run on Android")

// hookRunnable is errHookAndroid: CheckDNS01, which OpenDNS01 asks first,
// refuses the order before any hook is looked at.
func hookRunnable() error { return errHookAndroid }

// runHook starts nothing: no DNS01 exists on Android, as hookRunnable
// refuses it, and a run that came anyway meets the same error and no
// program.
func (d *DNS01) runHook(context.Context, string, string, string) error { return errHookAndroid }
