// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The signed answer (AP ServerTrust v1.1, Block 6, D9-A, D13-A;
// docs/api-v1.md, "The signed answer"), POST /api/v1/server-proof, without
// a sign-in. An app that pins the box's CA asks it at an address whose
// certificate that CA did not sign, with a random number of its own, and
// the box's signing key, one for these answers alone (D36-B), signs the
// number, the node id and what the server can vouch for (certs.Proof):
//
//   - over its own TLS, not through a trusted proxy: the SHA-256 of the
//     certificate the connection showed;
//   - through a trusted proxy whose certificate files are given: the
//     SHA-256 of each file's certificate and of the one before it, that
//     one for seven days;
//   - through a trusted proxy without them: the origin the app named, only
//     where it is one of the server's own;
//   - otherwise nothing, and the request is refused.
//
// A request is a proxy's where a trusted proxy sent it with a header a
// proxy sets. Nothing a Host or a forwarding header says is signed, and no
// address by number as an origin: the server's origins are those of the
// host names of MASSIMO_PUBLIC_URL and of its public certificate.

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/idna"

	"go.metaworx.ch/massimo/internal/certs"
)

const (
	// proofNonceLen is the length of the asker's random number.
	proofNonceLen = 32
	// maxProofBody bounds what is read of a request.
	maxProofBody = 1024
	// One address, or IPv6 /64, has proofBurst answers within proofWindow.
	proofBurst  = 30
	proofWindow = time.Minute
	// proxyCertsRead is how often the proxy's certificate files are read
	// beside the requests, so that a change is noted when it is made.
	proxyCertsRead = time.Hour
)

// proofPurposes are the purposes a server signs for, which the signed text
// names; address is the app's question whether the server at an address is
// the node it knows.
var proofPurposes = []string{"address"}

// prover is a certificate source that signs an answer with the box's
// signing key (certs.ByName).
type prover interface {
	Prove(text string) (certs.Proof, error)
}

