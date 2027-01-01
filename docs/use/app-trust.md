# How the app knows a server

How the app makes sure that the server it opens is yours.

A box signs its server's certificate with a certificate authority of its own.
The phone does not know that authority,
so when you add such a server you confirm once that it is yours.
Nothing is saved before that:

- **With your password.**
  The sheet **Sign in to check the server** asks for your name and password.
  The password is not sent:
  the server proves itself with it,
  and the app checks that the certificate shown is that server's own.
  Then the server is in the list and you are signed in;
  a second factor's code is asked for in the same sheet.
- **With the server's link.**
  The server's page shows it under **System info** → **Add to the Android app**,
  and `massimo server link` prints it on the box.
  Open it on the phone, or paste it as the address:
  it names the key of the server's authority,
  and the app adds a server only where it shows that key.
  It asks for your password then too.
  **I sign in another way** adds the server on the link's word alone:
  do not type a password or a code on its page
  unless you made the link yourself.
  Once you tried a password with a link,
  that way is not offered for it for a day.
- **With a fingerprint.**
  Where you signed in through a provider or with an API key so far,
  **I sign in another way** asks for the server's link
  or for a fingerprint that `massimo tls show` prints on the box,
  of the box CA key or of the certificate.
  The app adds the server only where it shows the same;
  then sign in on the server's page.
  It asks for this at once where the server has no authority of its own.
  A server that has no users yet has no password to check:
  touch **I sign in another way** there.

Where the app says **Do not go on**, someone may be in between: cancel,
and type no password there.

From then on the app trusts whatever that authority signed, at every address:
a renewed certificate or a new address asks nothing.
A server you added before is taken over without a question.

A server reached through publicly trusted certificates,
behind a reverse proxy for one, gives the app that key itself:
before the app first sends something it holds, such as your sign-in,
to the server's `https://` address,
it asks the server for the key, where the phone's own authorities
vouch for the address and the address is a name, not a number.
It asks you nothing.
A key learned so only makes the app stricter.
From then on the app sends what it holds to that server
only over `https://`, where the phone trusts the certificate
and the server proves the address with that key.
It no longer opens that server at an `http://` address,
unless that one leads on to an `https://` address that passes the same check,
and signing out or revoking a key from the app
needs the `https://` address too.
A certificate the phone does not trust,
the box's own in your home network for one,
is not accepted by that key, and the app asks you nothing there:
it says that the certificate is not proven to be the server's.
Use the server's public address, or remove the server and add it again at its
home-network address, where you confirm it as you do any new server,
and add the public address
under Connection in [its settings](app-servers.md#a-servers-settings).

**At home and away.**
For a server with a public address whose certificate authority the app has
pinned, you need no second page at home:
the app shows the same page at the public address everywhere,
and at home it connects to the box directly, under the same name.
You stay signed in, and the page stays as you move between your Wi-Fi and
mobile data.
The app needs to know where the box is at home:
enter its home-network address as the server's LAN address,
or let the server tell the app, which it does once you are signed in.
Where the server is behind a reverse proxy in your home network and its
administrator has named the proxy's address there, the app connects to the
proxy at home, under the public address and with the same certificate check
as from outside.
That works for every server with a public address,
one whose key the app has only taken on trust among them.

The key is taken on trust from the first answer.
If the app says that an address did not show that it is the server it knows,
and you are sure the server is the right one,
remove the server in the app and add it again.
Removing it forgets its login by fingerprint and its settings in the app
([Forgetting a login](app-fingerprint.md#forgetting-a-login)).

What follows holds only for a server the app has such an authority for.
A server you trusted by its certificate's fingerprint is not asked,
and one that cannot answer, behind a proxy it was not told of for one,
has none for the app:
the app trusts it as the phone's browser would, and cannot ask it for proof.

Where the app reaches the server at an address with another certificate,
behind a reverse proxy for one, it asks the server to prove that the address
is its own before it sends anything there;
where the address cannot, the list says so.
An address that redirects to another is followed,
never from `https://` to `http://`;
a server without a certificate authority of its own asks you first,
naming both addresses.
If the box takes a new key, the app tells you once;
you may need to sign in again.
