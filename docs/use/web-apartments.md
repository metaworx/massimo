# Apartments and guests

How rooms are grouped into apartments, how a guest is invited and signs in,
and what a guest sees; and the names a room, a device, an apartment or a role
can have in other languages.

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
The rules are in [api-v1.md](../api-v1.md), "Apartments".

The key **events** cannot be given to an apartment;
an apartment that has it already keeps it.

## Looking at an apartment's rooms

A user with the capability `apartments` (and `read`) sees the apartments
in the header's **Apartments** menu, after its entry **Cubes**.
Choose one, and the page, then titled **Apartments**,
shows that apartment's card alone in place of the Cubes' cards,
with the rooms of every Cube it holds side by side as tiles.
The card is always open and has no ⋯;
at its head are the apartment's name
and the modes for the whole apartment.
They work as a Cube's do: set a temperature, choose AUTO or MANU,
Eco, Comfort, Holiday, Boost, lock and unlock the thermostats and,
where your role may configure, open a tile's cog
for its **Temperatures** and **Week programme**.
While settings are being sent to a Cube (a room's Copy, week programmes
or a restore), the settings under the cog and the locks of its rooms
cannot be changed, and the page says so;
setting a temperature and choosing a mode stay free.
The page remembers your choice, an apartment or a Cube,
and shows it again when you reload.
If the apartment is removed, or you are no longer allowed to see it,
the page goes back to the Cubes' cards.
**Cubes** in the menu leads back to them at any time.

Some things stay on the Cube's card,
which you reach with **Cubes** in the menu:
deleting a room, **Wake up**, **Repair…**, renaming a room,
a device's New batteries, its replacement, its settings restore and its history,
the **Devices**, **Room** and **Copy** tabs of a tile's cog,
and the devices that are in no room.
The header's pile still shows every Cube's problems,
and the log still follows the Cube you looked at last:
its live lines and its notifications reach you while an apartment is shown,
and the log's device choice lists that Cube's devices.
Choosing a problem, or opening a room of a Cube from the log or a message,
leaves the apartment for that Cube's card.
A look at a Cube on Cube settings, in the log's **Cubes** choice,
on Week programmes or on Room settings does not:
⌂ shows the apartment again.
A Cube whose link dropped keeps what the server last had of it,
and its rooms are listed;
only a Cube that is not served, or that the server has not read since it started,
shows none.

## Guest roles

A role with the **guest role** switch on (System settings, **Roles**) is a
guest role; the built-in **guest** is one.
Its users are always limited to their apartments: without a stay they see
nothing until they are in an apartment.
Such a role can hold only the capabilities a guest may have (reading,
setting temperatures, locking, its own settings, notifications and managing
guests);
the switches of the others are off while it is a guest role.
Turning the switch on for a role with users asks first and says how many
users then see only their own apartments.
Turning it off gives its users what the role allows, those who have held a
stay staying limited to their apartments, so it asks for your password and
needs every capability the role holds.
A user bound by its maker (made by someone limited to apartments) stays
limited once the flag is off.
A new role can be made a guest role at once.
Who may manage guests gives only guest roles, and only those no wider than
their own.

After an upgrade from a release before 0.22,
the guests you already had see nothing
until you give each a stay in an apartment.
Update the app on phones that a guest signs in on:
while a guest is signed in, an older app can say that another user's key
on this phone was revoked, although it still works.

## Inviting a guest

Who may manage guests (and, unless limited to apartments of their own, who may
also manage apartments) finds **Invite a guest…** in the ⋯ menu of **System
settings → Users**, when signed in (an API key does not do).

Type the guest's name (a login name), choose the apartments and, for each, the
dates of the stay: the times start at 15:00 and 11:00, and a date left empty
means no start or no end. The times are the apartment's local time.
**The code is good for** 1, 7 (the default) or 30 days, or until the account
ends, if you set an end within 30 days.
**Create invitation** asks for your password, once.

The page then shows the links for the app and for the browser, with a QR code to
scan, **Send by mail**, and a copy icon on each link.
These links contain the one-time code, so whoever reads them can use it.
**Link without the code** gives links that hold the name alone, and shows the
code beside them, to pass on another way (by telephone, say).
The card says until when the code is good.
The code is shown only there: once you close the card, it is gone.
The page warns you if the link opens only on your home network, or if a browser
will warn at the server's own certificate (the app trusts it by the link).

