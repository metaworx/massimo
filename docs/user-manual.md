# User manual

How to use Massimo, for the people who live with it rather than run it.
The first chapters cover the app: its list of servers,
and its login by fingerprint; more chapters follow.
The web UI's pages are described in [ui.md](ui.md),
and how the apps work inside in [app.md](app.md).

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
- **Add server…**, which shows the card to add one:
  the servers the app finds on your network, and a field for an address.
  The card closes once a server is added, or with **×**.
  While the list is empty, the card is always there.
- **Sign out of all**, which signs the app out of every server; it asks first.
- **Forget all stored credentials**,
  where a server keeps a login by fingerprint; it asks first,
  and forgets every such login (below).
- **App settings**, below.
- **Exit**, which closes the app as swiping it away from the recent apps does:
  the sessions it held only in memory end at the next start.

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
  which the server's **System settings** → **Maintenance** shows as its node.
  While the server does not answer, the id the app saved,
  and that the version is unknown until the server answers.
- **Certificate**, for a server reached over `https://`:
  who it is for and who issued it,
  its names, its validity, its SHA-256 fingerprint,
  and since when the app trusts it:
  since you compared its fingerprint when you added the server,
  or because a certificate authority the phone knows signed it.
  For a server with a certificate authority of its own box,
  it shows the fingerprint of that authority's key,
  the line "box CA key" of `massimo tls show`,
  and what the authority may sign for.
  While the server does not answer, it shows what the app trusts.

### How the app knows a server

A box signs its server's certificate with a certificate authority of its own.
When you add such a server, the app asks you to compare the fingerprint of
that authority's key with the line "box CA key" of `massimo tls show` on the
box, once.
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
and the server proves the address with that key:
at an `http://` address you sign in on the page yourself,
and signing out or revoking a key from the app
needs the `https://` address.
A certificate the phone does not trust,
the box's own in your home network for one,
is not accepted by that key, and the app asks you nothing there:
it says that the certificate is not proven to be the server's.
Use the server's public address, or remove the server and add it again at its
home-network address, where you compare the fingerprint of the box CA key
as when you add a server, and add the public address under Connection in
its settings.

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
remove the server in the app and add it again,
or open it in your home network and trust the box's certificate there.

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

Over a plain `http://` address outside your home network,
the app never sends the key: anyone on the way could read it there.
The sign-in form then says so and offers your password only.
At home, on the local network, plain `http://` works as usual.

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

## A device's lives

Massimo remembers each device by its serial, from the day it is paired.
Its **life** is the time between its pairing and its removal from a Cube,
or until you move it and say that a new one starts.
The log and the history belong to the life they were written in,
so that a device that left a room does not take that room's past along,
and a device that was factory-reset and paired again can pick up where it was.
The exact rules are in [api-v1.md](api-v1.md), "Device lives".

### Moving a device

On a room's **Devices** tab, once you choose another room for a device,
**Its life** appears under the room.
**Keep its life** is chosen: the device stays the same one and its history goes with it.
**Start a new life in the new room** ends its life in the room it leaves
and starts a new one in the new room; what was logged before stays with the old room.
The question you answer before Send names the choice.
If the move went through but the new life did not start,
the result line says why and the device's form offers **Start the new life**,
which starts it without a second move.
The server remembers the failed move only until it restarts or the device moves again;
after that the offer answers that it no longer knows the move,
and the way to a new life is to move the device back with **Keep its life**
and then again with **Start a new life in the new room**.

### A device that was here before

When a device you pair again was a device of this Cube before,
the pairing's card asks whether it was here before:
**Continue its life** takes up its old life,
**It is a new device** keeps it as a new one.
It does not matter until you answer; nothing is lost either way.

### A device that replaces another

