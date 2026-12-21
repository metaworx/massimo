# NOTE ServerTrust v1.4: D53-A, no relay, and Block 9 as built

For the next revision to fold in.

## D53-A: the app dials the reverse proxy's LAN address

The owner's answer of 2026-12-16.
Block 13 has no relay on the box:
`MASSIMO_RELAY_NAMES` and `MASSIMO_RELAY_PROXY` and what hangs on them
are not built.
Not taken: B, the relay built as well.

The proxy inside the app dials the reverse proxy's LAN address,
announced to signed-in users from the settings file,
under the public URL's name.
On that route the public certificate check alone counts,
as on the public route, for a learned-key server as for any.
The order of the routes:
the box's LAN address where its pinned-CA check passes,
else the proxy's LAN address,
else the public address.
Without an announced address a learned-key server behaves as before.

## Block 9 as built (#772)

- `GET /ca.crt` serves the CA certificate without a sign-in,
  but not through a reverse proxy:
  the certificate names the box, which D36-B keeps from the public side.
  This is narrower than the block's text.
- The download is offered on Windows, macOS, desktop Linux
  and Safari on iOS 27 or newer, and elsewhere the page says why.
- The page shows both fingerprints
  and says to check the downloaded file's against `massimo tls show`.
- `docs/ca.md` has the platforms' steps.
  No installation was tried in a real browser or phone,
  and iOS may refuse the download over the box's own certificate.
