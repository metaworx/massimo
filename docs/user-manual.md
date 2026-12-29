# User manual

How to use Massimo, for the people who live with it rather than run it.
The first chapter covers the home page,
the next ones the app: its list of servers,
and its login by fingerprint; more chapters follow.
The web UI's pages are described in [ui.md](ui.md),
and how the apps work inside in [app.md](app.md).

## The home page

⌂ shows a card for each of your Cubes.
With one Cube the card is open; with several they are closed,
and the browser remembers which you opened.
A closed card has a line per room: a flame, filled while the room is heating,
the temperature measured, the temperature set, and the room's name.
Open a card with its name to see its rooms in full
and to change them.

With several Cubes a row at the top holds a button for each card that fits,
and the list button at its right end holds all of them;
on a phone the list button alone.
Press one to open that card and bring it into view.
The filled button is the card you are looking at.
Where that card's button does not fit in the row,
the list button is filled instead.

You can put the cards in your own order:
**⋯** on a card has **Move up** and **Move down**,
and **☰** → **Personal settings** → **My settings** lists them under
**Order of the cards**.
The order follows you to your other browsers where your settings do;
switch on **only on this device** there to keep this browser's own.

With several Cubes on a small box, the page may load one Cube at a time:
one card is open, opening another closes it,
and a closed card shows no room lines and no mode.
What you have typed stays for when you open the card again.
The switch is under **☰** → **Maintenance**, **Cubes loaded at once**:
**Automatic** picks one at a time on a Raspberry Pi 1 or the first Pi Zero.

At the top of each card is the mode the house is in: **AUTO**, **MANU**,
**HOLIDAY**, or **Mixed** where the rooms differ
(on a wide screen, a button for each).
This is where you set the whole house or some rooms:
press the mode and choose, or press its button, ECO and COMFORT among them.
Nothing changes until you press **Send**.
A click beside the panel closes it while you have changed nothing in it;
after that, **Send** what you chose, or give it up with **Cancel** or Escape.
The signs beside a card's name tell of an open window, a weak battery
or a device that is not reached by radio.

A card drawn in grey belongs to a Cube the server cannot reach at the moment.
Its mode and temperatures are the last ones known.
Its **⋯** offers **Search again**, if you may use it.

## The list of servers in the app

The Massimo app opens on its list of servers,
or straight on the server you chose to open at start.
The servers are in the order of their names.
Each server in the list says whether the app reaches it (on the LAN, remote,
not reachable, a changed certificate,
or "another server answers here", below) and, in green,
who you are signed in as there.
Touch a server to open it; its **⋯**, or a long press, opens its menu:
open it, sign in or out, its settings, remove it.
A server's page that does not load brings you back to the list,
which says that the server does not answer.
Pull the list down to check every server again, as ↻ does.
**Back** closes an open menu or panel first;
from the bare list it leaves the app.
Where the app keeps a login by fingerprint for a server,
touching it asks for your fingerprint first (below),
and **Sign in another way…** in its **⋯** opens its sign-in form straight away.

### The list's menu

**☰**, at the top right, beside Massimo's logo, holds:

- the app's version: touch it, or its copy icon, to copy it;
  the menu closes, and "Copied" shows at the foot of the screen.
- **Sign out of all**, which signs the app out of every server; it asks first.
- **Forget all stored credentials**,
  where a server keeps a login by fingerprint; it asks first,
  and forgets every such login (below).
- **Exit**, which closes the app as swiping it away from the recent apps does:
  the sessions it held only in memory end at the next start.

### Add a server and the app's settings

Above the list are the links **Servers**, **Add server** and **Settings**.
**Add server** shows the servers the app finds on your network,
and a field for an address;
it stays until a server is added or you choose another link,
and it is the first page while the list is empty.
**Settings** are the app's own settings ("App settings", below).

### A server's settings

