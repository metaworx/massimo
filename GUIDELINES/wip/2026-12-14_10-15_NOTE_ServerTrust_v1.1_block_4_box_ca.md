# NOTE ServerTrust v1.1: block 4 the box's CA

Where block 4, "The box's CA signs the server's certificate",
differs from the plan's text, what was chosen where the plan is silent,
and what it leaves open.

## Deviations

- **Block 4 is built before the phone half of block 3.**
  The owner decided this on 2026-12-14 (D33-A).
  The block's pull request stays a draft until the results of
  Chrome on Android and Safari on iOS are in.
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

## What the desktop browsers did with the name limit (block 3)

Chrome 156 and Firefox 162, the limit of D17-A with `.local`,
`home.arpa` and a short name, marked critical and not;
Go agrees in all 30 cells.
Block 4 writes the same form of names, marked critical.

| Server certificate | With the limit | Without |
|--------------------|----------------|---------|
| a name or the short name inside; an address inside (loopback v4 and v6, LAN); an inside address whose certificate also lists an inside name | accepted | accepted |
| a name outside; an address outside; an inside address whose certificate also lists an outside name or address | refused: Chrome `ERR_CERT_INVALID`, Firefox `SEC_ERROR_CERT_NOT_IN_NAME_SPACE` | accepted |

That test had neither the extended key usage,
the e-mail and URI constraints nor an excluded name.
Chrome 156 alone was then tried with the CA certificate as block 4 writes it:
it accepts inside names, addresses and `box`,
and refuses `x.box` and an outside name or address.
Firefox and the phones have not been tried with it.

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
