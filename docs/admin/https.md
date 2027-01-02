# HTTPS and the listener

How `massimo serve` listens:
plain HTTP and TLS on one port, the certificates,
and what a reverse proxy needs.

## The listener and plain HTTP

The listener defaults to localhost.
Its port always speaks TLS, and plain HTTP beside it:
the first byte of a connection tells which.
Over TLS it presents the box's own certificate (below),
and, where a public certificate is set, that one for its names.
Plain HTTP is answered to this computer itself
(its loopback, or the address the connection reached),
to the trusted proxies (`-trusted-proxies`),
and to the callers `-plain-http` names (`MASSIMO_PLAIN_HTTP`,
`massimo service install -plain-http`): addresses and CIDRs, or `all`.
Only `all` means everyone:
`0.0.0.0/0` covers every IPv4 caller and no other,
`::/0` no IPv4 caller.
From anyone else a `GET` or `HEAD` is redirected to `https://` on the same port,
and any other request is refused with 403 `plain_http_refused`;
the log names the setting that would allow the caller,
once a minute for an address.
A request that came through a reverse proxy which is not trusted
(it carries `X-Forwarded-For` or another forwarding header)
gets the 403 whatever its method, and is not redirected.

**Upgrading** from a release that answered plain HTTP to everyone:
a reverse proxy on another host, or in a container network,
must be named in `MASSIMO_TRUSTED_PROXIES`,
or the requests through it are refused;
a program that calls over plain HTTP from another host,
such as an integration, a script or a monitoring check,
needs `https://` or a place in `MASSIMO_PLAIN_HTTP`;
an app that saved an `http://` address of the server needs `https://`;
with `files` or `acme`,
a connection by address now gets the box's own certificate,
also where the public one names that address,
so an app that pinned the public one there asks again;
after a rollback to an older release,
an app that saved the server with `https://` and the box's certificate
cannot reach one set to `off`;
and a browser on the LAN that opens `http://<the box>:8099/`
is redirected to `https://`,
where it warns about the box's certificate once per device
and asks to sign in again.

## Your own certificate files