Opening a server's settings does not open the keyboard;
touch a field to change it.
On a server's page, **☰** → **This server's settings** opens them too,
on the list, and **App settings** the app's own.
They have three tabs, **Connection**, **Login** and **Info**,
**Connection** first; ✕ at the top closes them.

**Connection**:

- the name and the two addresses;
- **Open at start**:
  the app opens this server when it starts, in place of the list.
  One server at most has it,
  and the first server you add has it until you choose another.
  **Select server** in its ☰, or **Cancel** on its sign-in form,
  takes you back to the list.
  When the server does not answer, the app shows the list;
- when the app asks for your fingerprint (below);
- **Cancel** and **Save**, on once you change something;
  the tab shows a disk while a change is not saved,
  and **Cancel** puts back what is saved.

**Back** or ✕ with changes not saved asks first: **Discard** them, or **Stay**.

**Login**, where each button acts at once:

- **Signed in as …** and **Sign out**, where the app is signed in there:
  Sign out ends that session on the server and on the phone.
  While the server does not answer, the list's "signed in as …" is grey,
  and the line says that Sign out ends the session there
  the next time the app reaches the server.
- **Store login**, where you signed in without the login by fingerprint,
  keeps it now: the phone asks for your fingerprint once.
  Where you signed in more than 5 minutes ago,
  or the app left the screen since,
  the server asks for your password first:
  the app asks for it, as the server's page does, then for your fingerprint.
  Cancel keeps nothing, and the line under the button says so.
  Where you sign in through a provider,
  sign out and in again on the server's page, then store the login.
- **Bound to this phone**, **Kept before binding:
  the next sign-in binds it** or **This server cannot bind the login**,
  under the kept login (below, "The login is bound to the phone").
- **This phone's time for the server is … s ahead of / behind the server's clock.
  Try again.**, where the server found the phone's time for it off (below,
  "The phone's clock").
- **A session of this phone is still valid here**,
  where the app forgot a session while the server did not answer (Sign out,
  Forget login, Forget all, or a new sign-in in its place,
  or the app closed or ended by the phone while it was signed in):
  the next time the app reaches the server,
  it ends that session there by itself, and the line goes;
  a server older than the app's way of doing that ends it at the next sign-in
  there as the same user.
- **A key of this phone is still valid here**, where Forget login or Forget all
  could not remove the phone's key at the server,
  or the phone no longer opens its login, or a new certificate was trusted:
  **Show in My profile** checks the server, then opens it at My profile,
  the key marked, to revoke it there;
  it is off while the server does not answer.

The Login tab shows a dot while such a key or session is there.

**Info**, in two parts:

- **Server**:
  the server's version, as the app last found it, and its id,
  which the server's ☰ → **System info** shows under **Store** as its node.
  While the server does not answer, the id the app saved,
  and that the version is unknown until the server answers.
- **Certificate**, for a server reached over `https://`:
  who it is for and who issued it,
  its names, its validity, its SHA-256 fingerprint,
  and since when the app trusts it:
  since you confirmed the server when you added it (below),
  or trusted a new certificate of it since,
  or because a certificate authority the phone knows signed it.
  For a server with a certificate authority of its own box,
  it shows the fingerprint of that authority's key,
  the line "box CA key" of `massimo tls show`,
  and what the authority may sign for.
  While the server does not answer, it shows what the app trusts.

### How the app knows a server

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
  and `massimo link` prints it on the box.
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
and add the public address under Connection in its settings.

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
("Forgetting a login", below).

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

### Another server answers here

The list says **another server answers here**
where a Massimo server answers at a server's address with another id
than the one the app saved for it.
It may be the same box, set up anew with a new store,
or another server in its place: put there by you, or by someone else.
Touching the server opens nothing; the app says so instead.

**Info** shows both ids, the one saved and the one of the server answering,
and the version of the one answering.
Compare that id with the one in the server's **Maintenance**.

