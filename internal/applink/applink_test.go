// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package applink

import (
	"net"
	"net/url"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

const node = "01999999-0000-7000-8000-0000000abcde"

// The CA's fingerprint of the SHA-256 of nothing, and the link's "ca" of
// it.
const (
	ca     = "SHA256:47DEQpj8HBSa+/TImW+5JCeuQeRkm5NMpJWZG3hSuFU"
	caLink = "47DEQpj8HBSa-_TImW-5JCeuQeRkm5NMpJWZG3hSuFU"
)

func TestString(t *testing.T) {
	t.Parallel()
	l := Link{Node: node, CA: ca, Addresses: []string{"https://heating.example.invalid/massimo/", "https://[2001:db8::7]:62910/"}, Name: "Haus & Hof + Äh"}
	got := l.String()
	want := "https://app.massimo.metaworx.ch/add#v=1&n=" + node + "&ca=" + caLink +
		"&a=https://heating.example.invalid/massimo/&a=https://%5B2001:db8::7%5D:62910/&name=Haus%20%26%20Hof%20%2B%20%C3%84h"
	if got != want {
		t.Errorf("the link\n%s\nwant\n%s", got, want)
	}
	// what a reader of the fragment gets back
	u, err := url.Parse(got)
	if err != nil {
		t.Fatal(err)
	}
	q, err := url.ParseQuery(u.EscapedFragment())
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(q["a"], l.Addresses) || q.Get("name") != l.Name || u.RawQuery != "" {
		t.Errorf("read back: %q", q)
	}
}

// A link without a node or an address is none, and one without a CA's
// fingerprint names none.
func TestStringLeftOut(t *testing.T) {
	t.Parallel()
	a := []string{"https://heating.example.invalid/"}
	for _, l := range []Link{{Addresses: a}, {Node: node}} {
		if got := l.String(); got != "" {
			t.Errorf("%+v: %q", l, got)
		}
	}
	for _, fp := range []string{"", "SHA256:short", "md5:x", "SHA256:" + strings.Repeat("!", 43)} {
		if got := (Link{Node: node, CA: fp, Addresses: a}).String(); strings.Contains(got, "&ca=") || strings.Contains(got, "&name=") {
			t.Errorf("%q: %q", fp, got)
		}
	}
}

func TestName(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		" box\n\x00one‮ ": "boxone",
		"":                "",
		"\xff":            "",
	} {
		if got := Name(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
	if got := Name(strings.Repeat("ä", 100)); utf8.RuneCountInString(got) != 60 {
		t.Errorf("%d characters", utf8.RuneCountInString(got))
	}
}

// A computer's interfaces: its network, a bridge of containers, one that
// is down, and the loopback.
func interfaces() []Interface {
	ips := func(s ...string) []net.IP {
		var out []net.IP
		for _, v := range s {
			out = append(out, net.ParseIP(v))
		}
		return out
	}
	return []Interface{
		{Name: "lo", Up: true, Loopback: true, IPs: ips("127.0.0.1", "::1")},
		{Name: "eth0", Up: true, IPs: ips("192.0.2.7", "2001:db8::7", "fe80::1")},
		{Name: "docker0", Up: true, IPs: ips("198.51.100.1")},
		{Name: "br-0123456789ab", Up: true, IPs: ips("198.51.100.2")},
		{Name: "lxcbr0", Up: true, IPs: ips("198.51.100.3")},
		{Name: "lxdbr0", Up: true, IPs: ips("198.51.100.4")},
		{Name: "podman1", Up: true, IPs: ips("198.51.100.5")},
		{Name: "wlan0", IPs: ips("203.0.113.9")},
	}
}

func TestAddresses(t *testing.T) {
	t.Parallel()
	const local = "https://massimo-000abcde.local:62910/"
	for name, c := range map[string]struct {
		r    Reach
		want []string
	}{
		"every address":       {Reach{Listen: ":62910"}, []string{"https://192.0.2.7:62910/", local}},
		"0.0.0.0":             {Reach{Listen: "0.0.0.0:62910"}, []string{"https://192.0.2.7:62910/", local}},
		"the listener on all": {Reach{Listen: "[::]:62910"}, []string{"https://192.0.2.7:62910/", local}},
		"one address":         {Reach{Listen: "192.0.2.8:443"}, []string{"https://192.0.2.8/"}},
		"a name":              {Reach{Listen: "Box.example.invalid:62910"}, []string{"https://box.example.invalid:62910/"}},
		"loopback":            {Reach{Listen: "127.0.0.1:8099", PublicHosts: []string{"heating.example.invalid"}}, nil},
		"localhost":           {Reach{Listen: "localhost:8099"}, nil},
		"loopback behind a proxy": {Reach{Listen: "127.0.0.1:8099", PublicURL: "https://proxy.example.invalid/massimo"},
			[]string{"https://proxy.example.invalid/massimo/"}},
		"the public URL first, once": {Reach{Listen: ":443", PublicURL: "https://heating.example.invalid",
			PublicHosts: []string{"Heating.example.invalid", "nas.example.invalid"}},
			[]string{"https://heating.example.invalid/", "https://nas.example.invalid/", "https://192.0.2.7/", "https://massimo-000abcde.local/"}},
		"a public URL over http is none": {Reach{Listen: "127.0.0.1:8099", PublicURL: "http://heating.example.invalid"}, nil},
		"a public URL with a user":       {Reach{Listen: "127.0.0.1:8099", PublicURL: "https://user:pw@heating.example.invalid/"}, nil},
		"a public URL of this computer":  {Reach{Listen: "127.0.0.1:8099", PublicURL: "https://127.0.0.1:8099/"}, nil},
		"no port":                        {Reach{Listen: "bad"}, nil},
	} {
		c.r.Node, c.r.Interfaces = node, interfaces()
		if got := Addresses(c.r); !slices.Equal(got, c.want) {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
}

// Six addresses at most, the announced name among them; IPv6 where there
// is no IPv4.
func TestAddressesLimitAndIPv6(t *testing.T) {
	t.Parallel()
	many := Interface{Name: "eth0", Up: true}
	for i := range 10 {
		many.IPs = append(many.IPs, net.IPv4(192, 0, 2, byte(i+1)))
	}
	got := Addresses(Reach{Listen: ":62910", Node: node, Interfaces: []Interface{many}})
	if len(got) != 6 || got[5] != "https://massimo-000abcde.local:62910/" {
		t.Errorf("%q", got)
	}
	v6 := []Interface{{Name: "eth0", Up: true, IPs: []net.IP{net.ParseIP("2001:db8::7")}}}
	if got := Addresses(Reach{Listen: "[::]:62910", Interfaces: v6}); !slices.Equal(got, []string{"https://[2001:db8::7]:62910/"}) {
		t.Errorf("IPv6 alone: %q", got)
	}
	// a listener on 0.0.0.0 takes no IPv6 connection
	if got := Addresses(Reach{Listen: "0.0.0.0:62910", Interfaces: v6}); len(got) != 0 {
		t.Errorf("IPv4 listener: %q", got)
	}
}

// The addresses MASSIMO_LAN_ADDRESSES names stand in the place of those
// the server finds, also where it listens on the loopback alone, in the
// link and in Home.
func TestConfiguredHome(t *testing.T) {
	t.Parallel()
	lan, err := ParseHosts(" 192.0.2.9, box.example.invalid:8443 ,https://[2001:db8::9]/")
	if err != nil {
		t.Fatal(err)
	}
	const local = "https://massimo-000abcde.local:62910/"
	for name, c := range map[string]struct {
		r          Reach
		link, home []string
	}{
		"every address": {Reach{Listen: ":62910", PublicURL: "https://heating.example.invalid"},
			[]string{"https://heating.example.invalid/", "https://192.0.2.9:62910/", "https://box.example.invalid:8443/", "https://[2001:db8::9]:62910/", local},
			[]string{"https://192.0.2.9:62910/", "https://box.example.invalid:8443/", "https://[2001:db8::9]:62910/", local}},
		"behind a proxy on the loopback": {Reach{Listen: "127.0.0.1:8099", PublicURL: "https://heating.example.invalid"},
			[]string{"https://heating.example.invalid/", "https://192.0.2.9:8099/", "https://box.example.invalid:8443/", "https://[2001:db8::9]:8099/"},
			[]string{"https://192.0.2.9:8099/", "https://box.example.invalid:8443/", "https://[2001:db8::9]:8099/"}},
	} {
		c.r.Node, c.r.Interfaces, c.r.LAN = node, interfaces(), lan
		if got := Addresses(c.r); !slices.Equal(got, c.link) {
			t.Errorf("%s: link %q, want %q", name, got, c.link)
		}
		if got := Home(c.r); !slices.Equal(got, c.home) {
			t.Errorf("%s: home %q, want %q", name, got, c.home)
		}
	}
}

// Without the setting, Home is what the server finds itself, never the
// public URL or the public certificate's names, and none on the loopback.
func TestHomeFound(t *testing.T) {
	t.Parallel()
	got := Home(Reach{Listen: ":443", PublicURL: "https://heating.example.invalid", PublicHosts: []string{"nas.example.invalid"},
		Node: node, Interfaces: interfaces()})
	if want := []string{"https://192.0.2.7/", "https://massimo-000abcde.local/"}; !slices.Equal(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
	if got := Home(Reach{Listen: "127.0.0.1:8099", PublicURL: "https://heating.example.invalid", Node: node, Interfaces: interfaces()}); len(got) != 0 {
		t.Errorf("loopback: %q", got)
	}
}

// AtHome takes a request's Host that is one of Home's, however the name is
// written, and no other: not the public address, another port or an empty
// one.
func TestAtHome(t *testing.T) {
	t.Parallel()
	lan, err := ParseHosts("192.0.2.9, box.example.invalid:443, [2001:db8::9]:8443")
	if err != nil {
		t.Fatal(err)
	}
	r := Reach{Listen: ":62910", PublicURL: "https://heating.example.invalid", Node: node, LAN: lan, Interfaces: interfaces()}
	for host, want := range map[string]bool{
		"192.0.2.9:62910":               true,
		"box.example.invalid":           true,
		"Box.Example.INVALID.":          true,
		"box.example.invalid:443":       true,
		"[2001:db8:0:0::9]:8443":        true,
		"massimo-000abcde.local:62910":  true,
		"192.0.2.9":                     false,
		"192.0.2.9:8443":                false,
		"192.0.2.7:62910":               false,
		"box.example.invalid:62910":     false,
		"heating.example.invalid":       false,
		"heating.example.invalid:62910": false,
		"":                              false,
		":62910":                        false,
	} {
		if got := AtHome(r, host); got != want {
			t.Errorf("AtHome(%q) = %v, want %v", host, got, want)
		}
	}
}

func TestParseHosts(t *testing.T) {
	t.Parallel()
	for in, want := range map[string][]Host{
		"":                               nil,
		"192.0.2.9":                      {{Name: "192.0.2.9"}},
		"192.0.2.9:8443,192.0.2.9:8443":  {{Name: "192.0.2.9", Port: "8443"}},
		"2001:db8::9":                    {{Name: "2001:db8::9"}},
		"[2001:db8::9]":                  {{Name: "2001:db8::9"}},
		"[2001:db8::9]:0443":             {{Name: "2001:db8::9", Port: "443"}},
		"Proxy.Example.invalid":          {{Name: "proxy.example.invalid"}},
		"https://192.0.2.9:8443/":        {{Name: "192.0.2.9", Port: "8443"}},
		"box.example.invalid.,192.0.2.1": {{Name: "box.example.invalid."}, {Name: "192.0.2.1"}},
		// what the start checks is "usable", not "of another computer":
		// a public name or address, an IPv4 link-local, a multicast and
		// the broadcast value are taken as they are (docs/api-v1.md)
		"203.0.113.9,public.example.invalid":    {{Name: "203.0.113.9"}, {Name: "public.example.invalid"}},
		"169.254.1.1,224.0.0.1,255.255.255.255": {{Name: "169.254.1.1"}, {Name: "224.0.0.1"}, {Name: "255.255.255.255"}},
	} {
		got, err := ParseHosts(in)
		if err != nil || !slices.Equal(got, want) {
			t.Errorf("%q: %v %v, want %v", in, got, err, want)
		}
	}
	for _, in := range []string{
		"http://192.0.2.9", "https://192.0.2.9/massimo", "https://user@192.0.2.9", "127.0.0.1", "::1", "0.0.0.0",
		"fe80::1", "localhost", "box.localhost", "192.0.2", "192.0.2.9:0", "192.0.2.9:65536", "box name", "[box]", ":443",
		"192.0.2.0/24",
		// names the Android app's URL parser gives no host for, which it would drop without a word
		"box_1", "a_b.example.invalid", "box-.example.invalid", "box.example.1a",
	} {
		if got, err := ParseHosts(in); err == nil {
			t.Errorf("%q: %v, want an error", in, got)
		}
	}
}
