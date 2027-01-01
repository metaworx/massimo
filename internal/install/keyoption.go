// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package install

import (
	"fmt"
	"os"
	"strings"

	"go.metaworx.ch/massimo/internal/env"
	"go.metaworx.ch/massimo/internal/store"
)

// The option that puts the key file into the server's backups (AP
// ServerTrust v1.1, Block 2, D20-D): -key-in-backups sets
// MASSIMO_KEY_IN_BACKUPS=on in the settings file, as -tls sets
// MASSIMO_TLS, and later installs keep it; -no-key-in-backups removes
// the line. It is the settings file's and never a setting of the store,
// so that the store a backup restores does not carry it. An install
// that leaves the option off says what that means.

// keyInBackupsVar is the variable serve reads.
const keyInBackupsVar = env.KeyInBackups

// keyOptionWarning is what an install without the option says.
const keyOptionWarning = "warning: the key file (identity.key) is not put into the server's backups: a restore of users and sign-in on another box " +
	"needs a copy of it kept elsewhere, and a box lost with its key file loses them; massimo service install -key-in-backups puts it into the backups; " + store.OlderBackupsNote

// keyInBackupsOn reads a switch's value as serve does for this option:
// on, true, yes, 1 or enabled, in any case.
func keyInBackupsOn(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "on", "true", "yes", "1", "enabled":
		return true
	}
	return false
}

// keyOption installs the option in the settings file envPath (a system
// path), owned by the service user where chown is set, and says that the
// key file stays out of the backups where the option is not on, which the
// file says where this run does not.
func (in *installer) keyOption(envPath string, chown bool) error {
	switch {
	case in.KeyInBackups:
		in.say("set %s=on in %s", keyInBackupsVar, envPath)
		if in.DryRun {
			return nil
		}
		if err := setEnvLines(in.path(envPath), [][2]string{{keyInBackupsVar, "on"}}, nil); err != nil {
			return err
		}
		return in.chownSettings(envPath, chown)
	case in.NoKeyInBackups:
		in.say("remove %s from %s", keyInBackupsVar, envPath)
		if !in.DryRun {
			if _, err := os.Stat(in.path(envPath)); err == nil {
				if err := setEnvLines(in.path(envPath), nil, []string{keyInBackupsVar}); err != nil {
					return err
				}
				if err := in.chownSettings(envPath, chown); err != nil {
					return err
				}
			}
		}
	default:
		// read quietly: the run's one saying of the file's notes is
		// readSettings', which comes later
		if file := in.checkedFile(in.path(envPath)); file != "" {
			if vars, _, err := env.ReadFileLenient(file); err == nil && keyInBackupsOn(vars[keyInBackupsVar]) {
				return nil
			}
		}
	}
	fmt.Fprintln(in.Out, keyOptionWarning)
	return nil
}

// chownSettings gives the settings file to the service user where chown
// is set.
func (in *installer) chownSettings(envPath string, chown bool) error {
	if !chown {
		return nil
	}
	return in.run("chown", "-h", in.svcUser+":"+in.svcUser, in.path(envPath))
}
