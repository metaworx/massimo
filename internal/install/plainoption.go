// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package install

import (
	"os"
	"strings"

	"go.metaworx.ch/massimo/internal/env"
)

// The settings that are lists an install option sets and "off" removes:
// -plain-http, the callers served in plain HTTP beside the box itself and
// the trusted proxies (AP ServerTrust v1.1, Block 5, D8-B), and
// -local-names, the names of the box's own certificate (D35-E). Each is
// written into the settings file, as -tls sets MASSIMO_TLS, and later
// installs keep it.

// plainOption installs Options.PlainHTTP (listOption).
func (in *installer) plainOption(envPath string, chown bool) error {
	return in.listOption(env.PlainHTTP, in.PlainHTTP, envPath, chown)
}

// localNamesOption installs Options.LocalNames (listOption).
func (in *installer) localNamesOption(envPath string, chown bool) error {
	return in.listOption(env.LocalNames, in.LocalNames, envPath, chown)
}

// listOption sets the variable name to the list value, separated by
// commas, in the settings file envPath (a system path), owned by the
// service user where chown is set; "off" removes the line, and "" keeps
// what the file says.
func (in *installer) listOption(name, value, envPath string, chown bool) error {
	v := strings.Join(strings.FieldsFunc(value, func(r rune) bool { return r == ',' || r == ';' || r == ' ' || r == '\t' }), ",")
	switch {
	case v == "":
		return nil
	case strings.EqualFold(v, "off"):
		in.say("remove %s from %s", name, envPath)
		if in.DryRun {
			return nil
		}
		if _, err := os.Stat(in.path(envPath)); err != nil {
			return nil // no settings, so no line
		}
		if err := setEnvLines(in.path(envPath), nil, []string{name}); err != nil {
			return err
		}
	default:
		in.say("set %s=%s in %s", name, v, envPath)
		if in.DryRun {
			return nil
		}
		if err := setEnvLines(in.path(envPath), [][2]string{{name, v}}, nil); err != nil {
			return err
		}
	}
	return in.chownSettings(envPath, chown)
}
