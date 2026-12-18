// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// GET /api/v1/app-link: the link that adds this server to the Android app
// and its QR code (AP ServerTrust, "The link and its code"), which the
// web page's system information and the app's Server info show.

import (
	"net/http"

	"go.metaworx.ch/massimo/internal/announce"
	"go.metaworx.ch/massimo/internal/applink"
	"go.metaworx.ch/massimo/internal/certs"
	"go.metaworx.ch/massimo/internal/qrcode"
)

// appLinkView is the answer of GET /api/v1/app-link. Link and QR are ""
// where the server has no address a phone could reach it at, or no node.
// LAN are the addresses the box itself is reached at in the home network
// (applink.Home), ProxyLAN the reverse proxy's there.
type appLinkView struct {
	Link      string   `json:"link"`
	QR        string   `json:"qr"`
	Addresses []string `json:"addresses"`
	LAN       []string `json:"lan"`
	ProxyLAN  []string `json:"proxy_lan"`
	// Why says, where Link is "" because the proxy's certificates give no
	// address, why: certs.ProxyHostSeveral or certs.ProxyHostWildcard.
	Why string `json:"why,omitempty"`
}

// getAppLink handles GET /api/v1/app-link. The addresses are the server's
// own: nothing of the request, its Host among it, is in the link.
func (s *Server) getAppLink(w http.ResponseWriter, _ *http.Request) error {
	r, l := s.appLink()
	v := appLinkView{Link: l.String(), Addresses: []string{}, LAN: []string{}, ProxyLAN: []string{}}
	if l.Node != "" {
		v.LAN = append(v.LAN, applink.Home(r)...)
		for _, h := range s.opts.ProxyLAN {
			v.ProxyLAN = append(v.ProxyLAN, h.URL("443"))
		}
	}
	if v.Link != "" {
		qr, err := qrcode.PNGURL(v.Link)
		if err != nil {
			return err
		}
		v.QR, v.Addresses = qr, l.Addresses
	} else if l.Node != "" {
		_, v.Why = s.linkPublicURL()
	}
	writeJSON(w, http.StatusOK, v)
	return nil
}

// appLink is what the link says of this server now, and what its addresses
// are taken from.
func (s *Server) appLink() (applink.Reach, applink.Link) {
	var l applink.Link
	var r applink.Reach
	if s.opts.Store == nil {
		return r, l // no node: no server to add by a link
	}
	l.Node = s.opts.Store.NodeID()
	// the CA is the box's, also beside a public certificate
	if src := s.opts.TLS; src != nil {
		if b, ok := src.(interface{ Box() certs.Source }); ok {
			src = b.Box()
		}
		l.CA = src.Status().CAFingerprint
	}
	host, _ := hostName()
	l.Name = announce.InstanceName(host)
	publicURL, _ := s.linkPublicURL()
	r = applink.Reach{PublicURL: publicURL, Node: l.Node, LAN: s.opts.LAN}
	if src, ok := s.opts.TLS.(interface{ PublicHosts() []string }); ok {
		r.PublicHosts = src.PublicHosts()
	}
	s.mu.RLock()
	if s.apiAddr != nil {
		r.Listen = s.apiAddr.String()
	}
	s.mu.RUnlock()
	if ifs, err := hostInterfaces(); err == nil {
		for _, i := range ifs {
			r.Interfaces = append(r.Interfaces, applink.Interface{Name: i.Name, Up: i.Up, Loopback: i.Loopback, IPs: i.IPs})
		}
	}
	l.Addresses = applink.Addresses(r)
	return r, l
}

// linkPublicURL is the public address the link carries: MASSIMO_PUBLIC_URL,
// else, where the proxy's certificate files name exactly one host, that
// host over https (D55-A), as the host's root on port 443, read now so
// that a renewed certificate is followed; and why the certificates give
// none, where they say it. Only the link takes it: the signed answer and
// the announcement do not, and no address a proxied request names is.
func (s *Server) linkPublicURL() (string, string) {
	if s.proxyCerts == nil {
		return applink.Public(s.opts.PublicURL, nil)
	}
	return applink.Public(s.opts.PublicURL, s.proxyCerts.Host)
}
