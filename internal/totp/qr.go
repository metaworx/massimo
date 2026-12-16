// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package totp

import "go.metaworx.ch/massimo/internal/qrcode"

// QR returns the QR code of uri as an image's address: a data URL of an
// SVG (qrcode.DataURL).
func QR(uri string) (string, error) { return qrcode.DataURL(uri) }