A new device that takes the place of one that is broken or gone is told so,
either by **It replaces a device…** on its pairing card,
or later by **Replaces…** in its ⋯ menu.
A device replaces only a device of its own kind on the same Cube:
the two radiator thermostats count as one kind,
and wall thermostats, window contacts and eco buttons are each a kind of their own,
so that a radiator thermostat never replaces a wall thermostat.
The page asks Massimo which devices this one may replace and lists them with their state:
**active** ones, still in the Cube's list,
**hidden** ones (one on the hidden list that is still in its room is listed
as **hidden, still in its room** and treated as an active one),
**ended** ones that left the Cube or whose life ended,
and **no longer paired** ones, whose removal stopped halfway.
One that another device replaces already is not listed.
Both entries need the capability to change the house's structure;
neither needs the repairs'.
For an active device, or a hidden one still in its room,
choose what happens to it:
**Take it out of its room**, where it stays paired in room 0,
or **Remove it from the Cube**.
Neither is chosen for you.
Massimo then shows what it would send and what that costs,
the name the new device takes and the room it moves into,
and asks a warning question before it does any of it:
both choices end the replaced device's life.
Change the choice and the preview is read again and the question asked again.
A device that is no longer paired can only be removed from the Cube,
which completes its removal.
For an ended or a hidden device there is nothing to choose:
Massimo shows at once what it would send, the name the new device takes
and the room it moves into where the replaced device had one on this Cube,
and asks before it does it, as for an active one;
a hidden device's life ends with the replacement, so that question is a warning,
while an ended device's is a normal question.
The devices offered are those of the same kind:
the two radiator thermostats count as one kind,
and the wall thermostat, the window contact and the eco button one each.
They include ended and hidden devices of other Cubes that Massimo keeps,
but not one that is still active on another Cube,
and not the device the new one replaces already.

**Restore settings**, in the same menu and for a role that may configure,
copies the settings of the device whose life it continues or replaces
(its temperatures, valve settings and week programme) to the new one,
after the same kind of preview.
It stays greyed, with its reason, for a device that is no thermostat,
for one whose life still waits for your answer
(see "A device that was here before"),
and for one that neither replaces another device nor continues an earlier life,
since there is no source to restore from.

**Life history**, in the same menu for every role, lists the device's lives
on every Cube Massimo keeps, the oldest first:
the life's number, its Cube, when it started and ended, its room,
and whether it replaces another device,
was replaced by another and how,
or is a re-pairing that an earlier life continued or that still waits for your answer.

### A replaced device that came back

A device that a replacement took out of its room, or that was hidden,
may be seen again.
It starts a new life, and the log raises the alert **replaced device back**,
which says how it was replaced and the room its successor took.
**Move it…** on the alert opens the device's move form in its room;
put the device into a room other than that one, or settle the alert by hand.

## Names in other languages

A room, a device, an apartment and a role has one name, and can also have a name in
each language you choose. The owner, or a user whose role holds `settings`, lists the
languages in **System settings → Maintenance → Languages for names**; none are listed
to begin with, and then no name field shows anything more than its name.

Where languages are listed, a name field has a button under it, **Translations: 1 of 2**
(the languages that have a name, of the languages listed). It shows a row for each
language, with its code and a field; type the name in that language and save the form
as usual: the name goes first, then each translation you changed. A translation is
shown to everyone who reads the page in that language (a user's own language setting
decides, then the browser's); anyone else sees the name that has no language of its own,
else the name the field itself holds. **Delete** beside a row removes that translation
after asking, so that those who read the page in that language see the other name again;
a field cannot be emptied, only deleted. Taking a language off the list hides its row
but deletes nothing: its names come back if you put it back.
A translation is only a name the server keeps: the Cube is never sent one, and a room's
or a device's own name, the one the Cube holds, is what the name field itself edits.
You need the capability for the thing you rename: `rename` for rooms and devices,
`apartments` for apartments, `roles` for roles; without it the button does not show.

## Apartments

An apartment groups rooms of your Cubes under a name and a short key, and lists
the users who stay in it, from date to date.
The owner, or a user whose role is given the capability `apartments` (no role has
it to begin with), sets them up in **System settings → Apartments**, which only
such a user sees.

**Add an apartment…**, in the card's ⋯ menu, takes a key (lower-case letters,
digits, `_` and `-`, starting with a letter), a name and, if you like, the
apartment's own **Time zone** (a name such as `Europe/Zurich`, or an offset such as
`+01:00`; left empty, the apartment uses the server's zone, which you set in
**System settings → Maintenance → Time zone**).
Open its panel to change them, to add rooms with **Add a room…**, which lists
the rooms of every Cube under that Cube's name (greyed for a role that may not
read the Cubes: it still sees the names of the rooms in the apartment), and to take
a room out.
A room that no longer exists (its room or Cube was removed, or a restore left
it out) is marked **lost**, and the apartment says so on its card until you take it out.
**Remove**, in the apartment's ⋯ menu, asks first: its rooms leave it,
and the stays of its users keep their dates.