**Connection** then starts with a warning:
the server may have been replaced, or manipulated,
and the app trusts it as this server from now on once you take it on.
To take it on, copy the id shown into the box under it;
**Take on this server** stays off until the box holds that id.
Taking it on ends, on the phone,
the login kept and the session held for the server before:
sign in again with your password, and keep the login again if you like.
The server keeps its name, its addresses and your choices.
A certificate that changed too is still asked about on its own,
as for a new certificate.

### App settings

**Appearance**:
as the phone, light or dark.
It sets the list, and every server's page whose own appearance
(My settings) is "as the system".

### The server on the phone

The phone can be a Massimo server itself:
it talks to the Cube directly, with no box in between.
That takes two apps:

- **Massimo**, the app with the list of servers.
  It shows the pages of every server, the phone's own too,
  and is where you choose how that server runs.
  It never talks to a Cube itself.
- **Massimo Server**, an add-on to it, which runs the server on the phone,
  keeps its data and asks Android for what the server needs.
  Its one screen says whether the server runs,
  switches it off while it does, and opens Massimo.

The add-on is optional:
without it the app is a client of the servers in its list, as it always was.
It is built for 64-bit ARM phones alone,
and the app from Google Play does not offer it.
Massimo shows the card **Run the server on this phone**, under the list,
where Massimo Server is installed or the phone can have it.
While it is not installed, **Get the add-on** on the card opens the page
to download it from.
Install Massimo and Massimo Server from the same place
and update them together: the app talks only to an add-on signed as it is.
The card says so where the add-on is older or newer than the app,
and where it does not answer.
Where Massimo Server on the phone is not signed as the app is,
the app does not use it:
to use it, remove it, which loses what it holds,
and install both from the same source.

Before the server runs for the first time,
the card asks you to create its **owner**:
a name and a password, typed twice, with which you sign in.
The server never runs without one,
so that nobody can claim it before you do.
Where you chose a mode and no owner was made,
**Create the owner** on the card does it.

With the add-on in place the card chooses how the server runs:

- **Off, the app is a client only** (the default):
  nothing runs, no notification shows, and nothing is asked of you.
- **While the app is open**:
  the server runs while Massimo is in front.
  It stops when you leave the app or the screen goes off,
  so that the Cube is free again.
  No notification shows, and no server keeps running.
- **Always, in the background**:
  the server runs all the time, in the background,
  with a notification that stays.
  The card asks you first; then Massimo Server opens,
  and Android may ask you to allow its notifications
  and to leave it out of battery saving.
  If you say no, the card says what is missing: without them Android may stop
  the server in the background, or not show its notification.
  Where the server is not running in the background yet,
  **Finish setting up** opens Massimo Server again.
  **Start when the phone starts** starts it with the phone.

The card says whether the server runs, starting or stopped, and why where it stopped.
**Open this phone's server** opens it:
the first time it adds it to the list as **This phone**, then opens it like any server.
Turn the mode to **Off** and the Cube is free; the app is a client again.

**Forgot the password** on the card sets a new password for a user of the server
on this phone, and ends that user's sessions.
Switch **Also turn off the second factor** where the user has lost it too:
the next sign-in then asks, with the new password,
for the one-time code the card shows once.
If that code is lost, set the password once more with the switch on:
the card shows a new code, which replaces the lost one.

**Maintenance mode** on the card shuts this phone's server to everybody,
you included, for example after an incident:
nobody can sign in, apps and integrations are shut out,
and programs that reach a Cube through the server are cut off.
The heating goes on by its programmes.
The card asks you first.
Switch it off on the card to end it; there is no maintenance key,
and the server's own pages only say that the mode ends in the app.

**Other devices may connect** (in both modes that run) opens the server to the LAN.
It speaks TLS with this phone's own certificate authority:
another phone adds it by its link,
which is under **Info** in the settings of this phone's entry in the list
(**Add to the Android app**), once you have signed in to the server there.
Another phone's app can also find the server in its list under **On this network**,
or take its address in the Add form.
It then asks you to sign in there: a user's name and password confirm
that this is your server,
and **I sign in another way** takes the link or a fingerprint instead.

