# Behind a reverse proxy

`massimo serve` listens on the box by default,
and a reverse proxy in front of it is the usual way to add TLS where one exists already:
nginx or Caddy on the box or another one, Traefik,
the reverse proxy of a Synology or QNAP NAS.
The proxy terminates TLS with its own certificate and renews it with its own client,
and sets HSTS itself; the server then needs `-tls` not at all.
The server's port speaks TLS with the box's own certificate in any case,
and plain HTTP to this computer, to the proxies it is told to trust
and to the callers of `-plain-http` alone:
**every request through a proxy that is neither on the box
nor in `-trusted-proxies` is refused with 403 `plain_http_refused`**,
logged as a warning that names the setting;
a proxy that adds no forwarding header looks like any other caller,
whose `GET` is redirected to `https://`.
A proxy in a container reaches the server from the container network's address,
not from the loopback, and is to be named too.
What the server must learn from the proxy, and what the proxy must do,
is below;
the server's own TLS (`-tls files`, `-tls self-signed`,
`-tls acme`) is in [docs/admin/https.md](admin/https.md).

## The client's address

The server locks an address out after repeated failed token checks or logins,
offers the first-owner form to the local network only,
and writes the client's address into the audit and the log.
Behind a proxy every request comes from the proxy's address,
so without more every client would share one lockout and the form would see the proxy.
`-trusted-proxies <addresses or CIDRs>` (`MASSIMO_TRUSTED_PROXIES`) names
the proxies whose headers the server believes:
for a request from one of them the client is the rightmost entry of
`X-Forwarded-For` that is not a trusted proxy itself (its header lines read as one list,
the leftmost entry when every one is a trusted proxy),
and `X-Real-IP` only when the request came without `X-Forwarded-For`,
else the proxy.
An entry that is not an address, such as `unknown` or `192.0.2.10:443`,
makes the client the proxy itself, whatever `X-Real-IP` says:
a client can set that header, and a proxy that appends to
`X-Forwarded-For` may leave it in place.
Without the option the headers are ignored, since anyone can set them,
except on an open server (no regular users, an integration's not counting,
or no store and no token),
which refuses a request that carries them:
it answers its local network only, and behind a proxy it needs the option
to know whether the client is on it.
It also answers only its own names, the host the proxy forwards included:
an open server behind a proxy answers the proxy's public name only
where `MASSIMO_ALLOWED_HOSTS` or `MASSIMO_PUBLIC_URL` names it
(docs/api-v1.md, "Authentication").

```bash
massimo server run -trusted-proxies 127.0.0.1          # a proxy on the box
massimo server run -listen 192.168.1.5:8099 -trusted-proxies 192.168.1.2   # a proxy on another host
```

A proxy on another host gets the server's `-listen` on a LAN address,
is named in `-trusted-proxies`,
and the firewall limits that port to the proxy,
since the token and the sessions travel in the clear between the two.
A proxy may speak `https://` to the port instead;
it then either trusts the box's CA (`massimo tls ca`)
or does not verify the server's certificate.

An API key held to a list of addresses (`allowed_from`, docs/api-v1.md,
"Tokens") is checked against the client as the server reads it here.
Behind a proxy in `-trusted-proxies` the list names the clients,
such as `192.0.2.10` for a script that calls through the proxy,
and should not name the proxy:
a request whose headers do not name a client reads as the proxy's own.
A proxy in `-trusted-proxies` must write `X-Forwarded-For` itself,
appending the client it saw as the samples below do;
one that writes `X-Real-IP` alone and passes on the `X-Forwarded-For`
a client sent lets the client pick its address.
For a key held to a list the server therefore refuses a request
whose `X-Real-IP` names another client than the one read from `X-Forwarded-For`,
unless that `X-Real-IP` is a trusted proxy itself (a chain of proxies):
`401` `token_wrong`, as for a token that ended, logged as a warning that
names both and written on the key's row (`refused_from`, `refused_at`).
The lockout, the audit and the log go on reading the client as above.
Behind a proxy that is not in it, every request it forwards with a header
is refused for such a key (`401` `token_wrong`; v0.18.0-alpha.1 answered
`403` `key_address_refused`, a code that is gone),
and one that adds no header, as a plain port forward,
is the proxy's own address, which the list must then name.
A key bound to its phone (docs/api-v1.md, "A key bound to its phone") holds no
list, so no proxy setting changes it: its signature, in the header
`X-Massimo-Key-Proof`, does not depend on the client's address, and the proxy
must pass that header on, as it passes `Authorization`.
The phone also signs by the server's clock, which it reads from the `Date`
of every answer, and a proxy may send its own: nginx replaces the upstream's
`Date` with its own unless `proxy_pass_header Date;` is set, and the phone
then follows the proxy's clock, which the server judges by its own.
Keep the proxy's clock synced, or pass the header through.