**Stays** are the dates a user stays in an apartment.
The date and time fields are the apartment's local time, in the zone named
beside them, the times starting at 15:00 and 11:00 so that one guest can leave and the
next arrive on the same day; a date left empty means no start or no end.
A stay is kept as the local time you typed: if you change the zone, the stay keeps
its date and time on the clock and moves in real time.
Use a zone that names a place, such as `Europe/Zurich`: UTC, a fixed offset or a short
name such as CET names no place, so the server cannot know the place's rules, summer
time among them, and the log says so as a warning.
Where the zone does not fit the Cube's own time-zone rules (a Cube set to CET/CEST in
an apartment whose zone is `Asia/Tokyo`), the apartment shows a warning naming the Cube
and its rules.
A stay takes effect as soon as it is saved: the guest sees the apartment's
rooms from its start and its log only from the moment the stay was saved, and a
shortened or ended stay ends the guest's page at once.
The rules are in [api-v1.md](api-v1.md), "Apartments".

### Looking at an apartment's rooms

A user with the capability `apartments` (and `read`) sees the apartments
in the Cube choice in the header, in a group **Apartments** after the Cubes.
Choose one, and the page shows its rooms in place of a Cube's,
the rooms of every Cube it holds side by side as tiles,
with the House tile above them for the apartment.
They work as a Cube's do: set a temperature, choose AUTO or MANU,
Eco, Comfort, Holiday, Boost, lock and unlock the thermostats and,
where your role may configure, open a tile's cog
for its **Temperatures** and **Week programme**.
The page remembers your choice, an apartment or a Cube,
and shows it again when you reload.
If the apartment is removed, or you are no longer allowed to see it,
the page goes back to the Cube you chose before.

Some things stay in the Cube's own view, which you reach by choosing the Cube:
deleting a room, **Wake up**, **Repair…**, renaming a room,
a device's New batteries, its replacement, its settings restore and its history,
the **Devices**, **Room** and **Copy** tabs of a tile's cog,
and the devices that are in no room.
The header's Cube information (its clock, its radio budget and its problems)
still shows the Cube you chose last, and the log follows it too:
its live lines, a pairing you start on it and its notifications
reach you while an apartment is shown, as they do in its own view,
and the log's device choice lists that Cube's devices.
A Cube whose link dropped keeps what the server last had of it,
and its rooms are listed;
only a Cube that is not served, or that the server has not read since it started,
shows none.

### What a guest sees

A guest is a user with a stay of any date in an apartment,
or whose role has the guest flag (the built-in **guest** has it),
or who was made by a guest, whose own stays then bound it.
It needs no `apartments` capability to see its apartment, but it does need `read`.
The page never offers it the list of all apartments: it is shown its own.

- **One apartment.**
  A guest with one current stay lands in that apartment when the page opens,
  and sees its rooms as in "Looking at an apartment's rooms".
  The Cube choice lists that apartment alone, under **Apartments**.
- **Several apartments.**
  A guest with stays in more than one apartment at once
  is asked **Choose your apartment**, with a button for each.
  The page shows the one it chose last, and again after a reload,
  as long as it is still the guest's.
- **No current stay.**
  A guest between two stays, or before its first, is told
  **You have no current stay.**
  If a stay is coming, the notice says in which apartment it is
  and when it starts, in the apartment's local time.
  **Show my stays** leads to the list.
  A guest that has no stay at all is told it has **no apartment yet**.
- **My stays.**
  On the personal page (☰ → Personal settings), the card **My stays**
  lists the guest's own stays, current first, then the coming ones, then the past ones.
  Each shows the apartment's name, whether it is current, coming or past,
  and its dates in the apartment's local time.
  A stay of an apartment that was removed says **Removed apartment**.
  The list is read-only: whoever set the stays up changes them.
- **The log.**
  The log shows a guest the lines of its rooms written during its own stays,
  those of its earlier stays there too while a stay goes on, never the lines of
  the guest before or after it, of the days between two stays, or of a room
  before the apartment took it in, and none after its last stay.
  A stay made after the fact reads from the moment it was saved.
  The lines show no serial number, no name the Cube holds, no address or
  error text of the house, and no one's name but the guest's own and that of
  the users it made: who else acted is left out.
  The alerts of the log follow the same window.
  A guest settles its own failed sign-ins and those of the users it made.
  It sees the other alerts of its rooms, such as a failed command or
  an unconfirmed write, but cannot settle them:
  they are the house's to settle.
- **When a stay ends.**
  At the end (or start) of a stay the page reads who is signed in again by itself,
  without a reload.
  A guest in an apartment whose stay is over leaves it
  and is told it has no current stay,
  or is put into the one apartment it has left.
  The same happens when the server ends the page's streams because the stays changed.
  A guest may sign in before and after its stay,
  to see its own settings and its stays.
