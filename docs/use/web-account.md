# One's own settings in the web UI

Personal settings: one's profile, settings and notifications.

## Personal settings

☰ → **Personal settings** opens the personal settings,
a page built as System settings is:
its title stays under the header while the page scrolls,
with who is signed in under it (with the role, or the API key and whose it is),
**Sign out** at its right end, which ends the session,
and **Sections** (a bulleted list) beside it,
which lists the page's cards with their icons and brings the one chosen into view.
Where the row is narrow, the button's words wrap and the title stays whole;
below 360 px the button shows its words without its icon, so that **Sections**
stays in the window.
An API key or the server's token is only forgotten in this browser (**Forget key**,
with a key, which asks first, under its button, as ☰'s does),
and an open server says that it is open to everyone and has nothing to sign out of.
The page has three cards, **My profile**, **My settings** and **Notifications**,
each with its icon in its head, that fold as System settings' do;
from 900 px they stand two side by side, and My settings takes the whole width
while its colour editor is open.
A user who has stays in apartments has a fourth card, **My stays**
([What a guest sees](web-apartments.md#what-a-guest-sees)).
The addresses of the pages they were, `#profile`, `#prefs` and `#notify`,
open the page at their card.
The groups inside a card have titles of one look, a muted heading with a line above it
(the part `GroupTitle`; AP Dropdowns v1.3, Block 8):
**Sessions and keys** and **Linked accounts**, Notifications' three groups,
**Appearance** and, on Maintenance, the server backups' three.

### My profile

**My profile** is for a user signed in (not on an open server,
nor with the server's API token).
An ⓘ opens what a group's buttons do, as the settings' ⓘ do:
the one of **Sessions and keys** at the right end of its title,
its text under the title, the others behind the group's last button.
What a change of the card's comes to is said on the line at the card's foot;
a failure also as an error at the page's foot (AP MobileApp, D104-A, F45),
since that line may be out of view on a long card,
as after a Revoke the server did not answer;
the two close as one, by the message's × or the line's,
and a change taken after it takes the message away with the line's failure:

- **Display name**, the name the personal page and the users list show,
  with **Reset** and **Save**, off while it is the one stored.
  What is typed stays when the personal page is shown again;
  left unsaved, the card's head shows the disk, which opens the form,
  and ☰ and its Personal settings carry the mark, as System settings' forms do.
- **Change password**, for a user with a password,
  a fold of the shared kind (`Foldable`: a muted summary and a chevron),
  closed at first, opened by a click or by `#profile?password`:
  the own password, with the current one,
  which a sign-in by OPAQUE proves without sending it;
  the new one is registered by OPAQUE, as every password the page sets.
  A Save with the current one empty says that it is needed,
  puts the focus in it and sends nothing;
  only a holder of `users` whose password is still of version 1 may leave it empty,
  and the page then asks for the password in its dialog.
  Under the new password's fields, a **switch** **End my other sessions and API
  keys**, **on** at every opening, and a line saying that the other devices are
  signed out and that the API keys stop working, except two that stay: the key
  the session was made from and the server's own key from its settings file
  (AP ServerTrust v1.6, Block 18, D70-A).
  It sends `end_others` with the new password, the calling session stays,
  and the sessions and keys of the card below are read again.
  If the others could not be ended, the message says that the password is
  changed and that the user signs in again and revokes them under Sessions and
  keys; it is an error message, which stays until it is closed.
  **Set a password** has the same switch: a session taken over at the home
  address can be one of a user who has no password yet, and the words of
  `session_moved` send that user to the box too.
  A user with keys only, such as the owner made from `MASSIMO_API_TOKEN`,
  has **Set a password** instead, without a current one, and a line saying
  that it lets the user sign in by name in any browser.
  Opened at `#profile?password`,
  as the notice of failed sign-ins links to it (see [Log](web-log.md#log)),
  the form is open and the focus in its first field;
  the address then reads `#profile`.
  Its summary says when the password was last set,
  in a badge beside the title, such as "changed 12/14/2026" on an English page,
  the date in the page's language with its year, the date and time as its tooltip;
  there is none for a password set before the server kept the date,
  nor for a user with keys only (AP UiCleanup, D67-A).
  A change the server takes is said by a message at the page's foot,
  "Password set." or "Password changed.":
  the fold closes with its fields empty and the focus on its title,
  and no line is left.
  A change refused is said on the form's line, the fold open.
  The new password has the rule's line under it,
  and one eye for it and its repetition,
  which is outlined in red while it differs
  ([at the sign-in](web-start.md#password-fields));
  a Save the rule refuses says so there, puts the focus in it,
  and sends nothing;
  a Save where the two differ says so under the repetition alone,
  the focus in it (D118-A).
  **Reset** empties the fields;
  a new password typed is marked as the display name is,
  but kept nowhere but in its field, and gone at a sign-out;
  the current one alone, as a password manager fills it in, is no change.
- **E-mail address** (AP Mail v1.0, Block 6; `Email`, `shared/email.tsx`;
  see [Your e-mail address](web-email.md#your-e-mail-address)),
  a fold of the same kind, closed at first, opened by a click or by `#profile?email`;
  none for a session limited for want of a second factor, which reads no address.
  Its summary says how the address stands, in a badge beside the title:
  "confirmed" in green, "not confirmed" in the warning colour while an address waits,
  none where the user has no address.
  Open, it shows the confirmed address where there is one,
  an earlier one, removed or replaced, that still receives security notices,
  with until when,
  and for an address that waits a line saying that the link in the mail to it
  is to be opened, signed in, within 24 hours, with **Send again**;
  under it, always, a line saying the limit of the mails to such an address;
  where no mail can go, the line says why instead
  (e-mail off, no public address, the user disabled or ended);
  a restored address that waits has no link, and Send again mails a new one.
  Under them the form: the **Address**, the **current password**,
  which every change of one's own address takes
  (a Save or a Remove without it says so and puts the focus in it),
  **Reset**, **Save**, off while the address is the one stored,
  and **Remove address** where the user has one.
  With a confirmed address and one that waits there is also
  **Drop the new address**, which gives up the waiting one alone
  (it names that one, and where another waits by now
  the server refuses, the line says so and the two are read again),
  and **Remove address** asks first, naming both.
  What is typed in the address stays as a draft, as the display name's does;
  the password is the part's own and is never kept.
  The card's line says how it went: that a mail with a link is on its way,
  or that the address is saved and why no mail was sent
  (the e-mail off, no public address, too many for now).
  A user without a password gets a line in place of the form,
  saying that a password is set first.
  A link confirmed in the page's dialog (`signin/MailLink.tsx`)
  has My profile read its user again, so the badge follows without a reload.
- **Second factor (2FA)**, for a user with a password, a second factor or an
  account at a provider, or who needs one (AP SecondFactor v1.14, Blocks 7 and 18),
  a fold of the same kind as Change password that says whether it is on.
  Its summary says where the factor stands, in a badge beside the title
  as Change password's has one: "active" in green where the user has a factor,
  "required" in the warning colour, led by its mark, where the user needs one
  and has none, and no badge else (AP UiCleanup, D73-A, Block 12).
  The badge follows turning the factor on and off without a reload,
  and is there with the fold closed.
  Where the user needs one and has none, a notice above the fold says so.
  Opened at `#profile?factor`, the fold is open and **Turn on** starts by itself;
  where the password is asked and the question is cancelled,
  the fold stays open with its button.
  The recovery codes it shows stay
  where the read of who is signed in fails meanwhile.
  **Turn on** asks for the password first where it was not just entered (D78-B),
  and shows the new secret as a QR code, as a key in groups of four to type,
  which copies, and as an `otpauth` link, **Add to an authenticator app on
  this device** (`factor.openApp`, no product named; a browser opens it where
  an app has registered the scheme, the Android app hands it to Android,
  docs/app.md, "The links a server's page passes on");
  the app's first code turns it on,
  with **End my other sessions and keys** beside it, off at first.
  Where the server wants your one-time code before a setup,
  **Turn on** asks for it first.
  With an account at a sign-in provider, a switch
  **Ask it when I sign in through <provider> too**,
  off at first and greyed while there is no factor;
  switching it asks first, on with a field for a code of the factor,
  off with one where none was just entered.
  The ten recovery codes then show, once, with **Copy**,
  until **I have kept them**.
  On, the fold says since when and how many recovery codes are left, with
  **Turn off** and **New recovery codes**,
  each asking first, under its button, saying what it does.
  The password is asked where it was not just entered, and both take a code
  of the factor (D90-D): where none was entered in the last 5 minutes,
  as at the sign-in or with that password,
  the question has a field for the app's code or a recovery code.
  Where the server can no longer read the factor, a notice says
  that someone who manages users has to reset it;
  after 30 wrong codes, that signing in takes a recovery code
  until the factor is turned off and on again.
- **Sessions and keys**,
  a title with its ⓘ at the right end of its row,
  and under it the fold **New API key**
  (a `Foldable`, AP Dropdowns v1.3, Block 9), closed at first,
  with **Purpose** (what the key is for), the fields below
  and **Create key** inside it:
  **Create key** shows the new key once, in a box above the fold and outside it,
  so that closing the fold hides nothing, closes the fold again
  and gives the focus to the box's **Copy**, the button that had it gone with the fold;
  a refusal leaves the fold open with what was typed;
  its state is kept as the page is shown again and goes at a sign-out;
  an integration's user, offered no new key, has no fold;
  the own sessions and API keys follow, a row each with a line after it,
  read top down (AP Dropdowns v1.2, Block 5):
  its kind, its id (AP MobileApp, D66-A) and a tag such as **this device**,
  with its menu **⋯** at the right end of that line;
  its name; what else it says; and where and when it was last used;
  **⋯** holds what the row offers, **Change…**, **New secret** and **Revoke**,
  and takes the focus back after each;
  **Revoke** signs another browser out without an administrator;
  a session made from a key, as the app's login by fingerprint makes one,
  names the key by its label, and revoking the key ends it;
  a key the phone made bound to itself (AP MobileApp v1.7, Block 22;
  D147-E) says **bound to its phone** on its line, and one whose request,
  or its session's, was refused,
  without the phone's signature or from an address outside a list,
  says **last refused <time>, from <address>** (the key's `bound`, `refused_at`,
  `refused_from`); it has no **New secret**,
  which a bound key does not take (D156-C);
  a key made with another key as the bearer says **made by the API key**
  and that key's label, or its id where the list does not hold it,
  and revoking the maker revokes it,
  the message naming the keys that went with it (AP KeyLife, Block 2, D5-A);
  the session or key the page is signed in with says **this device**,
  the key that session was made from **its key**,
  and Revoke on this device signs out, as **Sign out** does;
  **Revoke** asks first (AP Dropdowns v1.0):
  that whatever uses the key is refused from then on,
  or that whoever uses the session is signed out,
  and, where the list holds keys that key made, how many end with it;
  of this device, of its key and of this device's key it says that revoking
  signs you out here;
  in the app the key the phone keeps for the server says **this device's key**,
  in place of its key where both hold,
  however the session was made (the app's status, `key_id`,
  read again each time the page is shown; D65-A);
  the key that is the settings file's `MASSIMO_API_TOKEN` (`from_settings`) says
  **from the settings file: change or remove it there** and has no ⋯:
  the server refuses its revoke (D86-A);
  under the idle limit (`auth.key_idle_days`, AP KeyLife,
  Block 3) a key's line says **ends … unless used**,
  the date and time it ends unused,
  or **kept while unused** for one kept from it,
  and a key that ended says **Ended** and **unused since …**,
  listed to be revoked; for one who manages its own user (with `users`,
  as an owner, or `guests` where it is a guest itself;
  D7-A) a key's ⋯ has **Change…**,
  which opens a small form in a box under ⋯,
  with the switch **Keep while unused**, **Save** and **Cancel**,
  the two staying in view where the box scrolls,
  but not on the settings file's key, and **New API key** has the same switch;
  a tap outside the box, Escape or a change of page closes it
  and keeps what was typed until Cancel or a save (D7-C):
  it is a settings form, with the disk of one left unsaved,
  and the question before leaving the page lists it;
  while a save is sent ⋯ turns and the box stays, Change… too leaving it open,
  and **New secret** and **Revoke** are off;
  one who manages nobody keeps the limit on its keys,
  and sees the switch nowhere;
  every change of a key asks for the password where the server asks (AP KeyLife v1.3,
  Block 9):
  the dialog **Confirm with your password** ("The password asked again", below),
  the page's own key included;
  the key's line and its Change… show a change the server took
  also where the read that follows fails; a key with an end date (AP KeyLife,
  Block 4) says **ends …** on its line,
  and one past it **Ended** and **ended …**, listed to be revoked;
  **Create key** has the field **Ends**, a date and time, empty for no end date,
  and a key's **Change…** has it too, with **No end**, which empties it:
  every user sets or shortens its own keys' end dates,
  one who manages nobody too (D4-A),
  and one who manages its own user also moves them later or removes them;
  for one who does not, Change… offers no No end on a key with an end date,
  and its field takes no date after it, the server refusing a later one (D10-A);
  the switch Keep while unused beside it only for one who manages its own user;
  Save sends what changed, an end emptied as none,
  and a time that has passed is refused, the message line saying so;
  a date half typed, which the browser reads as empty, is never taken for none:
  Save and Create key then send nothing,
  the message line says that the date is not complete and the focus goes back
  into the field; never on the settings file's key;
  **Create key** has the field **Only from**,
  addresses or ranges separated by commas or spaces,
  empty for anywhere (AP KeyLife v1.3, Block 11, D44-A),
  and Change… has it beside **Ends**, emptied for anywhere;
  a key held to addresses says **only from …** on its line,
  each as a range (`192.0.2.10/32`);
  a list the server refuses is said in the message line, the form left open;
  while Only from is filled,
  Create key and Change… have the switch **Manages other users without the
  password** (Block 12, D26-A, D45-A), off by default,
  its line in the warn tone under it:
  "Whoever controls an allowed address can make with this key a sign-in that
  works from anywhere.
  Give a script its own user with a narrow role.";
  a key so switched shows the badge **manages users** on its line,
  and keeps the switch when its user's role changes later, to owner too,
  doing then what that role may; setting it asks for the password,
  and the server refuses it on a key without a list,
  the message line saying why; a live key's ⋯ has **New secret** (AP KeyLife,
  Block 5; MobileApp.D76-A), for every user on its own keys,
  a key kept while unused for one who manages its own user alone (D10-A),
  which asks first, "A new secret for …:
  whatever holds the key now is refused.
  Keys made with it stay; Revoke ends a key and the keys made with it.
  The new secret is shown once.",
  saying how many such keys the list holds where it holds some,
  **Cancel** closing the question;
  at **New secret** the key gets a new secret, its id and label kept,
  shown once where a key just made is,
  under **The new secret of key …, shown once:**, and copied as that key is;
  every session of the key ends, and the focus is back on ⋯;
  the new secret counts as a use, so the key's line then says it ends unused
  the limit's days after it, its last use unchanged (D12-A, D16-A);
  never on a key that ended, the settings file's key,
  the key the page is signed in with or the key its session was made from,
  nor in the app on this device's key,
  whose kept login would hold the old secret;
  **Create key** shows the new key once,
  and it copies as the page's other strings do (AP KeyLife, D1-A):
  a tap or a click on it, or Enter or Space, copies the key,
  **Copied** showing above it in the page's bubble and said in its status region;
  its copy icon does the same, right after the key's last line.
  Both are named **Copy the key**, not by the key,
  so that neither a screen reader nor the tooltip says it again.
  In the app the list is read once the app has revoked what the last sign-in
  revoked there, the keys and sessions of the phone's left valid (D67-A),
  so that none of them is listed.
  Opened at `#profile?key=<id>`, the page marks that API key's row,
  tinted and outlined in the accent, and brings it into view:
  the app opens a server's page there, as `<server address>#profile?key=<id>`,
  for a key of the phone's it could not revoke,
  the page asking for a sign-in first where it has no session;
  a key that sign-in revoked is not marked, and a message says so.
  The address then reads `#profile`, so that a reload marks nothing,
  and the mark goes once a page is shown again, My profile among them;
  an id that is no number, or no API key of the user's, marks nothing.
- **Linked accounts**, where a sign-in provider is enabled or an account is linked:
  the own accounts at the providers, each with its e-mail or user ID,
  what the provider said of it at the last sign-in (name, user name,
  groups) and when, and the account's **⋯** at the right end of its first line:
  **Link Nextcloud again** for a bound account at an enabled provider
  (below), and **Remove**, last, which asks first
  and is refused for the last way the user signs in (no password and no other
  linked account);
  where the user's e-mail address was confirmed through the account
  (AP Mail v1.0, Block 6), the question holds a switch,
  **Also remove the address … that this account confirmed**, on as it opens,
  with a line under it that a kept address was never proved by a mailed link
  and waits a day before a password reset by mail to it,
  and Yes opens the password's dialog
  ("The password asked again", below), one's own at every time,
  the manager's in a user's panel as any change that asks,
  and a user without a password is told in the line under the card
  to set one first, the account staying;
  a user's panel under System settings (manager) has
  **Change…**, first, for an account no sign-in used yet, whose form floats
  from the **⋯**, and no **Link again** and no **?**, which only My profile has;
  My profile's **?** that explains the group is in the title's row,
  always there (AP Dropdowns v1.7, Block 21, D36-A), and says what linked
  accounts are, how one is linked, and what **Link again** and **Remove** in
  an account's **⋯** do, never removing the last way to sign in;
  where the last account goes and nothing is left to show (no provider is enabled),
  the group goes with it and the focus is on the card's head;
  **Link Nextcloud** under the list for an enabled provider with no linked account
  goes there to sign in and back to My profile,
  which shows the account before it is linked: its e-mail, name, user name,
  user ID and groups,
  and "This replaces your link to …" where the user has one there,
  with the same switch, on, where that one holds the address,
  with **Link** and **Cancel**; an account another user has,
  or one in none of the provider's groups, comes back refused, saying so.
  The app shows no **Link** buttons and no **Link again**, as no provider buttons
  on its sign-in.

### My settings

**My settings**, the page's settings:

Signed in with a role that has the capability `preferences` (manager,
operator and viewer by default),
the settings and your own colour schemes follow you:
the server keeps them for you,
and every browser you sign in on takes them at sign-in,
the first one handing over what it had.
Once the server has your schemes, its list is the list:
a scheme deleted in one browser goes from the others when they next load the page.
The tabs of one browser that are signed in as the same user show at once what is changed in one of them.
A setting is saved as it is chosen, Poll every as its field is left,
and a poll being typed stays when your settings arrive from the server.
A browser tab saves only what you changed in it, a setting or a scheme,
so that one left open does not put back what you changed elsewhere since;
after a save it shows what the server then has.
For the same setting, scheme or notification rule the later save wins.
A change that could not be sent goes with the next save,
also over one made elsewhere meanwhile.
The order of the cards is one setting, saved whole.
**Reading speed**, **Shown in full** and **Mode** are sliding switches
(the sign-in card's ☰ has the Mode's too):
their options side by side,
a filled part behind the chosen one that glides to the next,
at once where the device asks for reduced motion.
A tap or a click chooses; by keyboard the switch is one Tab stop
and the arrow keys choose, as radio buttons do.
Where the options do not fit in one row,
as on a phone's width or with a large text size,
they take more rows, none cut.
Beside each of **Poll every**, **Expert mode**, **Cube clock shown in**,
**Language**, **Messages stay until closed**, **Reading speed**,
**Shown in full**, **Order of the cards**, **Mode**,
**Colour scheme**, **Blinking signs**,
**Window icon**, **Radio icon** and **Second factor icon**,
in a column of its own at the right headed **only on this device**,
a switch keeps that setting's value in this browser instead (its tooltip names
the setting),
for a phone that polls less often or a wall tablet that stays dark;
switched off, your value applies again.
My settings and My profile are at most 640 px wide.
Sign out takes your settings and schemes out of the browser,
a change made just before still reaching the server,
so that the next one to sign in there starts from the defaults
and does not take yours into its account;
what is kept only on this device stays.
The same goes where another signs in with no sign-out before,
after a reload or a read of who is in that failed:
the browser keeps whose settings it holds (`massimo.settings.owner`).
One that holds no name yet keeps them for whoever is in.
Tabs with two users signed in each keep their own,
the browser holding those of the one who changed or read them last;
what is chosen on the sign-in card after a Sign out is the next one's.
A browser keeps one set of settings:
where a user whose settings follow them signs in in it, also in another tab,
a guest's own, which are nowhere else, give way.
A guest, a server without users and the API token keep every setting in the browser,
without the switches.
In a tab the maintenance key opened, the settings are neither taken from the server
nor sent to it, and a change is kept neither there nor in the browser:
what the browser holds stays for its user or guest.

- **Poll every**:
  how often the page asks the server for the state.
  Device changes arrive in between as they happen.
  The home page shown from another page polls at once, the rooms with it,
  and the next poll comes a whole interval after it (see [Header](web-basics.md#header)).
- **Expert mode**:
  radio addresses, device types, the Cube's budget and the server version.
- **Cube clock shown in**:
  the browser's time zone or the Cube's.
- **Language**:
  from the browser, or English, German, French, Italian, Dutch or Polish.
  A text without a translation is shown in English.
  The server's error messages are in English.
  French, Italian, Dutch and Polish are machine-translated and not yet reviewed
  by a native speaker; a note under the choice says so,
  in the language and in English.
  A mail to the user is written in the language chosen here;
  with **from the browser**, in the one the last sign-in asked for,
  else in English.
- **Messages stay until closed**:
  no message at the page's foot goes by itself ([Toasts](web-basics.md#toasts)),
  off at first;
  a line in a card that says something went well still does.
- **Reading speed**:
  how fast you read, fast, medium (at first) or slow,
  which sets how long a message, and such a line, stays.
- **Shown in full**:
  how much of the window's height the messages at the page's foot may take,
  25, 40 (at first) or 60 %, the pile's front card and its bar included
  ([Toasts](web-basics.md#toasts), "The limit");
  texts that do not fit are shortened and scroll
  inside their cards, and a preview that has no room left goes into the pile.
- **Order of the cards**, with several Cubes:
  a row for each Cube in the order of the cards,
  with **Move up** and **Move down**, off at the ends (see [Rooms](web-rooms.md#rooms)).
  A move is saved at once.
  Its switch for this device keeps an order of this browser's own.
  A user who is limited to apartments has no **Order of the cards**
  ([Apartments and guests](web-apartments.md)).
- **Appearance**:
  **Mode** is **Light**, **Dark** or **System**, as the system,
  which follows the device's setting and changes with it.
  **Colour scheme** picks the colours: the built-in Massimo (the default),
  High contrast and Graphite (a grey accent in place of the blue), and your own.
  Every scheme has a light and a dark set; the mode picks which is shown.
  The **⋯** at the right end of the group's title row,
  in the column of the "only on this device" switches
  (flush right where the settings do not follow the user),
  holds **Customise…**, **Export** and **Import…**.
  **Customise…** opens an editor with a colour input per token for both sets
  (it reads **Close the editor** while the editor is open),
  applied to the page as you change them,
  and a number in front of each background's colour that is the contrast of the text on it
  (from 4.5 it reads well, under 3 badly),
  and in front of the warning icons' colour its contrast on a tile
  (from 3 they stand out).
  A scheme saved before a colour was added takes the default's for it.
  **Blinking signs**: whether a warning's triangle and a failure's cross blink,
  so that they are not missed; as the system (blinking unless the device asks
  for reduced motion), on, at first (five times when a sign comes) or off.
  **Window icon**: an open window drawn as the opening sash (the default),
  its mark inside its frame,
  or as the paned window of the original MAX! software,
  its mark at the bottom right;
  a window contact's icon follows.
  **Radio icon**: a radio fault drawn as the Wi-Fi fan (the default)
  or as the tower of the thermostats' display, its mark at the bottom right.
  **Second factor icon**: how the header's pill warns of your second factor,
  two keys (the default), a shield with a keyhole,
  or a phone with a key.
  One part of it blinks, the second key, the keyhole or the key,
  as **Blinking signs** says, but never where the device asks for reduced motion.
  Beside each choice it is drawn as the page shows it, plain and with its marks,
  and the page is drawn again at once.
  Next to each colour input is its hex value, `#f6f6f4`, in a text field:
  a value typed or pasted there, with or without the `#`,
  also as `#abc` and in any case, applies at once
  and is written as `#rrggbb` in lower case when you leave the field.
  Anything that is not a colour is refused: the field is marked,
  a message under the sets says why, the colour stays,
  and Escape puts the field back.
  The browser's own colour picker (the popup with R, G, B fields in Chromium)
  cannot be changed by the page, so the hex field is the place to paste a value.
  **Save as** keeps the edited scheme in this browser under the name given,
  off while nothing differs from the scheme the editor started from,
  as Enter in the name is,
  **Reset** goes back to that scheme, its colours and its name,
  **Delete** removes one of your own, once asked.
  What is edited stays when your settings arrive from the server;
  left with changes, My settings' head shows the disk, which opens the editor,
  and ☰ and its Personal settings carry the mark;
  Close, choosing another scheme, an import and a sign-out drop the edit.
  **Export** downloads the chosen scheme (or the one being edited) as a JSON file,
  `{"format": "massimo-scheme/1", "name": …, "light": {…}, "dark": {…}}` with
  the token names of style.css without `--`;
  **Import…** reads such a file and keeps it under its name.
  A token the file lacks takes the default's value, unknown ones are ignored,
  and a file that is not a scheme says so under the choices.

### Notifications

**Notifications** chooses which events notify you and where,
for a user whose role has the capability `notifications` (manager,
operator and viewer by default), whatever it holds of `preferences`,
which My settings follows;
a guest, a role without it, a server without users and the server's API key
see a line saying why they have none.
The server decides what to tell you, from the Cubes' events,
and sends it to your devices by Web Push (docs/api-v1.md, "Notifications"),
also while no page is open.

- **On this device**:
  whether this browser is notified,
  with **Turn on on this device** or **Turn off on this device**.
  Turning on asks the browser's permission once,
  subscribes with the server's key and tells the server,
  under the **Name of this device** given before,
  or the browser's own name when it is left empty.
  The browser must reach the page over HTTPS, or from its own address;
  without push, or with notifications blocked for the page, a line says so.
  On an iPhone or iPad the page has to be added to the Home Screen first.
- **What notifies you**:
  a switch per kind, with its delay or threshold, each with its help
  (a change is saved for its kind alone, so that another browser's stay):
  a window open (after 30 min), frost (below 8 °C),
  "Batteries low, replace now" and "Batteries weak, replace soon",
  a device's communication error or link error,
  the Cube out of reach (after 10 min) and back,
  and, off by default, a device that sends no news, a device paired,
  a new Cube on the network and a new version of Massimo;
  and, on by default, a backup of the server that fails, which only a user
  who sees the server's backups (`backup.retry`) is told and offered.
  A change is saved a second after the last one,
  at once where you sign out within that second;
  a delay is 1 to 1440 minutes, the threshold −10 to 20 °C,
  and a value outside is not saved:
  its box turns red, with the range in amber before it,
  until it holds one inside, whatever a save meanwhile says,
  and what is typed stays when the page is shown again.
  One kind notifies once per device per half hour,
  a device's error once per flag:
  a link error set while the communication error lasts notifies too.
- **Your devices**:
  every browser and app notified for you,
  with its name, when it was added and last notified,
  and the deliveries that failed since;
  this browser is marked, and **Remove** in the device's **⋯** ends one,
  without a question; the **⋯** turns while it runs, and the focus goes to the next
  device's **⋯**, or to the group's title where none is left.
  Revoking a session or a key under My profile removes the devices it subscribed.

After the box took a new key (docs/server.md, "A stolen key")
every device is gone from **Your devices**.
A browser that had notifications on is subscribed again, under its old name,
once the page is opened and signed in, without a tap and with nothing to set
(the rules are the server's);
where the browser does not allow that, **On this device** says
that the server's notification key is new and to turn notifications on again.

A line under the lists says what came of reading them, of a save,
and of turning this browser on or off or removing a device.
Each clears only its own outcome when it next succeeds,
so the outcome of turning on stays after the lists are read again,
and the page opened again starts with the line empty.

While the page is open,
a notification shows as a message at its foot instead ([Toasts](web-basics.md#toasts)),
in the page's language, of the kind of what it reports:
an error for a device's error and a failed backup of the server;
a warning for an open window, frost, batteries, a device that sends no news,
a Cube out of reach and a second factor switched off;
a success for a Cube back, a device paired and a second factor set or renewed;
information for a new Cube, a new version and a one-time code.
It goes by its kind's time, but a "Cube offline",
which stays until its Cube is back:
the page takes it away at the Cube's "Cube back",
or at its next read of the Cubes that lists the Cube connected,
or no longer lists it, as a removed one.
The stream brings the notifications of every Cube, whichever the page shows,
and the same one from the stream and from the push shows once.
Where the user has several Cubes, one about a Cube the page does not show,
whose text names only the device and its room
(an open window, frost, batteries, a device's error or silence),
has the Cube's name after its title, "Window open · Annex";
a push's title is as it was.
The page shows what the server sends it and asks no capability itself:
the server sends nothing to a user without `notifications`.
A device's error names its flag, here as in the push:
the communication error, with the radiogram that failed where the device
gives it ("The radiogram that failed: ControlMode (0x40)."),
the link error, or both (`notifytext.js`).
The page is at most 640 px wide, as My settings is.

**The installable page.**
`manifest.webmanifest` names the page, its icons and its colours,
so that a phone's browser offers to add it to the Home Screen,
where it opens without the browser's bar.
Its icons are Massimo's mark, from `ui/brand/` (`make ui-brand`,
`tools/brand/README.md`): the mark in white on a blue rounded square,
and for the launchers that cut an icon to a shape of their own (Android's maskable icons,
the Home Screen of iOS) the same blue as a full square,
the mark within the circle they keep.
The browser's tab shows the small mark: `favicon.svg`,
in the colours of the browser's own light or dark,
and `favicon.ico` at `/favicon.ico` for browsers without SVG icons.
Its service worker, `sw.js`, beside the page so that it covers the page,
shows a notification in the language the page last told it
(the texts of the page's tables, kept for when the server is out of reach),
or hands it to the page in front, and a tap opens the page.
It caches nothing else: the page loads from the server as before.

### The password asked again

A change that gives access asks for the password where no password was entered
on the page's session in the last 5 minutes, a window that every ask it lets
through slides on, to 30 minutes from the password (AP SecondFactor v1.20,
Block 30),
and at every such change on a page signed in by a pasted key (AP KeyLife v1.3,
Block 9; docs/api-v1.md, "The password asked again"):
a change of a key under My profile or in a user's panel, one's own password,
a link to a provider confirmed, a linked account removed or replaced
where an e-mail address stands on it (AP Mail v1.0, Block 6),
and the idle limit under System settings;
and from Block 10 every other change that gives access,
wherever its form is drawn: a user added with a password, another's password,
a role beyond the user's,
a user enabled again or its end moved later in its panel; an account assigned,
a provider added or changed, a role added or widened,
a role or a capability enabled again; an integration approved, accepted,
widened, made active or its user linked; the password sign-in turned on;
a server backup uploaded, pulled or restored, and a backup key added or confirmed.
The server refuses it with `403 password_needed`,
and the page opens the dialog **Confirm with your password**,
which leads with the line **This change requires your authorization.**
for the password, the providers and who can give the user a password,
and says the user's name and, by how that user can answer:
the password's field with **Confirm** and **Cancel**,
**Wrong name or password.** in the dialog for a wrong one,
the password staying in the field, masked and selected
(a wrong password, or the one whose code's step ended),
so that typing replaces it and an arrow key edits it,
the eye still offering to show it,
the change then sent once more with the password's proof, at once;
the providers the user has an account at, **Sign in with …**,
whose sign-in comes back as a new session,
the change then to be made again (in the app: sign out and sign in again);
**Set the first password**, while the server has never had a password,
the user's new password with its suggestion, set and then used as the proof;
or **your one-time code**, for a user who has no password and signs in with
codes (and the factor's code beside it, where there is one),
after which the next code is shown, to be kept before the change goes on;
or who can give the user a password, with **Close**.
**Cancel** and Escape fail the change with the refusal's text.
One dialog at a time: a second change waits for the first's answer.
For a user with a second factor the password is followed, in the same dialog,
by the code's form as the sign-in card has it, with **Cancel** and **Confirm**.
Where the page signs in through this dialog and a step is asked,
as the setup for the first owner of a server that needs one,
the dialog shows the same steps, titled as the card is.
The password asked again on a running session asks for no setup;
the session stays, and the page warns of the missing factor
(see
[The second factor's warning
and its dialog](web-log.md#the-second-factors-warning-and-its-dialog)).
The dialog is modal but not in the browser's top layer:
a password manager's extension adds its icon and its list of entries
to the page's body, and the top layer would lie over them
and a modal dialog block them,
so that the icon does nothing and a click on an entry fills nothing.
So it is a `dialog` opened with `show()`, fixed in the window's middle
(`PageModal`, `ui/src/shared/dialog.tsx`),
with a backdrop element under it that a click leaves alone,
and the page's own content, `#page-root`, inert while it shows;
the body never is, so what an extension adds to it stays clickable.
It is still `role="dialog"` and `aria-modal`,
Escape, the app's Back and the Back of a phone's browser close it
and leave it where a request is held,
and the focus goes back to where it was.
A dialog that `show()` opened takes a browser's close request,
which the phone's Back is, only where it says so
(`closedby="closerequest"`); a browser without it goes back in its history.
An Escape from a node that an extension added to the body leaves it,
and a click on its backdrop closes no box that floats under it.
Where a modal dialog of the top layer is open already
(a server backup's restore, whose request asks for the password),
it opens as such a dialog too.
**Change password** in My profile, and one's own in a user's panel,
which prove the current password themselves,
ask for the code in the dialog **Enter your code**;
**Cancel** there leaves the password as it was and the form says that no code
was entered.
With the password sign-in off, a password of the old kind gets no proof:
the same dialog takes the app's code, no recovery code,
which goes to the server with the current password (D66-A).
In the app the page forgets the password entered as the app leaves the screen;
a move to another page inside the app (`pagehide` first) keeps it.
