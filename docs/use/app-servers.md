# The list of servers in the app

The Massimo app's list of servers and a server's settings,
then what a server's page shows you, in the app or in a browser.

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
touching it asks for your fingerprint first
([Signing in](app-fingerprint.md#signing-in)),
and **Sign in another way…** in its **⋯** opens its sign-in form straight away.

## The list's menu

**☰**, at the top right, beside Massimo's logo, holds:

- the app's version: touch it, or its copy icon, to copy it;
  the menu closes, and "Copied" shows at the foot of the screen.
- **Sign out of all**, which signs the app out of every server; it asks first.
- **Forget all stored credentials**,
  where a server keeps a login by fingerprint; it asks first,
  and forgets every such login
  ([Forgetting a login](app-fingerprint.md#forgetting-a-login)).
- **Exit**, which closes the app as swiping it away from the recent apps does:
  the sessions it held only in memory end at the next start.

## Add a server and the app's settings

Above the list are the links **Servers**, **Add server** and **Settings**.
**Add server** shows the servers the app finds on your network,
and a field for an address;
it stays until a server is added or you choose another link,
and it is the first page while the list is empty.
**Settings** are the app's own settings ("App settings", below).

## A server's settings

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
- when the app asks for your fingerprint ([When the fingerprint is
  asked](app-fingerprint.md#when-the-fingerprint-is-asked));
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
  under the kept login ([The login is bound to the
  phone](app-fingerprint.md#the-login-is-bound-to-the-phone)).
- **This phone's time for the server is … s ahead of / behind the server's clock.
  Try again.**, where the server found the phone's time for it off
  ([The phone's clock](app-fingerprint.md#the-phones-clock)).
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
  since you confirmed the server when you added it
  ([How the app knows a server](app-trust.md#how-the-app-knows-a-server)),
  or trusted a new certificate of it since,
  or because a certificate authority the phone knows signed it.
  For a server with a certificate authority of its own box,
  it shows the fingerprint of that authority's key,
  the line "box CA key" of `massimo tls show`,
  and what the authority may sign for.
  While the server does not answer, it shows what the app trusts.

## Another server answers here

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

## App settings

**Appearance**:
as the phone, light or dark.
It sets the list, and every server's page whose own appearance
(My settings) is "as the system".

## Moving between servers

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
it is on the app's card
([The server on the phone](app-phone-server.md#the-server-on-the-phone)).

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
(the administrator gives it to you, [ca.md](../ca.md)),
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