- **At home.**
  A guest reaches the server at home as anyone does:
  its page offers **Open at home address** ("At home, in a browser"),
  and the app learns the server's address in the home network.
  An app that has the server's address at home alone
  may ask the guest whether to use the public one when away from home.
  To that end the server tells a guest its addresses, at home and public,
  and its name in the home network.

### The proxy on a shared LAN

The server's proxy ([proxy.md](proxy.md)) answers the LAN as a Cube does,
so that Home Assistant's `maxcube` and the original software can use it.
It has **no sign-in**: any client on the LAN that reaches it can read
and set every room of its Cube through it,
whatever an apartment's stays allow a guest to see on the page.
Where guests share the LAN, switch it off,
for the whole server or for one Cube.

- **System settings → Cubes**, at the top of the card,
  has **Proxy of all Cubes** (the setting `proxy.enabled`; you need `settings`).
- A Cube's panel there, or **Cube settings**, has **Proxy for this Cube**
  above its fields (you need `cubes`).

Turning either off asks first: the clients connected through the proxy,
Home Assistant's `maxcube` and the original software among them,
are cut off.
Turning it on again asks nothing and starts the proxy where it was,
on the same address.
A Cube's proxy runs only where both switches are on,
and the Cube's panel says which one stopped it.
With the proxy off, the massimo commands (`massimo status`, `backup` and
the rest) try the proxy first and then the Cube itself,
which the running server holds, so they wait or fail until it is on.
Where `massimo serve` is started with `-proxy`, the command line decides:
the switches are disabled, and their line names the flag.

The log's alert **shared LAN** says it where it matters:
it shows while a proxy listens and an apartment has a user,
a stay that is current or coming, so a guest who arrives tonight counts.
It is raised once, when that begins (at the server's start,
when the first user joins an apartment, or when a switch starts a proxy),
and the server settles it itself when either ends:
the last stay over or removed, the user or the apartment removed,
or every proxy stopped.
Whoever holds `settings` may settle it by hand as well;
it then stays quiet while the proxy and the stay remain,
a restart of the server included,
and a new alert comes only after one of them has ended and both hold again.

## E-mail

