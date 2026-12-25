// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package serve

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/bytemare/opaque"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

// A sign-in's check (docs/api-v1.md, "The sign-in by OPAQUE") fits the CA
// a client sees in its own TLS handshake, in every TLS mode that shows the
// box's certificate, and after a new key; the public certificate of files,
// asked for by its name, comes with no box CA to compare (AP AppPages
// v2.2, Block 31, D55-A).
func TestServerCheckFitsHandshake(t *testing.T) {
	t.Parallel()
	noCubeEnv(t)
	certPath, keyPath, _ := testkit.CertPair(t, t.TempDir())
	for name, o := range map[string]TLS{
		"unset":                    {},
		"off":                      {Mode: "off"},
		"self-signed":              {Mode: "self-signed"},
		"files":                    {Mode: "files", Cert: certPath, Key: keyPath},
		"acme, no certificate yet": {Mode: "acme", Names: "massimo.example.net", ACMEDirectory: "http://127.0.0.1:1/directory"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			inst, stop := openChecked(t, dir, o)
			addCheckedUser(t, inst, "anna")
			ca := signInChecked(t, inst, "anna")
			if o.Mode == "files" {
				// by the public certificate's own name: nothing to compare
				resp := getChecked(t, inst, "localhost")
				if got := boxCAOf(resp.TLS.PeerCertificates); got != nil {
					t.Errorf("a box CA in the chain of the public certificate: %s", got.Subject.CommonName)
				}
			}
			if err := stop(); err != nil {
				t.Fatal(err)
			}
			if name != "unset" {
				return
			}
			// A new key with the server stopped removes every password.
			st, err := store.OpenAlone(dir, store.Options{Logger: quietLog()})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := st.NewKey(t.Context()); err != nil {
				t.Fatal(err)
			}
			if err := st.Close(); err != nil {
				t.Fatal(err)
			}
			inst, _ = openChecked(t, dir, o)
			addCheckedUser(t, inst, "carl")
			if next := signInChecked(t, inst, "carl"); next.Equal(ca) {
				t.Error("the new key left the CA as it was")
			}
		})
	}
}

// checkedPassword is the password of the users TestServerCheckFitsHandshake signs in.
const checkedPassword = "correct horse"

// openChecked opens and runs a server with a store in dir and the TLS
// settings o, and what with changes of its configuration.
func openChecked(t *testing.T, dir string, o TLS, with ...func(*Config)) (*Instance, func() error) {
	t.Helper()
	cfg := Config{Listen: "127.0.0.1:0", DataDir: dir, TLS: o, Version: "massimo test", Proxies: []string{"off"},
		RefreshInterval: &never, DiscoverInterval: &never, Logger: quietLog()}
	for _, f := range with {
		f(&cfg)
	}
	inst, err := Open(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	return inst, runInstance(t, inst)
}

func addCheckedUser(t *testing.T, inst *Instance, name string) {
	t.Helper()
	if _, err := inst.Store().AddUserOpaque(t.Context(), store.User{Name: name, Role: store.RoleOwner}, checkedPassword, 0); err != nil {
		t.Fatal(err)
	}
}

// getChecked reads /healthz over TLS as a client that asks for serverName.
func getChecked(t *testing.T, inst *Instance, serverName string) *http.Response {
	t.Helper()
	resp, err := (&port{addr: inst.Addr()}).client(serverName, nil).Get("https://" + inst.Addr() + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	return resp
}

// boxCAOf is the box's CA in a handshake's chain, the one whose key signed
// the certificate shown; nil where there is none.
func boxCAOf(chain []*x509.Certificate) *x509.Certificate {
	for _, c := range chain[1:] {
		if c.IsCA && strings.HasPrefix(c.Subject.CommonName, "Massimo box CA ") && chain[0].CheckSignatureFrom(c) == nil {
			return c
		}
	}
	return nil
}

// signInChecked signs name in over TLS, asking for no name, as a client
// that does not trust the certificate yet: the check computed from the key
// of the CA in the handshake's chain fits, and only then is KE3 sent. It
// returns that CA.
func signInChecked(t *testing.T, inst *Instance, name string) *x509.Certificate {
	t.Helper()
	m, passes, lanes, err := store.ParseKSF(store.OpaqueKSF)
	if err != nil {
		t.Fatal(err)
	}
	c, err := opaque.DefaultConfiguration().Client()
	if err != nil {
		t.Fatal(err)
	}
	ke1, err := c.GenerateKE1([]byte(checkedPassword))
	if err != nil {
		t.Fatal(err)
	}
	b64 := base64.RawURLEncoding
	client := (&port{addr: inst.Addr()}).client("", nil)
	// Built by hand, not through testkit.Request, which has not the client's TLS configuration.
	post := func(path, body string, out any) *http.Response {
		t.Helper()
		resp, err := client.Post("https://"+inst.Addr()+path, "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("%s: %s", path, resp.Status)
		}
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			t.Fatal(err)
		}
		return resp
	}
	var started struct {
		Login, KE2, Check string
		NodeID            string `json:"node_id"`
	}
	resp := post("/api/v1/login/start", `{"user":"`+name+`","ke1":"`+b64.EncodeToString(ke1.Serialize())+`"}`, &started)
	raw, err := b64.DecodeString(started.KE2)
	if err != nil {
		t.Fatal(err)
	}
	ke2, err := c.Deserialize.KE2(raw)
	if err != nil {
		t.Fatal(err)
	}
	ke3, _, _, err := c.GenerateKE3(ke2, nil, nil, store.BrowserKSF(m, passes, lanes))
	if err != nil {
		t.Fatal(err)
	}
	ca := boxCAOf(resp.TLS.PeerCertificates)
	if ca == nil {
		t.Fatalf("no box CA in the chain of %s", resp.TLS.PeerCertificates[0].Subject)
	}
	h := hmac.New(sha256.New, ke3.Serialize())
	h.Write([]byte("massimo server check v1\n" + started.NodeID + "\n" + base64.StdEncoding.EncodeToString(ca.RawSubjectPublicKeyInfo) + "\n"))
	if want := b64.EncodeToString(h.Sum(nil)); started.Check != want {
		t.Fatalf("check %q, want %q for the CA of the handshake", started.Check, want)
	}
	var session struct{ Token string }
	post("/api/v1/login/finish", `{"login":"`+started.Login+`","ke3":"`+b64.EncodeToString(ke3.Serialize())+`"}`, &session)
	if session.Token == "" {
		t.Fatal("no session")
	}
	return ca
}