Inviting a name that exists does the right thing: a guest who has never signed
in gets a new code, and the old one stops working; one who signs in already just
gets the new stays, with no code. A user who is no guest is refused: add the
stay on the apartment's card instead.

In the users list, a guest with a code says until when it is good.
**New one-time code…** in its ⋯ menu gives a guest who cannot sign in a new
code: it removes the password and ends the sessions, and asks first.
**Revoke** removes a guest whose invitation was never used (no sign-in yet, a
code still good), with its stays; for any other guest the entry is **Remove**.
To keep the user and only end the access, end the stays on the apartment's card,
if you may manage apartments.

## Accepting an invitation

Whoever invites you sends a link, or a one-time code and your user name.

- **With a link:** open it. The sign-in card opens with your name and the code
  filled in; press **Sign in**. Nothing happens until you do, and the code is
  removed from the address bar at once.
- **With a name and code:** on the sign-in card choose **OTP** and type both.
- The card then says who invited you and to which apartments, and asks you to
  choose a password, or to keep using one-time codes.
- **Or use an account you have already:** where the server has a sign-in
  provider, the same step has **Sign in with** *Nextcloud* (or its name).
  You sign in there, come back and confirm **Link** for that account; from
  then on you sign in with it, without a password of this server.
  Stay in the same browser tab: a tab closed on the way, or another browser,
  starts again with your code, which coming back from a provider does not use
  up.
  If it does not work, the card says why and offers to try again, to choose
  a password or to get a new code. The app offers no provider: open the server
  in a browser to use one.
- If someone else is signed in on the device, the page first asks
  **Sign out and accept the invitation?**
- If the code no longer works, ask the person who invited you for a new one.
- **If you have a password already:** the link fills in your name; type your
  password.

## Login names

A login name has up to 254 characters: the letters a to z, digits and
`. _ - @ + '`, starting with a letter or a digit; capitals count as small
letters.
System settings, **Users**, **Login names of new users** (you need
`settings`) can ask that a new name be an e-mail address, or one whose
domain takes mail, which the server looks up.
It applies when a user is added or renamed, to a guest you invite
and to a user a sign-in provider creates; names that exist stay and sign in
as before, and the list marks those that are no e-mail address.
Where a provider creates a user under this setting, the name is its e-mail
address, and no user is made while that name is taken;
its domain is not looked up, since the provider has verified the mailbox.

## What a guest sees

A guest is a user with a stay of any date in an apartment,
or whose role has the guest flag (the built-in **guest** has it),
or who was made by a guest, whose own stays then bound it.
It needs no `apartments` capability to see its apartment, but it does need `read`.
For a user limited to apartments the page is titled **Apartments**
and shows the card of an apartment alone, never a Cube's;
**Cubes loaded at once** (System settings) changes nothing for it.
Such a user has no order of cards to set
and neither of the two pages for all rooms,
[Week programmes](web-programmes.md) and [Room settings](web-roomsettings.md).
The page never offers it the list of all apartments: it is shown its own.

- **One apartment.**
  A guest with one current stay lands in that apartment when the page opens,
  and sees its rooms as in [Looking at an apartment's rooms](#looking-at-an-apartments-rooms).
  The header then has no menu, there being nothing else to choose.
- **Several apartments.**
  A guest with stays in more than one apartment at once
  is asked **Choose your apartment**, with a button for each;
  the header's menu lists them, and no Cube.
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
  The view of setpoint changes (address `#log?setpoints=all`) lists who or what
  changed the temperatures in the apartment's rooms; a change by anyone but the
  guest or a user it made reads **Someone else**.
  **Setpoint changes** in the ⋯ of a room, an RT or a WT lists the last three
  of that room or device, and all of the last hour, in the same words;
  **More …** opens the view of it.
  Other lines of the same moment in the log can show whether that was a person
  using Massimo or another program, but never who.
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
  its page offers **Open at home address**
  ([At home, in a browser](app-servers.md#at-home-in-a-browser)),
  and the app learns the server's address in the home network.
  An app that has the server's address at home alone
  may ask the guest whether to use the public one when away from home.
  To that end the server tells a guest its addresses, at home and public,
  and its name in the home network.

## The proxy on a shared LAN

The server's proxy ([proxy.md](../proxy.md)) answers the LAN as a Cube does,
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
With the proxy off, the `cube` commands (`massimo cube status`, `cube backup`
and the rest) try the proxy first and then the Cube itself,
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
