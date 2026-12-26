// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package applink

import "strings"

// HTTPS is s as an address a link may name: an https URL of a host that is
// not the loopback, without user, query or fragment, ending in "/"; "" for
// any other.
func HTTPS(s string) string {
	a, _ := address(s)
	return a
}

// Public is the address a link takes as MASSIMO_PUBLIC_URL (Reach.PublicURL)
// (AP ServerTrust, D55-A): set, where it is set, which always wins and
// leaves the proxy's certificates unread; else https:// and the host that
// the proxy's certificate files name (certs.ProxyHost, which host asks for,
// read now), the default port. Where the files name no host, the address is
// "" and why is theirs where they say it (certs.ProxyHostSeveral,
// certs.ProxyHostWildcard). host is nil where the box has no such files.
// The address is the host's root on port 443: no prefix a proxy serves the
// server under, and no other port, is known to the box, and the address a
// proxied request names is never taken (Reach.PublicURL).
func Public(set string, host func() (host, why string)) (address, why string) {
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
	return "https://" + h, ""
}
