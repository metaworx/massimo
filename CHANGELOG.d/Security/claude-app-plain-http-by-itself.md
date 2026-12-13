- The Android app sends no session check or revoke code by itself over
  `http://` (the `/healthz` probe carries no secret), and never the kept
  key: the fingerprint login needs an `https://` address.
