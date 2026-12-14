# NOTE ServerTrust v1.1: block 5 TLS on the server's port

Where block 5, "TLS always on the server's port, and plain HTTP off",
differs from the plan's text, what was chosen where the plan is silent,
and what it leaves open.

## The callers over plain HTTP

The list the block asks for first.
Served as before, since they ask from the box itself:

- the update helper's health check (systemd, the Debian package, launchd,
  the Windows service, the Homebrew formula);
- the packaging checks (`packaging/deb/systemd-cases.sh`,
  `packaging/launchd/template-test.sh`, the formula's test, the Windows job);
- the commands that talk to the running server
  (`store backup`, `backups`, `push`, `pull`, `restore`, `update`);
- the UI suite's servers, the store fixture, and the LAN test's servers,
  which are asked from inside their containers;
- a reverse proxy on the box.

Not served any more without a change:

- a reverse proxy on another host, or in a container network,
  that `MASSIMO_TRUSTED_PROXIES` does not name
  (its requests are refused);
- an integration, a script or a monitoring check on another host
  (a `GET` is redirected, a write refused);
- a client of a container whose port is mapped, whose address is the bridge's;
- a browser on the LAN at `http://<box>:8099` (redirected to `https://`);
- an `http://` address saved in the Android app:
  its probe follows no redirect.

Not touched: the listener of `MASSIMO_TLS_HTTP`, the Cubes' connections
and the Cube proxy.

## Deviations

- **The health checks, the units and `serve.api` are unchanged**,
  where the plan says the update helper's check and the packaging's follow.
  They ask from the box, which plain HTTP answers,
  and their scheme still goes by `MASSIMO_TLS` (`http://` with `off`),
  so an update and a rollback to a release before this one work as before.
  Only the macOS job's check changed: the box's certificate sends no HSTS.

- **`GET /api/v1/system` reports the connection's certificate too**,
  where the plan names `/healthz` alone,
  so that System info says what the browser was shown
  and still tells a proxied page from a direct one.

- **A request through a proxy that is not trusted is refused
  whatever its method**,
  where the plan redirects a `GET` and `HEAD`:
  the proxy's `Host` is its own public name,
  so the redirect would point at `https://<that name>:80/`
  or at this port on the proxy's host.
  A forwarding header tells it: `X-Forwarded-For`, `X-Real-IP`,
  `Forwarded`, `X-Forwarded-Proto` or `X-Forwarded-Host`.
  The 403 is `plain_http_refused`, whose text names `MASSIMO_TRUSTED_PROXIES`.

- **`docs/server.md` is not changed**:
  it is the design of the server mode and says nothing about the port.

## Chosen where the plan is silent

- **The switch is `MASSIMO_PLAIN_HTTP`, `serve -plain-http` and
  `massimo install -plain-http`** (`off` takes the line out),
  in the settings file and no setting of the store,
  applied at the next start.

- **"The machine itself" is a loopback peer,
  or a peer at the address the connection reached.**

- **The redirect is 302 with `no-store`**, to the same port
  (a `Host` without a port becomes `:80`),
  so that naming a caller takes effect at once.
  The refusal is 403 `plain_http_refused`.
  Redirects and refusals are logged, once a minute for one address,
  since a proxy not named shows as a redirect loop.

- **A name is the public certificate's when that covers it**
  (files: its names; ACME: the names asked for);
  an address never is.

- **A resumed TLS session keeps the record of its certificate**,
  and is not resumed under a name that gets the other one.

- **`MASSIMO_TLS_NAMES` goes into the box's CA and certificate
  in every mode but `acme`**, where it holds the public names.

- **`serve -addr` without a key file holds the box's certificate in memory**,
  but with `self-signed`, which writes its pair as before.

- **The box's certificate holds the announced name,
  `massimo-<id>.local`**, since the default `url=` names it.
  `massimo tls self-signed` reads the node id from the store.

- **An IPv4 range in IPv6 form is read as the IPv4 range**
  in `MASSIMO_PLAIN_HTTP` and `MASSIMO_TRUSTED_PROXIES`,
  and a trusted proxy matches whatever zone its address names.

- **A connection has one minute for its TLS handshake,
  and a request one minute for its header.**
  Neither bounds a body or an answer, so event streams stay open.

- **Every server with a store announces `tls=1` and an `https://` address**,
  and `fp` is the box's certificate's, which a connection to an address gets.

- **With `-key-in-backups` the box's pair is in the backup with `off`
  as with `self-signed`.**
  With `files` and `acme` it is not: a restored box issues a new one.

## Findings left open

- **No integration was tried against this.**
  Whether Loxone's Miniserver can speak TLS to the box's certificate
  is not known, nor what the Home Assistant integration does
  with a box that announced plain HTTP before and `https://` now.

- **A public certificate is no longer presented at an address**,
  also where it names the address,
  and an app that pinned it there asks about the box's certificate.

- **With `acme` no name can be added to the box's CA**,
  since `MASSIMO_TLS_NAMES` holds the public names.
  The messages say so now; a setting of its own would be the owner's decision.

- **A refused caller has sent its password or key in plain text already.**

- **A proxy that adds no forwarding header is taken for any other caller**:
  its `GET` is redirected, with the proxy's `Host`.

- **The Android app with a saved `http://` address shows the server offline
  and offers no move until block 8** (D25-C).
  Its probe follows no redirect, so the 302 is no answer.
  Discovery gives `https://<the announcing address>:<port>`
  (`serviceURL` takes the resolved host and `tls=1`, not `url=`),
  which `maybeMoveLan` in `connect.js` sees is not the saved address.
  With no pin it is not proven, so `moveableLan` has to pass
  before `askMove`: it probes the address without a pin,
  the box's certificate is not trusted on the phone,
  the probe is not `ok`, and no sheet is shown.
  A server whose remote address is pinned is probed under that pin,
  which the box's certificate does not match, with the same result.
  This is from the code; no phone was tried.

- **A server without a store (`serve -addr`) and without a key file
  presents a new certificate, with a new fingerprint, at every start.**
  It announces nothing, having no node.

- **The names of the box's certificate are fixed when it is issued.**
  A new address or host name, and the announced name
  in a certificate a build before this block made,
  come in at its renewal or with `massimo tls self-signed`;
  until then each start logs what is missing.

- **A key's `allowed_from` still takes an IPv4 range in IPv6 form
  as written**, and it matches nobody.
