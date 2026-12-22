# NOTE ServerTrust v1.4: Blocks 13 and 14, where they differ from the plan

For the next revision to fold in.
It holds the decisions taken since the earlier NOTEs,
where Blocks 13 and 14 went differently from v1.4,
and the findings of the owner's phone and browser test of 2026-12-21
that are left open.
It follows the NOTEs on D52-A and D53-A, and does not repeat them.

## Decisions

- **D55-A** (taken, merged as #784).
  The link's public address comes from the proxy's certificate files
  (`-proxy-certs`, `MASSIMO_PROXY_CERTS`)
  where `MASSIMO_PUBLIC_URL` is not set
  and the certificates name exactly one host that is no wildcard:
  the link then holds `https://<host>/`, on port 443.
  Several hosts, or wildcards alone, give no address and a reason,
  `proxy_cert_several` or `proxy_cert_wildcard`,
  which `GET /api/v1/app-link` carries as `why`.
  A path prefix or another port still needs `MASSIMO_PUBLIC_URL`,
  which always wins.
  No value is taken from a proxied request.
- **D57-B** (taken by the owner on 2026-12-21 in the phone test,
  built in Block 13, not yet in the plan text).
  A server added from discovery has no public address,
  and the link told the app none (B9, B10 of the test).
  After the first sign-in of such an entry
  the app reads the link's `addresses` over the pinned route
  and, where exactly one public `https://` address is listed,
  asks once whether to use it away from home.
  Yes saves it through the existing validated save,
  and No is remembered for that host, per server and node.
  With several candidates, none, or a public address already, nothing is asked.
  `docs/app.md`, "A public address for a server found on the LAN",
  has which addresses count.
- **D58-A** (taken by the owner on 2026-12-21).
  The handover page keeps asking "Continue as `<name>`?"
  also where the browser holds a session of its own,
  and Continue replaces it.
  Block 14 is built so; no change.
- **Block 11 goes to AP AppPages.**
  "The password confirms the server at the first sign-in" (D4-B)
  is that plan's Block 31, at its session's request, accepted.
  AP ServerTrust no longer waits for it at its next revision.

## Block 13, where it differs from the plan

- The box's addresses at home are two settings of the settings file,
  `MASSIMO_LAN_ADDRESSES` and `MASSIMO_PROXY_LAN_ADDRESS`,
  and `GET /api/v1/app-link` lists them as `lan` and `proxy_lan`.
  A value that is no address of the home network stops the start
  with `start_lan_address_bad`,
  so does a host name the app's URL parser finds no host in
  (an underscore, a label ending in a hyphen, a last label with a digit first).
- Without a box CA the app opens a server as before,
  with no route, except by the reverse proxy's address (D53-A):
  v1.4 left a server with no box CA to the block.
- The app keeps the box's addresses with the server,
  read from the link over a session held at an `https://` address,
  and probes them where the public address does not answer.
  The plan left where it keeps them to the block.
- "Open at home address" is in the list of the server's sign,
  not in the page's warning after "Retry now".
  The page reads the address at its start, at a sign-in
  and where the server is back after it was gone, not at each poll,
  never behind a sign-in card,
  and offers the first `https://` address that is not the page's own.
- A certificate refused on a way at home is told to the user
  where no other way holds, and where the same way comes back,
  and the page is loaded again by the way that does.
  The plan kept the page and its warning that the server cannot be reached.
- The reviews added what the plan has not:
  a request is signed for the server it is for,
  an address a server tells as at home is left out where another saved server
  has it, and the next address is tried beside one that has not answered
  in 250 ms.

## Block 14, where it differs from the plan

- The exchange is refused also where the TLS name sent,
  if one is sent, is not the `Host`'s,
  and from any address of the box's own interfaces.
  A browser on the computer that runs the box is therefore refused (C3 of the test).
- `POST /api/v1/login/handover/discard` is new:
  the page at home ends a token unexchanged
  where its question is left without an answer of the exchange,
  so that a cancelled question's link no longer works.
  The ended session keeps its hash, so that a second try after a lost answer
  counts nothing against the address.
- The page asks for the token where it reads the home address,
  and the poll only renews it.
  A tab keeps a token only if it ends later than the one it holds,
  and a password the page sets drops it.

## Findings left open

The owner's test of 2026-12-21, for the owner to rank; none is decided here.
The full list is in the test's RESULT message.

- A black screen of about 8 seconds on opening the app, with no spinner.
- An entry with no LAN address and no internet says "Unable to resolve the host"
  when opened and "not reachable" in the list.
- The handover's refusal card keeps the question's title,
  and a link that is refused asks first.
- The sign-in card's self-signed CA line stays after the CA is installed.
- The handover's refusal text names a proxy
  where the cause was the box's own host.
- The CA install wizard put the file in the Intermediate store,
  where the browser still warned.
- A refused handover leaves no line in the box log.
- The handover dialog says "no longer works"
  where the plan says the token is used.
