// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// Package applink makes the link that adds a server to the Android app
// (AP ServerTrust, "The link and its code"): the app's page with the
// server's node id, the fingerprint of its CA's key, its addresses and
// its name in the fragment, which a browser does not send to the page's
// host. The server's API and `massimo link` make it; the app reads it
// (Link.kt).
package applink

import (
	"crypto/sha256"
	"encoding/base64"
	"net"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"go.metaworx.ch/massimo/internal/announce"
)

const (
	// Base is the address the link names, the app's host, which the app
	// declares in its manifest.
	Base = "https://app.massimo.metaworx.ch/add"
	// version is the link's form, its "v"; an app refuses a higher one.
	version = "1"
	// maxAddresses is how many addresses a link carries at most, so that
	// its QR code stays small enough for a terminal.
	maxAddresses = 6
	// maxName is how many characters of the server's name a link carries.
	maxName = 60
)

// Link is what a link says of a server.
type Link struct {
	// Node is the server's node id, as /healthz answers it.
	Node string
	// CA is the fingerprint of the key of the server's CA, "SHA256:" and
	// unpadded base64 (certs.KeyFingerprint); "" where there is none.
	CA string
	// Addresses are the https:// URLs the server is reached at, each
	// ending in "/" (Addresses).
	Addresses []string
	// Name is the name the app gives the server.
	Name string
}

// String is the link; "" where it has no node or no address, which no app
// can add a server from.
func (l Link) String() string {
	if l.Node == "" || len(l.Addresses) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(Base + "#v=" + version + "&n=" + escape(l.Node))
	if ca := encodeCA(l.CA); ca != "" {
		b.WriteString("&ca=" + ca)
	}
	for _, a := range l.Addresses {
		b.WriteString("&a=" + escape(a))
	}
	if name := Name(l.Name); name != "" {
		b.WriteString("&name=" + escape(name))
	}
	return b.String()
}

// encodeCA is a CA's fingerprint as the link's "ca" holds it, the SHA-256
// of the key in unpadded base64 of the URL's alphabet; "" for anything
// that is no fingerprint.
func encodeCA(fp string) string {
	b64, ok := strings.CutPrefix(fp, "SHA256:")
	if !ok {
		return ""
	}
	sum, err := base64.RawStdEncoding.DecodeString(b64)
	if err != nil || len(sum) != sha256.Size {
		return ""
	}
	return base64.RawURLEncoding.EncodeToString(sum)
}

// escape percent-encodes a value of the fragment: every character but the
// unreserved ones, a space as %20, and ":" and "/", which a fragment
// takes as they are.
func escape(s string) string {
	return strings.NewReplacer("+", "%20", "%3A", ":", "%2F", "/").Replace(url.QueryEscape(s))
}

// Name is s as a link carries a server's name: no control or format
// character, among them those that reorder a text, and no more than 60.
func Name(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, strings.ToValidUTF8(s, ""))
	if r := []rune(strings.TrimSpace(s)); len(r) > maxName {
		return strings.TrimSpace(string(r[:maxName]))
	}
	return strings.TrimSpace(s)
}

// Reach is what the addresses of a link are taken from. None of it is a
// request's Host or a header of one.
type Reach struct {
	// PublicURL is MASSIMO_PUBLIC_URL, taken over https alone. The
	// address a proxied request names is no part of a link: a proxy that
	// passes a client's headers on lets the client choose it, which only a
	// holder of settings may do to the announcement (server.ProxiedURL).
	PublicURL string
	// PublicHosts are the host names of the public certificate.
	PublicHosts []string
	// Listen is the address the API listens on, host:port.
	Listen string
	// Node is the server's node id, from which its announced name comes.
	Node string
	// Interfaces are this computer's.
	Interfaces []Interface
}

// Interface is a network interface of this computer.
type Interface struct {
	Name     string
	Up       bool
	Loopback bool
	IPs      []net.IP
}