// serverProof handles POST /api/v1/server-proof.
func (s *Server) serverProof(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set("Cache-Control", "no-store")
	if !s.proofs.allow(callerNet(s.clientIP(r)), time.Now()) {
		return withRetryAfter(refuse(http.StatusTooManyRequests, codeServerProofTooMany), int(proofWindow/time.Second))
	}
	var req struct {
		Purpose string `json:"purpose"`
		Nonce   string `json:"nonce"`
		Origin  string `json:"origin"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxProofBody)).Decode(&req); err != nil {
		return fail(http.StatusBadRequest, "bad body: %v", err)
	}
	if !slices.Contains(proofPurposes, req.Purpose) {
		return fail(http.StatusBadRequest, "purpose must be one of %s", strings.Join(proofPurposes, ", "))
	}
	// The number is a line of the signed text as it came, so it is taken
	// in one spelling alone: the decoder would pass over a newline.
	if b, err := base64.StdEncoding.DecodeString(req.Nonce); err != nil || len(b) != proofNonceLen || base64.StdEncoding.EncodeToString(b) != req.Nonce {
		return fail(http.StatusBadRequest, "nonce must be %d random bytes in base64", proofNonceLen)
	}
	src, ok := s.opts.TLS.(prover)
	if !ok || s.opts.Store == nil {
		return s.refusedProof(r, slog.LevelInfo, codeServerProofUnvouched, refuse(http.StatusForbidden, codeServerProofUnvouched))
	}
	kind, value, err := s.vouch(r, req.Origin)
	if err != nil {
		return err
	}
	proof, err := src.Prove(certs.ProofText(req.Purpose, req.Nonce, s.opts.Store.NodeID(), kind, value))
	if errors.Is(err, certs.ErrNoProofKey) {
		return s.refusedProof(r, slog.LevelInfo, codeServerProofUnvouched, refuse(http.StatusForbidden, codeServerProofUnvouched))
	}
	if err != nil {
		s.log.Error("api: the answer not signed", "error", err)
		return fail(http.StatusInternalServerError, "the answer was not signed")
	}
	writeJSON(w, http.StatusOK, proof)
	return nil
}

// vouch is what the server signs about the address a request came to, and
// the refusal where there is nothing it can vouch for. origin is the
// address the asker used, read only where the answer names it.
func (s *Server) vouch(r *http.Request, origin string) (kind, value string, err error) {
	switch {
	case s.trustedProxy(peerIP(r.RemoteAddr)) && proxyHeaders(r.Header):
		// Where the proxy's certificates are given, they alone bind the
		// answer: with none read the server does not fall back to the
		// name, which would bind less than was asked for.
		if s.proxyCerts != nil {
			prints := s.proxyCerts.Fingerprints()
			if len(prints) == 0 {
				return "", "", s.refusedProof(r, slog.LevelWarn, codeServerProofNoProxyCertificate, refuse(http.StatusServiceUnavailable, codeServerProofNoProxyCertificate))
			}
			return certs.ProofCert, strings.Join(prints, ","), nil
		}
		if slices.Contains(s.ownOrigins(), origin) {
			return certs.ProofOrigin, origin, nil
		}
		return "", "", s.refusedProof(r, slog.LevelWarn, codeServerProofOriginForeign, refuse(http.StatusForbidden, codeServerProofOriginForeign))
	case r.TLS != nil:
		if shown, ok := certs.ShownFrom(r.Context()); ok && shown.Status.Fingerprint != "" {
			return certs.ProofCert, shown.Status.Fingerprint, nil
		}
	}
	return "", "", s.refusedProof(r, slog.LevelInfo, codeServerProofUnvouched, refuse(http.StatusForbidden, codeServerProofUnvouched))
}

// refusedProof gives the refusal err, of code, and says it in the log at
// level once a minute for one address.
func (s *Server) refusedProof(r *http.Request, level slog.Level, code *errCode, err error) error {
	if from := s.clientIP(r); s.proofRefusals.due(callerNet(from), time.Now()) {
		s.log.Log(r.Context(), level, "api: signed answer refused", "remote", from, "code", code.name)
	}
	return err
}

// ownOrigins are the origins the server vouches for by name: that of
// MASSIMO_PUBLIC_URL, and https:// on the default port of each host name
// of its public certificate. An address by number is none of them
// (originOf): whose it is changes without anyone's say.
func (s *Server) ownOrigins() []string {
	var out []string
	if o := originOf(s.opts.PublicURL); o != "" {
		out = append(out, o)
	}
	if src, ok := s.opts.TLS.(interface{ PublicHosts() []string }); ok {
		for _, h := range src.PublicHosts() {
			if o := originOf("https://" + h); o != "" {
				out = append(out, o)
			}
		}
	}
	return out
}

// originOf is the origin of an https:// address of a host name as a
// browser writes it, the host in lower case, in ASCII and without the dot
// a full name may end in, and the port left out where it is 443; "" for
// any other address, an address by number among them.
func originOf(address string) string {
	u, err := url.Parse(strings.TrimSpace(address))
	if err != nil || u.Scheme != "https" {
		return ""
	}
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	if ascii, err := idna.Lookup.ToASCII(host); err == nil {
		host = strings.TrimSuffix(ascii, ".")
	}
	if host == "" || byNumber(host) {
		return ""
	}
	if p := u.Port(); p != "" {
		n, err := strconv.Atoi(p)
		if err != nil || n < 1 || n > 65535 {
			return ""
		}
		if n != 443 {
			host += ":" + strconv.Itoa(n)
		}
	}
	return "https://" + host
}

// byNumber reports whether a browser reads host as an address: an IPv6
// one, or one whose last label is a number, decimal or hex, which it
// takes for IPv4 in every spelling.
func byNumber(host string) bool {
	if strings.Contains(host, ":") {
		return true
	}
	last := host[strings.LastIndexByte(host, '.')+1:]
	if hex, ok := strings.CutPrefix(last, "0x"); ok {
		return strings.Trim(hex, "0123456789abcdef") == ""
	}
	return last != "" && strings.Trim(last, "0123456789") == ""
}

// callerNet is the caller a bound counts: an IPv4 address, and of an IPv6
// one its /64, which one host has to itself and changes within at will.
func callerNet(addr string) string {
	a, err := netip.ParseAddr(addr)
	if err != nil || !a.Is6() || a.Is4In6() {
		return addr
	}
	p, err := a.WithZone("").Prefix(64)
	if err != nil {
		return addr
	}
	return p.String()
}
