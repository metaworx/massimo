// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package certs

// The public address the link that adds the server to the Android app
// takes from the proxy's certificate files (AP ServerTrust, D55-A): where
// MASSIMO_PUBLIC_URL is not set and the files name exactly one host, that
// is the address. It changes what the link carries and nothing the server
// vouches for. The files are read when it is asked, as the link is, so a
// renewed certificate is followed at once; the certificate is the one the
// signed answer names, the first of a file, read under the same bound.

import (
	"slices"
	"strings"
)

const (
	// ProxyHostSeveral is why the certificates give no host: they name
	// several.
	ProxyHostSeveral = "proxy_cert_several"
	// ProxyHostWildcard is why the certificates give no host: the only
	// names they have are wildcards.
	ProxyHostWildcard = "proxy_cert_wildcard"
)

// ProxyHost is the host the proxy's certificate files name, lower case:
// the DNS names of their Subject Alternative Names, which are exactly one
// name in all the files. No wildcard name counts, none that is an address,
// and the Common Name is never one. Where the files give no such host, host
// is "" and why says ProxyHostSeveral where they name several, or
// ProxyHostWildcard where a wildcard is all they name; "" where they name
// none, or do not read. A file that does not read is passed over, as the
// signed answer passes it over.
func ProxyHost(paths []string) (host, why string) {
	var hosts []string
	wildcard := false
	for _, path := range paths {
		cert, err := leafCert(path)
		if err != nil {
			continue
		}
		for _, n := range cert.DNSNames {
			n = strings.ToLower(n)
			switch {
			case strings.Contains(n, "*"):
				wildcard = true
			case plainHost(n) && !slices.Contains(hosts, n):
				hosts = append(hosts, n)
			}
		}
	}
	switch {
	case len(hosts) == 1:
		return hosts[0], ""
	case len(hosts) > 1:
		return "", ProxyHostSeveral
	case wildcard:
		return "", ProxyHostWildcard
	}
	return "", ""
}

// Host is ProxyHost of the files, read now; none for no files.
func (p *ProxyCerts) Host() (host, why string) {
	if p == nil {
		return "", ""
	}
	p.mu.Lock()
	paths := make([]string, len(p.files))
	for i, f := range p.files {
		paths[i] = f.path
	}
	p.mu.Unlock()
	return ProxyHost(paths)
}

// plainHost reports whether s is a host name of letters, digits, hyphens and
// dots, in labels: no address, which a name of digits alone in dots is.
func plainHost(s string) bool {
	if s == "" || len(s) > 253 {
		return false
	}
	digits := true
	for _, label := range strings.Split(s, ".") {
		if label == "" || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, r := range label {
			switch {
			case r >= '0' && r <= '9':
			case r >= 'a' && r <= 'z', r == '-':
				digits = false
			default:
				return false
			}
		}
	}
	return !digits
}