// Interfaces reads this computer's network interfaces; none where they
// cannot be read.
func Interfaces() []Interface {
	ifs, err := net.Interfaces()
	if err != nil {
		return nil
	}
	out := make([]Interface, 0, len(ifs))
	for _, ifc := range ifs {
		i := Interface{Name: ifc.Name, Up: ifc.Flags&net.FlagUp != 0, Loopback: ifc.Flags&net.FlagLoopback != 0}
		addrs, _ := ifc.Addrs()
		for _, a := range addrs {
			if n, ok := a.(*net.IPNet); ok {
				i.IPs = append(i.IPs, n.IP)
			}
		}
		out = append(out, i)
	}
	return out
}

// virtual are the starts of the names of the interfaces that containers
// and virtual machines of this computer are reached on, which no phone
// reaches.
var virtual = []string{"docker", "br-", "veth", "virbr", "cni", "flannel", "vmnet", "vboxnet", "vethernet", "lxcbr", "lxdbr", "podman"}

// Addresses are the https:// URLs a link names for a server, each once:
// the public URL; then, unless the server listens on a loopback address
// alone, the names of its public certificate at the port it listens on, the
// addresses it listens on, IPv4 before IPv6, which is left out where there
// is an IPv4 one, and, where it listens on every address, the name it
// announces itself by. Six at most.
func Addresses(r Reach) []string {
	var out []string
	hosts := map[string]bool{}
	add := func(u string) {
		if u == "" || slices.Contains(out, u) || len(out) == maxAddresses {
			return
		}
		out = append(out, u)
	}
	if a, host := address(r.PublicURL); a != "" {
		add(a)
		hosts[host] = true
	}
	host, port, err := net.SplitHostPort(r.Listen)
	if err != nil {
		return out
	}
	if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
		return out
	}
	ip := net.ParseIP(host)
	if strings.EqualFold(host, "localhost") || ip != nil && ip.IsLoopback() {
		return out
	}
	at := func(h string) string {
		hp := net.JoinHostPort(h, port)
		if port == "443" {
			hp = strings.TrimSuffix(hp, ":443")
		}
		return "https://" + hp + "/"
	}
	for _, h := range r.PublicHosts {
		if !hosts[strings.ToLower(h)] {
			add(at(strings.ToLower(h)))
		}
	}
	switch {
	case host == "" || ip != nil && ip.IsUnspecified():
		v4, v6 := hostIPs(r.Interfaces)
		if len(v4) == 0 && (ip == nil || ip.To4() == nil) {
			v4 = v6
		}
		for _, a := range v4 {
			add(at(a.String()))
		}
		if r.Node != "" {
			// one place is kept for the announced name, which outlives a
			// change of address
			if len(out) == maxAddresses {
				out = out[:maxAddresses-1]
			}
			add(at(announce.HostName(r.Node)))
		}
	case ip != nil:
		if !ip.IsLinkLocalUnicast() {
			add(at(ip.String()))
		}
	default:
		add(at(strings.ToLower(host)))
	}
	return out
}

// hostIPs are the addresses of the interfaces that are up, neither the
// loopback nor a virtual one, without the link-local ones.
func hostIPs(ifs []Interface) (v4, v6 []net.IP) {
	for _, i := range ifs {
		name := strings.ToLower(i.Name)
		if !i.Up || i.Loopback || slices.ContainsFunc(virtual, func(p string) bool { return strings.HasPrefix(name, p) }) {
			continue
		}
		for _, ip := range i.IPs {
			switch {
			case !ip.IsGlobalUnicast():
			case ip.To4() != nil:
				v4 = append(v4, ip)
			default:
				v6 = append(v6, ip)
			}
		}
	}
	return v4, v6
}

// address is s as a link carries an address, and its host: an https URL of
// another computer than the reader's own, without credentials, query or
// fragment, its path ending in "/"; "" for any other.
func address(s string) (string, string) {
	u, err := url.Parse(strings.TrimSpace(s))
	if err != nil || u.Scheme != "https" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.Opaque != "" {
		return "", ""
	}
	host := strings.ToLower(u.Hostname())
	if ip := net.ParseIP(host); host == "" || host == "localhost" || ip != nil && (ip.IsLoopback() || ip.IsUnspecified()) {
		return "", ""
	}
	if !strings.HasSuffix(u.Path, "/") {
		u.Path += "/"
		if u.RawPath != "" {
			u.RawPath += "/"
		}
	}
	return u.String(), host
}
