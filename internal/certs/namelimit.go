// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package certs

// The limit of the box's CA (AP ServerTrust v1.1, D17-A): server
// certificates alone, for the local scope and the names the admin adds
// (MASSIMO_LOCAL_NAMES; MASSIMO_TLS_NAMES where those are the box's).
// This file is the one place that says what the limit permits and how it
// is written into the CA certificate (critical or not), so that what
// browsers and phones are found to honour is changed here alone. The CA
// certificate is made again where it differs from what this file writes
// (boxCA.ensure), and a server certificate lists only what the limit
// permits, because Chrome and Firefox refuse a certificate that lists
// even one entry outside it.

import (
	"crypto/x509"
	"net"
	"slices"
	"strings"

	"golang.org/x/net/publicsuffix"
)

// limitCritical marks the name constraints extension critical (RFC 5280
// asks for it on a CA certificate).
const limitCritical = true

// noNames is the one e-mail domain and URI host the CA permits: a name
// that is no one's (RFC 6761), so that a certificate for an e-mail
// address or a URI fails under it. The extended key usage, server
// authentication alone, refuses every other purpose.
const noNames = "invalid"

// localDNS are the DNS names the limit permits on every box, beside the
// box's short name: a leading dot permits the names below it alone, a
// name permits itself and every name below it. localhost is the loopback
// address's name, which every certificate of the box holds.
var localDNS = []string{".local", "home.arpa", "localhost"}

// localRanges are the addresses the limit permits on every box: the
// private, link-local and loopback ranges.
var localRanges = []string{
	"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "169.254.0.0/16", "127.0.0.0/8",
	"::1/128", "fc00::/7", "fe80::/10",
}

// NameLimit is what a CA may sign certificates for.
type NameLimit struct {
	// DNS are the permitted DNS names, as the constraint writes them; the
	// box's short name, where it has one, first.
	DNS []string
	// Excluded are the names below those of DNS that are public suffixes,
	// as ".box": such a name is permitted itself and nothing below it.
	Excluded []string
	// IPs are the permitted address ranges.
	IPs []*net.IPNet
	// Refused and Left say what LocalLimit did not take, and are not
	// written: added wildcards of a public suffix, and public suffixes
	// left out because a permitted name lies below them.
	Refused, Left []string
}

// LocalLimit is the limit of a box whose short name is short ("" for
// none) and whose admin added the names and addresses of added
// (MASSIMO_LOCAL_NAMES and the box's MASSIMO_TLS_NAMES): an added name the local scope holds already adds
// nothing, an added address outside the ranges is permitted alone, and a
// wildcard permits its domain. A short or added name that is a public
// suffix (box, com, co.uk) is permitted exactly, not the names below it,
// and left out where a permitted name lies below it; a wildcard of one
// is refused. What is no DNS name and no address adds nothing.
func LocalLimit(short string, added []string) NameLimit {
	var l NameLimit
	if s, ok := dnsName(short); ok && !strings.Contains(s, ".") && !strings.HasPrefix(s, "*") && s != "localhost" {
		l.add(s)
	}
	for _, n := range localDNS {
		l.add(n)
	}
	for _, r := range localRanges {
		_, n, err := net.ParseCIDR(r)
		if err != nil {
			panic("certs: " + err.Error()) // a constant of this file
		}
		l.IPs = append(l.IPs, n)
	}
	var names []string
	var addrs []*net.IPNet
	for _, a := range added {
		a = strings.TrimSpace(a)
		if ip := net.ParseIP(a); ip != nil {
			if !l.allowsIP(ip) {
				addrs = append(addrs, hostRange(ip))
			}
			continue
		}
		n, ok := dnsName(a)
		if !ok {
			continue
		}
		domain, wildcard := strings.CutPrefix(n, "*.")
		if wildcard && publicSuffix(domain) {
			l.Refused = append(l.Refused, n)
			continue
		}
		names = append(names, domain)
	}
	// The shorter first, so that a domain covers the names below it.
	slices.SortFunc(names, func(a, b string) int {
		if len(a) != len(b) {
			return len(a) - len(b)
		}
		return strings.Compare(a, b)
	})
	for _, n := range names {
		if !l.allowsDNS(n) {
			l.add(n)
		}
	}
	slices.SortFunc(addrs, func(a, b *net.IPNet) int { return strings.Compare(a.String(), b.String()) })
	for _, n := range addrs {
		if !slices.ContainsFunc(l.IPs, func(h *net.IPNet) bool { return h.String() == n.String() }) {
			l.IPs = append(l.IPs, n)
		}
	}
	l.leaveSuffixes()
	return l
}