## A path prefix

Every URL of the web UI is relative to the page,
so the proxy may serve it at `https://name/` or under a prefix such as
`https://name/massimo/`,
as long as it strips the prefix before passing the request on,
and the page is opened with the trailing slash (the samples redirect `/massimo`
to `/massimo/`).
The server never learns the prefix, and needs no flag for it.

## The event stream

The web UI's live updates are server-sent events on `/api/v1/cubes/{sn}/events`,
a response that never ends;
`/api/v1/events`, one stream of all Cubes, is such a response too,
and needs the same.
Its event ids are longer, a part for each Cube,
and a client may send one back in the URL (`last_event_id`),
which a proxy's limit on request lines must allow
(nginx's default, 8 KiB, holds more than 100 Cubes).
The server sends a keep-alive comment every 30 seconds,
which satisfies the read timeouts of nginx (60 s) and of the NAS proxies,
and `X-Accel-Buffering: no`, which tells nginx not to hold the stream back;
Caddy streams `text/event-stream` by itself.
The proxy must speak HTTP/1.1 to the server with the `Connection` header cleared,
as the samples do.
A page that shows an apartment holds two such streams, the Cube's and the apartment's,
and one that shows the heating card two, the Cube's and the units',
and a browser allows six connections per host over plain HTTP/1.1, shared by all its tabs;
over HTTP/2, which the samples switch on for TLS, there is no such limit.

## The `Host` header

The server refuses a write that another site's page sent:
see `docs/api-v1.md`, "Authentication".
A browser says where a request comes from in `Sec-Fetch-Site`,
which every browser since 2023 sends and a proxy passes as it is;
for an older browser the server compares the `Origin` with the `Host` the request
arrived with,
so the proxy passes the `Host` the browser used.
Caddy does that by itself; nginx needs `proxy_set_header Host $host`,
as its sample has.

## The scheme

The proxy shows in the server's System Info, `proxy` in `GET /api/v1/system`:
the scheme, host and port it serves the server at,
and for HTTPS the proxy's certificate,
which the server reads through a TLS handshake with the proxy.
The scheme comes from whichever of the usual headers the proxy sends;
`docs/api-v1.md`, "GET /api/v1/system", has them in order.
Without one, System Info shows no scheme and no certificate,
and nothing else changes.
Caddy sends `X-Forwarded-Proto` by itself;
nginx needs `proxy_set_header X-Forwarded-Proto $scheme`, as its samples have.
A client's own `Forwarded` header passes nginx as it is,
and the server reads it before `X-Forwarded-Proto`,
so the samples drop it with `proxy_set_header Forwarded ""`.
The address the announcement's `url` takes from the proxy is noted only from
the request of a caller who holds `settings`,
so that a proxy that passes a client's header on cannot let a viewer choose it;
`MASSIMO_PUBLIC_URL` needs no such request.

## The app behind the proxy

The Android app pins the box's CA,
not the proxy's certificate, which that CA did not sign.
At the proxy's address it therefore asks the server to vouch for the address
(docs/api-v1.md, "The signed answer"), and the server can only through a proxy
in `-trusted-proxies` that sends a header such as `X-Forwarded-For`.
A phone that has pinned nothing of the server takes the box's CA key
from this same answer (docs/app.md, "The server's CA"),
so that through a proxy the box was not told of it takes none.
A phone that holds the box's CA is refused at a proxy the box was not told of,
one not in `-trusted-proxies`, or, without `-proxy-certs`,
at a host name the box does not know as its own (no `MASSIMO_PUBLIC_URL`).
Name the proxy's own address there, not a range around it:
a neighbour inside the range can get an answer that names only the host name,
where one that names the proxy's certificate was due.
Send `X-Forwarded-For`, else all the proxy's clients share one rate limit.

- with `-proxy-certs <files>` (`MASSIMO_PROXY_CERTS`) it names the proxy's
  certificate, which the app compares with the one it saw;
- without, it names the origin the app used, and only where its host name is
  the server's own:
  that of `MASSIMO_PUBLIC_URL`,
  or one of a certificate of the server's own
  (`-tls files`, `-tls acme`).
  Set `MASSIMO_PUBLIC_URL=https://massimo.example.net` at least.
  An address by number is never named:
  a proxy reached by one needs the first way.

The first is the stronger one:
with the name alone, whoever gets a certificate for that name can stand in
between.
Give the files the proxy serves, separated by commas,
by their absolute paths, readable by the server's user:

```bash
massimo server run -trusted-proxies 127.0.0.1 \
  -proxy-certs /etc/massimo/proxy/fullchain.pem
```

The server takes the first certificate of each file and nothing else.
Give it the certificate file, never the proxy's private key.
With a proxy on another host, or certbot's files that only root reads,
copy the certificate file over at each renewal;
the server reads a changed file by itself
and keeps vouching for the certificate before for seven days,
or until the next change or a restart,
so that the proxy may take the new one up a little earlier or later.
A file that is removed is such a change too.
A chain's file, which begins with the certificate authority's, is refused:
give `cert.pem` or `fullchain.pem`, not `chain.pem`.
Every trusted proxy an app comes through needs its certificate in the list,
and a proxy that serves an RSA and an ECDSA certificate needs both files.
A certificate the proxy shows that is in none of the files is logged
at the server's check of the proxy's certificate:
the check starts when System Info is opened through the proxy
and repeats at most once a day.

### The link that adds the server to the app

The link of System info's **Add to the Android app**, of `massimo server link`
and of `GET /api/v1/app-link` names the address the phone reaches the server at.
Where `MASSIMO_PUBLIC_URL` is not set and the proxy's certificate files
are given, the link takes that address from them:
where the certificates' DNS names (the Subject Alternative Names)
are exactly one host name in all the files,
it carries `https://<that name>`, on the default port,
as if `MASSIMO_PUBLIC_URL` had it.
No wildcard name counts, nor an address, nor the certificate's Common Name,
and a file that does not read is passed over.
The files are read each time the link is read,
so that a renewed certificate is followed.
Several names, none or a wildcard alone give no address from the files:
then `MASSIMO_PUBLIC_URL` is to be set,
and System info says which of the two it is
where the certificates are why there is no address.
`MASSIMO_PUBLIC_URL`, where it is set, always wins.
The address from the certificates is the host's root, `https://<host>/`,
on port 443:
the box never learns a path prefix the proxy serves it under,
so a proxy that serves it under one (`location /massimo/`, below)
sets `MASSIMO_PUBLIC_URL=https://massimo.example.net/massimo/`.
A proxy that serves it on another port sets `MASSIMO_PUBLIC_URL` too:
the address a proxied request names is never taken for the link.
This changes the link alone:
the signed answer, the announcement's `url`
and the origins the server vouches for stay as they are.

## At home, past the proxy

A phone at home need not go the public way.
The Android app and the web page learn from the server
where things are at home (docs/api-v1.md, "GET /api/v1/app-link"),
and the app keeps the public address for its page on every way
(docs/app.md, "The way at home"):

- the box itself, where the app pinned the box's CA,
  and which the page offers in a browser while the server cannot be reached;
- the reverse proxy, where it runs in the home network:
  the app connects to it there under the public name,
  with the public certificate and the phone's normal check of it,
  for a server of any kind.

The server finds its own addresses, unless it listens on the loopback alone,
as it does behind a proxy on the same computer:
there the box is not reached at home past the proxy,
and it listens on the network for that
(`-listen` or `MASSIMO_LISTEN`, the port the proxy passes to,
with `-trusted-proxies` naming the proxy as before).
Where the server cannot see its addresses, in a container say,
name them in the settings file.
The proxy's address it never finds by itself:

```bash
MASSIMO_LAN_ADDRESSES=192.0.2.7:62910
MASSIMO_PROXY_LAN_ADDRESS=192.0.2.5
```

The first is the box itself, the second the proxy, at port 443 where it names
none.
Set the second where the reverse proxy is in your home network,
so that the app gets there when the public name does not lead there from home:
with no internet, or behind a router that does not loop back.
A proxy on the internet needs none.
The box tells both to signed-in users.

In a browser, "Open at home address" takes the page's session along:
the page at home asks "Continue as <name>?"
and, on Continue, the box moves the session there
(docs/api-v1.md, "A session taken to the home address").
The box does that only for a request that came to it straight
from the home network, under one of the addresses it names:
a request with a header a proxy adds, or from `-trusted-proxies`,
is refused, and the user signs in as before.
A request counts as from the home network where its address is private or
link-local, or a global IPv6 one inside the network of an interface of the box
that is up and no tunnel: the whole network counts, so a wide public IPv6
prefix (64 to 126 bits) on such an interface makes its neighbours home.
For global IPv6 addresses one subnet is what works: a browser in another
IPv6 subnet than the box's (a routed IPv6 home) is refused, which fails
closed, the user signing in once more.
A unique local IPv6 address (`fc00::/7`) counts as private from any subnet,
and two private IPv4 subnets pass.
A proxy or forwarder that passes the TCP or TLS connection through unread
adds no header.
One that routes by the public name is refused,
since the browser's TLS greeting (SNI) still says that name.
Any other in the home network in front of the box's own address
belongs in `-trusted-proxies`,
or the box cannot tell its requests from a browser's at home.
A proxy that ends TLS and forwards over HTTPS adds no forwarding header either
where it is left as it is
(nginx with `proxy_pass https://…` and no `proxy_set_header`):
the box sees the proxy's own address as the peer,
so a client of that proxy anywhere on the internet passes for one at home
and the check is defeated;
have the proxy pass `X-Forwarded-For` and name it in `-trusted-proxies`,
of which either alone makes the box refuse the exchange.
As a net, the box also refuses an exchange whose TLS greeting offered no ALPN
protocol (it logs `api: handover refused, no ALPN in the TLS handshake`
and the peer, at warn once in five minutes for an address): that catches a
TLS-ending proxy that offers none.
It does not catch a proxy that offers ALPN or a TCP forwarder, so "refused"
proves no proxy and "not refused" no browser.
Which proxies send none is from memory and not run here:
nginx at its default is thought to send none, which the project's browser
checks run; Caddy and Traefik are thought to offer ALPN; Envoy, HAProxy and a
Go proxy at their defaults are thought to send none, and Apache to offer
`http/1.1`, none of them verified.
The browsers' own ALPN is unverified until those checks have run.
Where the box runs in a container,
Docker's or Podman's port publishing can rewrite a connection's source
address to one of the container's network, which the box does not detect:
where a request comes from then says nothing about it.

## nginx

```nginx
server {
    listen 443 ssl;
    server_name massimo.example.net;
    ssl_certificate     /etc/letsencrypt/live/massimo.example.net/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/massimo.example.net/privkey.pem;
    add_header Strict-Transport-Security "max-age=31536000" always;

    location = /massimo { return 301 /massimo/; }
    # Under a prefix, set MASSIMO_PUBLIC_URL=https://massimo.example.net/massimo/
    # for the app's link; the proxy's certificate names the host's root alone.
    location /massimo/ {                 # or "location / {" on a name of its own
        client_max_body_size 8g;         # a backup upload
        proxy_pass http://127.0.0.1:8099/;
        proxy_http_version 1.1;
        proxy_set_header Connection "";
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_set_header Forwarded "";
    }
}
```

The trailing slash of `proxy_pass` strips the prefix.
`client_max_body_size 8g` is the server's own limit on an uploaded backup, 8 GiB;
at nginx's default of 1 MB, nginx refuses a larger backup with 413.
nginx keeps the whole upload in its temporary directory first
(`client_body_temp_path`), which needs the room;
`proxy_request_buffering off;` beside it passes the upload straight on.
On the box: `massimo server run -trusted-proxies 127.0.0.1`.

### A Raspberry Pi with the Debian package and a DNS-validated certificate

Tried on a Raspberry Pi 5 with Raspberry Pi OS Lite 64-bit (Debian 13),
for a name that resolves only in the site's own DNS,
so Let's Encrypt validates through the DNS provider's API (DNS-01)
and the box needs no port open to the internet.

1. Massimo from the apt repository (docs/install/debian.md, "The apt repository"),
   nginx and acme.sh from Debian:
   `sudo apt install massimo nginx acme.sh`.
2. Massimo on localhost only, trusting nginx's headers:
   `sudo massimo service install -listen 127.0.0.1:8099`
   and `MASSIMO_TRUSTED_PROXIES=127.0.0.1` in `/etc/massimo/env`,
   then `sudo systemctl restart massimo`:
   a changed proxy list takes a restart, not a reload.
   Create the first owner before nginx forwards the LAN to it,
   since an empty store leaves the API open:
   `sudo -u _massimo /usr/bin/massimo user add <name> -role owner`.
3. The certificate, here with Infomaniak (`dns_infomaniak`, token in
   `INFOMANIAK_API_TOKEN`; for Cloudflare `dns_cf` with `CF_Token`).
   acme.sh defaults to ZeroSSL, so name Let's Encrypt;
   `--server letsencrypt_test` first is cheap, a failed real order counts
   against the rate limits:

   ```bash
   sudo install -d -m 0700 /etc/acme.sh /etc/nginx/ssl
   A="--home /etc/acme.sh --config-home /etc/acme.sh --cert-home /etc/acme.sh/certs"
   sudo INFOMANIAK_API_TOKEN=… acme.sh $A --server letsencrypt --issue \
       --dns dns_infomaniak -d massimo.example.net --keylength ec-256 \
       --accountemail certificates@example.net
   sudo acme.sh $A --install-cert -d massimo.example.net --ecc \
       --fullchain-file /etc/nginx/ssl/massimo.example.net.fullchain.pem \
       --key-file /etc/nginx/ssl/massimo.example.net.key.pem \
       --reloadcmd "systemctl reload nginx"
   sudo chmod 600 /etc/acme.sh/account.conf
   ```

   acme.sh keeps the token in `account.conf` for the renewals,
   but writes that file with mode 644 (the 0700 directory protects it;
   the `chmod` makes it explicit).
   Debian's acme.sh brings no timer:
   a oneshot service running `acme.sh --cron` with the same three directory options,
   and a timer with `OnCalendar=daily`,
   `RandomizedDelaySec=1h` and `Persistent=true`,
   renew 30 days before the end and run the reload command.
   Debian 13's lego (4.9.1) fails with Infomaniak (`expected record, got: <id>`,
   the record is created but not removed),
   since Infomaniak's API now answers a new record with its id;
   acme.sh's hook only checks for success.