`-tls files -tls-cert <pem> -tls-key <pem>` (or `MASSIMO_TLS_CERT`
and `MASSIMO_TLS_KEY` in the settings) adds a public certificate,
any certificate you have, presented for the names it is for;
the chain after the server's certificate as every ACME client writes it;
the files are re-read when they change,
so a renewal by certbot or acme.sh needs no restart,
only a deploy hook that copies the files where the service user can read them
(`massimo service install -tls-cert … -tls-key …` does that once,
see [docs/install/linux.md](../install/linux.md#install-with-massimo-install)).

## The box's certificate and its CA

The box's own certificate needs no setup, and is served in every mode:
the server has a certificate authority (CA) of its own,
whose key derives from the box's key file,
and the CA signs the certificate the server serves
to every name and address that no public certificate is for,
and to a client that names no host.
`-tls off` (the default) and `-tls self-signed` both serve it alone;
with `self-signed` the update helper and the `massimo` commands on the box
call the server over `https://`, with `off` over `http://`.
The certificate is for the box's names
(its hostname, `<hostname>.local`, `localhost`, its addresses,
the name it announces on the LAN, `massimo-<id>.local`,
and the names you add),
is kept in the data directory's `tls/`,
is valid 825 days and is renewed 30 days before the end.
`-local-names <list>` (`MASSIMO_LOCAL_NAMES` in the settings,
which `massimo service install -local-names` writes and `off` takes out)
names further names and addresses of the box's own certificate,
in every mode of `-tls`, a public domain among them;
with `off` and `self-signed`, `-tls-names` (`MASSIMO_TLS_NAMES`) does the same;
with `acme` it names the public certificate instead,
and with `files` it is ignored, since the file has its names.
A name is served by one certificate only:
the public one for its names once it is loaded,
the box's for everything else.
A Let's Encrypt certificate past its end counts as not loaded;
your own certificate files keep their names when expired.
So the box's certificate lists no DNS name that the loaded public certificate covers,
wildcards included,
and is issued again when that overlap appears or goes away.
A name moves from the box's certificate to Let's Encrypt
with `-tls acme -tls-names <name>`:
the box's certificate answers for it, where it lists it,
until Let's Encrypt's is there,
and the CA certificate stays, so no device installs it again;
then take it out of `-local-names`.
The CA may sign server certificates alone,
and for the local scope and your names alone:
names below `.local` and `home.arpa`, `localhost`, the box's short name,
the private, link-local and loopback addresses,
and the names and addresses of `-local-names`
(and of `-tls-names` with `off` and `self-signed`).
Beside them it signs only the certificate of the signed answer
(docs/api-v1.md, "The signed answer"),
which names nothing of the box and is no server's.
A short or added name that is a public suffix, under which anyone registers
(`box`, `casa`, `co.uk`, `ck`),
is permitted itself and nothing below it (`https://box/`, not `x.box`);
a wildcard of one (`*.com`) is refused.
The short name is the one the CA was first made with, also after `-renew`:
a box renamed since adds its new name to `-local-names`.
A name or an address outside, such as a public address
or the box's name in a router's own domain,
is left out of the certificate and named in the log:
add it to `-local-names` and the next start makes the CA certificate again
with it, with the same key;
`massimo tls self-signed` then puts it into the server's certificate
(the `massimo tls` commands here run as the service's user,
`sudo -u _massimo massimo tls …`, on Linux;
for macOS, Homebrew and Windows see [docs/ca.md](../ca.md)).
A name taken out of the settings leaves the server certificate
at the next start,
but a CA certificate made again keeps what the one before permitted,
so the name stays in the CA's,
and a start logs what it may still sign that no setting names.
`massimo tls ca -renew` makes it again from the current settings alone;
devices that installed the old one keep the wider limit
until they install the new one.
A public name that the CA newly may sign is warned of once,
in the log or by the command that made it:
get such a name a certificate from a public CA.
Every browser warns once per device:
compare the fingerprint in its certificate details with the one in the log,
in `massimo server settings` or in `massimo tls show` on the box,
before signing in, as the page asks (`/healthz` carries it too,
but over the connection in question).
A browser that has the CA installed warns no more,
also after a renewal or a new address.
It then takes, inside that limit, whatever the CA's key signed:
whoever takes the box's key file, or a backup that holds it,
can pose to it as any host there,
your router among them,
which the browser's exception for the one certificate does not allow.
So install it only where the limit was seen applied:
Windows, macOS, desktop Linux and Safari on iOS 27 or newer.
**On Android use the app, and install no CA certificate.**
☰ → **System info** shows the CA's fingerprint and its limit
and offers the certificate for download (`/ca.crt`, without a sign-in),
and `sudo -u _massimo massimo tls ca > massimo-ca.crt` writes it on the box
(`massimo tls show` prints its fingerprint, to compare before installing,
and the names it may sign);
[docs/ca.md](../ca.md) has the steps for each system.
A CA certificate made again, for a new name or by `-renew`, is installed again.
A box whose address changed gets a new certificate with
`massimo tls self-signed`, which a running server takes up at once.
`massimo tls self-signed -names <list>` adds names by hand,
which later certificates keep until `-names` is given again
(`-names ""` takes them out).

**Upgrading** a box that already served `-tls self-signed`:
its first start with the CA replaces the certificate,
so every browser warns once more;
an app that trusted the old certificate follows the box's statement
to its CA by itself
([docs/api-v1.md](../api-v1.md), "Key statements").
The old certificate's key signs that statement and is then deleted.
**Server backups made before the upgrade still hold that key**
(`tls/self-signed.key`):
whoever can open one can sign a statement
that leads an app which has not moved yet to a CA of their own.
Delete those backups, or encrypt them again for keys only you hold.
A rollback to the release before makes itself a new self-signed pair,
which browsers and apps ask about once more.
A server given its own certificate files, or `-tls acme`,
now presents that certificate for its names alone:
an address, another name and a client that names no host
get the box's own certificate.

## A Let's Encrypt certificate

`-tls acme -tls-names <name>` gets a certificate from Let's Encrypt for a
DNS name that resolves to the box, and renews it by itself:
the validation reaches the box on port 443 (a router forwards its public
443 to the server's port; the name's record is the public address,
dynamic DNS where it changes), by TLS-ALPN-01 on the listener itself,
or with `-tls-http :80` by HTTP-01 on a plain port 80 as well,
which then redirects to `https://<name>:443/`,
the port the router forwards, whatever `-listen` says.
`-acme-email` gives the account a contact address;
the account key and the certificates live in the data directory's `tls/acme/`.
A client that names no host, as one does for an address (`https://127.0.0.1`,
the update helper's health check among them),
gets the box's own certificate.
Let's Encrypt allows five failed orders an hour per name,
so experiments use its staging directory
(`-acme-directory https://acme-staging-v02.api.letsencrypt.org/directory`,
which `massimo service install` takes too and writes into the settings).
`-acme-dns-hook <script>` takes the DNS-01 challenge instead,
the script by its absolute path (`massimo service install` refuses a relative one):
the server asks the script to set and clear a TXT record under `_acme-challenge.<name>`,
so no port has to be open, the name may point at the box's LAN address,
and wildcards (`-tls-names '*.example.net,example.net'`) work;
`packaging/acme-dns-hooks/infomaniak.sh` and `cloudflare.sh` are the scripts
for a zone at Infomaniak or at Cloudflare (they need `curl` and `jq`);
for any other provider an ACME client that knows its API,
such as acme.sh, lego or certbot, writes the files of `-tls files` instead
(see [docs/install/linux.md](../install/linux.md#install-with-massimo-install)).
A certificate that ends within two weeks, or an order that has not succeeded,
is a warning in the log, in `/healthz` and under the page's header.

## HSTS

Over a connection that showed a public certificate
the server tells browsers to use `https://` for that host for a year
(`-hsts <days>`), never with the box's own certificate;
a browser that saw that refuses `http://`,
and any certificate it does not trust, until the days are up,
so before dropping the public certificate or going back to plain HTTP,
run the server once with `-hsts 0` over it,
which clears it.

## Behind a reverse proxy

A reverse proxy with TLS in front works as before and sets its own HSTS;
the UI needs the same token as the API either way.
`-trusted-proxies <addresses or CIDRs>` tells the server which peers'
`X-Forwarded-For` to believe,
so the lockout and the first-owner form see the real client,
and the page works under a path prefix such as `/massimo/`
([docs/reverse-proxy.md](../reverse-proxy.md), with nginx and Caddy samples).
The Android app asks the server to vouch for such a proxy:
name the proxy's host name in `MASSIMO_PUBLIC_URL`,
or better give its certificate files in `MASSIMO_PROXY_CERTS`,
which a proxy reached by an address by number needs
(`-proxy-certs`, the certificate alone, never the proxy's key;
[docs/reverse-proxy.md](../reverse-proxy.md), "The app behind the proxy").

## The address at home

The box also tells signed-in apps and pages where it is reached at home,
so that they get there while the public address is not:
its own addresses, or those of `MASSIMO_LAN_ADDRESSES`
where the server cannot see them
(in a container, or behind a proxy while it listens on the loopback),
and the proxy's of `MASSIMO_PROXY_LAN_ADDRESS`.

## See also

The design of a server reached at home and from outside under one name:
[docs/server.md](../server.md#one-name-at-home-and-away),
"One name at home and away".
