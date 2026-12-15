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
  for every change of a known node, `takeNode` being the only one that may
  make one for a server with a CA (D39-D, below),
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

## No question for a server with a CA (D39-D)

The owner chose D39-D, after the trust question of a server with a CA
had been left to him (D39), and it is built:
a server with a CA, confirmed or learned, gets no certificate question.
Where its address shows another CA, or a certificate that does not fit its CA,
at an address of its own or at a redirect's target,
the page says one error (`connect.caOther`, with the address)
and nothing else: no sheet, no **Trust**, no replacing of the CA,
no dropping, no confirming of a learned key,
no certificate kept beside a learned key at a redirect's target.
The row still says the certificate changed,
and the server's info shows the old and the new fingerprint, as information.

The app holds it as the page does, whoever calls:

- `ServerStore.trust` refuses for a server with a CA, pinned or learned,
  with the `code` `ca_kept`, whatever its arguments,
  `added` and a redirect's target included.
  A certificate its own pinned CA signed changes nothing, as before.
  The first-time flow of Add is not touched:
  it trusts a server saved a moment before, which has no CA yet,
  and the redirect target's own trust is asked only for a server whose first
  certificate had none.
- `ServerStore.save` refuses a changed `node` of such a server, with the same
  code: that drops its CA, which only the take-on may do,
  and `TakeOn.take` is the one caller that passes `takingOn`.
  A page could have dropped the CA that way and then trusted at will.
- `ServerStore.save` also refuses a second record, a new one or one whose
  node changes to it, with the node of a server that has a CA.
  The page stopped that alone (`knownNotChanged`); Remove and a new Add are
  not touched, the removed record being gone.
- **A removed server's revoke codes go back only under its CA.**
  Remove then Add at an address that shows a certificate of its own,
  under the same node, used to take the codes of the removed server back
  (`Codes.adopt`) or be posted them (`Codes.postGone`),
  and an answer that the server took none dropped them:
  the real server never ended those tokens.
  A removed server that held a CA, confirmed or learned,
  now has its codes taken back, or posted at a server of the list,
  only where that server holds the same CA;
  `Bridge.trust` takes them back once it has pinned it,
  since a server is saved before its certificate is trusted.
  Where it does not, they stay in Gone until their time.
  A removed server that held no CA is as before:
  the tokens of a pinned certificate alone are not compared.
  A server reinstalled under another CA leaves its old codes in Gone,
  which is right, the old tokens being of the old installation.
  The emulator case `CodesTest.aServerAddedAgainWithItsNodeTakesItsCodesBack`
  looked for the codes in the answer of `save`, which a server without a CA
  yet no longer gives; it is not the Add card's flow, which saves and then
  trusts, and it now looks after the `trust`, and that none were taken
  before (compiled, not run).
  A server re-added at an address the phone trusts, with no `trust` call,
  gets its codes posted by `postGone` once the key is learned,
  but not taken into its entry.
- What sets a CA by itself is left: the hand-over and a certificate its own
  CA signed (`pinned`), the new key the old one vouched for (`newKey`),
  and a learned key where nothing is pinned (`learned`).
  They are proofs, not a user's yes.

The ways on are the take-on, where another server id answers,
and Remove with a new Add.
The take-on's warning ends with the owner's hint:
if the administrator has not said the server was reinstalled or replaced,
do not take it on, cancel and get in touch.
No confirmation dialog was added to it; that is the coordinator's option.

What stops working with it, besides the sheet:
a wrong key learned at the first proof, or a box set up anew under another CA,
is put right by Remove and a new Add alone;
a learned key cannot be confirmed by trusting the LAN certificate any more.
What the user trusted by hand of such a server before stays as it is.
The answer to "which rules can the trust sheet get around" is none now,
for a server with a CA: the three open items of D39 are closed.
An address typed in Add that shows a certificate nobody vouches for
still gets the first-time sheet, whatever server the node says it is;
**Trust** there pins nothing for a saved server (`knownNotChanged`).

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
Two emulator cases were changed for D39-D, compiled and not run:
`ServerCaTest` no longer taps the certificate question of another CA,
which is gone, but the error, and stands in a renewal
by a record made anew with the fingerprint trusted before the CA is pinned,
since `ServerStore.trust` refuses it for a server with a CA now;
`ListTest.aCertificateThatChangedKeepsItsDialogAndSaysNothingOfAnAnswer`
pins another certificate for a server without a CA,
which a server with a CA no longer takes.
The others that call `trust` do so for a server just added.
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
