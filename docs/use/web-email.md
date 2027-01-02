# E-mail in the web UI

The mails Massimo sends: setting them up, resetting a password by mail,
one's own address, the security notices and a lost second factor.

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
- To switch mail off, use **Send mail**, or `massimo server mail off` on the box.
- **After a restore of the users**, or of settings with another mail server,
  sender or reply-to address, with mail switched off
  or with another **Security notices** switch, mail is off, so that you can look
  before anything is mailed.
  The card says so and how many mails wait, and the log holds a warning.
  Switch **Send mail** on and save to send them,
  or press **Dismiss** to leave mail off; both ask for your password.
  Until you do one of the two, waiting mail does not get too old.
  `massimo server restore` says so too, with how many mails wait;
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
  The log warns where that mail could not go, also after `massimo server mail off`,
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

- After an incident an owner may ask everybody to confirm their address again.
  Yours then shows as **not confirmed**.
  It still gets the account's security mails, and no other mail.
  Should you enter another address or remove it instead,
  it gets them for seven days more, from when the new one is confirmed
  or the address is removed.
  Confirm it again: press **Send again** and open the link, signed in,
  or sign in through a provider that names the address.
  After all passwords were removed you first get in with a one-time code.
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
- everybody's sign-ins, passwords or API keys are ended
  ([Ending everybody's sign-ins](web-maintenance.md#ending-everybodys-sign-ins));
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
Massimo never asks you by mail for a password or a code.
A link in a mail from Massimo only opens your own server's page:
check its address before you type anything.

- Notices go only to a **confirmed** address.
- For seven days after your address changes or is removed,
  the old one receives them too.
- An address that goes at once, rather than staying for seven days,
  gets one last notice of the change that took it.
- You cannot turn them off for your account, and a disabled account
  still gets them. The owner can switch them off for the whole server
  ([E-mail](#e-mail) above);
  the notice of everybody's sign-ins ending goes all the same,
  though to no disabled account.
- One wrong code sends no mail.
- Of one kind you get at most five a day, and twenty a day of the less urgent kinds.
  The password, the address, turning off or resetting the second factor,
  a one-time code in place of the password, a linked account
  and what widens a way into your account (enabled again, more rights,
  a later end, a limit lifted,
  no second factor after a provider sign-in, a key that can do more,
  a changed provider, the old address dropped)
  a requested reset of the second factor
  and the ending of everybody's sign-ins are held by the five alone.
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