4. One nginx site with the name of its own, the server's own `location /`
   instead of the prefix above, port 80 redirecting to it,
   and Debian's `sites-enabled/default` removed so that the box's address
   no longer shows nginx's welcome page:

   ```nginx
   server {
       listen 80 default_server;
       listen [::]:80 default_server;
       server_name massimo.example.net;
       return 301 https://massimo.example.net$request_uri;
   }
   server {
       listen 443 ssl default_server;
       listen [::]:443 ssl default_server;
       http2 on;
       server_name massimo.example.net;
       ssl_certificate     /etc/nginx/ssl/massimo.example.net.fullchain.pem;
       ssl_certificate_key /etc/nginx/ssl/massimo.example.net.key.pem;
       ssl_protocols TLSv1.2 TLSv1.3;
       add_header Strict-Transport-Security "max-age=31536000" always;
       location / {
           client_max_body_size 8g;   # a backup upload, as above
           proxy_pass http://127.0.0.1:8099;
           proxy_http_version 1.1;
           proxy_set_header Connection "";
           proxy_set_header Host $host;
           proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
           proxy_set_header X-Real-IP $remote_addr;
           proxy_set_header X-Forwarded-Proto $scheme;
           proxy_set_header Forwarded "";
       }
   }
   ```

To check from another machine before the site's DNS has the name,
`curl --resolve massimo.example.net:443:<the box's address> https://massimo.example.net/healthz`;
one failed `POST /api/v1/login` must appear in the log with that machine's
address as `remote`, not 127.0.0.1.
The Cubes' LAN proxy (port 62910 and discovery) does not go through nginx:
`MASSIMO_CUBE_<SN>_PROXY` names an address of the box as before.