On this phone itself the server is **This phone**,
and it is not added a second time:
while it runs, **On this network** leaves it out,
and its link, its QR code or its address asks whether to open **This phone**.
An entry of it that you added before at its network address
is what these open, under its name and still signed in:
the app reaches it inside the phone from then on,
with or without Wi-Fi.

What to know:

- **A Cube takes one connection at a time.**
  While the phone's server holds it,
  nothing else reaches that Cube directly: not another app, not a box.
- **Every app on the phone can reach the server** at `127.0.0.1`,
  the phone's own address, not the app's.
  Only its sign-in protects it.
- **Whoever holds your phone unlocked can reset any user's password**,
  yours among them, with **Forgot the password**,
  and turn that user's second factor off.
  The same person can switch the **Maintenance mode** on and off.
  The app asks for no screen lock first.
- **The phone's own server is plain HTTP** at `127.0.0.1:8099`,
  so the app keeps no login for it:
  you sign in with your password, and the notices of plain HTTP apply.
- **A lost phone loses the server**, and so does removing Massimo Server.
  Its data stays on the phone, in that app, and Android's backup leaves it out:
  the server, its users and its key are gone with it.
  The app cannot save a backup file yet, so a backup works only through
  a backup target, which you set up in the server's own pages:
  open this phone's server, sign in as its owner,
  and under **☰** → **Maintenance** → **Server backups**
  add a key (**Keys**) and a target (**Targets**)
  of the kind **SMB share** or **S3-compatible storage**.
  Without a key the server makes no backup.
  It makes one each night while it runs,
  so with **While the app is open** only if the app is open then;
  **Back up now** makes one at once.
  A target that is a directory of this phone is lost with it.
  The server's users and their sign-ins cannot be restored from such a backup
  on a phone.
- **A file you choose takes the app out of the front.**
  Uploading a backup or reading a key from a file opens the phone's file picker,
  which is another app's screen.
  With **While the app is open** the server then stops a moment later,
  in the middle of what the file was for:
  paste the key instead of reading it from a file,
  and use **Always** for what needs a file.
- A phone may stop a server that runs in the background to save battery:
  Massimo Server asks to be left out of it for **Always**,
  and the card says where it was not.
  With the screen off for a long time, whether the Cube's connection holds
  is not yet checked on a phone: it relies on that exemption.
  A connection lost with the screen off is a known open point of this version.

## The login by fingerprint in the app

The Massimo app for Android can sign you in to a server with your fingerprint,
so that you type your password once.

### Turning it on

1. Open the app and choose the server.
2. On the sign-in form, switch on **Enable login by fingerprint**,
   then sign in with your name and password as usual.
3. The phone asks for your fingerprint.
   Touch the sensor.

The app now keeps a key for you on the phone, locked by your fingerprint.
If you cancel the fingerprint, you are still signed in,
and the form offers **Try again** or **Sign in without it**.

The switch shows only where the phone has a fingerprint enrolled.

### Signing in

The sign-in form's row of the ways to sign in, **Password** and **API key**,
starts with the fingerprint, **Login by fingerprint** for your name.
Touch it and then the sensor.

On the list of servers, touching a server with a login by fingerprint
asks for your fingerprint, or your PIN, and opens it signed in,
without the form.
If you cancel, the server opens at its sign-in form,
where the fingerprint, your password and an API key are all offered.
**Sign in another way…** in the server's **⋯** opens that form at once,
without asking for the fingerprint.

Your password still works as before.

### The login is bound to the phone

The login the app keeps is bound to the phone: the phone makes a key of its own
that never leaves it, and the server knows only the part that checks it.
Every request of the login, and of a session made from it, carries a signature
of that key.
A key or a session copied off the phone,
from a browser's tools or from a network where the connection is not protected,
is worth nothing anywhere else:
the server answers it as it answers a key that has ended,
**missing or wrong token**, and says nothing that tells whether the key is live.
Under **My profile**, the phone's key says **bound to its phone**,
and where a copy was tried, **last refused <time>, from <address>**,
the address the copy came from.

