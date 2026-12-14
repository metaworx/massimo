// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package install

import (
	"os"
	"strings"

	"go.metaworx.ch/massimo/internal/env"
)

// The callers served in plain HTTP beside the box itself and the trusted
// proxies (AP ServerTrust v1.1, Block 5, D8-B): -plain-http sets
// MASSIMO_PLAIN_HTTP in the settings file, as -tls sets MASSIMO_TLS, and
// later installs keep it; -plain-http off removes the line.

// plainOption installs Options.PlainHTTP in the settings file envPath (a
// system path), owned by the service user where chown is set; "" keeps
// what the file says.
func (in *installer) plainOption(envPath string, chown bool) error {
	v := strings.Join(strings.FieldsFunc(in.PlainHTTP, func(r rune) bool { return r == ',' || r == ';' || r == ' ' || r == '\t' }), ",")
	switch {
	case v == "":
		return nil
	case strings.EqualFold(v, "off"):
		in.say("remove %s from %s", env.PlainHTTP, envPath)
		if in.DryRun {
			return nil
		}
		if _, err := os.Stat(in.path(envPath)); err != nil {
			return nil // no settings, so no line
		}
		if err := setEnvLines(in.path(envPath), nil, []string{env.PlainHTTP}); err != nil {
			return err
		}
	default:
		in.say("set %s=%s in %s", env.PlainHTTP, v, envPath)
		if in.DryRun {
			return nil
		}
		if err := setEnvLines(in.path(envPath), [][2]string{{env.PlainHTTP, v}}, nil); err != nil {
			return err
		}
	}
	return in.chownSettings(envPath, chown)
}