### The box's own web console beside it

A second name with its own certificate on the same nginx can carry the box's web console,
Debian's Cockpit (`sudo apt install cockpit`): system state, the journal,
services such as `massimo` and `nginx`, updates, a terminal,
and a clean reboot or shutdown.
Cockpit keeps listening on its own port 9090 on every interface with its own TLS,
which stays usable while nginx is down or restarting,
and nginx serves the same at the name without a port:

- The certificate for the second name comes from acme.sh as above;
  its reload command copies it into Cockpit as well,
  `/usr/bin/install -m 0644 <fullchain> /etc/cockpit/ws-certs.d/<name>.crt &&
  /usr/bin/install -m 0600 <key> /etc/cockpit/ws-certs.d/<name>.key &&
  systemctl reload nginx && systemctl try-restart cockpit.service`.
  The full path matters: inside a reload command acme.sh's own shell
  function `install` shadows the system tool and fails ("Reload error").
- `/etc/cockpit/cockpit.conf`:

  ```ini
  [WebService]
  Origins = https://pi.example.net https://pi.example.net:9090
  ProtocolHeader = X-Forwarded-Proto
  ForwardedForHeader = X-Forwarded-For
  ```

- The nginx site is the one above with the second name,
  without `default_server`, and this `location`, since Cockpit speaks TLS on
  9090 and needs its WebSocket:

  ```nginx
  location / {
      proxy_pass https://127.0.0.1:9090;
      proxy_http_version 1.1;
      proxy_buffering off;
      gzip off;
      proxy_set_header Host $host;
      proxy_set_header X-Forwarded-Proto $scheme;
      proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
      proxy_set_header Upgrade $http_upgrade;
      proxy_set_header Connection "upgrade";
  }
  ```