- A key bound to its phone holds no list of addresses,
  cannot manage other users, and takes no new secret:
  the app renews it by keeping the login anew.
- The server's settings in the app say **Bound to this phone** for such a login.
  A login kept before the app could bind says **Kept before binding:
  the next sign-in binds it**: the first time you open the server,
  the sign-in form asks for your password once, and keeps a new,
  bound login in its place; the old key is ended at the server.
  With the form's switch turned off, the old login is forgotten, none is kept.
  A server that cannot bind says **This server cannot bind the login**,
  and the login stays as it was.
- A login that is bound is not renewed in place: to keep a new one,
  forget the login in the server's settings and keep it again.
- If the screen lock is turned off, or the phone takes the key back,
  the login is gone from the app, as after Forget login,
  and its key is ended at the next contact with the server.
  Sign in with your password and keep the login anew.
- The binding needs no fingerprint of its own:
  the fingerprint is still asked as the server's setting says,
  to keep the phone in another's hand out;
  the binding keeps a copy off other devices.

### The phone's clock

The phone signs for the server by the server's own time,
which it learns from the server's answers,
so that a phone whose clock is wrong still works.
If the server finds the phone's time for it more than 30 seconds off even so,
the app says by how much, and whether it is ahead or behind:
**This phone's time for the server is … s ahead of the server's clock.
Try again.**
Try again, and if it stays, set the phone's clock to automatic time.

### When the fingerprint is asked

Each server's settings, on the app's list of servers (**Settings** in the server's **⋯**),
say when the app asks for your fingerprint:

- **each time the app comes back**:
  whenever you return to the app, it is covered until you touch the sensor;
  the page is as you left it.
  Opening the server from the list asks each time too,
  and going back to it from the list shows its sign-in form.
  The phone also keeps no picture of the page in its list of recent apps.
  On Android 12 and older, this also blocks screenshots of that page;
- **when the app starts** (the usual choice):
  each time the app is started anew;
- **only after a logout**:
  you stay signed in until you log out,
  and the fingerprint is asked on the sign-in form only.

Logging out ends the session on this phone only.
The key stays, so the next sign-in can again be by fingerprint.

### The PIN, and a new fingerprint

- On **Android 11 and later**, the phone also accepts your screen lock's PIN
  in place of the fingerprint.
  Because the PIN opens the key too, enrolling a new fingerprint keeps it.
- On **Android 8 to 10**, only the fingerprint opens the key.
  Enrolling a new fingerprint ends it,
  and the form asks for your password again.
- On every version, turning the screen lock off ends the key.

The app keeps one key for all its logins, behind your fingerprint,
so that one fingerprint opens what a step needs: keeping a login,
signing in, turning one off, or Forget all.
When that key ends, every login by fingerprint ends with it,
and the app removes each key at its server the next time it signs in there
as the same user.

### Not encrypted

A server reached over a plain `http://` address has the badge **http**
in the list: anyone on the way can read what you send there,
your password too.
The app adds a new one only where you type `http://` in front of its address,
and asks first: **Add without encryption**, or Cancel.
Without the `http://`, it says that the server answers only without encryption,
and adds nothing.

Over a plain `http://` address, at home too,
the app neither keeps a login by fingerprint nor sends the key of a kept one.
The sign-in form then says so
and offers the other ways to sign in, without the fingerprint.
A server whose certificate authority the app knows
is never opened over plain `http://`.

### Forgetting a login

- **Forget login…**, in the server's settings on the app's list of servers,
  removes the key at the server,
  signs you out there and forgets the key on the phone.
  Where the app is signed in to that server it needs nothing more;
  where it is not, it asks for your fingerprint once.
- **Forget all stored credentials**, in the list's ☰,
  does the same for every server with a login by fingerprint,
  one after the other:
  it asks for your fingerprint once,
  for all the servers the app is not signed in to.
  A login kept by an older version of the app asks once more for itself,
  until you forget it or keep it again.
  If you cancel the fingerprint, it asks no more,
  and those keys stay valid at their servers (below).
  Its message names the servers where a key stays valid.
- **Remove server…**, in the server's **⋯**,
  forgets its login by fingerprint first, as Forget login does,
  or signs the app out there, then forgets everything the app kept for it.
  It says so before, and warns where a key or a session of the phone is still valid there;
  afterwards its message names any key or session that stays valid,
  to revoke under My profile.

Where the server refuses the phone's key (it was revoked,
has ended or was given a new secret elsewhere, and the app cannot tell which),
Forget login says only that the login is forgotten on this phone and the app signed out.
Forget all says nothing more of it,
and the server's settings show no line for it.
Remove says one line: if the key is still listed under My profile at the server,
revoke it there.
Where the server answers that the phone's key may not revoke itself (a key held
to addresses the phone is not on, or of a disabled user),
Forget login ends the key at once with its revoke code;
if the server does not answer,
the app ends the key the next time it reaches the server.

