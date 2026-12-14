# NOTE ServerTrust v1.1: block 4 the box's CA

Where block 4, "The box's CA signs the server's certificate",
differs from the plan's text, what was chosen where the plan is silent,
and what it leaves open.

## Deviations

- **Block 4 was built before the phone half of block 3.**
  The owner decided this on 2026-12-14 (D33-A).
  The results came the same day, below, and changed nothing in the code.
  What the limit permits and whether it is marked critical stand in one file,
  `internal/certs/namelimit.go`.

- **The CA certificate holds more than the plan's name limit**:
  extended key usage server authentication,
  and the one domain `invalid` for e-mail addresses and URIs,
  so that the CA's key signs nothing but server certificates.

- **A public suffix as short name or added name is permitted exactly**
  (`box`, `com`, `co.uk`, `ck`), the names below it excluded;
  a wildcard of one is refused.
  Where an added name lies below such a suffix,
  the suffix is left out of the limit and of the certificate and logged.

- **`localhost` is a permitted name**, and the permitted ranges include
  loopback and link-local beside the private ones.

- **Every server backup holds `handover.json`** (payload role `handover`),
  and a restore puts it on a box of the same node that has none.

- **A restore keeps no `box.key.before-restore`**:
  the server certificate's key is none of the box's key files.

## What browsers and phones did with the name limit (block 3)

Tried on 2026-12-14 with the CA certificate as block 4 writes it,
critical, installed in the browser or the system.
The server certificates were opened by address.
Inside the limit: the address, `heating.local`, `box`.
Outside it: `x.box`, a foreign name, a public address.

| Browser | Inside | Outside |
|---------|--------|---------|
| Windows: Chrome 158, Firefox 162 | accepted | refused |
| macOS Sequoia: Safari 27.2, Chrome 159, Firefox 162 | accepted | refused |
| Linux desktop: Chrome 156, Firefox 162 (with openssl and Go) | accepted | refused |
| iOS 27: Safari | accepted | refused |
| Android 17: Firefox 163 | accepted | refused |
| Android 17: Chrome 159 | accepted | **accepted** |
| iOS 12.5.8: Safari | accepted | **accepted** |

So Chrome on Android and the old iOS apply no limit of an installed CA.
The excluded `.box` is needed: without it desktop browsers accept `x.box`.

## The install where the limit is not applied (D34-C)

The owner's decision of 2026-12-14:
**block 4 stays as built**;
the CA's installation is offered and documented only where the limit was seen
applied (Windows, macOS, desktop Linux, current iOS);
for Android the app, and no installation of the CA,
Firefox on Android included,
since its CA lies in the store that Chrome reads;
the CA's fingerprint is shown, so that it can be checked at the installation.

Not taken:

- D34-A, an intermediate with the limit under a root whose random key is kept nowhere.
  Tried: Chrome on Android, both iOS versions and desktop Firefox applied
  the intermediate's limit; Firefox on Android opened nothing, unexplained.
- D34-B, keeping block 4 and only warning.

Not carried out here:
the fingerprint in the app is block 7's,
the install page and the docs are block 9's,
and the plan is revised for D34-C before block 9 is built.

For block 9, seen on the way:

- iOS uses an installed CA only once it is switched on under Settings,
  General, About, Certificate Trust Settings.
  iOS 12.5.8 needed a restart as well.
- A CA sent with `Content-Disposition: attachment` did not install on iOS
  (the likely cause; without the header it did).
- Firefox on Windows did not use the system's store; it imports the CA itself.
  On macOS it used the keychain.
- Between iOS 12.5.8 and 27 nothing was tried:
  from which version the limit holds is open.
- Whoever stands between the box and a browser while the CA is downloaded
  can hand it another one; the fingerprint is the check.

## Chosen where the plan is silent

- **A name or address outside the limit is left out of the server
  certificate and named in the log**;
  nothing adds itself to the limit.
  This takes a public address, a global IPv6 address of an interface,
  a shared address of an overlay network (`100.64/10`),
  and a host name in a router's own domain.

- **A name added to `MASSIMO_TLS_NAMES` makes the CA certificate again at the next start,
  and the server certificate takes it only at its next issue
  or `massimo tls self-signed`**, as a new name does today.

- **The CA certificate keeps the short name it was first made with.**
  A box renamed adds its new name to `MASSIMO_TLS_NAMES`.
  A short name that was left out as a public suffix
  comes back only through that setting too.

- **The CA certificate is made again narrower only at a start**;
  the running server and `massimo tls self-signed` only widen it.

- **The CA certificate lasts ten years** and is made again once less than
  825 days are left, so that no server certificate outlives it.

- **`serve -addr` without a store** takes the CA's key from the key file and
  signs no statement; without a key file it serves a self-signed pair.

- **The start fails where the statement cannot be stored**,
  and the key stays.
  A `handover.json` that does not parse is moved aside, and the start goes on.

## Findings left open

- **The CA covers every private network's ranges**,
  not only the home's (D17-A as decided):
  its key signs for a router of any network a device with the CA joins.

- **Server backups made before this block hold `self-signed.key`.**
  Whoever opens one can sign a statement
  that leads an app which has not moved yet to a CA of their own.
  The docs say to delete or re-encrypt them.
  The box does not refuse to sign for a new pair, since a rollback needs it.

- **Directory names and other kinds of names are not constrained**:
  Go writes no such constraint without encoding it by hand.
  The extended key usage still limits what such a certificate is good for.

- **A permitted name permits every name below it.**
  An admin who adds a domain permits all of it.
  What counts as a public suffix is the list that the build's `golang.org/x/net`
  holds.

- **The names of a restored server certificate carry into its next issue**,
  where the limit permits them.

- **A limit made narrower takes nothing back from a browser**
  that installed the wider CA certificate of before.

- **A build before this one cannot decrypt a backup that holds
  `handover.json`.**
