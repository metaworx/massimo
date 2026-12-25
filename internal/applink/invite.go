// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package applink

// The links of an invitation (AP Apartments v1.6, Block 15): the link to
// the app's page with the keys invite and user besides, which an older app
// drops, and the server's own page with the two in its fragment. The
// one-time code is in a fragment alone, which a browser sends to no host.

import (
	"net/url"
	"slices"
	"strings"
)

// Invitation are the links of an invitation of one user.
type Invitation struct {
	// Link and LinkBare are the app link with the code and without it, ""
	// where the server has no CA of its own, which an app refuses a link
	// without, or no address. Link is "" without a code too.
	Link, LinkBare string
	// Direct and DirectBare are the first address of the link with the
	// fragment of the two keys, "" where there is none.
	Direct, DirectBare string
	// DirectOwnCA says that the address of Direct is neither the public
	// URL nor a name of the public certificate, so that a browser warns.
	DirectOwnCA bool
}

// Invitation are the links that invite user to the server of l, whose
// addresses were taken from r; code is the user's one-time code, "" for a
// user that signs in already.
func (l Link) Invitation(r Reach, code, user string) Invitation {
	var out Invitation
	if app := l.String(); app != "" && encodeCA(l.CA) != "" {
		out.LinkBare = app + "&invite=&user=" + escape(user)
		if code != "" {
			out.Link = app + "&invite=" + escape(code) + "&user=" + escape(user)
		}
	}
	if len(l.Addresses) == 0 {
		return out
	}
	first := l.Addresses[0]
	out.DirectBare = first + "#invite=&user=" + escape(user)
	if code != "" {
		out.Direct = first + "#invite=" + escape(code) + "&user=" + escape(user)
	}
	out.DirectOwnCA = !publiclyNamed(r, first)
	return out
}

// publiclyNamed reports whether the address is the public URL, or its host
// a name of the public certificate.
func publiclyNamed(r Reach, addr string) bool {
	if public, _ := address(r.PublicURL); public != "" && public == addr {
		return true
	}
	u, err := url.Parse(addr)
	if err != nil {
		return false
	}
	return slices.ContainsFunc(r.PublicHosts, func(h string) bool { return strings.EqualFold(h, u.Hostname()) })
}