The owner sets up account mail under **System settings → E-mail**.
Massimo does not deliver mail itself: it hands it to a **smarthost**,
a mail server you have an account at (your provider's, or your own),
which passes it on and signs it with DKIM.

- As **Sender address** give a mailbox somebody reads:
  answers go there, or to the **Reply-to address**.
- Mail that cannot be delivered comes back to that mailbox.
  Massimo does not see it and shows nothing about it.
- The password is stored sealed and never shown again.
  Changing the smarthost, port, connection, user name or CA certificate
  forgets it, so enter it again with the change.
- A change of the smarthost, port, connection, user name, password,
  CA certificate, sender or reply-to address, a lower limit per hour
  or day, and switching mail or the security notices off,
  asks for your password every time: an owner without one sets one first.
- For a smarthost with its own **CA certificate**: whoever holds that authority
  and can answer for the server's name reads the password and every link.
- **Send test mail** sends one message by the saved settings,
  at most five in ten minutes and twenty a day,
  and none while the server's mail limit of the hour or the day is used up.
  It is written in your language.
- A mail from Massimo is written in the recipient's language:
  the one chosen under **My settings**,
  else the browser's at their last sign-in, else English.
- To switch mail off, use **Send mail**, or `massimo mail off` on the box.
- **After a restore of the users**, or of settings with another mail server,
  sender or reply-to address, with mail switched off
  or with another **Security notices** switch, mail is off, so that you can look
  before anything is mailed.
  The card says so and how many mails wait, and the log holds a warning.
  Switch **Send mail** on and save to send them,
  or press **Dismiss** to leave mail off; both ask for your password.
  Until you do one of the two, waiting mail does not get too old.
  `massimo store restore` says so too, with how many mails wait;
  run without a serving server, it also says how many users' addresses
  no longer stand on a provider's account, of which no mail can tell them.
- **Security notices** is a switch of its own, on by default.
  Off, nobody is told of changes to their account;
  all other mail, such as confirmation links, goes on.
  Every owner is mailed when it is switched off and on again,
  and the card and the log say so while it is off.
  Switching **Send mail** off, or changing any other setting of the card,
  mails every owner too, by the settings of before,
  also while the switch is off.
  Changes that asked no password, such as the limits, mail at most 6 a day.
  The log warns where that mail could not go, also after `massimo mail off`,
  and while security notices wait with mail off.

### Resetting a forgotten password by mail

It is off until the owner switches on **Password reset by mail**
under **System settings → E-mail**, which asks for the password.
An owner without a password, who signs in through a provider alone,
sets one first, to switch it on or to take a role back in;
switching it off and leaving roles out need none.
Every owner is mailed when it is switched on or off,
or the roles it leaves out change.

**An account without a second factor is then as strong as its mailbox:**
whoever reads the mail can set the password and sign in.

It needs a server reachable over `https` and working mail.
The sign-in card's **Forgot password?** then asks for a login name or address
and always answers the same, so it tells nobody who has an account.
A link is mailed, valid for 30 minutes and once, only to an account that
has a password and an address confirmed for at least 24 hours.
An address a sign-in provider's account confirmed, kept when that account
stops vouching for it, waits those 24 hours anew.
An account whose role needs a second factor is mailed nothing
until it has one.
Owners, managers and everyone else whose role can manage the system are never
reset this way, and you can leave further roles out.

One account is mailed at most 3 times an hour,
and one address gets at most 3 reset mails a day:
after that none goes to it until the next day, whoever asked,
and where more than three accounts share an address, some get none.
A newer link leaves an older one usable until it expires;
setting the password voids them all.

The new password ends every session and API key of the account;
a second factor stays and its code is asked for.
Wrong passwords typed by anyone do not keep you from the reset,
and it lifts the lock they put on your name.
You are then told by mail, with the linked sign-in accounts, which stay
linked, and owners see a warning in the log.
Without a link the one-time code from your administrator works as before.

### Your e-mail address

Each user gives an address under **☰ → Personal settings → My profile → E-mail address**,
with the current password.
Massimo mails a link to it; open the link, signed in as yourself, within 24 hours.
Until then the address is **not confirmed** and receives nothing else.
**Send again** mails a new link, and the one before still works;
at most three an hour and six a day.
Until an address is confirmed, at most 4 mails a day go to it,
counted over every account that gave it;
where none arrives, check the address and the spam folder,
then try again the next day or ask an administrator.

- A change takes the password again.
  The old address stays in use until the new one is confirmed,
  and then gets the account's security mails for seven days more.
  Change or remove it again within that time
  and the oldest address keeps its seven days;
  one that was in use in between is dropped at once.
  Where you go back to the old address and confirm it,
  the one you leave gets the security mails for seven days in its place.
  An old address only receives security mails:
  it no longer counts as the account's address.
- While a confirmed address and a new one stand side by side,
  **Drop the new address** gives up the new one alone.
  **Remove address** then asks first, naming both.
- **Remove address** takes the password too;
  the account then has no address.
  The removed one still receives the account's security mails for seven days.
  The fold names an old address, removed or replaced, and until when.
- After a change or a removal the old address gets a mail with a link
  that drops it at once, in place of after seven days.
  Open it only if you made the change yourself, signed in to your account.
  If you did not, leave the link alone, change your password
  and tell an administrator.
- While an address is not confirmed, its line says where no mail can go:
  e-mail is off, the server has no public `https` address,
  or the user is disabled or has ended.
- The page a mailed link opens names the address it confirms.
- After a restore from a backup the addresses, the old addresses
  and the time of the last change are those of the backup.
- An owner, or whoever may set a user's password, can enter the address
  for that user under **System settings → Users**.
  Only the user confirms it.
- Where a user signs in through a provider such as Nextcloud,
  the address the provider has verified is taken as confirmed,
  unless the provider's switch for it is off.
  It never replaces an address the user gave.
  Linking such an account while you have no address yet
  takes your password itself, if you have one,
  since your next sign-in through it gives you the address.
  When you remove that linked account, or link another in its place,
  the question asks whether the address goes too, and it does unless you switch that off.
  It also asks for your password, as removing the address does;
  without a password it is refused: set one first.
  An administrator who removes the provider, switches that trust off
  or changes its issuer or client id is asked the same for all its addresses;
  they stay unless the switch is turned on.
  An address you removed stays removed, also when a manager removed it:
  the provider fills none in until an address is set again here.
  With a second factor, this happens only
  where the sign-in through the provider asks for its code;
  a user whose role needs a factor and whose session is limited gets none,
  also after unlocking it, and gives the address here.

### Security notices

Massimo mails you when something changes how your account is signed in to,
or what it may do:

- your password is set, changed or removed,
  an old password's storage brought up to date at a sign-in among them;
- a one-time code is given for you;
- your second factor is turned on, turned off or reset,
  its recovery codes are renewed, a recovery code is used,
  the code entry is closed after many wrong codes,
  or a session is unlocked with a one-time code;
- an API key is made for your account or gets a new secret;
- a sign-in provider's account is linked to yours or removed from it,
  also because the provider itself was removed;
- your e-mail address is changed or removed (to the old address too);
  an address that a further change within the seven days drops
  is told of that change, though it gets nothing after it;
- the sign-in provider's account that confirmed an address of yours
  no longer vouches for it:
  the address was kept as your own
  (a password reset by mail to it then waits a day), or removed
  (told at it too, with until when it gets security mails);
- a reset of your second factor is asked for with your password;
- your old address is dropped by the link mailed to it
  (told at your present address, never at the dropped one);
- your account is disabled or enabled again,
  or its end date is moved later or removed;
- a limit of your account to certain rooms, or one from whoever made it, is lifted;
- your role is changed, or what your role may do,
  also when the role is switched off or on;
- the second factor after a provider sign-in is turned on or off for you;
- an API key of yours is changed so that it can do more:
  usable from more addresses, allowed to manage users,
  kept from the limit on unused keys, or ending later;
- a sign-in provider you have an account at is changed to another issuer or client;
- a session of yours is ended by another,
  or you end all your other sessions and keys
  (not at an ordinary sign-out);
- the server's users are restored from a backup:
  passwords, second factors, keys and addresses are then those of the backup's time;
- your account is deleted.

A notice says what happened, to which account, when,
from which network address and by whom:
a user (or an API key of theirs), or "at a sign-in to this account".
It names an API key by its number and the time it was made, not by its label,
and a sign-in provider by its key, not by its display name.
A login name with a dot or `@` is written with spaces around them
("www . example . com"), so that no mail program makes a link of it.
It holds no password, no code and no link.
If that was not you, change your password
and tell an administrator of the server.
Massimo never asks you by mail to call a number, open a link or send a password.

- Notices go only to a **confirmed** address.
- For seven days after your address changes or is removed,
  the old one receives them too.
- An address that goes at once, rather than staying for seven days,
  gets one last notice of the change that took it.
- You cannot turn them off for your account, and a disabled account
  still gets them. The owner can switch them off for the whole server
  ("E-mail" above).
- One wrong code sends no mail.
- Of one kind you get at most five a day, and twenty a day of the less urgent kinds.
  The password, the address, turning off or resetting the second factor,
  a one-time code in place of the password, a linked account
  and what widens a way into your account (enabled again, more rights,
  a later end, a limit lifted,
  no second factor after a provider sign-in, a key that can do more,
  a changed provider, the old address dropped)
  and a requested reset of the second factor are held by the five alone.
  When a notice is left out, a mail says that more changes followed:
  check your account then.
  It comes once a day,
  and again, at most once an hour, when a notice of the urgent kinds is left out.
- While sending mail is switched off, notices wait, for a day at most.
- A change made on the box's command line (`massimo user …`) sends none;
  a login name is changed there alone.
- After a restore of the users, notices that were still waiting
  in the backup and are less than three days old are sent then.
  Mails with a link are not: ask for a new one.

### A lost second factor

Lost the phone with your authenticator app and the recovery codes?
Sign in with your password, and at the code press
**Ask a manager to reset my factor**.
It is there where the server sends e-mail.
Everyone who may reset your factor and has a confirmed address is mailed
your login name, the time and the network address you asked from;
they reset it under **System settings → Users**, in your user's **⋯** menu
with **Reset 2FA…**, and give you the one-time code in person or by phone.
You can ask once a day, and the page says the same whether anybody was
reached: if you hear nothing, ask them yourself.
If you have a confirmed address, you are told of the request too,
unless security notices are off;
if it was not you, somebody knows your password: change it.

The button is not there if you sign in through a provider or with a
one-time code; ask an administrator in person.
If you are the only one who may reset factors (a sole owner),
nobody can be mailed: turn your factor off on the computer Massimo runs
on, with `massimo user totp <your name> off`.

## At home, in a browser

A browser that shows the server at its public address may lose it,
for one where the internet is down and you are at home.
The sign in the header's pile then turns red,
and its list offers **Open at home address**,
to a guest as to anyone,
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
