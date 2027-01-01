# Signing in to the web UI

The web UI in brief, the browser it needs, signing in, the first owner,
and what becomes of a session.

`massimo serve` serves the web UI at its listen address, by default
<http://127.0.0.1:8099/>. A box installed with `massimo service install` serves it
on the address its `-listen` names.
The page works on a phone as well as on a desktop,
and follows the system's light or dark mode.

## The web UI in brief

The web UI's settings and colour schemes follow a signed-in user with the
capability `preferences` to every browser (`/api/v1/me/preferences`),
each with a switch to keep it on one device; a guest's stay in its browser.
A web UI, plain HTML and JavaScript embedded in the binary,
is served at http://127.0.0.1:8099/ :
one tile per room with the measured and the set temperature with a thermometer
and a gauge icon, up/down chevrons that send two seconds after the last click,
AUTO,
MANU and a MORE menu (Eco, Comfort, Holiday…)
plus an info and a cog button for the device list and the configuration,
a card per Cube with its rooms' tiles,
whose ECO, AUTO, COMFORT, MANU and HOLIDAY open a one-screen panel
with mode, duration and room selection,
vacation per room inline, the device list with coloured mode badges,
offsets and locks, live updates plus polling with **Refresh now**,
the Cube clock in the browser's or the Cube's time zone,
an Expert mode switch for the technical details in My settings,
a home button (a house) and ☰ at the right of the header,
☰ holding the log, Week programmes, Room settings,
Cube settings, System settings, Maintenance,
System info and Personal settings,
a per-room configuration area (name, temperatures, boost and descaling,
device names and offsets, moves,
the week programme with a day editor that edits the days sharing a programme together,
copy of rooms' settings to other rooms), a help button next to every setting,
and a log view of the Cube's events.
The page speaks English, German, French, Italian,
Dutch and Polish (from the browser, or chosen in the settings),
from the translation files in `internal/server/ui/i18n/`, one per language.
How to use it is on this page and in
[web-basics.md](web-basics.md), [web-rooms.md](web-rooms.md),
[web-log.md](web-log.md), [web-account.md](web-account.md),
[web-email.md](web-email.md),
[web-system.md](web-system.md), [web-settings.md](web-settings.md),
[web-maintenance.md](web-maintenance.md),
[web-apartments.md](web-apartments.md)
and [web-devices.md](web-devices.md).
It is meant for the LAN.

## Which browser

Massimo's pages need a current browser.
The oldest one they are known to work in is Chromium 105 (Google Chrome,
Edge and other browsers built on it):
it was tried with the pages of the 0.20 line on a computer, not on a phone.
In an older browser a warning at the top of the page
says what will not work and what is missing.
It can be closed, and the page stays as it is:
there is nothing that does the missing work instead.
Update the browser; on Android, update the app "Android System WebView".
For Safari and Firefox no oldest version is stated.
In Firefox 115 (IceCat 115.24.0 on Windows) the warning shows, naming `:has()`,
and the password sign-in works.

## Signing in

The page asks who you are on a card in the middle of the window,
not over the page, its title centred under the logo,
its row **Password | API key** choosing the form,
on one line at a phone's width in every language:
a name and a password, chosen at first,
or an API key pasted into a form of its own,
which is chosen from the start once the page has seen a server without a store
ask for no key (its only way in is `MASSIMO_API_TOKEN`),
the field of the form shown in focus.
A screen reader names the row's group "Sign in with"; no label shows it.
A wrong name or password is said in the page's language,
any other refusal, too many attempts for example, in the server's words.
**Sign in** turns while it signs in, by the password or by a key,
and a second Enter meanwhile sends nothing.
An API key is tried before the page takes it:
a key the server does not know is said under its field, in the page's language,
the card staying on the API key's way with the field emptied and in focus;
a key refused for a reason (a user or an integration disabled, for example)
is said in the server's words and goes from its field too;
too many attempts, a server error or a server out of reach are said in the
server's or the browser's words, the key kept for the retry.
A refused key is not kept, neither by the page nor in the app,
and on a running page the session signed in goes on while the address is not locked out:
a wrong key counts against the lockout,
which refuses the session's own requests too until it ends (AP LooseEnds, D43).
The key's try is the sign-in's read of who is in:
the sign-in takes its answer and reads none more for it,
at the start's card and on a running page alike.
The card closes only once who is in is known,
whichever way signed in (AP SteadyTests, D71-A):
the sign-in reads it before the card closes, where no read of its own did,
and a start that waited for the card takes that read,
so that the page never shows nobody known after a sign-in,
when a "Mark seen" of the log's problems would go to the browser alone and a
page for another user's rights would open; where that read fails,
the card closes as before and the page reads who is in again.
Who is in is taken only as the user of the sign-in the read was sent with:
an answer that comes once another has signed in is not taken,
and the page reads again (AP PageLeftovers, Block 11).
An answer of any way of the card, the password's, the key's,
the fingerprint's in the app or a provider's start (below),
that comes after another way has signed in,
or after the card was closed or opened anew, does nothing (AP LooseEnds, D44):
it says nothing, takes no focus and sets no token,
a session it made is ended at the server (AP AccessEnds, D2),
and no provider's page opens.
**Sign in** and a provider's button turn for a sign-in of their own opening:
in a card opened anew they are ready again.
The first owner's form needs no such check:
while **Create the owner** turns, every way out of the card is off,
and another request's refusal does not turn the card (AP AccessEnds, D1).

## Password fields

The password form holds the one password field, its fields named,
so that a password manager such as KeePassXC fills it.
Every password field of the page, the sign-in's, the first owner's,
My profile's and System settings → Users',
has an eye at its right end, beside its input in the field's one frame,
so that a password manager's icon at the input's right end is not under it
(AP MobileApp, D84-A; AP Dropdowns v1.4, Block 16):
a closed eye while the password is hidden,
an open one while it shows in clear text,
labelled **Show password** and **Hide password**,
a button the keyboard reaches after its field; it keeps what is typed,
the caret and the field's focus,
and the password is hidden again at the submit and at each opening of the sign-in card.
A new password typed twice,
the first owner's and My profile's **Change password**,
has one eye, on the first field, which shows and hides both;
the repetition has none (AP MobileApp, Block 20).
The repetition is outlined in red while it is not empty and differs from the first,
**The two passwords differ.** on a line under it, its description,
both gone as the two match (D98-A), the line's place kept,
so that nothing under it moves as it comes and goes;
a submit where they differ says it there alone, the form's own line nothing,
and puts the focus in the repetition (D118-A);
a repetition left empty, which has no such line, the form's line says.
Once the card has closed on a sign-in or a new owner and the page's first reads after it,
of who is in and of the user's settings, have settled,
its password fields and the API key's are emptied (AP LooseEnds, D13, D41-A):
not at the close itself,
since a password manager takes a sign-in for done at the first request that
completes after the form is hidden;
a refused password keeps what was typed for the retry,
where a refused API key goes from its field (below).
A password shown is hidden again when its fold opens again (My profile's Change password,
a user's panel), and when the eye is switched off,
staying hidden when it comes back;
its field's type never turns inside a closed fold,
where Chrome would draw nothing of the field once the fold opens.
The browser's own eye (Edge's) is hidden on every field of the page,
so that a field has one at most.
The server's setting `auth.password_reveal` turns the eye off
([System settings](web-settings.md#system-settings) → Users);
the page learns it from `/healthz` before anyone signs in,
so that the card shows the eye or not from its first drawing,
and none shows until it has answered.
An API key's field, and a provider's client secret, have no eye.

## A new password

A new password, in the five forms that set one (the first owner's,
My profile's **Change password** and **Set a password**,
and in System settings → Users adding a user and a user's panel),
has 8 to 64 characters, counted as typed, one per code point,
as `massimo user` and the users' API hold it (AP PasswordRules, D4-A, D7-A):
a line under the field, its description and a status region,
says while it is typed what the rule finds: the hint "Min. 8 characters;
better 15 or a few words." with an i while it is empty,
then **Too short** or **Too long** with a warning's sign,
or **A common password: easy to guess**,
or **Contains the user's or the server's name**, with the same sign,
or that the password can be set, with a tick (D6-A).
A common password is one on the server's list (AP CommonPasswords),
the 10,000 seen most often in Have I Been Pwned's Pwned Passwords
(`third_party/pwned-passwords/`), as typed or lower-cased,
looked up by the page's own SHA-1,
which works over plain HTTP too, where `crypto.subtle` does not.
It is checked after the length and before the names, as Go checks it.
The page fetches the list, `/ui/common-passwords.bin`, 50,000 bytes,
at the first key in a new password's field;
until it has come the line checks the length and the names alone,
and is drawn again when it comes.
A submit says first whatever the form refuses without the list (the length,
the names, two passwords that differ, a user name,
an empty current password where one is needed),
and only one with nothing to refuse waits for it or asks (D14-B).
It waits 5 s at most,
then goes through the form's checks again.
After 5 s without it, where the fetch fails,
or where `/healthz` has not answered by then,
no password goes unchecked in silence (D13-C):
nothing is sent, and the form asks, under the button that sends it,
in a warning ([Questions before an action](web-basics.md#questions-before-an-action)),
**This password could not be checked against the common ones.**
**Try again**, in the accent colour and with the focus as the question comes,
so that Enter tries again,
fetches anew and checks, as a submit while the question stands does,
and, like such a submit, says what the form refuses by then;
**Use it anyway**, in amber, sends the form,
the length and the names still checked;
**Cancel**, Escape or a click outside leaves the form as typed.
The question goes where the password is changed,
where a submit is refused,
where the form is closed, its fold or its dialog,
and, for a form in no dialog, where another page of the app is shown;
a submit still waiting for the list is dropped in the same cases,
and nothing is sent;
a list that comes while it stands answers it, as a Try again that got it.
A fetch that failed is also tried again at the next key.
Where the server's `-common-passwords=off` turned the list off,
as `/healthz` says it, the page asks for no list,
asks nothing and takes such a password.
A suggestion is never on the list.
The names are the user's login name and display name as they are typed
(the first owner's name, a new user's name and display name,
the display name typed in a user's panel beside the one stored),
so that the line follows a name changed after the password;
the server's, as far as the page knows it:
the first label of the page's host where it is no IP address and not `localhost`,
and in the app the name it gives the server, every run of letters in it,
where Go takes of a host its first label alone,
none where that name is the server's address or its host and port,
or holds `://`;
and `massimo` and `maxcube`;
each, and each run of letters in it, a word where it has 4 letters or more,
found in the password whatever the case,
as `internal/password` finds it (D50-A).
The page does not know the host's own name,
and its passwords go to the server as an OPAQUE record,
which the server never checks:
a page opened by an IP address takes a password with the host's name,
which `massimo user` on that box refuses;
it is written again only when what it says changes,
and its place is as tall as its longest text,
one line at 390 px in each language, so that the rows under it do not move.
A submit the rule refuses, also by Enter in the field, sends nothing:
the line says that it was refused,
the field is outlined as refused and has the focus, until the next key,
which brings the line back to what the password is,
and only while the field holds a password the rule refuses (Reset empties it);
the form's own message line says nothing of it,
so that nothing says "too short" once the line says the password can be set.
The rule's refusal comes before the mismatch of the two fields.

### A suggested password

The first new password of each of the five forms has a dice beside its eye,
before it, or at the field's end where there is no eye (AP PasswordRules,
D14-A to D19-A): a press fills the form with a suggestion,
both fields, and shows the pair as the eye does
(AP Dropdowns v1.7, Block 21, D62-A), also where the eye is switched off:
the first field as text, the eye pressed, the repetition hidden
and holding the same.
A key keeps the pair shown, the repetition following,
and the eye hides both and empties the repetition, as after its own press.
Submitted, its fold or the card closed, or changed by its form
(**Reset**, a save), it is a password's field again,
the fields keeping what they hold.
Where the eye is switched off, a pair the dice showed stays shown
while the password is edited,
and is hidden again, both fields, also when the whole password is replaced
(AP Dropdowns, D74-D):
the first field brought down to one character or none,
or one change that replaces all of it,
as a paste or a drop over everything, a password manager's fill
or the browser's, or typing with everything selected does.
What the first field then holds stays in it, hidden,
and the repetition comes back empty, as at a press of the eye.
Adding to the password, or replacing a part of it, leaves it shown.
The presses give five words and twenty characters by turns (AP AccessEnds,
D44-A, D50-A, D51-A): five words at the first press,
and again after a new start (**Reset**, a save, the fold closed,
the card's next opening), then the other kind at each press,
whatever the last one filled; a key leaves the turn as it is.
The dice is labelled by what its next press gives,
**Suggest five words** or **Suggest twenty characters**,
for a screen reader and as its tooltip.
A suggestion still drawn when another press, a key in either field, a submit
or the form's **Reset** came fills nothing.
A suggestion is five words of EFF's long list (`/ui/words-en.txt`,
`third_party/eff-wordlist/`), lower case and joined by "-",
or twenty characters of letters and digits without `0 O o 1 l I`;
each word and character is picked without bias,
by `crypto.getRandomValues` with the numbers above the last whole multiple drawn again,
and a suggestion the rule refuses, one holding the user's name, is drawn again,
at most 20 times,
after which the line says that no suggestion could be made and the field keeps
what it had.
The rule's line says that a password was suggested, never which,
written anew at each suggestion, so that a screen reader hears each.
While the field holds the suggestion, a line right under the field, before
the rule's line, shows it whole (AP PasswordRules, D58-A):
the field shows about three and a half of five words at 390 px.
It is in the page's font at 16 px, to be read and copied by hand,
broken after a "-",
and it copies itself as the page's other strings do (AP AccessEnds, D44-A):
a tap or a click on it, or Enter or Space, copies the suggestion,
**Copied** showing above it in the page's bubble and said in its status region,
over plain HTTP by the browser's copy command, as every copy of the page;
its copy icon does the same, right after the words while they take one line,
and at the line's right end, between its lines, once they wrap.
Twenty characters take one line, and five words one or two;
the icon and its gap take 30 px of the line's width.
With the test machine's fonts (CI's differ),
five words take a third line in a draw of about one in 16 million in Add a user at 390 px,
one in 70 million in a user's panel at 390 px,
less than one in 10^10 in the first owner's card at 390 px and less than one in
10^13 in My profile at 390 px and wider forms (the list's widest word five times,
which the UI test draws);
twenty characters take a second line in each form at 390 px,
in a draw of less than one in 10^13 (the widest letter twenty times).
A screen reader does not hear the password (D52-A):
the copy and its icon are both named **Copy the password**,
and the words are hidden from a screen reader inside the copy (`aria-hidden`),
since the field, text while it holds the suggestion, gives the value,
the rule's line says that it was suggested,
and words read out inside the live regions of My profile and Users would
speak the password as they appear;
the line itself is not hidden, which a control inside it cannot be.
A page's translation leaves the line alone (`translate="no"`).
At a press a screen reader hears the rule's line, written anew ("Suggested;
this password can be set."), and the dice keeps the focus,
named now for the press after.
The shown line keeps its place from the first press on, two lines tall,
empty while the suggestion is not shown;
there is no row under the field (D49-A).
The line is not there before,
so that a form keeps its height until the dice is used,
and once there a key never takes it away,
so that nothing under the field moves between presses or while one types,
but after one of those rarest draws, whose third line the first key gives back;
it goes with **Reset**, a save, the fold closed or the card's next opening,
and the card's close empties it, its fields keeping what they hold.
It makes a form 52 px taller at the first press:
a first owner's card it makes taller than the room the window leaves it
(868 of 900 px) starts at its top and the page scrolls,
in the app at 390 by 900 px in German and French,
and in Dutch with the test machine's fonts (CI's differ),
and one that still fits stays in the middle and moves up by half of it,
26 px, the dice with it (D53-A):
in the app in English, Italian and Polish, and in a browser in every language.
The list is fetched at the first press that needs it, once,
and taken only as 7,776 lines, each a word of `a-z` with `-` inside, none twice;
a fetch that fails, or a file of another form,
says so in the line ("No word list: press again for characters."),
and the next press suggests twenty characters, which need no list.

## The card and the session

The sign-in takes any password a user has, of any length,
and so does the upgrade of a user of version 1 at its sign-in (below).
At the page's start and after a sign-out the page waits for the card:
the Cubes, the rooms, the log's alerts and the stream are read,
and the poll that reads them again starts,
once it has closed.
The page keeps the session in the browser for 30 days from its last use;
**Sign out** in ☰, or on the personal settings, ends it.
The card's ☰, at the end of that row, shows the version first,
then sets the language and the appearance (light, dark, as the system)
before anyone signs in, the same settings as My settings,
kept in this browser.
On a touch screen the card puts no field in focus by itself,
at its opening or when the way is switched:
the keyboard comes when a field is tapped;
on a desktop the chosen way's first field takes the focus.
The two ways' forms take one height, so that the card stays where it is
when the way is switched (UiParts D224).

## Sign-in providers and the app's card

Above the form, a button per enabled OpenID Connect provider,
**Sign in with Nextcloud** for example (docs/api-v1.md,
"Sign-in through OpenID Connect"), goes to the provider and back signed in,
the provider's answer taken from the address at once;
an account the server does not know, or a refusal, comes back to the card,
which says why under the providers' buttons: the account not known,
no e-mail sent, the e-mail not verified,
or the account in none of the groups the provider admits.
The app shows no such button yet:
the providers refuse a sign-in inside an app's page.
In the app the card names the server it signs in to,
on a line of its own above its title (AP MobileApp, Block 20),
in place of the address bar the app has not (`login.status()`'s `server`,
docs/app.md):
the server's name as the app's list has it and the full address the page was
opened at (`https://host:port`), the name once where it is the address, and ⓘ,
"About this server", right after the address, no line breaking between them,
which shows the server's instance id (its `node`) and the certificate's
fingerprint the app pinned, each copied with a tap or by its copy icon,
one the app does not have left out; the line shows on the sign-in,
the first owner's form and the confirmation that keeps the server open alike,
the ⓘ closed again at each opening; a browser shows none,
its address bar naming the server.
In the app the card has the login by fingerprint instead of the providers (docs/app.md,
"The login by fingerprint"): **Enable login by fingerprint**,
a switch under the password, its label to its right,
where the phone has a fingerprint and keeps no login for the server,
which after the sign-in asks for the fingerprint and keeps an API key of the
user's own behind it, or says that nothing was kept,
with **Try again** and **Sign in without it**;
the same switch on the card's form that creates the first owner;
a login kept before the app could bind it, at a server that can,
shows the password and no fingerprint,
with a line that says the app keeps a new, bound login after it,
ending the old key, or, with the switch turned off,
forgets the old login and keeps none,
the switch on by itself (`login.status`'s `rebind`, `login.off()`, D155-C);
the fingerprint first in the row where a login is kept,
named with the user's name,
which signs in at once with a new session from the key,
the password staying the form chosen,
its spinner in the icon's place while it runs, the other ways' **Sign in**,
Cancel and **Select server** off meanwhile,
as while the first owner is created (AP AccessEnds, D1):
the app ends the session it held as it keeps the fingerprint's,
so that no other way's session is made beside it,
and it does not start while the password's or the key's sign-in runs;
a line instead of both where the page is open over plain HTTP, the home network included,
where the app sends no key; **Select server**, back to the app's servers,
last in the card's ☰ (no "…", D96-A); and **Cancel** left of each **Sign in**,
the password's and the key's, and of the first owner's **Create the owner**,
which goes back there too:
with **Open at start** the card is the app's first page,
where the back gesture closes the app.
A browser has no Cancel.

## The card alone on the page

While it asks, the page shows the card alone, with the logo and,
at its foot, the version, and no header,
the card as far from the window's top as from its bottom
(a card taller than the window starts at the top and the page scrolls);
from its first moment until the server has said who is in,
the header's logo and name alone,
so that no button shows before the sign-in:
Sign out forgets what the page loaded of the Cubes,
so that the next to sign in sees nothing of the last session.

## The password at the sign-in

The password stays in the browser:
the page signs in by OPAQUE (docs/api-v1.md, "The sign-in by OPAQUE"),
running argon2id itself while the button turns,
a fraction of a second on a laptop, more on an old phone.
A user whose password the server still hashes (`auth_version` 1) is signed in
with the password after the OPAQUE attempt, while the server takes that,
and the page registers the password by OPAQUE at once:
it is the last time that password goes to the server.

## A second factor and other steps

A user with a second factor is then asked for its code (AP SecondFactor v1.14,
Blocks 6 and 18; docs/api-v1.md, "The second step"),
in the card, in the password form's place,
the ways to sign in hidden and the providers' buttons off:
one field, a phone offering the app's code for it,
which takes a recovery code too while any is left, the text saying how many,
then **Back** and **Sign in**.
A wrong code is said with the tries left and the field emptied:
"Wrong code, or one used already", for any code but one this device had the
server take in the last 90 seconds;
that one (a TOTP code, never a recovery code, kept in the page's memory,
in the app in the app's, and never written)
is said used a moment ago, to wait for the next code
(AP AppPages v1.4, Block 17, D31-D);
the third wrong code, or a step older than five minutes,
returns to the form and says to sign in again.
**Back** returns to the password, which is kept.
Where the server says it takes the request (`ask_manager`: it sends mail),
the form has **Ask a manager to reset my factor** under the field
(AP Mail v1.0, Block 8; docs/api-v1.md, "Asking a manager to reset the
factor"): pressed, a line says that the request was taken,
the same whoever is mailed, and the button takes no more clicks.
The app's connect page and the password dialog do not offer it.
Where the browser's clock and the server's differ by more than 30 seconds,
the step says so and to check both.
A factor the server cannot read any more is not asked for:
the card says that it has to be reset.
A code that answers after **Back**,
or after the card was closed or opened anew, signs nobody in,
and its session is ended at the server.

The server may ask other steps in the same place (docs/api-v1.md,
"The second step"), the card's title saying which:

- **After a reset** of the second factor the password is followed by the
  one-time code, with the hint to ask for a new one (whoever invited, or the
  administrator);
  then by the setup, which says who reset the factor and when, and
  "If you did not ask for it, tell your administrator."
- **OTP**, a way beside **Password** and **API key** (AP SecondFactor v1.17,
  Block 27), takes the name and the one-time code of a user who has one in
  place of a password: "Enter the one-time code you were given. You'll then
  choose a password, or keep using one-time codes." and "Don't have one? Ask
  the person who invited you, or your administrator, for a new code."
  **Forgot password?**, under the password's **Sign in**, opens it with the
  name typed.
  Where the server offers the reset by mail (`GET /api/v1/password-reset`),
  **Forgot password?** opens a field for the login name or address and
  **Send the link**, which answers one line whatever was typed;
  the way by one-time code stays beside it.
  The mailed link's dialog asks the new password twice,
  and the factor's code where the user has one (`signin/MailLink.tsx`),
  which registers one password once, however often its code is refused.
  After the code (and the factor's code, where the user has one) the card asks
  a new password, twice, or **Use one-time codes instead**.
  Where the server says who invited the user (below), the step says it first:
  "Olga invited you to:" and the apartments, or "Olga invited you." where the
  list is empty.
  An account at a provider may take the password's place (below).
- **The setup** of a factor, for a user who needs one and has none:
  why, the new secret as My profile shows it,
  the app's first code with **End my other sessions and keys**,
  off at first, **Back** and **Turn on**,
  then the ten recovery codes, once, with **Copy** and **I have kept them**.
  **Later, with a code** (**Skip** where one-time codes were just chosen)
  signs in without a factor.
- **A new one-time code**, wherever one was spent and another made:
  shown once, with the time it is good until, **Copy** and
  **I have kept it**, which signs in.

**Back** before the code sets nothing up.
While a request is under way whose answer shows codes, **Back** is off,
and a dialog that shows the step stays open.
Where the server turned the factor on and could not sign the user in,
the card returns to the password and says so.
A sign-in through a provider shows the same steps in the card
where the server asks them.

**A provider at the password step.** The password step offers
**Sign in with Nextcloud**, one button for each enabled provider,
above **Use one-time codes instead**
(AP Apartments v1.6, Block 18; docs/api-v1.md, "A provider at the password step").
Pressing one leaves for the provider and comes back to the card.
Back, the card asks
**Link anna@example.com at Nextcloud to the user anna?**, with the e-mail
and the name the provider says, and the account it would replace;
**Link** stores it and signs in, **Cancel** returns to the password.
Nothing is stored before **Link**, and every value of the provider is shown as
text.
After the way back the step names the user it signs in, and the question does
too.
Where it failed, the step says why (refused at the provider, not in the
admitted groups, the account another user's, the provider gone, or the sign-in
did not work), that coming back does not use up the one-time code, and offers
the providers' buttons, **Choose a password**, **New code**
and **Back**. A single provider's button says **Retry** where it is known to
be the one that failed (the groups, the account another user's); after a
refusal at the provider or a sign-in that did not work it shows the name,
since that provider may be gone. Who invited the user stays on the card.
Where the server or the network fails at the way back, the step is kept in
memory and **Retry** reads it again.

**Where the step's id is.** The server's way back carries the account's confirm
code, never the step's id (D72-A), so that a leaked address of the provider's
is worth nothing: who follows it has no step. The page keeps the id in the
tab's `sessionStorage`, under the one key `massimo-invite-step`, with no code,
password or name, written right before it leaves, and read and removed at the
next load of the page (also where the browser shows it again from its
back-forward cache), after which it is in memory only. A sign-in, a sign-out
and **Back** leave none behind. The `#invite-back` fragment is taken out of the
address and the history at once.

- Back pressed at the provider: the step is read again; a step that is gone
  says to start again with the code, which coming back does not use up.
- A way back in another tab or browser, or a leaked link: nothing is sent, and
  the card says the same.
- An invitation's link opened in the tab wins over a step kept, which is
  dropped.
- A tab closed on the way: the code is entered again.
- A browser that keeps no `sessionStorage` shows one sentence in place of the
  buttons. In the app there are none, since the provider would send the way
  back to the phone's browser: one sentence says to open the server in a
  browser to use one.

## An invitation's link

A link ending in `#invite=<code>&user=<name>` opens the sign-in card on **OTP**
with the name and the one-time code filled in
(AP Apartments v1.6, Block 15; `#invite=&user=<name>` fills the name alone).
`#user=<name>`, for a guest who has a password already, opens it on
**Password** with the name filled in.
The name is filled in every way of the card.
Nothing is sent until **Sign in** is pressed, so that a link preview cannot
redeem the code.
The page reads the fragment before anything else, both as it loads and where a
link is opened on a page that runs already,
and rewrites the address at once, so that the code stays neither in the address
bar nor in the history.
It keeps the code in memory and in the field alone, never in storage or a log.
Other keys are ignored, and a name or code of no such form too, without a word.
A link opened on a running page leaves the page shown as it is.

Where someone is signed in already, the page asks under ☰
"You are signed in as Olga. Sign out and accept the invitation?",
**Cancel** focused.
**Sign out and accept** signs out, showing the card with the link's values, in the
app too; anything else keeps the session and forgets the code.
Where the invited user is the one signed in, the link is forgotten without a
question, as is one still held at a sign-out.
On a server without users, or one that asks for no sign-in, the link does nothing.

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

## The maintenance card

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

While the server is in maintenance mode (docs/server.md, "Maintenance mode";
AP IncidentTools v1.0, Block 3),
the page shows one card in place of the sign-in card
(`ui/src/signin/Maintenance.tsx`, the logic in `ui/app.js`,
"the maintenance mode"):
it comes at the first `503` `maintenance`,
or a `/healthz` that says `maintenance: true`,
so within seconds on a page whose stream is open.
It says what the mode is, not since when,
since nothing tells that without a sign-in,
and holds a field for the **Maintenance key**, the card's ☰
and, in the app, **Cancel** back to the servers.
Where `/healthz` says `maintenance_key: false`,
as the server on a phone does (AP IncidentTools v1.2, Block 12),
the card has no field and no **Enter**,
and says that the mode ends in the app's App settings.
A wrong key or a lockout is said in the server's words.
The page reads nothing behind the card but `/healthz`, every 5 s,
and loads itself again once the mode has ended:
the session it kept, or the sign-in card.
Where it holds an invitation or a way back from a provider,
in memory alone with the address already stripped,
it first puts the link's fragment back into the address,
in the same history entry,
which the load reads and strips at once as when the link is opened
(`keepForReload`; nothing of it goes into storage, a request or a log):
the sign-in card shows again, filled as the link opened it,
or a user signed in is asked again.
A way back from a provider reads its step again;
where its confirm code had been sent already,
the page shows what a load shows,
and the person starts again with the code of the invitation.
Signing in with the maintenance key loads the page as the key's user:
an invitation is not kept then, and the link is opened again.
A sign-in card that is open and untouched when the mode goes on
turns into this card at its next request.

A right key loads the page as the key's user.
That session is kept in the tab alone (`sessionStorage`,
`massimo.maintenance`);
the token the page kept, in the browser or the app, is not written over,
and is used again once the mode has ended or the session is refused.
A banner above the page says **Maintenance mode.**,
with **Switch off**, which asks first;
it ends the mode and the key's sessions.

How an owner switches the mode on is under
[Maintenance mode](web-maintenance.md#maintenance-mode).

## The first owner

A server without users asks whoever opens its page from the local network
to create the owner, in the sign-in card,
at each load of the page (AP FirstOwner);
an integration's users do not count,
so an integration approved on an open server leaves it open (AP LooseEnds, D1):
the card is titled that there are no users yet,
and has the form that creates the first owner instead of the ways to sign in:
its text, then the command that creates the owner on the box,
`massimo user add`, on a line of its own, in monospace and never wrapped,
copied by a tap or by its icon (AP MobileApp, Block 20);
its name, its password typed twice with one eye,
and, in the app, the switch and Cancel;
its ☰ as at a sign-in, no provider.
Its fields are emptied at each opening,
and its two passwords once the owner is made,
the card has closed and the page's first reads after it have settled (AP LooseEnds, D13),
never at a refusal, Skip for now, Back or Escape;
what Create the owner finds wrong is said alone,
the focus on the field to change: the name, Password where the rule refuses it,
which its line under Password says (above),
or Again where the two passwords differ,
which the line under Again says alone (D118-A);
a missing password the browser refuses itself, its focus on Password;
under the form, **Skip for now**, which shows the page as it is for this load,
and the next load asks again, and **Keep it open…**,
where the server is not kept open already.
Keep it open… shows a confirmation in the form's place, of the same height:
the warning "Not recommended - ONLY use it on a local network you trust!" first,
what keeping it open means, this page's address, which a tap copies,
and a field to enter it into;
**Keep it open** is off until the address entered is this page's own as the
browser reads it: the same origin, scheme, host and port,
with no path but "/" or the page's own base under a prefix, and no user,
query or fragment; spaces around it,
the letters' case and other spellings of the same address do not matter,
and a line under the field says when it is not (FirstOwner D13, D28).
It is a confirmation, not a lock:
anybody on the local network may write the setting through the API.
**Back** shows the form again with what was typed in both.
Keep it open writes the setting `auth.keep_open`, reads who is in,
and closes the card as Skip for now does, Back and Select server off meanwhile;
a refusal is said under the field, and one that says the server has users now
turns the card to the sign-in.

### Start from a backup

**Start from a backup…**,
beside them where who is in says `new_box` (a store without a Cube,
a room or an integration, which a restore without a backup first would lose),
shows in the form's place, at its own height,
the start from another box's backup (AP ServerBackup, Block 11; docs/api-v1.md,
"A new box from a backup"), titled so, its source in focus:
**A file on this device**, whose **Choose the backup file…** sends it as it is,
or **On a backup target**,
its kind chosen of those the server reads from (not SFTP,
whose key only the old box's backup holds),
its fields drawn from what the server says of the kind,
as Server backups' form is, the secret a password field,
whose **List its backups** lists the target's backups and **Fetch this backup**
fetches the one picked; the target is stored nowhere,
and its fields and secret are emptied once the backup is fetched,
when the card closes and at a sign-out.
The backup's line says when it was made, by which Massimo,
its users, Cubes and rooms, and under the key's field which keys it opens with;
one of a newer Massimo says to update first, and is not opened.
The key is pasted into its field, or read into it from a file
by **Read the key from a file…** in the browser;
it goes in the body of the plan and of the restore alone,
and the field is emptied at each opening, at Back, when the card closes
and once the restore is sent.
**Open with the key** plans the restore: everything replaced, the Cubes,
and the switches of the old server's identity, with a warning where that server
still answers on the network, of its settings file and of its certificate files
where the backup holds them, each switch planned again;
a refusal of the plan, such as a server that cannot restart itself, is said,
in the page's language as the restore's errors are (AP ErrorCauses, D3-A),
and **Start from this backup** is off with it.
A backup that holds no key file,
or whose key file the plan says is needed or wrong (the plan's `keys` without a
`source`, or `source: file`;
the refusals `server_restore_no_identity_key` and `server_restore_key_wrong`),
shows a second field, **Key file of the backup's box**, hidden before,
where the text of that box's `identity.key` is pasted or read from a file
(**Read the key file from a file…**);
it is sent as `identity_key` in the bodies of the plan and of the restore where
it is not empty, held like the key and emptied with it (at each opening,
at Back, when the card closes and once the restore is sent),
and **Open with the key** plans again with it.
The plan's `keys` are said as text under the switches:
where the key file comes from, the CA and signing keys' fingerprints after and,
where they change, now, that they change, that another box has them,
how many former keys of the backup's box are added to this box's record
(`former_added`); the server's `effects`, English sentences written for a box
in use, are not shown.
The field takes the focus when it first appears.
Start from this backup asks first, then restores and follows the restart
by `/healthz`'s start as Maintenance's restart does;
then the card turns to the sign-in, saying that the backup's users sign in now,
and the page signs in as before.
A backup without an enabled owner is refused by its plan, and so never restored.
While a request of the step runs, Back and the card's Select server are off,
and Escape leaves nothing;
a refusal that says the server has users now turns the card to the sign-in.
The page behind the card is hidden as at a sign-in.

### The start, and the new owner

At the page's start and after a sign-out the start waits for the card:
the Cubes, the rooms, the stream and the providers are read,
and the poll starts, once it has closed,
only the version and the update's state before;
where a read of who is in opens it on a running page,
the poll and the stream go on behind it.
**Create the owner** turns until the owner is created,
signed in and the card closed, Skip for now and Cancel off meanwhile,
then a message says so,
and in the app, as a warning, that the login by fingerprint was not kept
where it was not.
Where the server's answer lists what was set up before the owner and still works,
as a rule while the server was open (`open_setup`: an integration with its key,
or one whose key may still be collected, a sign-in provider,
a role added or changed, a capability turned off, a server-backup key or target),
the message says that too,
"Still in effect from before you: …", by name,
and is a question then, which stays until it is closed,
its **Show** under the text, left of its ×,
never taller than the window;
Show opens System settings → Integrations with the card in view and its heading
in focus where an integration is listed, else the log with its title in focus,
whose line of it stays a warning until it is marked seen (AP AccessEnds, D11,
D13).
A sign-out takes the message away, as every message.
Where the server has users after all,
another device having made the owner meanwhile,
the card becomes the sign-in's, the password's way chosen,
with a line that says the owner exists now;
a later sign-in on a server seen open with a store opens on the password's way too,
on one without a store on the API key's (FirstOwner D42).

### A server without an owner

A server kept open on purpose (the setting `auth.keep_open`) and a server
without a store do not ask.
Until the owner exists everything is open,
and a warning under the header's rule says so and what closes it:
the first owner, or `MASSIMO_API_TOKEN` in the server's settings file
(`-token` for a server without a store).
It goes once the server asks who is there.
On a server with a store it has **Create the owner…**,
which opens the sign-in card with the first owner's form,
and **Hide**, which hides it in this browser while the server has no owner,
the focus then on ☰'s button;
the hiding is forgotten as soon as this browser learns that the server has users,
from who is in or from a sign-in asked for (FirstOwner D45),
so that a server open again shows its warning (FirstOwner D2).
A server without a store keeps it as it is, without buttons (FirstOwner D39).
☰'s Create the owner… and System settings → Users open the card too.

### The automatic update's question

Under it, for a holder of `update`, the automatic update's question,
on every page, where automatic updates are on and an update is due,
as GET /api/v1/update's `auto.ask` says (`docs/api-v1.md`):
the version out, the window it is installed in tonight, the server's time,
and **Install now**, **Tonight** and **Skip this version**.
The answer is the box's (`PUT /api/v1/update/answer`):
Install now starts the update, Tonight leaves it to the night,
Skip this version keeps the night from installing it until a newer release is out.
While the server's next start refuses the settings file,
Install now asks first, under the one pressed:
the update's question, as Update asks it in Software update,
with the sentence that the server does not come back until the file is fixed;
its Install now starts the update, and Cancel closes the question,
the focus on Install now, with nothing sent.
Install now reads that at the press (`GET /api/v1/restart`), turning meanwhile;
without a refusal, or where the read fails, it starts the update at once.
The question goes in every other browser at the answer's line in the log,
and a refused answer says why under the buttons.
Everyone else sees nothing new.

### The card on a running page

Opened so on a running page, the card hides the page as at every opening,
and the page stands still behind it, its poll stopped and its stream closed,
a restart's end opening none meanwhile (FirstOwner D34, D35);
what a part follows by itself goes on (the log's own poll of All Cubes,
an update or a restart being followed),
a read of it refused while the owner is being made waiting for the sign-in;
**Back to the page**, in Skip for now's place, closes the card,
starts both again and gives the focus back to what opened it,
marking nothing as skipped (FirstOwner D36); Escape does the same,
on the form and on the confirmation that keeps the server open,
but not while a request of the card runs,
and where the card's ☰ is open the first Escape closes the ☰ alone (AP LooseEnds, D3);
the card at the page's start and a sign-in the server asks for are not left by Escape;
after Create the owner the page it was opened on is shown again,
read anew as the owner (FirstOwner D37).
A request refused while the owner is being made waits for the sign-in it ends in,
a read sent again, a write said not sent;
where the server gets its owner elsewhere,
the card turns to the sign-in as a refused request's sign-in:
the page's settings still to be saved held, a stepped setpoint dropped,
and another user's sign-in forgets the open page.
The first owner's name is checked as a new user's is (System settings → Users),
and its password is registered by OPAQUE, as every password the page sets.

## After the sign-in

What the signed-in role may not do is not shown (docs/api-v1.md,
"Authentication").
The live updates come over a stream that opens with a single-use ticket,
so the session never appears in a URL.
After an interruption the page opens a new stream that resumes after the last
event it read, so what happened meanwhile still arrives;
where the server no longer holds it, the page reloads the rooms (docs/api-v1.md,
"GET /api/v1/events").
It is one stream of every Cube, and the page holds every Cube's rooms,
so that a Cube looked at is drawn at once
from what the page holds where that is current
([The stream](../ui-internals.md#the-stream)).
A room's tile whose configuration has the focus is not drawn again under a click
or the user's typing, for a state event or a reload of the rooms alike;
it is drawn once the focus has left the configuration.

## Settings not saved yet

Settings typed and not saved (Cube settings, a room's virtual thermostat)
stay while the page is loaded, across its pages and the Cube seen;
moving to another page or choosing another Cube asks nothing,
since the disks of the problem lists say where they are.
Closing the tab, reloading it or going to another site while such settings have changes,
also those still being typed or being saved,
the browser asks with its own prompt, which says nothing of the page:
leaving drops the changes; staying, every changed form is unsaved now,
with its sign and its disk,
and a second later the page shows **Settings not saved**,
a dialog that lists them, red where a save failed,
each a button that closes it and opens its settings with the focus in them,
from any page, and **Close**;
the second keeps the dialog off a page that is leaving while the next one comes.
A browser asks only once the page has had a click or a key.
**Sign out** (or **Forget key**), which drops them too,
asks first with the same dialog, with **Stay** and the button that signs out;
without such changes it signs out at once.
The dialog closes by itself once the last of its settings is saved or reset,
and a sign-out it asked about then goes on, since nothing is lost any more.

## A session that ends

A session that expires, is revoked, or ends in another tab,
asks for a sign-in and nothing more:
the page forgets it at the first request the server refuses,
so that its reads and its stream do not go on sending it,
which the server refuses each time but does not count toward the address's lockout,
a session that ended being no guess (`docs/api-v1.md`, "Authentication");
the same user signed in again finds the changes,
another user does not.
What the page was reading when the session ended it reads again after the sign-in;
what the user did, a setpoint, a save, a deletion, any request but a read,
is never sent again, whoever signs in and however much later: it fails at once,
red where its result shows, as not sent since the user was signed out.
A settings change so refused goes back at once to the value that held,
which its field then shows:
the page sends it neither with a later push nor with the settings a sign-in
hands a server that holds none of the user's,
and the user makes it again if they want it (AP SteadyTests v1.1, D14-A).
A colour scheme saved,
imported or deleted so goes back the same way to the schemes that held,
the choice and the page's colours with it (AP SteadyTests v1.2, Block 19).
A setpoint stepped and still waiting for its two seconds is dropped as the sign-in opens,
and its tile says so;
a settings change waiting for its second waits for the sign-in.
The same user's sign-in sends it, a colour scheme's and a notification rule's too,
over what the server holds, whose other settings stay;
where the page is left with the sign-in open (a reload, a closed tab,
the app's Back or Cancel),
the browser keeps the changes waiting, with the user's name,
and the same user's next sign-in in this browser sends them;
another user's sign-in, or a sign-out, drops them,
with the settings this browser kept of the user who left,
and a change said not sent is not among them (AP SteadyTests v2.3, Block 11).
What is kept is the settings, the schemes and the rules alone, nothing secret
(`massimo.held`, gone once taken);
where the browser keeps nothing (its storage blocked), they are lost.
Each change is judged on its own at that sign-in,
each setting, each colour scheme and each notification rule
(AP SteadyTests v2.5, Block 18, D98-C):
the page keeps with it the value it replaced and when it was made,
and a change more than 12 hours old is dropped,
on the same page too;
one whose setting the server holds neither as it was before
nor as the change made it was changed meanwhile, on another device,
and is superseded: the newer value stays;
one the server holds already is passed over; the others are sent.
Of the notification rules only those changed go over the server's.
The settings and the colour schemes are saved one after the other,
the settings first, also where the scheme editor's **Save**, **Import**
or **Delete** changed a scheme first;
between the two saves another device may read a chosen scheme
that is not there yet, and shows the default colours until its next read.
Each is taken only just before its own save:
a colour scheme whose save waits behind that of the settings is still waiting,
so that where the settings' save meets the 401 the card holds the scheme,
which is neither said not saved nor taken back
(AP PageLeftovers v1.4, Block 9);
its choice, a setting, goes back with the refused save.
Where the page knows nobody any more
(the read of who is in failed, its card dismissed),
the card holds no waiting save:
the scheme goes at once and is said not saved.
What still waits is sent only for the user who changed it:
another user's sign-in drops it.
No setting, colour scheme or notification rule is saved
while the page has not read who signed in,
also where the sign-in card is closed before that
or the page knew nobody before:
what waits goes once the page has read that it is the same user,
and is dropped where it is another,
whose own notification rules the card then reads anew,
off until they are read
(AP PageLeftovers, Block 10).
A change still waiting when the page forgets who was signed in,
at a sign-out or where the read of who is in fails,
is dropped with the browser's settings and said not saved:
it is never sent later,
which would send what the browser holds by then.
The line saying a save failed goes once another user is known to be signed in,
so that they do not read of another's change;
the same user signing in again still sees it.
A save sent as the page was hidden that fails,
on a page that lives on and still knows the same user,
is sent again, and a failure of that is said;
while the sign-in card is open, the card holds it.
One that fails while the page knows nobody is not tried again,
and nothing is said.
Where the app has no proof to send a save with as the page is hidden,
that save stays waiting.
A change made while the settings are being read is kept:
the page sends nothing meanwhile,
lays the changed setting or colour scheme over what it read,
and sends it after.
A colour scheme waiting behind the settings' save waits like any other:
a read of the settings begun then keeps it,
and a page left or hidden, or a sign-out, sends it at once.
One that the sign-in card takes while they are read
stays in this browser,
and is judged at the sign-in as above;
where the card is dismissed it goes as any change the card held.
A notice at the top of every page, edged as the failed sign-ins' is,
**Some changes from before you signed in were not saved**,
lists each change dropped or superseded,
the setting, the scheme or the rule as the page names it, with its value,
and why ("Language “Deutsch”: superseded, it was changed in the meantime.");
it stays until its **Hide**, which gives the focus to ☰, a reload included,
for that user alone, and goes at a sign-out (`massimo.kept`).
Another user's sign-in drops the changes without a word.
For the same user a form's draft stays,
so that it is one click on **Save** again,
and where the page's message line said that a write was not sent,
the line says it again after the page's reload,
unless the reload put something there.
Another user's sign-in forgets on the page what a sign-out forgets:
the first user's settings in this browser,
which the page would otherwise hand to the second user's account, the drafts,
the settings changes still waiting, every line that said a write was not sent,
and the Cubes' data, which loads again.
The stream's ticket alone,
which the page asks for by itself and which changes nothing,
waits for the sign-in as a read does.
A request sent before a sign-in, with another token or none,
whose 401 comes once the sign-in is done,
as a read the card's slow link held back, opens no sign-in again (AP MobileApp,
D68-A): a read is sent again with the new session,
a write so answered fails as not sent, as any other, and is not sent again.
A change that the page sends once more by itself,
after a wait, a corrected clock
or a dialog that asked for the password or the second factor,
goes under the sign-in it was first sent under, or not at all:
where the page holds another sign-in by then, the same user's too, or none,
it fails as not sent;
where the server had answered that the change was still running,
it says instead that there was no answer
and it may have been done all the same (AP PageLeftovers, Block 11).
A sign-in that replaces the session the page holds,
the card opened on a running page,
ends that session at the server (`POST /api/v1/logout`),
in the app through the app, which holds it (docs/app.md);
a key replaced is not ended: a key is revoked under My profile.
The page that reloads by itself when the server has a newer version
waits while there are any.

## A session taken to the home address

A browser keeps each address's storage apart,
so that the page at the box's home address has no session of its own
(AP ServerTrust, Block 14, D46-B, D52-A).
While the page is signed in by a sign-in of its own,
not with an API key or the server's token,
and knows an address at home,
it holds a handover token for its session
(`POST /api/v1/me/handover`): asked for at the start, at a sign-in
and once the server is back,
renewed at a poll once it is ten minutes old or a link has carried it,
and kept in the browser's storage, `massimo.handover`, for every tab alike,
with its end:
a tab stores an answer only if it ends later than the one kept,
so that it does not put back a token the box has replaced since.
A password the page sets drops it, as the box empties its own,
and the next poll asks anew.
It goes nowhere until **Open at home address** is clicked:
the new tab's address is the home address
with `#handover=<token>&user=<name>`, and this page keeps both.
The app's page does neither.

The page opened so reads the two and removes them from the address bar
before anything else (`boot.js`), and has the box check the token
(`POST /api/v1/login/handover/check`), which uses it not up.
Where the box would take it, the page asks **Continue as <name>?**
in a dialog, also where this browser has a session there already,
saying that the page it came from is signed out.
A check that got no answer asks too: the exchange then has the last word.
Where the box refuses it, the dialog asks nothing:
under the title **Session not taken over**, which names no user,
it says why, and its **Close** leads to the sign-in or the page.
**Cancel** exchanges nothing and has the box discard the token
(`POST /api/v1/login/handover/discard`);
the page goes on as it was, or to the sign-in.
**Continue** exchanges the token (`POST /api/v1/login/handover`):
the page is then signed in, a session it had before is ended,
and the page it came from is signed out at its next request,
which the server answers `401` `session_moved` in place of `token_wrong`:
the page drops its token as at any 401 and opens the sign-in, and says once, on the
card, that the session was taken over at the home address, and that, if that was
not the user, they should change the password in My profile with the box
**End my other sessions and API keys** ticked.
The line is said at that card's opening alone: a card that is open already
keeps what it shows, and the words are dropped, as are they where a provider's
refusal takes the line.
A session that merely expired gets no such line.
The name only words the question:
an answer of another user ends the new session.
A refusal of the exchange is said the same way, under the same title:
the token no longer works
(replaced, used, ended, or a password changed),
or the box does not take it because the request did not come from home.
Where the exchange got no answer, the dialog says so and stays.
The try may have gone through all the same, the answer alone lost:
the next try then says that the handover no longer works,
and the user signs in.

The box's certificate is what protects the token on the way:
whoever answers at the home address after a user clicked past
the browser's certificate warning could pass the token on;
with the box's CA installed they cannot.
A browser may keep the opened address, the token in it, in its history:
the token is good once and four hours at most.
