# The QR encoder of rsc.io/qr

This is part of `rsc.io/qr` at release v0.2.0 (BSD-3-Clause, see `LICENSE`),
taken from the Go module proxy, for the QR code that sets up an authenticator
app (AP SecondFactor, D21-A) and that of the link that adds a server to
the Android app (AP ServerTrust, D19-A): the server draws both
(`internal/qrcode`), so the page and the app need no library.
`go.mod` replaces the module with this directory.

Taken, unchanged: `coding/qr.go`, `gf256/gf256.go`, `go.mod` and `LICENSE`.
Both packages are pure Go.

Left out: the root package, which draws images and PNG files;
`libqrencode`, a cgo binding, which Massimo's builds without cgo cannot use;
`coding/gen.go`, which generated a table of `coding/qr.go`;
and the tests, those of `coding` comparing with `libqrencode`.
The tests of `internal/totp` and `internal/applink` check what Massimo
draws with it.

`internal/qrcode` picks the smallest version that holds a text, as the root
package does, and the mask 0, as it does too.

System info's credits (`make credits`, `tools/credits/README.md`) take the
entry from this table:

| Directory | Package | Version | Licence |
|-----------|---------|---------|---------|
| `.` | `rsc.io/qr` | v0.2.0 | BSD-3-Clause, `LICENSE` |
