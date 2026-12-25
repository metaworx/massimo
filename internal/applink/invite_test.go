// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package applink

import (
	"net/url"
	"strings"
	"testing"
)

// testCA is a fingerprint of the shape certs.KeyFingerprint answers.
const testCA = "SHA256:47DEQpj8HBSa+/TImW+5JCeuQeRkm5NMpJWZG3hSuFU"

// The app link gains invite and user, the server's address a fragment of
// the two; a name is percent-encoded, + as %2B, and reads back.
func TestInvitationLinks(t *testing.T) {
	t.Parallel()
	const code, user = "abcde-fghij", "anna+flat&co@example.invalid"
	l := Link{Node: "n1", CA: testCA, Addresses: []string{"https://heating.example.invalid/", "https://192.0.2.7:62910/"}}
	r := Reach{PublicURL: "https://heating.example.invalid"}
	got := l.Invitation(r, ByCode(code), user)
	const enc = "anna%2Bflat%26co%40example.invalid"
	for _, c := range []struct{ name, got, want string }{
		{"link", got.Link, l.String() + "&invite=abcde-fghij&user=" + enc},
		{"link_bare", got.LinkBare, l.String() + "&invite=&user=" + enc},
		{"direct", got.Direct, "https://heating.example.invalid/#invite=abcde-fghij&user=" + enc},
		{"direct_bare", got.DirectBare, "https://heating.example.invalid/#invite=&user=" + enc},
	} {
		if c.got != c.want {
			t.Errorf("%s: %s, want %s", c.name, c.got, c.want)
		}
	}
	if got.DirectOwnCA {
		t.Error("the public URL counts as the server's own CA")
	}
	_, fragment, _ := strings.Cut(got.Direct, "#")
	v, err := url.ParseQuery(fragment)
	if err != nil || v.Get("user") != user || v.Get("invite") != code {
		t.Errorf("the fragment reads back as %v, %v", v, err)
	}
	// a space is %20, never +, which URLSearchParams would read as a space
	if s := l.Invitation(r, ByCode(code), "a b").Direct; !strings.HasSuffix(s, "&user=a%20b") {
		t.Errorf("a space: %s", s)
	}
}

// A user that signs in already has the bare links alone, with user and no
// invite; without a CA no app link,
// without an address none at all.
func TestInvitationLinksThatAreAbsent(t *testing.T) {
	t.Parallel()
	l := Link{Node: "n1", CA: testCA, Addresses: []string{"https://heating.example.invalid/"}}
	bare := l.Invitation(Reach{}, SignsIn(), "anna")
	if bare.Link != "" || bare.Direct != "" || bare.LinkBare != l.String()+"&user=anna" || bare.DirectBare != "https://heating.example.invalid/#user=anna" {
		t.Errorf("a user that signs in: %+v", bare)
	}
	noCA := l
	noCA.CA = ""
	if got := noCA.Invitation(Reach{}, ByCode("c"), "anna"); got.Link != "" || got.LinkBare != "" || got.Direct == "" {
		t.Errorf("without a CA: %+v", got)
	}
	noAddr := l
	noAddr.Addresses = nil
	if got := noAddr.Invitation(Reach{}, ByCode("c"), "anna"); got != (Invitation{}) {
		t.Errorf("without an address: %+v", got)
	}
}

// The first address is the server's own CA's unless it is the public URL or
// a name of the public certificate.
func TestInvitationOwnCA(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, first string
		reach       Reach
		want        bool
	}{
		{"the public URL", "https://heating.example.invalid/", Reach{PublicURL: "https://heating.example.invalid/"}, false},
		{"a name of the public certificate", "https://box.example.invalid:62910/", Reach{PublicHosts: []string{"box.example.invalid"}}, false},
		{"another name", "https://box.example.invalid/", Reach{PublicHosts: []string{"other.example.invalid"}}, true},
		{"an address of the home network", "https://192.0.2.7:62910/", Reach{PublicURL: "https://heating.example.invalid/"}, true},
		{"the public URL over http", "https://192.0.2.7/", Reach{PublicURL: "http://192.0.2.7/"}, true},
	} {
		l := Link{Node: "n1", CA: testCA, Addresses: []string{c.first}}
		if got := l.Invitation(c.reach, ByCode("c"), "anna").DirectOwnCA; got != c.want {
			t.Errorf("%s: own CA %t, want %t", c.name, got, c.want)
		}
	}
}
