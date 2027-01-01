// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

// massimo server link: the link that adds this server to the Android app and its
// QR code, on the box, for the first device (AP ServerTrust, "The link
// and its code"). It reads what GET /api/v1/app-link takes, from the
// settings, the data directory and the store, beside a running server, so
// it needs no sign-in; like store and tls, it runs as the service user.

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"

	"golang.org/x/term"

	"go.metaworx.ch/massimo/internal/announce"
	"go.metaworx.ch/massimo/internal/applink"
	"go.metaworx.ch/massimo/internal/certs"
	"go.metaworx.ch/massimo/internal/env"
	"go.metaworx.ch/massimo/internal/qrcode"
	"go.metaworx.ch/massimo/internal/serve"
)

// linkInterfaces reads this computer's interfaces; a variable for tests.
var linkInterfaces = applink.Interfaces

// runLink handles massimo server link.
func runLink(args []string) error {
	f, ok := stdout.(*os.File)
	code := ok && term.IsTerminal(int(f.Fd())) && ansiColours(f)
	return linkCommand(args, stdout, code)
}

// linkCommand is massimo server link writing to w, the QR code before the link
// where code is true, which a terminal that takes ANSI colours is asked
// for.
func linkCommand(args []string, w io.Writer, code bool) error {
	fl := newFlagSet(cmdServerLink)
	noCode := fl.Bool("no-qr", false, "print the link alone, without its QR code")
	fl.Usage = func() {
		fmt.Fprint(fl.Output(), `usage: massimo server link [-no-qr]

The link that adds this server to the Android app, and, on a terminal, its
QR code, which the phone's camera reads. The app asks before it adds the
server, and compares no fingerprint: the link names the server's CA. The
addresses are MASSIMO_PUBLIC_URL and, where the server listens on the
network, those of this computer, or those MASSIMO_LAN_ADDRESSES names. A
box behind a proxy sets MASSIMO_PUBLIC_URL, or, where it is not set, takes
the one host name that the proxy's certificate files (MASSIMO_PROXY_CERTS)
name, as the host's root on port 443: a proxy that serves the server under
a path prefix or on another port sets MASSIMO_PUBLIC_URL. Run it as the
service user, as store and tls.

`)
		fl.PrintDefaults()
	}
	if err := parseFlags(fl, args); err != nil {
		return err
	}
	if fl.NArg() > 0 {
		fl.Usage()
		return errors.New("server link: takes no arguments")
	}
	l, err := boxLink()
	if err != nil {
		return err
	}
	link := l.String()
	if link == "" {
		cause := ""
		if _, why := linkPublicURL(); why != "" {
			cause = " (" + proxyHostWhy[why] + ")"
		}
		return fmt.Errorf("server link: the server has no address a phone could reach it at%s: set %s, or listen on the network (-listen, MASSIMO_LISTEN)", cause, env.PublicURL)
	}
	if code && !*noCode {
		qr, err := qrcode.Terminal(link)
		if err != nil {
			return fmt.Errorf("link: %w", err)
		}
		fmt.Fprintf(w, "%s\n", qr)
	}
	fmt.Fprintln(w, link)
	return nil
}

// boxLink is what a link says of the server of the data directory.
func boxLink() (applink.Link, error) {
	var l applink.Link
	st, err := openStoreToRead()
	if errors.Is(err, fs.ErrNotExist) {
		return l, fmt.Errorf("link: no store in %s yet: serve makes it at its first start", dataDir())
	}
	if err != nil {
		return l, fmt.Errorf("link: %w", err)
	}
	defer st.Close()
	l.Node = st.NodeID()
	ca, err := certs.ReadCA(dataDir())
	if err == nil {
		l.CA = certs.KeyFingerprint(ca.RawSubjectPublicKeyInfo)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return l, fmt.Errorf("link: %w", err)
	}
	host, _ := os.Hostname()
	l.Name = announce.InstanceName(host)
	// where the running server listens, else where the settings say
	listen := cmp.Or(os.Getenv("MASSIMO_LISTEN"), "127.0.0.1:8099")
	if f, err := serve.ReadAPIFile(dataDir()); err == nil && f.Node == l.Node && f.Listen != "" {
		listen = f.Listen
	}
	hosts, err := serve.PublicHosts(tlsSettings(), dataDir())
	if err != nil {
		fmt.Fprintf(stderr, "note:          the public certificate cannot be read, so its names are not in the link: %v\n", err)
	}
	lan, err := applink.ParseHosts(os.Getenv(env.LANAddresses))
	if err != nil {
		return l, fmt.Errorf("link: %s: %w", env.LANAddresses, err)
	}
	publicURL, _ := linkPublicURL()
	l.Addresses = applink.Addresses(applink.Reach{PublicURL: publicURL, PublicHosts: hosts,
		Listen: listen, Node: l.Node, Interfaces: linkInterfaces(), LAN: lan})
	return l, nil
}

// proxyHostWhy says why the proxy's certificate files give no address
// (certs.ProxyHost).
var proxyHostWhy = map[string]string{
	certs.ProxyHostSeveral:  "the proxy's certificate names several hosts",
	certs.ProxyHostWildcard: "the proxy's certificate has only a wildcard name",
}

// linkPublicURL is the public address the link carries: MASSIMO_PUBLIC_URL,
// else the one host that the files of MASSIMO_PROXY_CERTS name (D55-A),
// read now; and why they give none, where they say it.
func linkPublicURL() (string, string) {
	paths := certs.ParseProxyCerts(os.Getenv(env.ProxyCerts))
	if len(paths) == 0 {
		return applink.Public(os.Getenv(env.PublicURL), nil)
	}
	return applink.Public(os.Getenv(env.PublicURL), func() (string, string) { return certs.ProxyHost(paths) })
}