// add permits a DNS name, a public suffix without the names below it.
func (l *NameLimit) add(n string) {
	l.DNS = append(l.DNS, n)
	if publicSuffix(n) {
		l.Excluded = append(l.Excluded, "."+n)
	}
}

// leaveSuffixes takes out each public suffix below which a permitted
// name lies: an exclusion wins over a permission, so it would take that
// name, which was asked for, with it.
func (l *NameLimit) leaveSuffixes() {
	for _, x := range slices.Clone(l.Excluded) {
		if !slices.ContainsFunc(l.DNS, func(n string) bool { return strings.HasSuffix(strings.TrimPrefix(n, "."), x) }) {
			continue
		}
		s := strings.TrimPrefix(x, ".")
		l.DNS = slices.DeleteFunc(l.DNS, func(n string) bool { return n == s })
		l.Excluded = slices.DeleteFunc(l.Excluded, func(n string) bool { return n == x })
		l.Left = append(l.Left, s)
	}
}

// publicSuffix reports whether anyone may register a name below n, as a
// top-level domain or co.uk (the public suffix list): n is a suffix of
// the list, or the list's wildcard rule (*.ck, *.kawasaki.jp) makes the
// names right below it suffixes. A name the list does not know is none,
// and neither is one of the local scope (home.arpa is on the list).
func publicSuffix(n string) bool {
	if slices.Contains(localDNS, n) {
		return false
	}
	// A label no rule names, to ask what a wildcard rule says below n.
	const unnamed = "zz"
	for _, asked := range []string{n, unnamed + "." + n} {
		s, icann := publicsuffix.PublicSuffix(asked)
		// Where no rule matches, the list answers the last label: that is
		// no rule of its own, as for "lan".
		if !icann && !strings.Contains(s, ".") {
			continue
		}
		if s == n || s == unnamed+"."+n || strings.HasSuffix(s, "."+n) {
			return true
		}
	}
	return false
}

// routerDomains are the domains home routers give their own networks,
// which no one registers a name in, whether the public suffix list holds
// their ending or not (box does).
var routerDomains = []string{"fritz.box", "attlocal.net", "easy.box", "o2.box", "kabel.box"}

// publicName reports whether n is a name someone on the Internet holds or
// could hold, so that a public CA can certify it: its ending is on the
// public suffix list, as publicSuffix reads it, and it is neither of the
// local scope nor of a router's domain. A single label, an address and a
// public suffix itself (co.uk), which no one gets a certificate for, never
// are.
func publicName(n string) bool {
	n, ok := dnsName(n)
	n = strings.TrimPrefix(n, "*.")
	if !ok || net.ParseIP(n) != nil || !strings.Contains(n, ".") || publicSuffix(n) {
		return false
	}
	for _, d := range slices.Concat(localDNS, routerDomains) {
		d = strings.TrimPrefix(d, ".")
		if n == d || strings.HasSuffix(n, "."+d) {
			return false
		}
	}
	// Where no rule matches, the list answers the last label.
	s, icann := publicsuffix.PublicSuffix(n)
	return icann || strings.Contains(s, ".")
}

// ShortName is the box's short name as the limit permits it: the first
// label of its host name, "" where that is localhost or no DNS label.
func ShortName(hostname string) string {
	label, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(hostname)), ".")
	if s, ok := dnsName(label); ok && !strings.HasPrefix(s, "*") && s != "localhost" {
		return s
	}
	return ""
}

// dnsName is a name in the form the limit compares and a certificate
// lists: lower case, without a trailing dot; false where it is no DNS
// name. A first label "*" is a wildcard.
func dnsName(s string) (string, bool) {
	s = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(s)), ".")
	if s == "" || len(s) > 253 {
		return "", false
	}
	for i, label := range strings.Split(s, ".") {
		if i == 0 && label == "*" {
			continue
		}
		if label == "" || len(label) > 63 || strings.Trim(label, "abcdefghijklmnopqrstuvwxyz0123456789-_") != "" {
			return "", false
		}
	}
	return s, s != "*"
}

// hostRange is the range of one address.
func hostRange(ip net.IP) *net.IPNet {
	if v4 := ip.To4(); v4 != nil {
		return &net.IPNet{IP: v4, Mask: net.CIDRMask(32, 32)}
	}
	return &net.IPNet{IP: ip, Mask: net.CIDRMask(128, 128)}
}

// Allows reports whether a certificate under the limit may list name, a
// DNS name or an address.
func (l NameLimit) Allows(name string) bool {
	if ip := net.ParseIP(name); ip != nil {
		return l.allowsIP(ip)
	}
	n, ok := dnsName(name)
	return ok && l.allowsDNS(n)
}

