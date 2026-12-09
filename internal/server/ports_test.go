// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import "go.metaworx.ch/massimo/internal/testkit"

// listenOn makes the server's proxies listen through ports
// (Options.ProxyListen), the listeners the test holds (docs/testing.md,
// "Ports").
func listenOn(ports *testkit.Ports) startOpt {
	return editOptions(func(o *Options) { o.ProxyListen = ports.Listen })
}
