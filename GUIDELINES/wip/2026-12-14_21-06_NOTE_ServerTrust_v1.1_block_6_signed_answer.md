# NOTE ServerTrust v1.1: block 6 the signed answer

Where block 6, "The signed answer",
differs from the plan's text, what was chosen where the plan is silent,
and what it leaves open.

## Deviations

- **The certificate before a change is kept for seven days only**,
  where the plan has the server remember it without a bound:
  one replaced because its key got out,
  or whose file was taken away, was otherwise named until a restart.
  The seven days count from when the change is read,
  which the server does at each request, at the check of the proxy
  and once an hour.

## Chosen where the plan is silent

- **The request** is `POST /api/v1/server-proof`,
  `{"purpose", "nonce", "origin"}`,
  and the answer `{"text", "signature", "certificate"}`,
  the certificate the leaf alone, which the app's pinned CA key verifies.

- **One purpose, `address`.**
  Another one is added with the use that needs it.

- **The random number is 32 bytes in one spelling of base64**,
  refused in any other:
  it is a line of the signed text, and Go's decoder passes over a newline.

- **Several certificates are one value**, joined by commas,
  each as `SHA256:AB:CD:…`; the app looks for its own among them.

- **An origin is matched exactly**, as a browser writes it,
  `https://` alone, and of a host name alone:
  an address by number is never signed, as the Analysis' section 4.2 has it,
  neither from `MASSIMO_PUBLIC_URL` nor from the public certificate,
  in any spelling a browser takes for one.
  A dot at the end of the public URL's name is left out.
  A name of the public certificate counts on port 443 alone,
  and a wildcard names none:
  any name under it would let another holder of such a name relay.
  The address a proxy was last seen at, which the announcement uses,
  is not among the origins, since a request told it.

- **What is a proxy's** is a request from a trusted proxy
  with any header the server takes as a proxy's (`proxyHeaders`).
  From such an address over TLS without one it is answered as own TLS,
  and in plain HTTP without one it is refused.

- **Certificate files that are given and do not read refuse**
  (`503`), with no falling back to the origin,
  which would bind less than the admin asked for.
  A start does not check them, so that a file away costs the answer alone.

- **The certificate before** is kept in memory,
  until the file changes again or the seven days end,
  and is lost at a restart.
  A file is read again only when its size or time changed;
  one that is gone or gives no certificate is a change.
  Its first certificate counts, and a key in it is passed over.
  A certificate authority's that is not self-signed is refused,
  so that a `chain.pem` names no issuer;
  a proxy's self-signed one is taken, also with `CA:TRUE`.

- **The setting** is `MASSIMO_PROXY_CERTS` (`serve -proxy-certs`),
  paths separated by commas, `off` for none.
  `massimo install` has no option for it and keeps the line of the file.

- **The mismatch** is logged where the server reads the proxy's certificate
  for the system information, and each time it reads it,
  which is at most daily for one proxy and host.
  The request for a signed answer starts no such read,
  so that nobody without a sign-in makes the server dial a port.

- **The bound** is 30 requests within a minute of one IPv4 address
  or one IPv6 `/64`,
  the client's where a trusted proxy names it.
  The limiter is the one of the registration requests,
  which now keeps at most 4096 addresses, those requests' too.

- **A resumed TLS session** is taken only while the certificate its ticket
  recorded is the one a full handshake would show for that hello
  (`ByName.ConnConfig`, block 5's code):
  the record, which the answer signs, names no certificate that was replaced.

- **No name in `/healthz`** says that the server signs:
  an older one answers the request with a refusal.

- **The vectors** are `internal/server/testdata/server_proof_vector.json`,
  beside the key file's, with its fake CA key and no private key:
  answers to take and answers to refuse, each naming the rule it fails,
  with the certificate the app saw as DER.
  The server's handler makes them, the box's key signs the texts it never
  forms, with `MASSIMO_WRITE_PROOF_VECTOR=1`.
  The test verifies them by the rule of `docs/api-v1.md`.
  They hold whole certificate fingerprints,
  whose pairs the identifier check read as MAC addresses:
  `tools/identifiers` now passes over `SHA256:` with all its 32 pairs,
  and nothing shorter.

## What block 7's app must do

The server cannot do these; the app does, or the answer binds less.

- **Remember the kind of answer at an address**,
  and refuse a later change there from `cert` to `origin`.

- **In `cert` mode, require the certificate shown to be within its dates**,
  besides being among the values.

- **Compare the leaf alone**, never a certificate of the chain.

- **Accept an `origin` answer only where a system root vouched for the
  address**, never one the user added.

- **Never read an answer as binding a path**:
  it speaks of a certificate or of an origin,
  not of what is served under a prefix there.

- **Check the answer itself**:
  the certificate under the pinned CA key and within its dates,
  its signature, the label, the purpose, the app's number and the node id.

## Findings left open

- **A certificate shared with other hosts**, a wildcard or a shared proxy's,
  lets a neighbour that holds it relay the answer.

- **The answer carries the box's own certificate**,
  whose names and addresses a stranger behind a public proxy thus reads.
  The owner's decision D36 on it is open, and it is left so.

- **With `MASSIMO_PROXY_CERTS` set, every trusted proxy's certificate
  belongs in the list**:
  an app through one that is missing is refused,
  and one list serves them all.

- **A restart between a renewal of the files and the proxy's reload**
  refuses the app until the proxy shows the new certificate,
  as does a proxy that takes the new one up more than seven days late.

- **A proxy that sends no `X-Forwarded-For` or `X-Real-IP`**
  has all its clients share one bound.

- **Not tried:**
  no real reverse proxy and no phone;
  Windows and macOS by `go vet` alone.