func (l NameLimit) allowsDNS(n string) bool {
	below := func(c string) bool { return strings.HasPrefix(c, ".") && strings.HasSuffix(n, c) }
	if slices.ContainsFunc(l.Excluded, below) {
		return false
	}
	return slices.ContainsFunc(l.DNS, func(c string) bool {
		if strings.HasPrefix(c, ".") {
			return below(c)
		}
		return n == c || strings.HasSuffix(n, "."+c)
	})
}

func (l NameLimit) allowsIP(ip net.IP) bool {
	if v4 := ip.To4(); v4 != nil {
		ip = v4
	}
	return slices.ContainsFunc(l.IPs, func(n *net.IPNet) bool { return len(n.IP) == len(ip) && n.Contains(ip) })
}

// Strings are the limit's DNS names and address ranges, as text.
func (l NameLimit) Strings() (dns, ips []string) {
	for _, n := range l.IPs {
		ips = append(ips, n.String())
	}
	return slices.Clone(l.DNS), ips
}

// write puts the limit into a CA certificate's template.
func (l NameLimit) write(t *x509.Certificate) {
	t.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}
	t.PermittedDNSDomainsCritical = limitCritical
	t.PermittedDNSDomains = slices.Clone(l.DNS)
	t.ExcludedDNSDomains = slices.Clone(l.Excluded)
	t.PermittedIPRanges = slices.Clone(l.IPs)
	t.PermittedEmailAddresses = []string{noNames}
	t.PermittedURIDomains = []string{noNames}
}

// closed reports whether c is closed to every purpose and kind of name
// but the ones write leaves open.
func closed(c *x509.Certificate) bool {
	return slices.Equal(c.ExtKeyUsage, []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}) && len(c.UnknownExtKeyUsage) == 0 &&
		slices.Equal(c.PermittedEmailAddresses, []string{noNames}) && slices.Equal(c.PermittedURIDomains, []string{noNames})
}

// LimitOf is the limit a CA certificate carries.
func LimitOf(c *x509.Certificate) NameLimit {
	return NameLimit{DNS: slices.Clone(c.PermittedDNSDomains), Excluded: slices.Clone(c.ExcludedDNSDomains), IPs: slices.Clone(c.PermittedIPRanges)}
}

// covers reports whether everything o permits l permits too.
func (l NameLimit) covers(o NameLimit) bool {
	for _, d := range o.DNS {
		if !slices.Contains(l.DNS, d) && !(!strings.HasPrefix(d, ".") && l.allowsDNS(d)) {
			return false
		}
	}
	for _, n := range o.IPs {
		ones, _ := n.Mask.Size()
		if !slices.ContainsFunc(l.IPs, func(h *net.IPNet) bool {
			hones, _ := h.Mask.Size()
			return len(h.IP) == len(n.IP) && hones <= ones && h.Contains(n.IP)
		}) {
			return false
		}
	}
	return true
}

// beyond are the DNS names and address ranges l permits and o does not.
func (l NameLimit) beyond(o NameLimit) (dns, ips []string) {
	for _, d := range l.DNS {
		if !o.covers(NameLimit{DNS: []string{d}}) {
			dns = append(dns, d)
		}
	}
	for _, n := range l.IPs {
		if !o.covers(NameLimit{IPs: []*net.IPNet{n}}) {
			ips = append(ips, n.String())
		}
	}
	return dns, ips
}

// union is l with what o permits and l does not, a public suffix below
// which the result permits a name left out again.
func (l NameLimit) union(o NameLimit) NameLimit {
	out := NameLimit{DNS: slices.Clone(l.DNS), Excluded: slices.Clone(l.Excluded), IPs: slices.Clone(l.IPs)}
	for _, d := range o.DNS {
		if !out.covers(NameLimit{DNS: []string{d}}) {
			out.add(d)
		}
	}
	for _, n := range o.IPs {
		if !out.covers(NameLimit{IPs: []*net.IPNet{n}}) {
			out.IPs = append(out.IPs, n)
		}
	}
	out.leaveSuffixes()
	return out
}

// CAShortName is the box's short name a CA certificate of this box
// permits, "" where it names none.
func CAShortName(c *x509.Certificate) string { return shortOf(c) }

// shortOf is the short name a CA certificate of the box's permits: its
// first DNS entry, where that is none of the local scope (LocalLimit
// writes the short name first, the local scope after it).
func shortOf(c *x509.Certificate) string {
	if len(c.PermittedDNSDomains) == 0 || slices.Contains(localDNS, c.PermittedDNSDomains[0]) {
		return ""
	}
	return c.PermittedDNSDomains[0]
}