A WebSocket handshake to `/cockpit/socket` answers `101` with the console's own
origin and `403` with another, through nginx and on 9090 alike.
Cockpit logs in with the box's accounts,
so a sudo user there is root in the browser: keep it to the LAN,
with a strong password.

## Caddy

```caddyfile
massimo.example.net {
    redir /massimo /massimo/
    handle_path /massimo/* {
        reverse_proxy 127.0.0.1:8099
    }
}
```

Caddy gets its certificate from Let's Encrypt by itself,
sets `X-Forwarded-For` and streams the events;
`handle_path` strips the prefix.
On the box: `massimo server run -trusted-proxies 127.0.0.1`.

## A NAS

The reverse proxy of a Synology NAS (Control Panel → Login Portal →
Advanced → Reverse Proxy) or a QNAP (Network & Virtual Switch → Access
Services → Reverse Proxy) takes a source such as
`https://massimo.example.net:443` and the destination `http://localhost:8099`
when the server runs on the NAS, else its LAN address,
with the NAS's own certificate.
It passes `X-Forwarded-For` and `X-Real-IP`;
on the box: `-trusted-proxies` with the NAS's address.
A prefix needs the NAS proxy to strip it, which not every one does;
a name of its own (a subdomain) avoids the question.

## What the server does not need

The scheme only feeds System Info (see "The scheme" above):
the server sets no cookies and builds no absolute URLs,
and HSTS comes from the proxy.
A second listener is not needed either: one `-listen` serves the proxy,
plain HTTP on the box.
