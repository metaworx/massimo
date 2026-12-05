// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The code of the server's own why it has not read the certificate of the
// proxy in front of it (proxied.go; AP ErrorCauses, Block 5), kept in
// GET /api/v1/system's proxy.certificate as its error_code. An error of
// the connection to the proxy is known by its cause instead
// (errcodes_causes.go).
var codeProxyNoCertificate = errorCode("proxy_no_certificate", "the proxy presented no certificate")
