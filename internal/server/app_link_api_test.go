// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"net"
	"net/http"
	"slices"
	"strings"
	"testing"

	"go.metaworx.ch/massimo/internal/applink"
	"go.metaworx.ch/massimo/internal/certs"
	"go.metaworx.ch/massimo/internal/qrcode"
	"go.metaworx.ch/massimo/internal/store"
)

// boxAndPublic is a source with a public certificate beside the box's: the
// link names the box's CA, and the public certificate's names.
type boxAndPublic struct{ fakeSource }

func (b boxAndPublic) Box() certs.Source {
	return fakeSource{certs.Status{Source: "self-signed", CAFingerprint: "SHA256:47DEQpj8HBSa+/TImW+5JCeuQeRkm5NMpJWZG3hSuFU"}}
}

func (boxAndPublic) PublicHosts() []string { return []string{"nas.example.invalid"} }

// GET /api/v1/app-link answers the link of the server's node, its CA and
// its own addresses, with its QR code; none without an address. The
// request's Host is in neither.
func TestAppLink(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored(), withCubes(), withOptions(Options{Token: "secret",
		TLS: boxAndPublic{fakeSource{certs.Status{Source: "files"}}}, PublicURL: "https://heating.example.invalid"}))
	var v appLinkView
	// before the listener is known: the public URL alone
	if code := getJSON(t, r.ts, "secret", "/api/v1/app-link", &v); code != 200 || len(v.Addresses) != 1 || v.Addresses[0] != "https://heating.example.invalid/" {
		t.Fatalf("%d %+v", code, v)
	}
	r.s.SetAPIAddr(&net.TCPAddr{IP: net.ParseIP("192.0.2.7"), Port: 62910})
	if code := getJSON(t, r.ts, "secret", "/api/v1/app-link", &v); code != 200 {
		t.Fatalf("%d", code)
	}
	want := "https://app.massimo.metaworx.ch/add#v=1&n=" + r.st.NodeID() + "&ca=47DEQpj8HBSa-_TImW-5JCeuQeRkm5NMpJWZG3hSuFU" +
		"&a=https://heating.example.invalid/&a=https://nas.example.invalid:62910/&a=https://192.0.2.7:62910/&name="
	if !strings.HasPrefix(v.Link, want) || len(v.Addresses) != 3 {
		t.Errorf("the link %q, want %q…", v.Link, want)
	}
	if qr, err := qrcode.PNGURL(v.Link); err != nil || v.QR != qr {
		t.Errorf("the picture is not the link's: %v", err)
	}
	if strings.Contains(v.Link, "127.0.0.1") {
		t.Errorf("the request's address is in the link: %q", v.Link)
	}
	if code := getJSON(t, r.ts, "", "/api/v1/app-link", &v); code != 401 {
		t.Errorf("without a sign-in: %d", code)
	}
}

// The address a proxied request names is no part of the link: any signed-in
// user, a viewer too, can set it through a proxy that passes its headers on.
func TestAppLinkNotOfAProxiedRequest(t *testing.T) {
	t.Parallel()
	trusted, err := ParseTrustedProxies("127.0.0.1,::1")
	if err != nil {
		t.Fatal(err)
	}
	r := startServer(t, stored(), withCubes(), withOptions(Options{TrustedProxies: trusted}))
	r.s.SetAPIAddr(&net.TCPAddr{IP: net.ParseIP("192.0.2.7"), Port: 62910})
	viewer := userToken(t, r.st, "guest", store.RoleViewer)
	var before, after appLinkView
	if code := getJSON(t, r.ts, viewer, "/api/v1/app-link", &before); code != 200 || len(before.Addresses) != 1 {
		t.Fatalf("%d %+v", code, before)
	}
	req, err := http.NewRequest(http.MethodGet, r.ts.URL+"/api/v1/app-link", nil)
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range map[string]string{"Authorization": "Bearer " + viewer, "X-Forwarded-Proto": "https",
		"X-Forwarded-Host": "foreign.example.invalid", "X-Forwarded-Port": "443"} {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if err := json.NewDecoder(resp.Body).Decode(&after); err != nil {
		t.Fatal(err)
	}
	// the request was taken for the proxied address, and the link holds none of it
	if got := r.s.ProxiedURL(); got != "https://foreign.example.invalid" {
		t.Fatalf("the proxied address %q", got)
	}
	if after.Link != before.Link || strings.Contains(after.Link, "foreign") {
		t.Errorf("the link %q, was %q", after.Link, before.Link)
	}
	if code := getJSON(t, r.ts, viewer, "/api/v1/app-link", &after); code != 200 || after.Link != before.Link {
		t.Errorf("the link afterwards %q, was %q", after.Link, before.Link)
	}
}

func TestAppLinkNone(t *testing.T) {
	t.Parallel()
	for name, opts := range map[string][]startOpt{
		"no store":   {withCubes(), withOptions(Options{Token: "secret", PublicURL: "https://heating.example.invalid"})},
		"no address": {stored(), withCubes(), withOptions(Options{Token: "secret"})},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, opts...)
			var v appLinkView
			if code := getJSON(t, r.ts, "secret", "/api/v1/app-link", &v); code != 200 || v.Link != "" || v.QR != "" || v.Addresses == nil || len(v.Addresses) != 0 {
				t.Errorf("%d %+v", code, v)
			}
		})
	}
}

// GET /api/v1/app-link names the box's addresses in the home network, those
// MASSIMO_LAN_ADDRESSES gives in place of the server's own, and the
// reverse proxy's apart, which the link does not hold.
func TestAppLinkHome(t *testing.T) {
	t.Parallel()
	lan, err := applink.ParseHosts("192.0.2.9")
	if err != nil {
		t.Fatal(err)
	}
	proxy, err := applink.ParseHosts("proxy.example.invalid,192.0.2.3:8443")
	if err != nil {
		t.Fatal(err)
	}
	r := startServer(t, stored(), withCubes(), withOptions(Options{Token: "secret", PublicURL: "https://heating.example.invalid",
		LAN: lan, ProxyLAN: proxy}))
	r.s.SetAPIAddr(&net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 8099})
	var v appLinkView
	if code := getJSON(t, r.ts, "secret", "/api/v1/app-link", &v); code != 200 {
		t.Fatalf("%d", code)
	}
	if want := []string{"https://192.0.2.9:8099/"}; !slices.Equal(v.LAN, want) {
		t.Errorf("lan %q, want %q", v.LAN, want)
	}
	if want := []string{"https://proxy.example.invalid/", "https://192.0.2.3:8443/"}; !slices.Equal(v.ProxyLAN, want) {
		t.Errorf("proxy_lan %q, want %q", v.ProxyLAN, want)
	}
	if want := []string{"https://heating.example.invalid/", "https://192.0.2.9:8099/"}; !slices.Equal(v.Addresses, want) {
		t.Errorf("addresses %q, want %q", v.Addresses, want)
	}
}