The next time you sign in to that server as the same user,
and the key still works, the app asks once whether to revoke it,
and says who gave it a new secret, when and from where.
This holds too for a key that Forget login could not end because the server gave no answer,
if it has a new secret since: the server's later answer proves no revoke.
Revoke ends it, and Keep leaves it as it is,
and you can revoke it later under My profile; if you dismiss the question,
it comes again at the next sign-in.
A key that was revoked or has ended is not asked about.

When Forget login or Forget all cannot remove the key at the server (it does not answer,
or you dismiss the fingerprint), the phone forgets the key all the same,
and the server's settings say that a key of this phone is still valid there.
Where the server did not answer,
the app ends the key the next time it reaches the server,
and says so in the message and on the key's line;
Remove does the same for up to 90 days after the server left the list,
wherever the app finds that server again;
so do they where the phone no longer opens its login,
or where you trusted a new certificate for the server.
Remove names such a key in its message instead,
since the server is gone from the list.
The next time the app signs in to that server as the same user,
it removes the key there by itself.
A login kept by an older version of the app does not know its key's number
until it is used once; where such a key cannot be removed,
the message says it is still listed at the server, under My profile.
To remove it at once, use **Show in My profile**,
or open **My profile** → **Sessions and keys** in the web UI:
the key carries the phone's name and "login by fingerprint",
and in the app the key the phone keeps says **this device's key**.
Every row there shows its id, and a server's settings in the app
name the id of the key its login by fingerprint keeps,
so that you can tell which row is which.
**Revoke** removes it, and the phone's session with it.
Do the same if you lose the phone.

### Moving between servers

**Select server**, last in the sign-in form's ☰,
at the end of the Cube choice in the header, and in the ☰ after
**App settings** and **This server's settings**, just before Sign out,
and **Cancel**, left of the sign-in form's **Sign in**,
take you back to the app's list of servers.
You stay signed in where you were; the list shows where.
**Sign out** on a server's page signs you out there and takes you back to the list too.

The sign-in form names the server above its title: its name, its address,
and ⓘ, which shows the server's instance id and its certificate's fingerprint;
touch either, or its copy icon, to copy it.
On a server without users, the form that creates its owner gives the command
that does it on the server's box, `massimo user add`, on a line of its own:
touch it, or its copy icon, to copy it.
A new password is typed twice; one eye shows and hides both,
and the second field turns red, with a line under it, while the two differ.
Submitted so, the form says it there only and puts you in the second field.

## Maintenance mode

Whoever runs the server can put it into maintenance mode,
for example after an incident.
The page then shows a **Maintenance mode** card instead of the sign-in:
nobody can sign in, and no change is taken.
The heating goes on by its programmes.
Wait; the page returns by itself once the mode has ended,
and you do not have to sign in again.

