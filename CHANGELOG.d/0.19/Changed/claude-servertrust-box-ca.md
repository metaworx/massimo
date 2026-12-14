- With `-tls self-signed` the box's own CA signs the certificate, so in
  `/healthz` `self_signed` is `false` and `ca_fingerprint` is set.
  Browsers, and until a later release the app, ask about it once more.
