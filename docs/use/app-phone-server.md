# The server on the phone

How to run a Massimo server on an Android phone, and what to know first.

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
Where Massimo Server is installed or the phone can have it,
Massimo has the card **Run the server on this phone** in three places:
on **Add server** until the server is switched on,
on the app's **Settings** page,
and, once the phone's server is in the list, in that server's
[settings](app-servers.md#a-servers-settings), under the tab **Server**.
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

**Delete the server's data** on the card, on the **Settings** page
and under the tab **Server**, starts the phone's server over.
It shows while the mode is **Off**.
The card asks first:
the users, the settings, the history, the certificate authority
and the backups kept on the phone are gone for good,
and the app removes its entry **This phone** with its stored login.
Other devices have to add the new server again.
An entry of this server that you saved under a network address alone goes too.
Where a server answers at that address, as a box with a copy of the phone's data,
the app removes the entry as **Remove** does: its session and stored login end there.
One without this server's certificate, as one saved over plain HTTP,
stays in the list: remove it there.
Where the app says that not all of the data could be deleted,
press the button once more.

**Maintenance mode** on the card shuts this phone's server to everybody,
you included, for example after an incident:
nobody can sign in, apps and integrations are shut out,
and programs that reach a Cube through the server are cut off.
The heating goes on by its programmes.
The card asks you first.
Switch it off on the card to end it;
there is no [maintenance key](web-start.md#the-maintenance-card),
and the server's own pages only say that the mode ends in the app.

**Other devices may connect** (in both modes that run) opens the server to the LAN.
It speaks TLS with this phone's own certificate authority:
another phone adds it by its link,
which is under **Info**
in [the settings](app-servers.md#a-servers-settings) of this phone's entry in the list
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
An invitation's link to it asks whom it signs in,
and opens **This phone** at the invitation.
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
- **The phone's own server speaks TLS** at `127.0.0.1:8099` too,
  with this phone's own certificate authority, which the app trusts by itself.
  You can keep your login by fingerprint there as at any other server.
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