The card takes the **maintenance key**,
which the person who switched the mode on was shown once.
With it you are in as the user it was made for,
under a banner **Maintenance mode.**;
**Switch off** on the banner ends the mode.

An owner can switch the mode on under **☰** → **Maintenance**,
in the card **Maintenance**, with **Switch on**.
The page asks first, then for your password.
Tick **keep the Cube proxies open** where programs on your network that reach a
Cube through the server are to go on; else they are cut off with the rest.
The page then shows the maintenance key **once**:
copy it and keep it as you keep a password,
since without it the mode ends only on the server.
**Enter with the key** takes you in with it.
Do not close or reload the page before you have copied the key.
If the page is reloaded, the tab is closed, the network drops,
or somebody signs out or in in that tab before the key is copied,
the mode is on, nobody holds the key,
and it can only be ended on the server.
Once it is ended there, the page loads itself anew and the key goes.
Your sign-in, like everybody's, waits until the mode has ended.
The server on a phone has no such switch on its pages:
it is on the app's card (above, "The server on the phone").

## When all passwords were removed

After an incident whoever runs the server can remove every password.
For 14 days the sign-in says so:
**All passwords were removed on <day>. Ask for a one-time code.**
Ask an owner or a manager for one,
sign in with it under **OTP** and choose a new password.
A second factor you had stays.
An account linked at a sign-in provider signs in as before.
They make it on the page once the server is open again;
it is good for seven days.
An owner who has no other owner to ask, and no linked account,
asks whoever runs the server.
Where every API key was ended too, an app's login by fingerprint
and an integration stop working:
sign in again in the app, and have the integration connected again.
Whoever may see the audit log is also warned under **☰** → **Maintenance** →
**Server backups**:
a backup made before that day restores no password.
The warning goes once somebody settles its alert in the **Log**.
Your RTs and WTs go on by their week programmes meanwhile.

## Restoring a Cube

A Cube's backup, one the server keeps or a file, is restored under
**☰** → **Cube settings** → **Backup and restore**
(**Restore…** in a backup's **⋯**, or **Restore from file…**).
The page first shows what would be sent and what it costs of the Cube's
hourly radio budget, and sends nothing until you say so.

A restore may take a while.
Where the budget runs short it waits and goes on by itself,
also after a restart of the server, and you may leave the page.
While it runs you cannot rename, change rooms or pair until the devices
are moved, nor change settings until it ends;
temperature and mode can still be changed.
The box shows each step, and others who see the Cube's backups see it too.
**Abort** stops it: what was sent stays on the Cube.
Once it is over, the box says which devices are not in their planned room
and what was not sent.
A device that a move may have left in no room is named first.
**Retry** sends the rest and puts such a device right,
and **Restore the backup from before** takes the Cube back towards
how it was before the restore.

## At home, in a browser

A browser that shows the server at its public address may lose it,
for one where the internet is down and you are at home.
The sign in the header's pile then turns red,
and its list offers **Open at home address**,
where the server knows its address in your home network.
It opens the server there in a new tab.

That tab asks **Continue as <your name>?**
**Continue** takes your sign-in along:
you are signed in at the home address,
and signed out in the page you came from.
**Cancel** takes nothing, ends the key the tab came with,
and you sign in as usual.
The home address keeps your sign-in like any other,
until you sign out there.

Your browser may warn that it does not know the certificate
of the home address.
Do not just click past that warning:
have the box's certificate installed in your browser or your system first
(the administrator gives it to you, [ca.md](ca.md)),
and only then continue.
Whoever answers at that address after a click past the warning
could use your sign-in.
The new tab's address carries a one-time key for the sign-in
for a moment, which your browser may keep in its history;
it works once, and for four hours at most.

If the tab says that the handover no longer works,
the key was used, replaced or too old, or your password changed:
sign in as usual.
The app does all this by itself and needs none of it.
