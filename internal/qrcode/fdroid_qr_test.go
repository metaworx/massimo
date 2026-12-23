// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package qrcode_test

import (
	"crypto/sha256"
	"encoding/pem"
	"errors"
	"fmt"
	"io/fs"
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
	requireFDroidQR(t, "app/android/signing/fdroid-cert.pem", "packaging/site/fdroid-qr.svg", "https://massimo.metaworx.ch/fdroid/repo")
}

// The same for the rolling repository (Block 24), which has a certificate, a
// picture and an address of its own: packaging/site/fdroid-rolling-qr.svg
// holds the link with the address https://massimo.metaworx.ch/fdroid/rolling/repo
// and the fingerprint of app/android/signing/fdroid-rolling-cert.pem. The
// certificate is made once by the owner and committed in the commit that
// brings the picture, so that until then neither file is there, and the test
// has nothing to hold the picture to: it skips, naming why. From the day the
// certificate is committed the picture is required, and a certificate with
// no picture, or with another one, fails here (packaging/fdroid/test-rolling-site.sh
// holds the pair together from the shell's side).
func TestFDroidRollingQRCodeHoldsTheCertificatesLink(t *testing.T) {
	t.Parallel()
	const cert = "app/android/signing/fdroid-rolling-cert.pem"
	if _, err := os.Stat("../../" + cert); errors.Is(err, fs.ErrNotExist) {
		t.Skip(cert + " is not committed yet, so packaging/site/fdroid-rolling-qr.svg, which is drawn from its fingerprint, is not either: this test holds the pair once the owner has made the key")
	}
	requireFDroidQR(t, cert, "packaging/site/fdroid-rolling-qr.svg", "https://massimo.metaworx.ch/fdroid/rolling/repo")
}

// requireFDroidQR reads the picture at <path> back and requires the
// fdroid.link link of the repository at <address> with the SHA-256 of the DER
// form of the certificate at <cert>, in capitals. Both paths are the
// repository's own, from its root. A certificate or a picture that is missing
// fails.
func requireFDroidQR(t *testing.T, cert, path, address string) {
	t.Helper()
	certPEM, err := os.ReadFile("../../" + cert)
	if err != nil {
		t.Fatal(err)
	}
	block, _ := pem.Decode(certPEM)
	if block == nil || block.Type != "CERTIFICATE" {
		t.Fatalf("%s holds no certificate", cert)
	}
	svg, err := os.ReadFile("../../" + path)
	if err != nil {
		t.Fatalf("%v: the QR code is drawn from the certificate's fingerprint and committed in the same commit as the certificate", err)
	}
	want := "https://fdroid.link/#" + address + "?fingerprint=" +
		strings.ToUpper(fmt.Sprintf("%x", sha256.Sum256(block.Bytes)))
	if got := decodeSVG(t, svg); got != want {
		t.Errorf("%s holds %q, want %q:\n"+
			"draw it again with internal/qrcode from the certificate's fingerprint, in the commit that changes the certificate (packaging/README.md, \"The F-Droid repository\")",
			path, got, want)
	}
}
