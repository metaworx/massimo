# NOTE ServerTrust v1.1: block 5 the box's own names

The owner's decision D35-E on the names of the box's certificate,
where it differs from the plan's text,
what was chosen where it is silent,
and what it leaves open.

## D35-E as taken

The owner's, 2026-12-14.
It changes where D17-A takes the admin's names from.

- **The settings.**
  `MASSIMO_TLS_CERT` and `_KEY` are the admin's certificate, mode `files`.
  `MASSIMO_TLS_NAMES` names the box's own certificate in `off`
  and `self-signed`, is ignored with a log line in `files`,
  and in `acme` names what to get from Let's Encrypt.
  `MASSIMO_LOCAL_NAMES`, new,
  with `serve -local-names` and `install -local-names` (`off` removes it),
  names the box's own certificate in every mode, a public domain among them.
  The box's host name, addresses and announced name are in it as before.

- **Which certificate answers a name.**
  The supplied one (the files, or Let's Encrypt's) for its names,
  once it is loaded; the box's for everything else.
  The box's certificate lists no DNS name the loaded supplied one covers,
  and is issued again, for this reason,
  only when that overlap appears or goes away.
  Until Let's Encrypt's certificate for a name is loaded,
  the box's keeps answering where it lists the name,
  and the order runs beside the handshakes.

- **The CA certificate** is made again for a name it cannot sign
  and for the reasons it had, and is never narrowed by itself.
  `massimo tls ca -renew` alone narrows it to the current settings.

- **A warning, once per name**,
  when a public name first enters what the CA may sign,
  but not for a router's domain or a name of the supplied certificate.

## Deviations

- **D17-A: the admin's names are those of `MASSIMO_LOCAL_NAMES`,
  and of `MASSIMO_TLS_NAMES` with `off` and `self-signed`.**
  With `files`, where block 5 put `MASSIMO_TLS_NAMES` into the box's CA,
  it now does nothing.
  With `acme`, names can now be added to the box's CA,
  which block 5's NOTE left open.

- **A start no longer narrows the CA certificate**, as block 4 built it.
  The one case left where a remake permits less:
  a public suffix permitted exactly (`box`) leaves the limit
  when a name below it is added, as block 4 already did.

## Chosen where the plan is silent

- **The box's own host name is left to the supplied certificate too**
  where that covers it,
  though the box's certificate otherwise always has it.

- **The server certificate is issued from the names of now alone:**
  the box's, the settings' and those given with `-names`,
  never those of the certificate before.
  A name the settings gave it and give no more leaves it at the next start,
  and the CA certificate stays byte for byte.
  A changed host name or address alone issues nothing.
  A name moved to the names of `-tls acme` is still in the settings,
  so it stays listed until Let's Encrypt's certificate is loaded.

- **Three records in `tls/`** say what the certificate cannot:
  `box.withheld`, the names left to the supplied certificate,
  taken again when it gives them up, also across a restart;
  `box.byhand`, the names of `-names`;
  `box.settings`, the listed names that came from the settings.
  A name added to a setting is still only logged as missing.

- **`massimo tls self-signed -names` replaces the names given before**,
  without `-names` they stay, and `-names ""` takes them out.
  They add to the names of the settings,
  where the option replaced `MASSIMO_TLS_NAMES` before.
  A name asked for that the supplied certificate covers is refused.

- **A covered name stays one of the server's names**
  for the host check of an open server,
  which compares names literally and would refuse
  a local name that only a wildcard of the files covers.

- **"Loaded"** is, for the files, the pair that loads, expired or not;
  for Let's Encrypt, an ECDSA certificate of the name, cached or got since,
  that is not past its end.
  The RSA one beside it, for an old client, counts for nothing.

- **The order beside the handshake is one at a time per name**,
  and autocert holds a failed one back for a minute.
  The TLS-ALPN-01 challenge reaches the ACME source for its own names alone.

- **DNS-01 orders when its certificate lacks one of the names**,
  not only near the end,
  so that a name moved to it gets its certificate at the next start.

- **`massimo tls ca -renew` keeps the CA certificate's short name**,
  since the host name may be the network's to set,
  and without a file prints no certificate.

- **`massimo install` keeps `MASSIMO_TLS_NAMES` with `off` and `self-signed`**,
  also after `acme`, whose public names then name the box's certificate,
  with the warning.
  A switch from `off` or `self-signed` to `files` or `acme`
  moves the names the new line does not hold into `MASSIMO_LOCAL_NAMES`,
  and none with `-local-names off`.

- **With `files` the warning names both ways to a public certificate:**
  "<name> is a public name: get it a certificate of a public CA,
  in your certificate files or with MASSIMO_TLS=acme,
  then remove it from MASSIMO_LOCAL_NAMES."
  A public suffix itself gets no such advice.

- **A start logs, at Info,
  what the CA may sign that no setting of the box's names**,
  a name since moved to Let's Encrypt among it.

- **`off` in `MASSIMO_LOCAL_NAMES` names nobody.**

## Findings left open

- **A wildcard among the local names** (`*.example.net`) stays in the box's
  certificate where the supplied one is for a name under it
  (`massimo.example.net`), since it is not itself covered.
  The supplied one still answers that name.
  Whether such a wildcard is to be left out or refused is the owner's.

- **`serve -addr` without a key file does not follow
  a changed public certificate:**
  its certificate in memory keeps the names it was made with.

- **After `-tls acme`, `install -tls off` makes the public names the box's**,
  and its CA is made again to sign them.
  Whether such a switch should drop them instead is the owner's.

- **The commands read the settings, not a running server's flags.**
  After `massimo tls ca -renew`, a `serve` given names on its command line
  alone widens the CA certificate again at its next start.

- **A running server issues from the settings of its start**,
  so that a name a command added from later settings
  is missing from what it issues before its restart.

- **The three records are in no backup**,
  and a certificate of an earlier build has none:
  a name the settings give up then stays until the next issue,
  and after a restore without them the names of `-names` go at that issue.

- **Where the box's certificate takes over an expired name**,
  `/healthz` and the page's header show the box's state on that connection,
  not the expired certificate's warning, which the log still has.
  Until the hourly check,
  a name the box does not yet list gets the expired certificate.

- **Two new fingerprints where the supplied certificate is away for a while**:
  an expired one of Let's Encrypt's,
  or a DNS-01 cache not found after its first name changed,
  has the box take its listed names back, and give them up after the order.

- **Not tried:**
  no real certificate authority, browser or phone;
  Windows and macOS by `go vet` alone;
  HTTP-01 (`-tls-http`) has no test of the handover.
