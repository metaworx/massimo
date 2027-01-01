// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// Package applink makes the link that adds a server to the Android app
// (AP ServerTrust, "The link and its code"): the app's page with the
// server's node id, the fingerprint of its CA's key, its addresses and
// its name in the fragment, which a browser does not send to the page's
// host. The server's API and `massimo server link` make it; the app reads it
// (Link.kt).
package applink

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"go.metaworx.ch/massimo/internal/announce"
	"go.metaworx.ch/massimo/internal/netif"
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
	// LAN are the box's addresses in the home network as
	// MASSIMO_LAN_ADDRESSES names them (ParseHosts). Where it names any,
	// they stand in the place of those the server finds itself (Home),
	// also where it listens on the loopback alone: a container knows none
	// that another computer reaches.
	LAN []Host
}

// Host is an address of the home network as a setting names it: a host
// name or an IP address, and its port, "" for none named.
type Host struct {
	Name, Port string
}

// URL is h's https:// URL, ending in "/", at defaultPort where h names no
// port; the port 443, the scheme's own, is left out.
func (h Host) URL(defaultPort string) string {
	port := h.Port
	if port == "" {
		port = defaultPort
	}
	if port == "" || port == "443" {
		if strings.Contains(h.Name, ":") {
			return "https://[" + h.Name + "]/"
		}
		return "https://" + h.Name + "/"
	}
	return "https://" + net.JoinHostPort(h.Name, port) + "/"
}

// hostName matches a host name a setting may hold, one a URL of the Android
// app can name: letters, digits and inner hyphens in each label, and the
// last of several labels beginning with a letter. The app drops an address
// with any other host, so a setting with one is refused at the start.
var hostName = regexp.MustCompile(`^(?:(?:` + hostLabel + `\.)+[A-Za-z](?:[A-Za-z0-9-]{0,61}[A-Za-z0-9])?|` + hostLabel + `)\.?$`)

// hostLabel is one label of hostName.
const hostLabel = `[A-Za-z0-9](?:[A-Za-z0-9-]{0,61}[A-Za-z0-9])?`

// HostError is an entry of a setting of ParseHosts that is no usable host
// name or IP address: malformed, or one no address of the home network can
// be (the loopback, the unspecified address, an IPv6 link-local one,
// localhost). A public name or address is usable and taken as it is.
type HostError struct{ Entry string }

func (e *HostError) Error() string {
	return fmt.Sprintf("%q is no usable host name or IP address: want a host name or an IP address, with a port or none, or an https:// URL of one without a path", e.Entry)
}

// ParseHosts parses a setting that names addresses of the home network
// (MASSIMO_LAN_ADDRESSES, MASSIMO_PROXY_LAN_ADDRESS), comma-separated:
// each a host name or an IP address with a port or none (an IPv6 address
// with a port in brackets), or an https:// URL of one without a path. An
// address of the loopback or the unspecified one, which no other computer
// reaches, is refused, as is one that is no address of those forms.
func ParseHosts(s string) ([]Host, error) {
	var out []Host
	for _, e := range strings.Split(s, ",") {
		if e = strings.TrimSpace(e); e == "" {
			continue
		}
		h, ok := parseHost(e)
		if !ok {
			return nil, &HostError{Entry: e}
		}
		if !slices.Contains(out, h) {
			out = append(out, h)
		}
	}
	return out, nil
}

