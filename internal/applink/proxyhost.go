// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package applink

import (
	"net/url"
	"strconv"
	"strings"
)

// Public is the address a link takes as MASSIMO_PUBLIC_URL (Reach.PublicURL)
// (AP ServerTrust, D55-A): set, where it is set, which always wins and
// leaves the proxy's certificates unread; else https:// and the host that
// the proxy's certificate files name (certs.ProxyHost, which host asks for,
// read now), the default port. Where the files name no host, the address is
// "" and why is theirs where they say it (certs.ProxyHostSeveral,
// certs.ProxyHostWildcard). host is nil where the box has no such files.
// The address is the host's root: no prefix a proxy serves the server under
// is known to the box. Its port is the default one, unless proxied, the
// address a trusted proxy was last seen at (server.ProxiedURL), is https at
// that same host: then its port, and nothing else of it, since a signed-in
// user can set it through a proxy that passes its headers on.
func Public(set, proxied string, host func() (host, why string)) (address, why string) {
	if strings.TrimSpace(set) != "" {
		return set, ""
	}
	if host == nil {
		return "", ""
	}
	h, why := host()
	if h == "" {
		return "", why
	}
	return "https://" + h + seenPort(proxied, h), ""
}

// seenPort is ":" and the port of proxied where that is an https address of
// host and the port is not 443; "" for any other.
func seenPort(proxied, host string) string {
	u, err := url.Parse(strings.TrimSpace(proxied))
	if err != nil || u.Scheme != "https" || !strings.EqualFold(u.Hostname(), host) {
		return ""
	}
	if n, err := strconv.Atoi(u.Port()); err != nil || n < 1 || n > 65535 || n == 443 {
		return ""
	}
	return ":" + u.Port()
}
