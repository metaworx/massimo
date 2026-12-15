# NOTE ServerTrust v1.1: block 8 the app never asks less than before

Where block 8, "The app never asks less of a server than before",
differs from the plan's text, what was chosen where the plan is silent,
what stops working with it, and what it leaves open.
"A server with a CA" is one whose CA key is pinned or only learned (D37-A).

## Deviations

- **`addressURLs` is unchanged.**
  The step from `https://` down to `http://` is refused in `addServer`'s choice
  of the answer, where the node is known.
  The plain addresses of what was typed are still asked there:
  the probe of Add names no server, learns the node from the answer,
  and carries nothing held.
- **The CA is dropped in `ServerStore.save`,**
  for every change of a known node, `takeNode` being the one that makes one,
  with the redirect targets trusted.
  The pinned certificate stays, as before:
  where the new node shows that very certificate under a box CA,
  the next probe pins that CA.

## Chosen where the plan is silent

- **"Marked not private"** is a server without a CA whose address found is
  plain HTTP, in the home network too.
  The words replace "not encrypted",
  which stood outside the private ranges alone,
  and Info's Server has a line of its own.
  A server without a CA over `https://` is not marked.
- **A plain address of a server with a CA is not asked,**
  and is not turned into an `https://` one.
- **`open` has the address prove itself anew** for a server with a CA,
  before any prompt: a `GET /healthz` that carries nothing,
  and the signed answer where the certificate is not the CA's.
  The WebView asks the app nothing about a certificate the phone trusts,
  so the check stands before the load.
- **A page the WebView would restore is dropped, for the list,**
  where the server has a CA and the run has not proven the address:
  after the system ended the app.
- **Add passes over a plain answer** of a node known with a CA,
  and takes an `https://` answer of it where the typed address has one.

## The trust question, which is the owner's

Its behaviour is as built.
It shows for a server with a CA where an `https://` address has a certificate
that neither the phone's authorities nor the CA vouch for,
now also where a plain address answers beside it.
**Trust** then replaces the CA with the box CA of that certificate,
or drops it, pinned or learned, where there is none.
Whoever can answer at one of the server's addresses, and gets that yes,
undoes the block for that server:

- with the CA dropped, plain HTTP is used again
  (the probe, a tap, a move at **Use it**, Add's step down),
  a certificate of the phone's authorities counts without the signed answer,
  and a restored page is loaded unchecked;
- with another box CA in its place, the rules hold, under that key.

A saved server's CA goes in two further ways:
`takeNode`, the plan's rule, and Remove with a new Add,
after which the app knows no CA of the node and Add takes `http://`
(the removed server's CA serves its revoke codes alone).

## What stops working

Read from the code, tried on no phone.

- A server with a CA is not reachable at an address saved as `http://`.
  A server of this release redirects plain HTTP from the network to
  `https://` on the same port, which the app followed until now;
  the address has to be changed to `https://` in the server's settings.
  Where the other address does not answer at home,
  the server shows as not reachable there until then.
  Asking the `https://` form of such an address in its place would spare that;
  it is not built.
- That holds for a plain LAN address beside a TLS proxy outside too,
  once the CA is learned at the public address:
  the owner's choice of 2026-12-11 for moving to a plain address
  now holds for a server without a CA alone.

## Findings left open

- **The check before a page loads and the load are two connections.**
  Whoever holds a certificate the phone trusts for the name,
  and is on the way, can pass the first and answer the second.
  What the page fetches later, and a certificate or a network that changes
  while it is open, the app does not see.
- **A CA learned while a plain page of the server is open** leaves the page
  open, its own requests carrying its token,
  which is block 1's finding, narrowed to that.
- **The page's list may be a probe behind** where the CA was learned since:
  a tap at the plain address is refused with a message
  until the next probe.

## Not tried

The two new cases of `ServerCaTest` are compiled and were not run.
The restore after the system ended the app has no test beyond
`Addresses.loads`'s, and `open`'s check none in the JVM beyond that rule's
and `ServerApi.proves`'s.
No phone.
