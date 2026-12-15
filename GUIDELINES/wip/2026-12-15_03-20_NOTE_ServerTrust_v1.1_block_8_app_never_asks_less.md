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
- **A plain address of a server with a CA is asked for a redirect alone**
  (the plan's "Redirects"), carrying nothing held:
  "never reached over plain HTTP" is read as nothing sent there
  and nothing taken from there but the pointer.
  Its own answer counts for nothing;
  only an `https://` target that passes the check does,
  and a redirect over plain HTTP never becomes the saved address.
  The first build of the block asked such an address not at all,
  which cut off a server saved as `http://` whose box redirects to `https://`.
- **`open` has the address prove itself anew** for a server with a CA,
  before any prompt: a `GET /healthz` that carries nothing,
  and the signed answer where the certificate is not the CA's;
  a plain address it asks for its redirect first, and loads the target.
  The WebView asks the app nothing about a certificate the phone trusts,
  so the check stands before the load.
- **A page the WebView would restore is dropped, for the list,**
  where the server has a CA and the run has not proven the address,
  after the system ended the app,
  and where the server was removed meanwhile.
  Remove forgets the opening,
  so that the connect page is restored as it was after it.
- **Why nothing opens is said as it is:**
  the probe's own error, an address not reached as that,
  and a proof that failed with what helps, to remove the server and add it
  again, for a confirmed CA key as for a learned one;
  not where the address asked to be asked later,
  or the phone's authorities do not vouch for an `origin` answer.
  A box set up anew is one of the causes.
- **An address the check does not reach is as a page that failed to load:**
  `open` rejects with the `code` `unreached`,
  and the connect page probes the server again
  and says that it does not answer;
  where it answers again at once, nothing is said.
  The first build of the check left the row as the last probe found it,
  which the emulator case of a page that fails to load showed.
- **Add passes over a plain answer** of a node known with a CA,
  and takes an `https://` answer of it where the typed address has one.

## The trust question, which is the owner's (D39)

Its behaviour and the take-on's are as built.
Open for the owner are three things its **Trust** can do:
**replace** a server's CA, **drop** it,
and **add** a certificate beside a learned key at a redirect's target.
It shows for a server with a CA where an `https://` address has a certificate
that neither the phone's authorities nor the CA vouch for,
now also where a plain address answers beside it.
For a server whose CA key was only learned it also shows for the target of a
redirect from a plain address, which may be anyone's:
**Trust** there keeps that certificate for the target's origin beside the
learned key, and the app then opens it and sends it what it holds.
A server with a pinned CA is asked nothing for a target.
**Trust** then replaces the CA with the box CA of that certificate,
or drops it, pinned or learned, where there is none.
Whoever can answer at one of the server's addresses, and gets that yes,
undoes the block for that server:

- with the CA dropped, plain HTTP is used again
  (the probe's answer, a tap, a move at **Use it**, Add's step down),
  a certificate of the phone's authorities counts without the signed answer,
  and a restored page is loaded unchecked;
- with another box CA in its place, the rules hold, under that key.

A saved server's CA goes in two further ways:
`takeNode`, the plan's rule, and Remove with a new Add,
after which the app knows no CA of the node and Add takes `http://`
(the removed server's CA serves its revoke codes alone).

**A box set up anew under another CA is not taken on at once:**
the take-on probes with the CA held, which refuses the box,
so it is refused until a tap has replaced the CA at the trust question.
An address with a certificate the phone vouches for asks no question:
for a server reached at such addresses alone, Remove and a new Add is the way.

## What stops working

Read from the code, tried on no phone.

- A server with a CA is not reachable at an `http://` address that answers for
  itself in place of redirecting:
  one the box allows plain HTTP to (its own address, a trusted proxy,
  `-plain-http`), or a proxy in front that serves plain HTTP.
  The address has to be changed to `https://` in the server's settings.
  A box of this release redirects everyone else on the network,
  and such an address goes on working.
- That holds for a plain LAN address beside a TLS proxy outside too,
  once the CA is learned at the public address, where the box serves plain
  HTTP there:
  the owner's choice of 2026-12-11 for moving to a plain address
  now holds for a server without a CA alone.
- A server saved with plain addresses alone is not opened at the start,
  as since block 1, a redirect or not.

## Findings left open

- **An `https://` announcement still moves the LAN address of a server with a
  CA without a question,** as before this block,
  where the address answers with the server's node and passes its check
  (`moveableLan`, `maybeMoveLan`).
  A server with neither a confirmed key nor a pinned fingerprint is asked.
- **The check before a page loads and the load are two connections.**
  Whoever holds a certificate the phone trusts for the name,
  and is on the way, can pass the first and answer the second.
  What the page fetches later, and a certificate or a network that changes
  while it is open, the app does not see.
- **A CA learned while a plain page of the server is open** leaves the page
  open, its own requests carrying its token,
  which is block 1's finding, narrowed to that.
- **The page's list may be a probe behind** where the CA was learned since:
  a tap at a plain address that answers for itself is refused with a message
  until the next probe.

## Not tried

The new cases of `ServerCaTest` are compiled and were not run.
What `open` and the restore decide is in `Addresses.opened` and
`Addresses.restores`, which the JVM tests call;
that `Bridge.open` calls the first, only the emulator suite shows,
and no test shows that `MainActivity` calls the second.
Remove's forgetting of the opening and the words of a page's proof that was
not reached have no test.
The emulator case of a page that fails to load now passes by the app's check,
and no case is left for a load the WebView itself fails,
every server of the rig having a CA.
No phone.
