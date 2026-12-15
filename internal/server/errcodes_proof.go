// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The refusals of the signed answer (proof.go; AP ServerTrust v1.1,
// Block 6; docs/api-v1.md, "The signed answer").
var (
	codeServerProofTooMany            = errorCode("server_proof_too_many", "too many requests for a signed answer from this address")
	codeServerProofUnvouched          = errorCode("server_proof_unvouched", "the server signs no answer for the way this request came: it signs over its own TLS, and through a trusted proxy that names its client")
	codeServerProofOriginForeign      = errorCode("server_proof_origin_foreign", "the address named is none of the server's own names: name its host in MASSIMO_PUBLIC_URL, or give the proxy's certificate in MASSIMO_PROXY_CERTS, as an address by number needs")
	codeServerProofNoProxyCertificate = errorCode("server_proof_no_proxy_certificate", "there is no certificate to name: no file of MASSIMO_PROXY_CERTS gives a server certificate, and none did within seven days")
)
