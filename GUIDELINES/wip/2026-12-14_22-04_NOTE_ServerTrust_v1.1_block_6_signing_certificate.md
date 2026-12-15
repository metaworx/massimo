# NOTE ServerTrust v1.1: block 6 signing certificate

The owner's decision on what the signed answer carries,
taken after block 6 was built,
what it replaces, what was chosen in carrying it out,
and what it leaves open.

## Decision D36-B

The answer gets a signing certificate of its own:

- an ECDSA P-256 key made in memory at each start, never written to disk;
- its certificate signed by the box's CA, with no DNS name, address or other
  subject alternative name, key usage digital signature alone,
  no server authentication;
- marked as signing-only by the subject common name exactly `massimo server proof`,
  which no server certificate of the box can get;
- valid as long as the box's server certificate is,
  never past the CA certificate,
  made again by the certificate watcher where fewer than 30 days remain
  and where the time is before its start;
- the answer's form stays, the key of the TLS certificate signs no answer,
  and without the CA key the request is refused as before.

It replaces the plan's sentence in "The signed answer",
"The answer is signed by the key of the box's own server certificate, and
carries that certificate, which the CA signed."
With it go that section's "no further key kind is needed"
and its paragraph on a TLS key that also signs this text.
The CA still signs no answer (D11-A).
It closes the finding of block 6's NOTE
that a stranger reads the box's names from the answer.

**Block 7's app takes a signing certificate only where** the pinned CA key signed it,
it is within its dates, it carries exactly that common name,
and its key verifies the signature; the rest of the rule is as before.

**Block 7's TLS rule refuses a server certificate**
with the common name `massimo server proof`:
the rule of the pinned key, which does not compare names,
would else take the signing certificate for a server's.

**Accepted:**
the certificate's issuer lets a stranger behind a public proxy
link that address to the box's CA.

## Chosen in carrying it out

- **"As long as the server certificate is"** is read as the same life,
  825 days, not the end date of the server certificate of the moment.

- **The certificate starts on a whole day**, a midnight UTC
  one to two days before it is made:
  a start to the second would tell whoever asks when the box last started.

- **A request renews it too**, where the time is outside its dates,
  with the CA certificate held in memory,
  so that a box that learns the time after its start
  does not refuse until the watcher's next hour.
  The watcher renews it first,
  whether or not the files' lock and the CA step then succeed.

- **The extended key usage is document signing**
  (RFC 9336), alone: a certificate without any is good for every purpose,
  a server's among them.

- **A certificate made again has a new key.**

- **The self-signed pair** of a box without a key file takes `massimo` as its
  common name where its first name is the mark,
  which a host name with spaces could be.

## Left open

- **A box whose first CA certificate was made while its clock was far behind**
  signs nothing an app takes until the watcher has made the CA certificate again,
  up to an hour after the time is right.
