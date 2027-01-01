// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package applink

// The links of an invitation (AP Apartments v1.6, Block 15): the link to
// the app's page with the keys invite and user besides, which an older app
// drops, and the server's own page with the two in its fragment. The
// one-time code is in a fragment alone, which a browser sends to no host.
// A user that signs in already has user alone, no invite: a page that asks
// for a code there would have it take the user's password away.

import (
	"net/url"
	"slices"
	"strings"
)

// Way is how the invited user gets in: ByCode or SignsIn.
type Way struct {
	code    string
	signsIn bool
}

// ByCode is a user that signs in with the one-time code.
func ByCode(code string) Way { return Way{code: code} }

// SignsIn is a user that signs in already, and needs no code.
func SignsIn() Way { return Way{signsIn: true} }

// Invitation are the links of an invitation of one user.
type Invitation struct {
	// Link and LinkBare are the app link with the code and without it, ""
	// where the server has no CA of its own, which an app refuses a link
	// without, or no address. LinkBare has invite empty, the code coming
	// another way, and no invite for a user that signs in already, for whom
	// Link is "".
	Link, LinkBare string
	// Direct and DirectBare are the same of the first address of the link,
	// with a fragment of the keys, "" where there is none.
	Direct, DirectBare string
	// DirectOwnCA says that the address of Direct is neither the public
	// URL nor a name of the public certificate, so that a browser warns.
	DirectOwnCA bool
}

// Invitation are the links that invite user to the server of l, whose
// addresses were taken from r.
func (l Link) Invitation(r Reach, way Way, user string) Invitation {
	var out Invitation
	name := "user=" + escape(user)
	bare, full := "invite=&"+name, ""
	if way.signsIn {
		bare = name
	} else {
		full = "invite=" + escape(way.code) + "&" + name
	}
	if app := l.String(); app != "" && encodeCA(l.CA) != "" {
		out.LinkBare = app + "&" + bare
		if full != "" {
			out.Link = app + "&" + full
		}
	}
	if len(l.Addresses) == 0 {
		return out
	}
	first := l.Addresses[0]
	out.DirectBare = first + "#" + bare
	if full != "" {
		out.Direct = first + "#" + full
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
