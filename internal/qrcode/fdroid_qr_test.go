// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package qrcode_test

import (
	"crypto/sha256"
	"encoding/pem"
	"fmt"
	"os"
	"strings"
	"testing"
)

// The QR code on the F-Droid page (AP MobileApp v2.0, Block 23) is a picture
// drawn once and committed, packaging/site/fdroid-qr.svg, and nothing else
// ties it to the repository's key. It reads back as the link the page shows,
// with the SHA-256 of the DER form of the committed certificate,
// app/android/signing/fdroid-cert.pem, in capitals, as packaging/site/build.sh
// puts it into the page: a certificate changed without a new picture, or a
// picture of another link, fails here.
func TestFDroidQRCodeHoldsTheCertificatesLink(t *testing.T) {
	t.Parallel()
	certPEM, err := os.ReadFile("../../app/android/signing/fdroid-cert.pem")
	if err != nil {
		t.Fatal(err)
	}
	block, _ := pem.Decode(certPEM)
	if block == nil || block.Type != "CERTIFICATE" {
		t.Fatal("app/android/signing/fdroid-cert.pem holds no certificate")
	}
	svg, err := os.ReadFile("../../packaging/site/fdroid-qr.svg")
	if err != nil {
		t.Fatal(err)
	}
	want := "https://fdroid.link/#https://massimo.metaworx.ch/fdroid/repo?fingerprint=" +
		strings.ToUpper(fmt.Sprintf("%x", sha256.Sum256(block.Bytes)))
	if got := decodeSVG(t, svg); got != want {
		t.Errorf("packaging/site/fdroid-qr.svg holds %q, want %q:\n"+
			"draw it again with internal/qrcode from the certificate's fingerprint, in the commit that changes the certificate (packaging/README.md, \"The F-Droid repository\")",
			got, want)
	}
}