// parseHost is ParseHosts of one entry.
func parseHost(e string) (Host, bool) {
	if strings.Contains(e, "://") {
		u, err := url.Parse(e)
		if err != nil || u.Scheme != "https" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.Opaque != "" || u.Path != "" && u.Path != "/" {
			return Host{}, false
		}
		e = u.Host
	}
	name, port := e, ""
	switch {
	case net.ParseIP(e) != nil: // an IPv6 address without brackets
	case strings.HasPrefix(e, "[") && strings.HasSuffix(e, "]"):
		name = e[1 : len(e)-1]
		if !strings.Contains(name, ":") {
			return Host{}, false
		}
	case strings.Contains(e, ":"):
		var err error
		if name, port, err = net.SplitHostPort(e); err != nil {
			return Host{}, false
		}
		n, err := strconv.Atoi(port)
		if err != nil || n < 1 || n > 65535 {
			return Host{}, false
		}
		port = strconv.Itoa(n)
	}
	if ip := net.ParseIP(name); ip != nil {
		if ip.IsLoopback() || ip.IsUnspecified() || ip.To4() == nil && ip.IsLinkLocalUnicast() {
			return Host{}, false
		}
		return Host{Name: ip.String(), Port: port}, true
	}
	name = strings.ToLower(name)
	// a text of digits and dots is a mistyped IP address, not a name
	if !hostName.MatchString(name) || strings.Trim(name, "0123456789.") == "" || name == "localhost" || strings.HasSuffix(name, ".localhost") {
		return Host{}, false
	}
	return Host{Name: name, Port: port}, true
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
	ifs, err := netif.Interfaces()
	if err != nil {
		return nil
	}
	out := make([]Interface, 0, len(ifs))
	for _, ifc := range ifs {
		i := Interface{Name: ifc.Name, Up: ifc.Flags&net.FlagUp != 0, Loopback: ifc.Flags&net.FlagLoopback != 0}
		addrs, _ := netif.Addrs(ifc)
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
// alone, the names of its public certificate at the port it listens on;
// then its addresses in the home network (Home). Six at most.
func Addresses(r Reach) []string {
	var out []string
	add := func(u string) {
		if u == "" || slices.Contains(out, u) || len(out) == maxAddresses {
			return
		}
		out = append(out, u)
	}
	hosts := map[string]bool{}
	if a, host := address(r.PublicURL); a != "" {
		add(a)
		hosts[host] = true
	}
	if port, network := listening(r.Listen); network {
		for _, h := range r.PublicHosts {
			if h = strings.ToLower(h); !hosts[h] {
				add(Host{Name: h}.URL(port))
			}
		}
	}
	lan, announced := homeOf(r)
	for _, a := range lan {
		add(a)
	}
	if announced != "" && !slices.Contains(out, announced) {
		// one place is kept for the announced name, which outlives a
		// change of address
		if len(out) == maxAddresses {
			out = out[:maxAddresses-1]
		}
		add(announced)
	}
	return out
}

// Home are the https:// URLs the box itself is reached at in the home
// network, each once, six at most: those MASSIMO_LAN_ADDRESSES names
// (Reach.LAN), at the port the server listens on where one names none;
// else, unless the server listens on a loopback address alone, the
// addresses it listens on, IPv4 before IPv6, which is left out where
// there is an IPv4 one; and, where it listens on every address, the name
// it announces itself by. The public URL is none of them.
func Home(r Reach) []string {
	lan, announced := homeOf(r)
	if announced != "" {
		lan = append(lan, announced)
	}
	public, _ := address(r.PublicURL)
	var out []string
	for _, a := range lan {
		if a != public && !slices.Contains(out, a) && len(out) < maxAddresses {
			out = append(out, a)
		}
	}
	// the announced name keeps its place, as in a link
	if announced != "" && !slices.Contains(out, announced) && announced != public {
		out[len(out)-1] = announced
	}
	return out
}

// AtHome reports whether host, a request's Host, is the host and port of
// one of the addresses of Home(r): the name in any case, with or without
// the dot at its end, port 443 where it names none.
func AtHome(r Reach, host string) bool {
	want := hostPort(host)
	return want != "" && slices.ContainsFunc(Home(r), func(a string) bool {
		u, err := url.Parse(a)
		return err == nil && hostPort(u.Host) == want
	})
}

// hostPort is a Host as AtHome compares it, "" for none.
func hostPort(host string) string {
	name, port, err := net.SplitHostPort(host)
	if err != nil {
		name, port = host, "443"
		if strings.HasPrefix(name, "[") && strings.HasSuffix(name, "]") {
			name = name[1 : len(name)-1]
		}
	}
	name = strings.ToLower(strings.TrimSuffix(name, "."))
	if ip := net.ParseIP(name); ip != nil {
		name = ip.String()
	}
	if name == "" {
		return ""
	}
	return net.JoinHostPort(name, port)
}

// homeOf are the addresses of Home, the announced name apart, "" for
// none.
func homeOf(r Reach) (lan []string, announced string) {
	port, network := listening(r.Listen)
	host, _, _ := net.SplitHostPort(r.Listen)
	ip := net.ParseIP(host)
	every := network && (host == "" || ip != nil && ip.IsUnspecified())
	if every && r.Node != "" {
		announced = Host{Name: announce.HostName(r.Node)}.URL(port)
	}
	switch {
	case len(r.LAN) > 0:
		for _, h := range r.LAN {
			lan = append(lan, h.URL(port))
		}
	case !network:
	case every:
		v4, v6 := hostIPs(r.Interfaces)
		if len(v4) == 0 && (ip == nil || ip.To4() == nil) {
			v4 = v6
		}
		for _, a := range v4 {
			lan = append(lan, Host{Name: a.String()}.URL(port))
		}
	case ip != nil:
		if !ip.IsLinkLocalUnicast() {
			lan = append(lan, Host{Name: ip.String()}.URL(port))
		}
	default:
		lan = append(lan, Host{Name: strings.ToLower(host)}.URL(port))
	}
	return lan, announced
}

// listening is the port of the listen address, "" where it names none, and
// whether another computer reaches what listens there.
func listening(listen string) (string, bool) {
	host, port, err := net.SplitHostPort(listen)
	if err != nil {
		return "", false
	}
	if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
		return "", false
	}
	ip := net.ParseIP(host)
	if strings.EqualFold(host, "localhost") || ip != nil && ip.IsLoopback() {
		return port, false
	}
	return port, true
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
