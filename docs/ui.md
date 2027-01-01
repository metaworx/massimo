# Using the web UI

`massimo serve` serves the web UI at its listen address, by default
<http://127.0.0.1:8099/>. A box installed with `massimo install` serves it
on the address its `-listen` names.
The page works on a phone as well as on a desktop,
and follows the system's light or dark mode.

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
The server's setting `auth.password_reveal` turns the eye off (System settings → Users,
below); the page learns it from `/healthz` before anyone signs in,
so that the card shows the eye or not from its first drawing,
and none shows until it has answered.
An API key's field, and a provider's client secret, have no eye.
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
in a warning (below, "Questions before an action"),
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
While it asks, the page shows the card alone, with the logo and,
at its foot, the version, and no header,
the card as far from the window's top as from its bottom
(a card taller than the window starts at the top and the page scrolls);
from its first moment until the server has said who is in,
the header's logo and name alone,
so that no button shows before the sign-in:
Sign out forgets what the page loaded of the Cubes,
so that the next to sign in sees nothing of the last session.
The password stays in the browser:
the page signs in by OPAQUE (docs/api-v1.md, "The sign-in by OPAQUE"),
running argon2id itself while the button turns,
a fraction of a second on a laptop, more on an old phone.
A user whose password the server still hashes (`auth_version` 1) is signed in
with the password after the OPAQUE attempt, while the server takes that,
and the page registers the password by OPAQUE at once:
it is the last time that password goes to the server.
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
What the signed-in role may not do is not shown (docs/api-v1.md,
"Authentication").
The live updates come over a stream that opens with a single-use ticket,
so the session never appears in a URL.
After an interruption the page opens a new stream that resumes after the last
event it read, so what happened meanwhile still arrives;
where the server no longer holds it, the page reloads the rooms (docs/api-v1.md,
"GET …/events").
A room's tile whose configuration has the focus is not drawn again under a click
or the user's typing, for a state event or a reload of the rooms alike;
it is drawn once the focus has left the configuration.

Settings typed and not saved (Cube settings, a room's virtual thermostat)
stay while the page is loaded, across its pages and the Cube chosen;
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

## Menus and tips

A menu, a tip and a room tile's list of temperatures float over the page,
under the button that opens them,
as wide as their content, up to the window less 16 px at each side
(AP Dropdowns v1.0, D11-A).
Where one does not fit below its button,
the page scrolls until it does,
at most until the button is at the top,
just under the header and a page's row under it;
only then does it scroll in itself, the page not taking the scroll over.
One that grows while it is open, so that it would end below the window,
scrolls the page on in the same way.
One under a button in the header or in a page's row, which stay at the top,
leaves the page where it is.
None opens above its button
(the tooltip below is no box of this stack),
but in a dialog that lies over the page, whose edge would cut it off:
there a box floats past that edge,
and moves up where the window is too low to hold it under its button.
One is open at a time,
but the one another is opened from inside, and one waiting for what it has sent,
stay open.
A tap or a click outside it, Escape, a change of page and a sign-out close it,
Escape giving the focus back to its button;
where a dialog lies over it, Escape and a click in the dialog are the dialog's.

The tooltip of an icon-only button is none of these
(AP UiCleanup, Block 9; D83-B, D114-A;
`Tooltip`, mounted by `mountTooltip` of `shared/tooltip.tsx` in each page's entry point):
one box that shows the `data-tip` of a button or a summary that shows an icon
or a character and no word, a ☰ and a ⋯ among them:
its title where it has one, else its name.
It shows 0.4 s after a real move of the mouse onto the button
(a page that scrolls under a still mouse moves nothing),
at once on the keyboard's focus (`:focus-visible`),
and on a touch screen after a hold of 0.5 s,
whose release is no press of the button.
A tip that the mouse showed can be hovered:
it stays while the mouse is on the button, on the tip
or in the gap between them,
and a press on the tip presses nothing and takes the tip away,
so that a second press reaches what it covered.
It goes with the mouse leaving the button and the tip, the focus leaving it, Escape,
a press elsewhere, Enter or Space, a scroll that moves the button, a resize
and the button being hidden or in a fold that closes;
none of these is taken from the page:
Escape still closes a menu, and the tooltip neither closes a menu
nor counts for the app's Back.
The focus that a menu gives back to its button as Escape closes it
shows no tooltip: after an Escape none shows for a focus
until Escape is released, another key is pressed or a press comes.
A button that is hidden has none to show.
On a touch screen a finger down on such a button keeps the browser's own
long-press menu away (Android 12 and later send it at about 0.4 s,
before the hold of 0.5 s, and it would cancel the touch),
and the style sheet starts no callout or selection there.
It lies above its button, centred on it, 16 px inside the window's sides at most,
and under the button where it would start less than 16 px from the window's top
(the header's buttons);
for a button in a modal dialog it lies in that dialog, as the bubble does.
Such a button has no `title`, which the browser would show as a second tooltip
and not on a phone, but `data-tip`, and `aria-description` where its text
says more than its name, so that a screen reader keeps what the title told it
(`tipAttrs` of `shared/icon.tsx`;
`iconButton` and `button`'s `icon` option of `components.js`).
A button with a word keeps its `title`.

## Questions before an action

An action that cannot easily be taken back asks first (AP Dropdowns v1.0, D3-C).
The question floats under the button that asked, as a menu's list does
(above), and the button stays where it is, as does everything around it.
One asked from a menu floats under the menu's button.
It lines up with its button's right edge,
and moves right just far enough where the window lacks the room to its left,
as do the **Change** forms of an API key and of a linked sign-in account.
It says what the action does and offers **Cancel**
and the answer that goes on, named after the action,
which has the focus as the question comes, so that Enter goes on
(AP Dropdowns v1.2, D15-C).
A question that comes only once the server has answered,
as Software update's does,
leaves the focus where you have gone meanwhile,
so that what you type there answers nothing.
An Enter held down answers nothing:
it takes a press of its own, also at the second of two questions in a row.
Nor does the second click of a double click.
Escape, a tap or a click outside it and a change of page are Cancel.
While that answer is being sent, the question stays, both answers off,
and so are the other buttons of its form; only a sign-out closes it then.
Where it does not fit the window, its text scrolls and the answers stay in view.
Two questions differ: the one about a shorter time under Maintenance's Limits
floats under its list, which keeps the focus, and the one about a password that
could not be checked has a third answer, **Try again**, which has the focus.

A question shows what it is, **Cancel** white on each:

| Kind | Mark | The answer that goes on | Asked where |
|---|---|---|---|
| normal | none | the accent colour | nothing is lost: setting a Cube's clocks, moving a device to another room, a repair that only resets or adds, a replacement of a device whose life has ended already |
| warning | amber triangle | amber | the action removes, ends, restarts or overwrites something, or goes against advice: every other question, a Cube restore's commands among them |
| error | red cross | the accent colour | a failure; nothing asks one yet |

The amber and the red are the colour scheme's warning and error colours.

The mark is hidden from a screen reader, which is told the kind in words
(AP Dropdowns v1.2, Block 4):
the name it reads as the question opens starts with the word of the kind,
**Warning:** or **Error:** in the page's language, and then the question's text.
The word is said once and first, and is not drawn;
a normal question has none, and its name is its text.
What a question shows under its text is not touched by it.

## Toasts

A message at the page's foot says what became of something the user did,
or what the server tells
(`showToast` of `components.js`, over `shared/toast.ts`; AP UiCleanup, D85-A).
It has a kind, which colours its left edge:

| Kind | Edge | What it is for |
|---|---|---|
| error | red | something failed |
| question | the accent | it offers a button |
| warning | amber | something needs a look |
| success | green | something was done |
| info | grey | something to know |

An error and a question stay until they are closed,
and a screen reader is told of them at once;
the others go once they are read, and it is told politely.
A card is told once, as it first comes into sight:
a card that waits to arrive or lies hidden in the pile
is hidden from a screen reader (`aria-hidden` on its cell),
and one that comes forward again has no live role, so that it is not told again;
a message put under its key again is told anew.
The reading time is that of the title, the text and the links' labels,
at 8, 12 or 18 characters a second as **Reading speed** under My settings says
(12 on the apps' connect page, which has no settings),
at least 2 s and at most 15 s (`autoMs`, `shared/time.ts`);
the line that says how an action went takes the same
("Signs, texts and buttons").
With **Messages stay until closed** no message has a time.
A caller may give one: `timeout` 0 stays, -1 is the reading time,
even for an error or a question, any other number the milliseconds.

### The column

Messages show as a few previews over a pile (AP UiCleanup, Block 10;
the open pile, its gestures and Clear all are Block 11's, "The open pile").
Every arrival is a preview, shown in full above the pile, the newest on top,
8 px apart; the pile holds the others, as a queue, and its front card stands
at the foot with a bar under it once two cards lie in the pile.
Behind the front card up to two frames stand for the hidden cards,
each stepped 6 px up and to the right, with the colour of its card's kind
at its left edge; the front card stands 6 px to the left of the margin for
every hidden card, and keeps its side while the user is on it.
Above the topmost preview stands **Hide previews**,
which puts them into the pile.
A lone card is the pile's front card, with no bar while the pile is closed.

`#toasts` is 16 px from the window's foot and side, outside `#page-root`
(the password box makes that inert), above the password box's layer;
while a dialog of the browser's top layer is open (Restore a backup, the
second factor box, the apps' connect boxes, `FormsDialog`) the column stands
in the topmost one, and goes back when it closes (`toastover.ts`).
While a question box is open it steps aside and drops nothing, and no time
runs.
The web page's "back to top" button stands above the column while it holds
messages (`--toasts-h` on the document element).

**The times.** A success, warning or info message whose reading time is 10 s
or less is short: it counts its full time as the lowest preview and is gone.
Any other, an error and a question too, is bound for the pile: it runs its own
5 s from its arrival and then falls into the pile, each counting its own
5 s. Of the previews that will be gone only the lowest counts down, and the
front card's time stands while the lowest preview counts, so that two cards
never run out at once; only where the pile is one card and the lowest preview
is short does the preview wait and the front card count. A card that becomes
the pile's first restarts at its full time: a success or a warning its reading
time, an error or a question its turn of 15 s, after which it goes to the back
of the pile where others lie behind it. A hidden card and a card waiting to
arrive count nothing, and **no time runs while a card moves**, while the page's
window is hidden, while the column steps aside or **while the help is open**
(UiCleanup.D90-A, `setHelp` of `toaststore.ts`: every time stands,
none runs on in the background; `plan` is the one place that says which time
runs). A line along each card's foot shows the time it has left:
solid where the card is gone at its end, dashed where it moves on (into the pile
or to the back), blue while it runs and gray while it stands,
none for the preview that waits for the counting front card;
with less motion asked for it goes in quarters, followed live.

**Holding.** The mouse resting on a card (at most 30 s since it last moved),
the keyboard's focus in it, a finger or a pen pressing it and a text selected in
it stop that card's time alone; the mouse on **Hide previews** holds the ladder.
A preview that is held holds every newer one and the front card,
and arrivals wait without room (state `waiting`), where they would fit too,
until it is let go;
a held card keeps its size and its place
(a held front card takes the bar's room, or gives it back, once it is let go),
and a mouse that moves through a gap keeps what it held for 0.25 s.
A card that moves by itself (the page, not the user) is guarded for 1 s,
and so is a card that has just arrived:
its **×**, answers and links are dimmed and do nothing; a card that stays
and comes into the place of a card the user just cleared is shielded for 0.5 s,
and **Hide previews** is off for 0.5 s after it moved, 1 s where the page moved
it. The user's own action never guards what it moves.

**The limit** (My settings, **Shown in full**: 25, 40 or 60 % of the window's
height, 40 by default; 40 on the connect page) covers the whole column: the
lowest preview is pushed into the pile while the column is taller, a held card
is not pushed out, and where the front card and one preview alone are too
tall their texts shrink, the longer first down to the other's length, then both
alike, none below a line and a half; a shrunk text scrolls inside its card and
fades at its foot.

**The ladder.** When a preview leaves (closed, its time out, or into the pile)
the cards above it fall once it has gone a third of its way
(`FRACTIONS.LADDER_FALL_FRACTION`, a test may set it): the wait is derived from
the durations and curves of `toastconst.ts`, which the style sheet reads as
custom properties on `#toasts` too, so that style and store cannot drift.
With less motion asked for there is no wait and no slide.

A card has no long-press menu where it is touched or pressed by a pen:
`contextmenu` from a touch or pen pointer is prevented, never from a mouse or
the keyboard and never on a link, and `-webkit-touch-callout: none` stands on
the card.

### The open pile

The pile opens (AP UiCleanup, D95-A,
Block 11) as every card in one column in the pile's order, not the time order:
the front card at the foot, the cards behind it in their queue,
then the previews, the oldest first, so the newest stands on top;
every card shows all its text and has no time line, nothing is guarded,
no time runs, and the page behind is dimmed.
The bar stays at the foot, 8 px under the lowest card; every gap is 8 px.
It is a **mode of the column**, not a second one:
`#toasts` gets the class `open`,
the cells are the same elements (a card keeps its focus,
its selection and its pointer's hold), each in the flow of `.toast-view`,
a column that scrolls from its foot (`column-reverse`) by the browser,
so that the scroll stays in the column, the page behind never scrolls,
and a message that comes stands at the top and moves none in view;
`#toasts.still` keeps anything from sliding while the mode changes.
At the column's ends it bounces.
Where cards lie beyond its foot it fades there (12 px).

**Opening.**
A tap or a click on a card,
a gap between cards (it flashes the two on its sides,
the nearer keeping its place), a frame, the bar or the layer behind opens it,
a lone card's too;
the card tapped keeps the height it had on the screen as far as it then shows in
full (a card higher than the window shows its top), has the focus,
and flashes about a second (`FLASH_MS`;
a steady outline where less motion is asked for).
In the open pile a tap anywhere closes it,
and so do Escape and the toggle in the bar, which is a button:
**Open all messages** (the basket with its chevron turned up) or **Close the
pile**.
Nothing opens or closes it where the press was a hold (`PRESS_MS`), a drag,
a swipe, a text selection, the second click of a double click,
within a third of a second of the user closing a card with its ×,
or on a button, a link or a field (the bar's buttons do only their own job).

**The keyboard**
(UiCleanup.D105-C, UiCleanup.D104-A).
**Hide previews** comes first in the page's order, then the front card's bar,
so its buttons (send to the back,
the toggle) and **Hide previews** can be reached and pressed without reaching a
card.
A card's own control (its ×, a copy icon,
its buttons and links) that Tab or Shift+Tab reaches opens the pile,
a lone card's too; the focus stays on it and the card keeps its place;
a focus a click or the page gives opens nothing.
Tab past the open pile's last stop, or Shift+Tab before its first,
leaves it and closes it;
Escape closes it and puts the focus back where it was before it entered the
column.
In the open pile Up and Down go by one card, Page Up and Page Down by one page,
Home and End to the ends, the focus with them; closed,
these keys keep their usual meaning,
and in a box opened from the bar they are the box's.
The Tab order is the cells' order in the page: while the pile is closed the
order of arrival (the cards that lie hidden are not reached),
in the open pile the order of the screen from its foot up (the front card with
its bar first, then the cards behind it in their queue, then the previews),
which a card sent to the back or one that moved on has left behind the
order of arrival;
Tab goes up the pile, Shift+Tab down.
The cells take that order as the pile opens and the order of arrival again as it
closes.
Preact moves a cell with `moveBefore` where the browser has it, which keeps the
focus; a browser without it (an older Chromium, any other that has not got it
yet) moves it by `insertBefore`, and a node that is moved lets go of the focus
there, with a `focusout` that has no related target.
The column then says that it is being drawn (`holdFocus`, `drawing`), so that
this is no Tab that leaves the pile, and gives the focus back to the control
that held it.
The closed column can be entered at the cards that show only, so Shift+Tab into
a pile with no previews enters at its front card, and the cards above it are
reached by Tab and the keys.
Where the control that holds the focus goes or is hidden meanwhile (the toggle
of a lone card's pile, which the bar leaves as the pile closes, and Clear all's
button, when the clear closes the pile with the last messages), the focus goes
to the element outside that had it before it entered the column, where that is
in the page still, else it is let go of, on the page (`body`), and never stays
on what is gone (`holdFocus`).
**Hide previews**, pressed by the keyboard, goes with the previews it hid, and
the focus goes on to the front card's bar (send to the back, else the toggle)
before it would go back to where it was.
While a question box is open the column steps aside, hidden, with the pile open
as it was and nothing dropped; the pile's keys and its wheel stand off, so that
they are the box's and the page's, and it has them again when the question has
gone.
The wheel's listener, which may cancel a scroll, is on the window only while
the pile is open.

**Scroll arrows.**
While cards lie beyond the column's top or its foot an arrow in the look of the
"back to top" button stands at that end (**Scroll up**, **Scroll down**);
a press scrolls one page with one card of overlap (to the end where less is
left).
A tap where an arrow has just gone does nothing for a second (`GONE_MS`),
as it would hit the card under it.

**Swipe**
(UiCleanup.D81-A).
A finger or a pen (a mouse drag selects text) drags a card to the right:
the card's box follows, the bar and the frames stay,
and past a third of its width (`FRACTIONS.SWIPE_COMMIT_FRACTION`) it closes,
else it springs back;
`touch-action: pan-y pinch-zoom` keeps the page's vertical scroll,
and no other direction does anything.
A hold of half a second is a selection, not a swipe.

**Clear all**
(UiCleanup.D86-A).
While the pile is open the bar's second button,
the basket with a cross (`icon-basket-clear`), opens a `Float` box above it,
right-aligned, **Clear messages?**, with a checkbox for each kind present,
in the order of the kinds, each with its sign and count ("2 errors").
Every kind is checked but questions, unless only questions are there;
the box's button says **Clear N messages** and is off with none checked;
**Cancel**,
Escape and a press outside close the box and leave the pile as it is,
the focus back on the button that opened it.
The pile stays open after a clear and closes with the last card.
The box is no `confirm-box`: the column does not step aside for it.
The column is a live region, so the box says `aria-live="off"` (`quiet`),
as the help's does, and the focus (on Cancel) gives a screen reader the box.
A finger dragged on the box's foot or on a scroll arrow (`touch-action: none`)
scrolls nothing behind it, and on the box's rows or its title it pans the box's
body where that has more than it shows (a low window), the page behind
never moving with it, at the body's ends neither (the body is a scroller with
`overscroll-behavior: contain`; panning is turned back on below a scroller, so
`touch-action: none` on the box as a whole would not hold there).
The wheel turned over the box's parts scrolls neither the column nor the page.
`Float` and `Floating` take `above` for it (also in a modal dialog, `inWindow`),
and `Choices` rows in the check look carry a sign (`ChoiceMore.sign`).

**The help**
(UiCleanup.D94-A, UiCleanup.D90-A).
The bar's first button, at its left end, is the **?**
(`HelpButton` of `help.tsx` with a `box`, named after "the messages",
its tooltip **About these messages**).
It opens a `Float` box (`HelpBox` of `toasthelp.tsx`, `role="dialog"`,
named by its title) above it, `above` and left-aligned:
its left edge is in line with the button's and its right edge is the column's.
It is no taller than the room above the bar,
and where that room is under 240 px (`HELP_ROOM`)
it takes the whole window, 16 px inside it at the top and the foot,
over the button (`Floating.whole`, `Float`'s `whole`).
There the **?** is pushed into the box (the owner's decision, 2026-12-20):
`popup.ts` tells the part after every placing whether the box took the whole
window (`Floating.placed`, `Float`'s `placed`),
and the box then draws a **?** of its own, a `HelpButton` in the pressed look
(`active`, `aria-expanded="true"`, the same name, tooltip and `aria-controls`),
fixed in the window at the place of the bar's, to a px
(`seat` of `toasthelp.tsx`, which reads the bar's button each time the box
is placed, so that it follows the bar's moves and the window's resizes),
in the box's foot, after its body in the Tab order.
The bar's own **?** stays under the box, whose layer (z-index 800)
the front card's cell cannot rise above, and is `inert`
while the box has one of its own:
it is out of the Tab order and of the accessibility tree,
so that one **?** only is reached and told at any moment
(`inert` of `HelpFloat`; set at once by an effect on `helpCovers`,
so that the focus Escape gives back to the bar's **?** finds it ready).
The box has a gutter at its left, the button and a gap wide, in that case,
so that no text runs under the button.
A press on the box's **?** closes the box as the bar's does:
by Enter or Space the focus goes to the bar's **?** as Escape gives it,
by the mouse or a finger to none (`pushedIn`;
a click with no pointer, `detail` 0, is the keyboard's).
A focus that rested on the bar's **?** as the window was made short
goes to the box's, and back as it is made high.
With room above the bar the box draws none.
Its text scrolls inside, its body in the Tab order (`scrolls`)
and the first to take the focus as it opens,
so that the arrows and Page Up and Down scroll it;
the wheel and a finger scroll nothing behind it.
The box is the column's own, drawn beside it as Clear all's box is,
and is no card and no result line:
no test that counts cards finds a sample of it.
Nothing of it is drawn while it is closed.
The column is a live region, so the box says `aria-live="off"` (`quiet`),
as Clear all's does, and the focus gives a screen reader the text.
The box follows the bar through every place it takes
(a resize, the front card stepping in),
shuts as the bar goes
(the last messages gone, the pile closed with nothing in it),
and shuts by the **?** again, by Escape, by a press outside
and by the focus leaving it (Tab or Shift+Tab: the box is no modal,
and no time runs while it is open, so it must not stay behind the focus;
`Float`'s `leave`);
a Tab without Shift on the box's last control closes it as well,
where that Tab goes on to the browser's own controls and no focus event
reaches the page (`popup.ts`).
Escape gives the focus back to the **?** (`popup.ts`), and so does Back
in the app (`MassimoParts.closeTop()`, which closes the box as Escape does:
the focus goes to the **?** where it was in the box);
a press by the mouse or a finger gives it to none,
as the **?** is in the front card's cell and a focus there holds that card's
time for as long as the pointer moves,
and the focus that left by Tab is not taken back.
As the bar goes with the focus in the box,
the focus returns to the element outside the column that had it before,
else it falls to the page
(`holdFocus` of `toastinput.ts`: the box is in the column, as the other
controls that go with the bar are).
A press that takes the box back is no tap on the column:
it never opens the pile.
The text is in six sections,
most with samples drawn as elements
(`aria-hidden`, classes of their own, `toast-help-*`).
A list with samples is a grid, its first column as wide as its widest sample
and 44 px at least: the label of the **Show** sample is wider than 44 px in
every language, and would run into the text beside it in a column of 44 px.
The first is the kinds, each with its sign.
The next is how long messages stay,
of which two texts follow the setting **Messages stay until closed**.
Then what the user can do:
hold a message by the mouse, the keyboard, a finger held for
the half second of `PRESS_MS`, or a selection;
open the pile; close a message by its × or a swipe; answer a question;
read a button's name;
and the second of `GUARD_MS` that dims the buttons after a move.
Then the time line (solid, dashed, gray),
with the line about less motion only while the system asks for less.
Then the pile: the bar and its counts,
the number of messages shown in full from **Shown in full**,
the front card waiting for the lowest message above it,
and the turn of `ROUND_MS`.
Last each button of the bar with its own symbol.
The numbers come from the constants and the settings,
so that a change of one changes the text.

**`cancel()` of a message in the open pile** (what showed it took it back)
leaves its card, marked **Resolved**, its buttons off (its × is not: it closes
the card), until it is closed; the handle's `done` resolves at once, and the card
goes when the pile closes.
A message shown again under the same key meanwhile is live again: the mark
goes, its buttons are on, and the pile's close leaves it; its handle's `done`
is a new, pending one (the first was settled by the take-back).

| Part | What it is |
|---|---|
| `PileFront({ behind, card, bar })` | The wrapper of a card (`pilefront.tsx`): the card and its bar as two adjacent boxes of one width and left edge, 4 px apart; `behind` is at most two kind names, a frame with that kind's left mark for each (drawn by `PileFrames`, `pileframes.tsx`); the layer behind the card and the frames, which lets no click through; every cell of the column is one, only the front card's has frames and a bar |
| `ToastBar` (`toastbar.tsx`) | The bar: 42 px high with a mouse (36 px buttons), 50 px with touch (44 px), a 4 px gray left edge; the help **?** at its left end; one count per kind with its sign, said in words to a screen reader, closer together and then each number under its sign where the width is short; "send the front message to the back" (`icon-basket-one`, off while nothing lies behind or the front card has just moved) while closed, "Clear all" (`icon-basket-clear`) while open, and at its right end the toggle (`icon-basket-open` to open, `icon-basket-pile` to close) |
| `toastgesture.ts` | The taps, the keys and the swipe of the column: `mountGestures` (once, on `#toasts`), `swipeable` (each card) |
| `toastscroll.ts` | The open column's scroll: the arrows, a page's move, the card that keeps its place as the pile opens, the bounce at its ends |
| `ClearBox` (`toastclear.tsx`) | The box of Clear all: a `Float` above its button, `quiet`, with a `Choices` in the check look |
| `HelpBox` (`toasthelp.tsx`) | The box of the **?** in the bar: a `Float` above its button, left-aligned, `whole` under 240 px of room, `scrolls`, `quiet`, `leave`; where it takes the whole window, a **?** of its own in the pressed look in its foot, fixed where the bar's is (`placed`, `seat`), the bar's `inert` meanwhile; its sections, samples and numbers |
| `ToastSign` (`toastsign.tsx`) | The sign of a kind, drawn as elements: octagon, circle, triangle, tick, rounded square |
| `layout` (`toastlayout.ts`) | Where each card stands, one function with the direction as its parameter (only the foot is built) |
| `toastinput.ts` | What the mouse, the focus and the fingers are doing |

The icons of the bar are Tab Stash's basket (MPL 2.0,
`third_party/tab-stash-icons/`): `icon-basket-one`, `icon-basket-pile` and
`icon-basket-clear` of the sprite in `index.html` and `connect.html`,
`icon-basket-open` (`icon-basket-pile` with its chevron turned over), and the
chevron twice, `icon-previews-hide`, of "Hide previews".

Messages stack in the order they come; a card has when it came,
its title where it has one, the text,
a copy icon for the whole and one for each code,
and its **×** at the bottom right, beside the text;
a card with buttons or links has them in a row of their own below the text,
left of the **×**, wrapping where they do not fit.
**×** closes it;
the focus it held goes back to where it was,
or from the keyboard to the card below it, else above.
A button does its own thing and takes the message away;
a link opens in a tab of its own and leaves it.
A caller gives at most two buttons (a convention, not checked),
and a message with a button is a question whatever kind it names.
A message put under a key already shown takes that one's place,
its time whole again.

A translated text may carry four tags, `<b>`, `<i>`, `<code>` and `<br>`,
without attributes.
`tTags(key, params)` of `i18n.js` reads them before the names are filled in,
so that a name that looks like a tag shows as written;
a plain string is never read for tags, and anything else shows as written.
Tags count nothing in the reading time and are not copied,
and a `<br>` copies as a new line.

`showToast` returns the message's handle: its `id` and `key`,
`state` (`waiting`, `preview`, `pileHidden`, `pileVisible` or `gone`),
`startTime` and `elapsed`, `cancel()`,
which takes it away (in the open pile it leaves the card marked "Resolved" until
the pile closes), `done`, which resolves with why it went (closed, timed out,
answered, cancelled or cleared), and `replace()`, declared and not built:
it throws.
`clearToasts()`, at a sign-out, takes away every message.
A question box takes none away: the column steps aside for it and drops
nothing, on the app's connect page as on the server's (UiCleanup.D107-A).

## Header

The header's row has Massimo's logo at the left,
the M as tall as the page buttons; at the right, the pile,
a pill that starts with the server's sign and shows every Cube's problems;
the Cube choice,
the cube in the colour of the server's link to it and the chosen Cube's name;
then the house, **Rooms**, and **☰**, the menu of every other page,
the Cube choice as near to them as they are to each other.
They all end on one line, the logo's baseline and the buttons' lower edge.
Where the row is short, it folds step by step, as far as it must:
first the logo becomes its M, the M with the clock in its V;
then the Cube choice becomes a button with the cube alone,
whose tooltip names the chosen Cube and which opens the same list;
then the pile goes to a row of its own under them, at the left.
The M stays at every width.
The row is measured as if ↑ were there,
so that scrolling never changes how it folds.
What sticks out of the row while it is measured is cut off,
so that the page never becomes wider than the screen for that moment.

The logo lies over the word "Massimo", which a screen reader reads:
the word shows until the drawing has come (`ui/brand/brand.svg`,
made by `make ui-brand`, `tools/brand/README.md`),
and stays where it never does.
The drawing has no margin: its bottom edge is the letters' baseline,
which the pile and the buttons end on.
Its colours follow the light or dark mode chosen, its letters the page's text.
The sign-in card, with the form that creates the first owner in it,
and the apps' connect page show the logo too, the card's larger,
above its title.

The header stays at the top while the page scrolls.
Scrolled, it keeps its rows as they are, the logo too,
and the lines under them go until the page is back at its top,
expert mode's line of the Cube's radio budget apart.
The compacted header has **↑**, back to the top, first of the page buttons:
↑ ⌂ ☰.

- **Cube**:
  a menu that chooses the Cube when the server has several.
  Closed it shows the cube in the colour of how the server stands with the Cube,
  then the chosen Cube's name (its serial where it has none):
  green while connected,
  amber while its lost connection is held open or it reboots,
  red while it holds the server's old connection, another client has it,
  or it is gone; its tooltip adds the serial, the address and the link in words,
  and the pile shows the link's sign with its mark where it is not connected (see Signs,
  under How the page is built).
  Open, each Cube has the cube, its name, its sign after it, always,
  then an icon for each kind of problem it has (the radio, a battery,
  a window open too long, a device's link and,
  for one who may change the settings, the cog,
  and the disk while the Cube's settings or the settings of one of its rooms'
  virtual wall thermostats are unsaved or a save of them failed),
  each in its worst colour, and under it its serial and address,
  the list as wide as they need; the arrow keys move between them.
  Closed, it opens at Alt+ArrowDown, Alt+ArrowUp and F4 too,
  as a browser's list, and at ArrowDown, as every menu,
  the focus on the chosen Cube,
  and the page does not scroll (AP ServerLimits, D16-A);
  open, it keeps a menu's keys:
  ArrowDown and ArrowUp move between its entries that can be chosen,
  the Cubes, the Cubes found, the search and, in the app, Select server,
  Alt+ArrowUp as ArrowUp, and Escape closes it, but F4 and Alt+ArrowUp do not.
  Wherever a Cube is named with its sign, the cube is before its name,
  in the text's colour, and the sign after it;
  a blue cube is the sign of the Cubes found and not served.
  Open, it stays open when data comes in, the focus where it was,
  and shows what came: a Cube's new name, a problem, a Cube found.
  In the app the list ends with **Select server**, which shows the app's
  servers (docs/app.md).
  The search's entry, **Search for new Cubes…**,
  asks the server to look for Cubes on the LAN (about two seconds;
  the server also looks every 30 minutes by itself),
  and reads **Searching…** meanwhile.
  What it found shows in a message at the page's foot ("Toasts"):
  the number of Cubes found and not set up,
  with **Show**, for a role that may add Cubes,
  which opens them in System settings and stays until closed;
  or that none was found;
  a failed search as an error, with the server's reason.
  Cubes it finds but does not serve are listed in the choice under "Found,
  not configured",
  as long as they answer: one that a search or the server's own look no
  longer hears leaves the list at the page's next poll.
  For a role that may add Cubes, a found Cube in the choice
  opens System settings with **Cubes** in view and its found list open,
  which lists them with **Add** and the lines for the server's settings file;
  for others the choice's entries cannot be chosen.
  A Cube the server finds by itself appears without reloading the page,
  and in the log.
- **The pile**, before the Cube choice:
  a pill that starts with the server's sign (below),
  then a green check where nothing is wrong on any Cube; where something is,
  an icon per kind (a Cube's link, the radio, a battery, a window open too long,
  the settings),
  and, first, your own second factor where you need one and have none, or the
  session has yet to give it: two keys, or the icon chosen under Appearance,
  in amber, one part of it blinking.
  The pill opens a list, whatever is wrong or not.
  Its first item is **Refresh now**,
  which asks the server for the current state now,
  turns while it asks and leaves the list open; under it, a row each,
  a label and its time, the times right-aligned: **Cube read**,
  how long ago the chosen Cube was read (the last message the server took from it,
  measured on the server's clock), **Server replied**,
  how long ago the server last answered the page,
  each "14 sec ago" in the page's language with its time of day as its tooltip,
  and **Current time** in the browser's time zone; they move on each second.
  While the server's sign offers something to do,
  that is the list's second item: **Software update** with the version,
  the reload for the server's new version,
  or, while the server cannot be reached,
  **Back to the server list** in the app and **Open at home address** in a browser.
  The second factor is listed first, under your name,
  as **Set up your second factor** or **Enter code**, which open its dialog
  (see "The second factor's warning and its dialog").
  Then the list says that nothing is wrong,
  or it lists every Cube with a problem as a heading,
  the cube before its name and its sign after it, its link's badge,
  and under it its devices with a problem as "Room › Device" with their badges;
  for one who may change the settings, **Settings**:
  a Cube proxy that does not listen, a settings file that differs,
  a Cube that discovery finds at another address than its fixed one.
  What discovery found and the server does not serve has the pill's last icon,
  a cube in the accent's blue with their number in a corner badge,
  as information rather than a problem, and its list's last group,
  **Found on the network**: "not set up",
  for a role that may add Cubes with a link to System settings → Cubes,
  and under it each Cube and Massimo proxy with its address,
  for a proxy the Cube it serves, and the Massimo server serving it,
  its name a link to the address its announcement on the network gives.
  A window open briefly is not listed: it is a state, not a problem.
  Its list is as wide as its entries need, up to the page's width, and,
  as every menu of the page,
  has a border a little stronger than a card's and a shadow,
  in dark mode a faint light glow, and opens inside the window,
  no higher than the room below it, and scrolls in itself, not the page; open,
  it stays inside the window as its pill moves,
  when the pill grows with the problems that come or the row folds.
  An open list stays open when data comes in, and follows it:
  a problem that comes is listed, one that goes leaves the list,
  until nothing is left to list and the list says so,
  the green check in the pill.
- **The version** is ☰'s first row, short and small, after Massimo's icon,
  its copy icon at the row's end, a rule under it;
  its tooltip is the whole version, "(server version)",
  and a click on it or on its icon copies the whole version and closes ☰,
  the focus back on ☰'s button;
  "Copied" shows at the window's foot,
  since a bubble above the row would go with ☰ (AP MobileApp, Block 20, D115-D).
  While the sign-in's card is open there is no header:
  the version is at the card's foot and first in its ☰.
  The Cube's clock is in the Cube's facts, under System settings → **Cubes**:
  the Cube tells it when the server connects, to the minute,
  and the page moves it on from then;
  a clock that was off by 90 s or more says by how much ("3 min ahead").
- **The house** shows **Rooms**, the header's one page button.
- **☰** holds every other page, at every width,
  each for the roles that may open it and with the icon of its page: **Log**;
  **Cube settings**, the chosen Cube's, for a role with `cubes` or with `pair`,
  **System settings**, for a role with one of its capabilities, **Maintenance**,
  for those and a role with `backup`, `settings`, `update`,
  `restart` or `reboot`,
  and **System info**, for every role with `read`; **Personal settings**,
  its tooltip naming whose they are, by display name and login;
  a rule, then in the app **App settings** and **This server's settings**,
  which show the app's own page with its App settings,
  or that server's settings open (docs/app.md; AP MobileApp, D73-A):
  the server's page neither reads nor saves them,
  each shown where the app has its call,
  and **Select server**, back to the app's servers,
  none of the three with "…", since each only opens a page (D96-A),
  and a rule after them;
  and **Sign out** (Forget key for an API key or the token, which asks first,
  under ☰; none on an open server),
  or on a server without users where the owner can be created from here **Create
  the owner…**, which opens the sign-in card with its form (FirstOwner D9),
  in the accent and bold, as the personal page's button.
  In a browser, without the app's three, the two rules draw as one,
  and no rule stands at ☰'s end where nothing follows it (Block 20).
  In the app **Sign out** shows the app's list once the session is ended and forgotten,
  in place of that server's sign-in card;
  where the app does not take the page there, the card shows, as in a browser.
  It is highlighted while one of its pages is shown, as a page button is,
  that page's entry marked current.
  While the log holds an open alert,
  a warning or an error not yet settled (see Log),
  ☰ carries one badge at its bottom corner (AP FailedSignIns, D3-A):
  an amber triangle or a red cross, and straight after it the log's count;
  the sheet of its Log entry turns amber or red, both named with the count.
  The badge is on the card's colour with a border,
  so that it shows on the highlighted ☰ too.
  An unsaved or failed form behind one of ☰'s entries gives ☰ the sign as well,
  the worse of the two;
  with no count the badge is the sign alone, on a disc.
  It hangs below ☰'s lines, and a long count grows to the left,
  under the icon of the button beside ☰;
  a number above 99 reads "99+" there.
  Open, it stays open when data comes in and when who is in is read again,
  the focus where it was.
  Closed, it opens at ArrowDown and Alt+ArrowDown too,
  the focus on its first entry, and the page does not scroll;
  open, the arrow keys move between its entries, round at the ends,
  and Escape closes it, the focus back on ☰ (AP ServerLimits, D16-A).
  The version row's copy text and icon are not entries: Tab reaches them,
  the arrow keys do not.
- The settings pages, Cube settings, System settings,
  Maintenance and System info, each have a row kept under the header, and in it,
  in the title's place, a button for each of them the role may open,
  with its icon and its name, always in this order,
  so that each keeps its place; the page shown is filled,
  and a click on it opens nothing.
  Below 900 px the buttons show their icon alone but for the page shown,
  which is as wide on every page,
  so that the buttons after it keep their places too: the longest of the names,
  as far as the row leaves room beside the sections menu's place,
  kept on every page; a longer name ends in "…".
  A role that may open one of them alone sees its title there, and no button.
- The page shown is in the address, Rooms without one: `#log`,
  `#me` (Personal settings, or at a card `#profile`, `#prefs` and `#notify`;
  `#profile?key=<id>` marks a key, `#profile?password` opens Change password
  and `#profile?factor` sets a second factor up,
  see My profile), `#cube` (Cube settings),
  `#system` (System settings),
  `#maintenance` (Maintenance) and `#info` (System info),
  so that a reload opens it again,
  the browser's back and forward move between the pages,
  and an address can be kept as a bookmark.
  The log's range, kind and device follow its page,
  as in `#log?range=today&kind=state&device=MEQ0000101` (see Log).
  A page the role may not open shows Rooms instead.
- Each page comes back at the place it was left,
  by its button and by back and forward alike;
  a page opened for the first time starts at its top.
- **Rooms** shown from another page,
  by its button, by back and forward or by the address,
  and by the page itself,
  for a room's form left unsaved, opened by its item from another page,
  or in place of a page the role may no longer open,
  polls at once, the rooms with it, as **Refresh now** does,
  so that the header and the tiles show what the server holds now,
  also what no event of the stream tells,
  and the poll starts anew,
  its next run a whole interval later (AP ServerLimits, D17-A).
  The house chosen while Rooms is shown reads nothing:
  the tiles follow the stream while they are shown,
  and **Refresh now** is the read asked for.
  Nor does the page's start, which reads the rooms anyway,
  nor a page signed out or asking for a sign-in, whose sign-in reads them.
- **↑**, round and filled in the accent's blue at the bottom right,
  shows on every page once it is a screen down,
  and another ↑ in the compacted header, first of the page buttons;
  each takes the page back to its top,
  the focus on the page's sections menu where it has one.
- **The server's sign**, first in the pile's pill,
  its state named first in the pill's label:
  the plug in green while the server answers;
  a blue "i" while an update is out,
  for one who may install it or choose its channel,
  a holder of `update` or `settings` (the list's second item opens Software update);
  an amber triangle, blinking, once the server runs a new version
  (the list's second item reloads the page);
  the open plug, blinking, the pill filled red, after a poll without an answer:
  the page's other signs are greyed, their state not known,
  Cube read says how long ago the last update came,
  and the page tries again at every poll,
  as **Refresh now** does at once.
  In the app the list's second item is then **Back to the server list**,
  with the icon of ☰'s **Select server**,
  which calls `connect()` (docs/app.md);
  it stands for every way the server is out of reach,
  the app's refusal to sign the request among them.
  The connect page probes each server and searches the network as it loads,
  and takes there, or asks for, a saved server's new address on the LAN
  where its rules allow
  (AP AppPages v2.2, Block 30, D53-A).
  In a browser the list's second item is then **Open at home address**,
  the box's address at home (the first `https://` one of `lan` of
  `GET /api/v1/app-link` that is not the page's own,
  read at the page's start, at a sign-in and once the server is back,
  its host under the label),
  in a new tab without a hold on this one, which stays;
  none where the server names no address of another origin than the page's.
  Where the page signed in with a password, a code or a provider,
  the link carries the session's handover token and the user's name
  after the `#`, on the click alone
  (see "A session taken to the home address");
  else the new origin asks for its own sign-in.
  After an update the page reloads by itself only when nothing is open:
  no setting being edited, no panel and none of the settings pages.
- In expert mode a line under the first shows the chosen Cube's name,
  how long ago it was read and the server replied, as under Refresh now,
  its duty cycle, free slots and radiograms pending,
  and the commands queued while there are any.
  The server's facts are in ☰ → **System info**,
  the Cube's in its panel under System settings → **Cubes**.
- With a certificate of the server's own, signed by the box's CA
  (`massimo serve -tls self-signed`) or by itself,
  the browser warned once, and a line under the header,
  and in the sign-in dialog, asks to compare the SHA-256 fingerprint in
  the browser's certificate details with the one `massimo tls show` prints on the box,
  or the server's log, before signing in.
  The command is drawn as code and copies itself, with its icon,
  inside the sentence, here and in the app's trust sheet.
  The page shows no fingerprint itself:
  it comes over the very connection in question,
  and a man in the middle would pass the server's along, or rewrite it.
  In the apps neither line asks for the comparison:
  the app pinned the certificate or the box's CA when the server was added
  (`docs/app.md`).
  Through a reverse proxy neither line shows:
  `/healthz` says nothing of the box's certificate there
  (`docs/api-v1.md`, "GET /healthz"; a proxy that adds no forwarding header
  and is not named as trusted is not told from a browser).
- A certificate that ends within two weeks, or one the server could not
  get from Let's Encrypt yet, is a warning in the same line.
  The duty cycle and the free memory slots limit how many radio commands the
  Cube can send.

## Rooms

When the Cube chosen is not connected, a notice above the rooms says so,
naming it by its name and giving its serial: first why,
where the server knows (its connection held open,
or the Cube refusing the server, as in System settings → Cubes),
the address the server tries,
when the Cube last sent data (or last answered discovery), and what to check,
a Cube serving one client at a time, or,
for a Cube whose address lies outside this machine's networks (`other_network`
of `docs/api-v1.md`), that the server reaches it only through a router,
that a Cube without a DHCP lease uses 192.168.0.222,
and the `massimo netconfig` line with its serial that gives it a fixed address,
which copies; the rooms the server still has stay under it.
Without a Cube, it says that none is configured.
For a role with `cubes` its button opens System settings → Cubes.

**A write goes to the Cube of the tile it was made on**,
whichever Cube the header has chosen by then:
a value stepped, a form opened before the choice,
the House tile's Send and Copy to their last room.
A room number is one Cube's,
so what a tile keeps and the House panel's unticked rooms are kept by Cube and room.
Choosing another Cube or apartment closes what is open on the tiles as its rooms are drawn,
a room two apartments hold among them,
and keeps a value waiting to be sent, a write under way
and a wait for the thermostats for the Cube they are of.
Where a tile's setpoint, mode or lock, **Wake up**, **Delete room**, **New batteries**,
a device's **Lock**, **Remove** or **Put into a room** without a room,
**Make them match**, the House tile's Send or Copy
is answered for a Cube that is not the one shown,
the page's message line says how it went,
with the Cube's name and, where there is one, the room's
(for **New batteries** the device's),
as they were at the tap.
The latest five failures stay, a line each,
until another message takes the line, its × or a sign-out;
a success goes after its time and takes no failure away.
Of the House tile's Send it names the rooms that failed,
or, where none did, every room.
A failed read of the rooms is said below them and taken back once a read works.
A form's **Save** is not said there: the header's problem list names it.
As the rooms of another Cube are drawn, the House tile's panel closes
and forgets its temperature and end.

Every room has a tile:

- **The setpoint row** under the room's name holds IS, SET and the chevrons:
  IS at the tile's left edge, the chevrons at its right edge, SET between them.
  Each temperature has its icon with its short label under it, then its value:
  IS, IST, ACT., ATT., IS or RZ. and SET, SOLL, CONS., IMP., DOEL or ZAD.
  in English, German, French, Italian, Dutch and Polish;
  the values are as large as the tile's width allows,
  smaller in a narrow tile, such as one of three columns,
  so that the row fits its tile in every language, the labels whole;
  a label too long for the space would be cut, its icon kept.
  Nothing of the row leaves the tile or lies over another part of it.
- **The full term** of IS and of SET shows in a tip under its icon
  at a tap or a click on the icon with its label, or Enter or Space there,
  "Measured temperature" for IS and "Set temperature" for SET.
  The icon with its label is a button, shown at every width,
  also where the chevrons wait for a hover;
  a screen reader names it by its label and then the full term,
  "IS measured temperature".
  The same again or Escape closes it, the focus staying on the button,
  and Escape closes the tip alone: an open holiday form stays.
  A tap outside the tip closes it too, the focus going where the tap went,
  and so does a change of page.
  One tip is open at a time, and one with the page's menus:
  opening a tip closes an open menu, and a menu that opens closes the tip.
- **IS** is the room's temperature,
  its virtual wall thermostat's (docs/api-v1.md, "The virtual wall thermostat"),
  which every client shows: the wall thermostat's,
  else the median of the radiator thermostats',
  or their mean where the room's setting says so.
  Under it is how long ago the server received it ("12 min", "5 h", "3 days");
  the tooltip has the exact time.
  "≥" means the value was already there when the server connected to the Cube,
  so it may be older.
  Radiator thermostats send the measured temperature only now and then,
  mostly after the valve moved.
- **Icons in the tile's head** say what is wrong in the room, each in its colour
  and with its mark (see Signs, below):
  the radio, a Wi-Fi fan or a tower as you choose (My settings),
  a device that lost its link (amber, a triangle, the badge **link error**,
  its tooltip the original software's sentence:
  "The radio communication with another MAX! device in this room is disturbed."),
  or the Cube could not reach (red, a cross, the badge **communication error**,
  its tooltip the radiogram that failed, where the server gives it,
  by its technical name and code:
  "Last radiogram that failed: TimeInformation (0x03)");
  a battery, by the level the server keeps, in words that say what to do:
  "Batteries weak, replace soon" in amber, "Batteries low, replace now" in red
  (their kind in the problems' tooltip: "batteries to replace");
  an alarm clock, a thermostat whose clock is off by the server's estimate
  at the switch points of its week programme (`clock` of a device,
  AP ClockWakeup v1.1, Block 5): **clock 20 min behind** or **ahead**,
  amber from 15 minutes, red from 30
  (the server's settings `clock_warn` and `clock_error`),
  its tooltip that the programme switches early or late and that
  **Set the clocks** on the Cube's page gives the Cube and its devices the server's time,
  its age when the switch point that told it was seen (its kind in the problems' tooltip:
  "clock off");
  a clock not known, as after new batteries or before two switch points agree,
  shows nothing;
  an open window, the opening sash or the paned window as you choose,
  a window contact reporting it:
  blue for its first 5 minutes, then amber with a triangle,
  red with a cross after 10
  (the server's settings `window_warn_after` and `window_alert_after`,
  Maintenance → **Limits**, see Maintenance),
  and at a change of them, from this page or another, the sign follows at once;
  an hourglass, amber, a device that has not shown a write by its deadline
  (`docs/api-v1.md`, "Writes confirmed by the devices"):
  five minutes after a setpoint, a key lock or a display mode,
  about six after a setting or a week programme;
  its badge **not confirmed**, its tooltip what the device does not show and
  what it shows, "mode (shows auto), setpoint (shows 20.0 °C)";
  nothing while the write is pending, and it goes once the device shows it
  or a newer write replaces it;
  crossed arrows, the room's thermostats in different modes;
  a pause sign, amber, a room whose commands are discarded until every device
  has reported since the Cube started, its devices that have not with the badge
  **not reported**, or **out of date** with its age as the device's row says it;
  the clock, amber, values not seen for long (below);
  the sliders, amber, where the Cube and its room list differ (below);
  a suitcase, a room on holiday, which is no problem but is listed there.
  A tap on them lists the devices concerned, each once with its serial,
  its badges under its name, led by the same icons, a warning's and a failure's
  by its mark, and how long ago each came,
  for different modes each thermostat's mode,
  and for a holiday its end, "holiday until 24.12., 18:00";
  what concerns the room itself, its commands discarded and a finding that names
  no device of the room in its whole sentence, under the room's own name first;
  Escape or a click outside closes the list.
  An icon goes as soon as its problem does.
  The room's virtual wall thermostat is not listed:
  its flags are the wall thermostat's.
- **One line under the tile's head** while the room's commands are refused:
  "Room commands are discarded until every device has reported",
  as that is why a change does nothing;
  **Show** opens the list of the tile's icons,
  which names the devices that have not.
  The tile's other notices are in that list alone.
- **Values may be old**:
  a thermostat of the room has reported nothing new for longer than its time,
  50 hours for a radiator thermostat and 24 for a wall thermostat by default
  (Maintenance → **Limits**),
  and its entry says how long, "Not seen for 30 hours".
  It may be out of range or its batteries flat,
  but a thermostat whose valve stays shut outside the heating season can be quiet as well.
  Its values are greyed.
- **Where the Cube and its room list differ** (`mismatches` of `docs/api-v1.md`,
  "The Cube's lines against its room list"), a badge each in the device's entry,
  with since when, "in Office for the Cube since 16.11., 00:41",
  its tooltip the whole sentence naming the device and both rooms: "Radiator:
  in Office by its configuration on the Cube, in Living room in the room list";
  a device the room list does not have whose configuration puts it in the room,
  which can block the room's commands;
  a device the room list has and the Cube does not; another type on each side;
  the room's master in the room list that is missing,
  no device of the Cube, in another room, or no thermostat;
  and a thermostat whose week programme or temperatures differ from the rest of the room.
  These last two go as soon as the room's thermostats agree,
  within minutes of a write or a repair that reached them all,
  and stay while one of them still differs or is silent;
  while a write to the room is on its way, no new one appears.
  The device's row in the device list has a badge for each,
  "in Office for the Cube", "own week programme",
  the whole sentence its tooltip;
  for a role with `configure`, the problem list's "own week programme"
  opens the room's Week programme tab, which offers **Make them match**;
  the log has its **room list** line, a warning until the two agree again.
- **SET** is the set temperature, the room thermostat's:
  the one whose setpoint the room's virtual wall thermostat shows,
  the first of its `sources.setpoint`,
  which its state events keep current between two reads of the rooms,
  else the one the room's entry names (`thermostat`) (RoomMajority.D19-A):
  what most of its thermostats show, else the newest change,
  else the first of its one order, its master, its wall thermostat,
  its radiator thermostats;
  during a boost the same over those that do not boost;
  from a server before them, its wall thermostat,
  else its first radiator thermostat. 4.5 °C reads **OFF**,
  as the devices' displays show it (there is no ON for 30.5 °C),
  here and wherever a setpoint is written: the device list,
  More's Eco and Comfort, the tile's and the House tile's result,
  what a device not confirming a write shows,
  the week programme's bar and the members' line below;
  the log adds the temperature, "OFF (4.5 °C)".
  The fields that take a temperature keep 4.5: the holiday form,
  the House tile's, the programme's switch points, the configuration.
  Right after the value, a small superscript in the accent colour of SET's icon,
  a mark says where it is one of the room's presets, as a display does:
  a crescent moon at its eco temperature,
  a sun with rays at its comfort temperature,
  the two side by side where comfort and eco are the same;
  its tooltip names it in the configuration's words ("Eco temperature"),
  and so does a screen reader.
  The value's box keeps the mark's room and is as wide as "30.5°" with it,
  whatever it shows,
  so that neither the value nor the chevrons move as a step passes a preset,
  and the tiles line up.
  The presets are the room's, its entry's `eco_temp` and `comfort_temp`,
  what most of its thermostats store, else the first of its order's,
  as the room's configuration shows them:
  a setpoint at a wall thermostat's own eco temperature,
  where most of the room's thermostats store another, is not marked;
  from a server before them, the room thermostat's own.
  The page reads the rooms again
  when a thermostat's `config` event says its presets changed (`changed` names `temps`),
  and when the Cube gains or loses a thermostat's state,
  which may make another the room thermostat;
  one read runs at a time and one more waits behind it for every call meanwhile,
  so that a burst, as a reconnect brings one per thermostat,
  reads the rooms twice at most, the last time after the last event.
  The up and down chevrons at the tile's right edge, under its ⋯,
  change it in steps of 0.5 °C,
  the value stepped marked as it goes;
  the value is sent 2 seconds after the last click, or at once with **Save**;
  **Cancel** drops it.
  A temperature set this way keeps the room's mode:
  a room in Auto stays in Auto,
  holding it until the next switch point of its week programme,
  and the result line says "until the next switch point";
  any other room gets it in Manual,
  which ends a holiday.
  In a boost the temperature ends the boost
  and goes in Auto where any thermostat of the room in the boost
  was in Auto before it,
  else in Manual:
  where they were in Manual or on holiday,
  and where the server saw none's boost begin,
  as a server started during the boost did not.
  The mode is that of the tile's latest write the Cube took
  while the room's thermostats do not all show it yet, for five minutes at most,
  else the room thermostat's,
  as a thermostat may show a new temperature before its new mode.
  The write no longer counts once every thermostat shows one mode
  that is neither its own nor one from before it, as another was set since;
  a change back to a mode from before it cannot be told from a late report.
  Another tab does not see the write that waits.
- **SET's list** opens under SET's value
  at a tap or a click on the small chevron under it, or Enter or Space there;
  the chevron stands exactly under the value's ° (under the last letter of OFF).
  On top a field holds the value shown, "21,5" in German;
  it takes a temperature typed with a point or a comma alike, or OFF,
  and Enter sends it.
  Under it are OFF and every half degree from the room's lowest setpoint
  to its highest (`min_setpoint` and `max_setpoint` of the room's entry),
  from 5.0 °C, as 4.5 °C is OFF, to 30.0 °C at most, without ON:
  5.0 to 30.0 °C from a server before them,
  OFF alone where the room's lowest is above its highest.
  OFF is there whatever the room's lowest, as the chevrons go down to it.
  Each entry carries its eco or comfort mark;
  the value shown is marked, and the list scrolls to it within itself,
  the page staying where it is.
  A typed value is rounded to the half degree, 4.5 °C being OFF;
  one the list has not got is marked on the field ("only OFF or 5.0 to 23.0 °C")
  and not sent.
  A choice or a typed value is sent at once,
  as **Save** sends the chevrons' value, with **Save** turning until the answer;
  the value every thermostat of the room shows already,
  in the mode it would be sent in, is not sent again,
  sparing the radio's duty cycle,
  and a stepped value waiting is dropped then;
  but it is on holiday or in a boost, while the thermostats differ,
  and while a write of a mode or a setpoint to them is open,
  pending or not confirmed after its deadline.
  The chevron and the entries do nothing while a write of the tile runs,
  keeping the focus, but for the chevron closing an open list;
  they are hidden for a user who may not set a temperature.
  The arrow keys move in the list, up from OFF to the field,
  Home and End to its ends, and Enter or Space chooses;
  Escape closes the list alone, the focus back on the chevron;
  a tap outside it closes it, the focus going where the tap went,
  and so do Tab out of it, a change of page and a sign-out.
  The list lies under the value, the page scrolled to make room for it
  ("Menus and tips");
  in a window too low for all of it, fewer of its entries are seen at a time,
  160 px of them at least.
  One list is open at a time, and one with the page's menus and tips;
  what is typed stays while it is open, whatever data comes in.
- **While the room's thermostats show different setpoints**,
  a line under SET names each with its setpoint and its own mark,
  " · " between them: "Thermostats differ:
  Radiator 21.0 °C · Wall thermostat OFF",
  the sun after the radiator's where 21 °C is its comfort temperature.
  It stays away while they may differ for a while for a reason of their own,
  as a room command reaches the devices one by one:
  while a write of the tile to the room's setpoint runs;
  from the answer of the tile's or the House tile's write the Cube took until
  every thermostat shows it, five minutes at most,
  the server's confirmation's time (a write without a temperature, such as AUTO,
  or one that replaces a waiting write of another mode,
  until they show its mode and agreeing setpoints taken since the write,
  which another report, a valve's or a window contact's, does not end);
  while a thermostat shows a write of its mode or setpoint not confirmed yet (pending),
  another client's or one from before the page was loaded too;
  and while a window of the room is open,
  its radiator thermostats then at their window-open temperature,
  an out-of-date contact by its last report, as the room checks count it.
  A boost waits for nothing and ends an earlier wait,
  and a write that failed or that the Cube discarded leaves an earlier wait as it was.
  The line goes once they agree,
  and comes at once where one is changed at the device after that.
- **AUTO** follows the week programme.
  **MANU** keeps the current temperature.
  **MORE** opens a menu, at ArrowDown and Alt+ArrowDown too,
  the focus then on its first item;
  the arrow keys move in it, Escape closes it:
  - **Eco** and **Comfort**, the room's eco or comfort temperature,
    its presets as SET's mark has them,
    shown under each (OFF for 4.5 °C).
    A click or a tap on one, or Enter or Space there,
    opens a box under it that says how long the temperature is to stay,
    the menu staying open:
    - **Permanently (Manu)** puts the room into Manual, holding it;
    - **Until {time or date} (then Auto)**, one entry:
      what ends it depends on the room.

    Outside a holiday that entry carries a clock and sends the temperature in Auto,
    held until the next switch point of the room's week programme,
    read as MORE opens, every minute while it stays open
    and right after that time.
    It says "Until the next switch point (then Auto)" where that is not known,
    as for a programme that never changes its temperature.
    A press reads the switch point once more,
    and where the entry would then name another time,
    it follows and nothing is sent.
    While the room is on holiday the entry carries a suitcase,
    as a holiday does elsewhere on the page, names the holiday's end
    and sends the temperature until then, holiday mode kept;
    once the Cube took it, a message under the room's name says
    "Holiday mode is still on until …".
    The next switch point is not offered then.
    Permanently, and **AUTO** and **MANU**, end the holiday.
    A holiday whose end the page does not know is offered none,
    and the box is as outside a holiday.

    Both ends are told by the Cube's clock,
    whatever the browser's clock and time zone are.
    Since that clock as the page knows it runs up to a minute behind,
    an end counts as come from a minute before it:
    the holiday then counts as over, and its entry gives way to the clock's,
    and a switch point is no longer named,
    "Until the next switch point (then Auto)" in its place
    until the following one is read.
    An end within the next 24 hours is written as its time of day alone,
    in the entry and in that message,
    tomorrow's 06:00 seen at 20:00 among them;
    a later one with its date, and every one with its date
    where the Cube's time is unknown.
    For half a second after the box's entry is another
    or comes to mean another time,
    a press in it does nothing,
    and an entry that goes leaves the focus on Eco or Comfort,
    so that a second press sends nothing that was not read.
    Permanently and Until the next switch point write the whole room,
    so they end a holiday also where only another of its thermostats is on one,
    for which the box has no entry to keep it.
    A choice closes the menu and sends it.
    Whether the room is on holiday is taken as the chevrons' value takes the mode:
    by the tile's latest write the Cube took while the thermostats do not all show it,
    else by the room thermostat;
    a boost has ended a holiday.
    The arrow keys move between the box's entries, round at its ends,
    Escape closes the box alone, the focus back on Eco or Comfort,
    and a click or a tap outside it, or Tab out of it, closes it too.
  - **Holiday…** opens the holiday form:
    a temperature kept until a date and time, then back to Auto.
  A room on holiday has MORE pressed, saying until when:
  "Holiday until 24.12., 18:00", the year added where it is not this one.
  The tile's **i** and cog stand at the right end of the modes' row, at its top:
  where MORE wraps under AUTO and MANU, as a holiday's does in a narrow tile,
  they stay level with AUTO;
  MORE's text wraps onto a second line where it is wider than the modes,
  rather than pushing the tools onto a line of their own (AP SteadyTests v2.3, Block 12).
- With the room's thermostats in different modes, for example after another
  program set one of them, the modes in use are outlined,
  and the head's crossed arrows list each thermostat's mode.
- **A room without an RT or WT**, one with no device
  (the virtual wall thermostat is not one) or with devices such as a window contact alone,
  keeps its card: IS – and SET –,
  with the chevrons, SET's list, **AUTO**, **MANU** and **MORE** greyed.
  A click or a tap on any of them, or Enter or Space there, sends nothing and
  opens a tip that says why:
  "This room has no device yet.
  Add one to set its temperatures and programme.",
  or "This room has no thermostat.
  Add one to set its temperatures and programme."
  MORE's menu does not open, by a tap or by the arrow keys.
  The same again or Escape closes the tip, the focus staying on the button,
  and a tap outside it does too;
  one tip is open at a time, and one with the page's menus.
  An open tip moves with its button, and goes once the room can be set again.
  Where a room loses its last RT or WT, SET's list, MORE's menu and
  the holiday form close, and a stepped value that waits is dropped.
  The **⋯** menu is as for any other room.
  Its configuration greys the tabs it cannot use, below.
- The **⋯** menu starts a **Boost** (the valves open by the thermostats' boost
  settings for their boost time, then the room returns to its mode),
  locks or unlocks the buttons on the room's thermostats,
  deletes a room that has no devices,
  with **Wake up** wakes the room's devices up (Repairs, below),
  and with **Repair…** opens the room's repairs under the tile (Repairs, below);
  a room with devices but no RT or WT has no menu,
  except while its master is warned of:
  then the menu shows **Wake up** and **Repair…** alone.
  The arrow keys move between its items,
  and ⋯ turns while a choice of it is sent.
- **Setpoint changes**, in the ⋯ menu of a room with an RT or WT
  and of an RT's or WT's row, for every role (`read`),
  opens a box under the item, the menu staying open:
  the last 3 changes, and every change of the last hour,
  as the log's view of them writes them (Log, "Setpoint changes"),
  the week programme's among them.
  They are read from the server's log at each opening,
  of the Cube that the tile is of,
  so an offline Cube's stored ones show,
  and the box does not follow new ones while it is open.
  It says **Loading…**, **No setpoint changes**,
  or that the log cannot be loaded, with **Try again**.
  **More …** opens the log's view of the room or the device,
  the focus on its title;
  where the header has another Cube chosen meanwhile, the tile's is chosen again.
  The focus is on **More …** as the box opens,
  the arrow keys move between the box's buttons,
  and Escape closes the box alone.
  A virtual WT, a window contact and an eco button have no such item,
  nor a room without a uid.
  A chosen apartment's view has no such item, and so none for a user limited
  to apartments, since a Cube's log is refused there
  (the log's view reads the apartment's own).
  A role that may not lock, restructure or repair, a viewer or a guest,
  has this item in a room's or device's menu all the same:
  a viewer sees it alone.
  A guest is limited to apartments and has none (above).
- The room name or the **i** button opens the device list:
  every device with its type's icon before its name (a radiator,
  a wall thermostat, a window, a leaf for the eco button),
  its values (valve and offset on the left,
  set and measured temperature on the right, ending at the row's right edge,
  or under them where the row is too narrow for both, as in a window of 320 px),
  its problems as icons that list them, the set temperature OFF at 4.5 °C,
  without a unit, and with the moon,
  the sun or both in the place of its gauge where it is the device's own eco
  or comfort temperature, so that the values stay where they are,
  as in the tile's head, a write not confirmed among them, and badges for lock,
  window and mode.
  A device whose battery is weak or low and whose battery flag is off offers
  **New batteries**, first item of the row's **⋯** menu, for a role with `configure`:
  it tells the server that the device has new batteries,
  and its level is ok at once (`POST …/devices/{rf}/battery`, `docs/api-v1.md`).
  The line under the row says that they are noted,
  or the server's error, as for a device that still reports its batteries low;
  the battery's badge and the item go with the level's `battery` event,
  or with the next device list, not with the answer.
  The menu ⋯ is at the top right of the row's first line, at 390 px too
  (AP Dropdowns v1.3, Block 13): New batteries where offered,
  **Lock** or **Unlock** for a thermostat (with `lock`), **Repair…**
  (with `repair`, marked while its box is open),
  **Replaces…** (with `structure`), **Restore settings** (with `configure`)
  and **Life history** (every role), the last three marked while their boxes are open
  (AP Apartments v1.4, Block 3, D48-A):
  each of the three is greyed, with its reason in a tip,
  where it needs what is not there
  (no life of its own type family that the server offers it to replace;
  no settings to restore for a device that is no thermostat,
  whose life waits for an answer, or whose life has no source: `restorable` false;
  for all three, a device the store keeps no life of, as one in no room:
  the detail has none),
  and none needs `repair`;
  the row reads what greys them, the device's detail and the lives it may replace,
  only as its ⋯ opens, and nothing for a row whose menu stays shut;
  a row with no item has no ⋯, a role without a capability does not see its item.
  A room's ⋯ in an apartment's view holds Boost, Lock and Unlock alone,
  and is there where the role holds `setpoint` or `lock`.
  The log's line of the level says so, and who marked them:
  "Batteries ok (new batteries, before: low), by Anna".
  A device the Cube has not heard for some minutes keeps the values of its last report,
  greyed, with the badge "out of date" and its age in place of "not reported".
  Expert mode adds each device's type, serial number and radio address,
  as "S/N MEQ0000103 · RF 0a0103": the serial is printed on the device,
  the radio address is not.
  A device without a name is shown by its serial number, here and on every page,
  and the page asks the server for a device by its serial.
  Valve, measured temperature, window and a low battery show how old they are,
  a value's age on the line under its name;
  in expert mode also the exact time, under the value on the same line,
  and when the device was last heard from.
  An age never widens its value's cell, however long it has grown ("≥ 17 min",
  "≥ 999 days"): it takes the width the value's line gives it.
  In expert mode, beside the exact time, it takes the width of the value's name
  and wraps between its words where it is longer;
  the exact time itself wraps between date and time in a row too narrow for it.
  Expert mode lists the room's virtual wall thermostat after the devices,
  a house with a thermometer its icon,
  with the devices its temperature comes from, by serial, and its two settings:
  how a room without a wall thermostat takes its temperature (**Median**
  or **Mean** of its radiator thermostats) and its radio address,
  which matters only to clients of the LAN proxy whose device numbers collide;
  **Save** writes them.
  What is typed there stays until it is saved or reset:
  when the device list closes and opens, when the rooms load again,
  when a device reports and when another Cube is chosen, each with its Cube.
  It is forgotten at a sign-out, when its Cube is no longer served,
  and when a load of the rooms from the Cube, connected,
  no longer gives the room or its virtual wall thermostat: deleted,
  or hidden in Cube settings; a Cube not connected forgets nothing.
  Opened again, the settings show what was typed at once;
  opened for the first time, they are off until they have come from the server,
  or say in their result line that they could not be read.
  After a save the settings show what the server has,
  or what was sent where they cannot be read again.
  **Save** and **Reset** say how they stand, as in Cube settings:
  off and plain while nothing is changed,
  in the accent colour once something is,
  with the warning mark once the focus has left them,
  the list was closed or a minute has passed,
  with the cross after a save that failed,
  and the check after one that went through.
  While they are unsaved, or a save failed,
  the virtual wall thermostat's problem list in its row,
  the tile's problem list in its head and the Cube's problem lists,
  in the header's list of every Cube and in its panel's head,
  show the disk with the corner mark, "Living room, virtual thermostat:
  not saved", amber, red after a failed save, outside expert mode too,
  where the virtual wall thermostat's row then shows as long as its settings have changes,
  and goes again once they are saved or reset.
  A click on it, from any page, chooses the Cube where another is chosen,
  shows the rooms,
  opens the room's device list and puts the focus into the settings.
  A thermostat that has not been heard from for longer than the stale threshold
  of its kind has a "Not seen for …" badge.
- The cog button opens the room's configuration.
  In a room with no device,
  **Temperatures**, **Devices**, **Week programme** and **Copy** are greyed,
  and in a room with devices but no RT or WT,
  **Temperatures**, **Week programme** and **Copy**:
  a click or a tap on a greyed tab, or Enter or Space there,
  opens a tip that says why, as on the card, and picks nothing.
  A tab that holds changes not saved stays available, so that they can be reset;
  its **Send** is off meanwhile.
  The configuration opens on the first tab available,
  also where the tab it was left on no longer is,
  and the tab shown gives way to it where it no longer is while the configuration is open,
  the result line of an earlier write going with it,
  not that of the write that did it, as the removal of the room's last device.
  Where no tab is available,
  in a room with no device for a role without `rename`,
  the reason stands in the tabs' place.
  - **Room**:
    the name, a `NameField` (the Cube's own name, `stored_name`) with its translations
    where languages are listed (AP Apartments v1.4, Block 6): Send writes the name
    first, then each changed translation, off while a translation is emptied.
  - **Temperatures**:
    comfort, eco, open window and its duration, maximum and minimum,
    and which thermostat the values come from.
  - **Devices**:
    for a room with radiator thermostats first their settings
    (also where they have left it and changes of them are not saved),
    Boost and its valve, descaling, maximum valve and valve offset,
    with a **Send** of their own;
    then per device its name, room, temperature offset,
    and for a wall thermostat whether its display shows the measured temperature.
    A device that has not shown a write by its deadline says which values first,
    "Not confirmed by the device: eco, Monday's program".
    A device moved to another room gets that room's settings,
    as when it is put into a room (System settings → Cubes, **Pair a device**),
    where the role has the capability `configure`.
    The **Room** choice ends with **New room…**,
    which shows a field for the new room's name, at most 32 bytes,
    under it;
    **Send** is held while the name is empty or too long,
    and then makes the room and moves the device into it,
    with nothing to copy.
    A **Send** that moves a device asks first, naming a new room by its name;
    Cancel leaves the room chosen as it is, and **Reset** takes it back.
    **Remove from the Cube**, in the menu ⋯ at the right end of the device's head,
    asks first, under ⋯,
    then deletes the device from the Cube:
    the Cube resets it to its factory settings,
    and it has to be paired again to be used again.
    A device out of range or out of battery stays in the Cube's memory
    and comes back under the devices without a room.
    After a move, a removal or a device put into a room,
    the message adds that the room's devices take it at their next wakeup
    and that the log says when it is done:
    the log's **device change** line, within about 15 minutes,
    a warning where the Cube still holds memory slots for it
    or a device of the room was left with a communication error or a link error.
  - **Week programme**:
    one bar per day, a segment at 4.5 °C reading OFF,
    its switch point's field 4.5.
    - A click on a day selects it together with every day that has the same programme.
    - With **Only {day}** on, changes apply to that day alone.
      Off, they apply to all selected days.
    - **Copy {day} to …** copies the day to the days you choose.
    - A switch point's time is typed in full, hours and minutes;
      the rows take the order of their times at the next change or at **Send**.
    - **Reset day** and **Reset all** go back to what the Cube has.
    - **Send** writes only the days that changed,
      naming the programme it was loaded as (its tag, `If-Match`).
      Where the programme was changed elsewhere since,
      or a write to it is still on its way, nothing is sent:
      the edits stay, and **Load the current programme** replaces them
      with the programme as it is now.
    - Where the programme names days on which the room's thermostats differ
      (`differing_days`, one that has not reported not counted),
      a notice above the editor offers **Make them match**:
      it writes those days of the programme shown to the room, with its tag,
      then reads the days that differ again, as a **Send** does,
      the programme shown staying the one sent.
      The problem list's "own week programme" loads the programme again
      where the configuration is open already.
      The temperatures are no part of it.
      The button is off while the editor has unsaved changes
      (**Send** or reset them first) and while a write runs.
  - **Copy**:
    copies this room's stored settings (temperatures, week programme,
    radiator settings) to other rooms.
    It copies what is stored, not changes that haven't been sent yet,
    and the week programme as the last **Send** of the Week programme tab left it.
    It is a command, as the House tile's panel is, and no settings form:
    what is chosen stays while the configuration is open and when it closes,
    marks nothing unsaved, and a copy that went through clears the rooms chosen,
    what is copied staying as it was set.
  - **Send** is off while nothing differs from what the Cube has,
    or on the Copy tab while no room is ticked.
    While one of the configuration's writes runs, its **Send** turns
    and every other **Send** of the configuration is off.
  - A field that shows what is stored keeps what is typed,
    where the stored value changed meanwhile,
    as another client renames the room, it says so under the field,
    with **Take theirs**.
  - Room, Temperatures and Week programme are settings forms, each of its own,
    and on the Devices tab the radiator settings and each device:
    what is typed stays until it is sent, reset or cancelled,
    from one tab to another and when the configuration closes; opened again,
    the configuration shows the tab it was on where it is still available,
    with what was typed,
    and the week programme's edits, its days marked changed.
    It is forgotten as the virtual thermostat's settings are,
    a device's form also when the device has left the room.
    **Send** and **Reset** say how a form stands, as in Cube settings:
    off and plain while nothing is changed,
    in the accent colour once something is,
    with the warning mark once the focus has left the form,
    its tab or the configuration was closed or a minute has passed since the last change,
    a key typed or a change of the week programme making it changed again,
    with the cross after a write that failed,
    the Cube discarded or a device did not take, the form then still changed,
    and the check after one that went through;
    **Cancel** resets the form and closes the configuration.
    The week programme keeps its own **Reset day** and **Reset all**.
    While a form is unsaved, or its write failed,
    the room's entry in the tile's problem list,
    and the Cube's problem lists, in the header and in its panel's head,
    show the disk, "Living room, Temperatures: not saved",
    "Living room, Devices: Radiator: not saved" for a device;
    a click on it, from any page, chooses the Cube where another is chosen,
    shows the rooms, opens the configuration on the form's tab
    and puts the focus into the form.
- Each setting has a **?** button that explains it,
  with the factory values from the eQ-3 manuals;
  an explanation shown stays shown when its tab is drawn again.

The **House** tile, named after the chosen Cube with the cube before its name
("All rooms of …" its tooltip), sets several rooms at once in one form,
opened by a button of its modes' row:
ECO, AUTO, COMFORT, MANU, or **Holiday**, its case before it,
outlined in the accent colour.
The form's choice of the five sets what it offers and its defaults:

| Choice | Temperature | Duration |
|--------|-------------|----------|
| ECO, COMFORT | none: each room's own preset, as its tile's More has them | Permanently or until a date |
| AUTO | none | none |
| MANU | a field, the first room's setpoint | Permanently or until a date |
| Holiday | a field, OFF (4.5) | until a date alone, a week ahead at 06:00 |

Another choice in the form gives its defaults
to a temperature and an end the user has not changed,
and keeps those the user typed or stepped;
the date and time are shown only with **Until**,
never while **Permanently** is chosen,
and a field hidden is no part of what is sent.
An end that has passed is refused at **Send**, the field marked and saying why;
one the user typed that has passed by the next open is forgotten there,
the choice's default instead.
Holiday sends each room ticked its holiday,
one room command after another,
each room's outcome in the result line, as the other choices do.
Its **Send** is off while no room is ticked,
the rooms a choice of checkboxes with **All rooms** first.
What its form holds stays when the rooms load again and when it closes:
the rooms ticked, the mode, the end typed.

Under the modes' row, two rows give the house's lowest and highest:
the thermometer with **IS**, the lowest and the highest measured temperature,
and the gauge with **SET**, the lowest and the highest setpoint,
OFF where it is,
each short label a tip with its full term, as on a room's tile.
They are taken from the rooms' virtual wall thermostats,
a room without a value passed over, and name no room;
a stale measured temperature is left out while any room has a fresh one,
as the server leaves a stale thermostat out within a room,
and with only stale ones they are shown, greyed as a tile greys them;
a row without any value shows "–".
On a phone the two rows stand one under the other,
the lowest under the lowest and the highest under the highest;
where there is room, on one line.
A tap on a value does nothing.

**Devices without a room** are listed at the end:
a device just paired, or one the original software paired through the proxy
and never put into a room.
Each row's menu ⋯ holds **Put into a room…**, **Remove from the Cube**, **Repair…**,
**Replaces…**, **Restore settings** and **Life history**
(the device's lives, as in a room's device list;
greyed, with their reason, where the store keeps no life of the device,
as for one the Cube's list does not name yet).
**Put into a room…** opens the form of System settings → Cubes' pairing under the row,
with name (offered as there), room (or **New room…**, as there)
and **Copy the room's settings**,
and takes Put and Remove out of the menu while it is open,
Cancel giving the focus back to ⋯;
**Remove from the Cube** asks first, under ⋯, then deletes it from the Cube.

Every change goes to the Cube as a radio command.
While it is sent, the tile's buttons that send are off,
the one clicked turning, so that a second click sends nothing;
a value of the chevrons stays shown, with **Save** turning, until the answer.
The tile shows the result when it is done: "ok", or what failed.
While radio commands wait for the devices' acknowledgement,
the header says how many are pending.

A tile is drawn once and follows the data in place:
a menu open, the focus, a click under way, a text selected, the result line,
the holiday form and what is typed in it stay
when a device reports or the rooms are loaded again.
So does the configuration, with the focus in it or not:
its tab, what is typed, an explanation shown, the week programme's edits
and a click on its buttons.

### Repairs

For a role with `repair` (the owner's and the manager's),
**Repair…** opens a box of repairs:
in a room tile's **⋯** menu, under the tile;
in a device's row of the device list and of the devices without a room,
under the row;
in a Cube's panel (Cube settings, System settings → Cubes), under the whole row of
its actions, which stays as it is.
Each repair is named and says what it does;
the box asks the server what each would send now, sending nothing,
and shows its cost under it:
the radiograms, about how much of the hourly radio budget they take,
the memory slots, those held until the devices' next wakeup, and the wakeups;
or that it costs no radio time, a reset or a list write.
Expert mode adds the lines themselves.
A repair with nothing to do says why, as the server words it,
and one the Cube's budget would stop halfway says that it cannot run now.
**Run…** asks first, naming the cost again;
**Run now** sends exactly what was shown,
and the box says how many lines the Cube accepted,
that the devices take radiograms at their next wakeup and the log says when
it is done (its **device change** line),
or for resets whether the Cube's device list still shows the error.
**Close** closes the box.
**Wake up** (AP ClockWakeup, Block 2), in a room tile's **⋯** menu
and last in a device's box, has no preview and asks nothing:
it sends the room's or the device's wakeup at once, which costs about 3 % of
the hourly radio budget, the item turning until the Cube answers;
the tile's line, or the box under the item,
then says that the room's devices, or the device, listen for about a minute,
with the duty cycle and the free memory slots,
so that what is sent to them next reaches them at once.
A room without devices offers none.
A box follows the data in place: while the tile, the device's row or the panel
follows a device's report, a reload of the rooms or a poll,
a rename of the device or the Cube among them,
it stays open, and a name typed in it, a question open and the focus stay.
A question never outlives the preview it asked about:
where a repair's preview is read again,
after a run in the same box or a name given,
its question is gone and **Run…** asks again.
At a sign-out, and when another user signs in after an expired session,
every box is closed and forgotten with what it held.

- In a room: **Reset the communication errors** of its devices, free;
  **Name the room's master**,
  where the Cube's list names no thermostat of the room, the wall thermostat,
  else the first radiator thermostat, one the Cube has no state for passed over,
  and none (000000) in a room with no radiator or wall thermostat,
  by the Cube and by its list,
  in the list only; **Re-link the room**,
  each device's links and room sent again, adding only;
  **Unlink all and re-link**, with `structure` as well,
  every link of the room removed and then built again: its **Run…** first warns,
  naming the cost, that it has not yet run on real hardware,
  and that a run that stops halfway leaves the room's devices without their
  partners until it is run again; **Continue** asks once more, in the same box,
  and only that question's **Unlink all and re-link now** sends it.
- At a device: **Re-send the configuration**, for a thermostat,
  the room's temperatures and each day of its week programme,
  where its own differ. In a room of two thermostats, the other one's,
  so that the two can be made to match from either side;
  the preview says which it copies from.
  In a room of two, the repair waits while a change
  to one of them is still on its way and the two differ.
  The preview names a thermostat that has not confirmed the last change,
  whose settings may be old; a **Run…** previewed before that warning
  is refused, and the preview read again shows it.
  In a larger room, what most of the room's thermostats share,
  its own included, as the room's differences name them, else its master's,
  its wall thermostat's or its first radiator thermostat's,
  one the Cube has no state for passed over (RoomMajority.D9);
  **Place in its listed room**, by radio,
  where the Cube has it in another room or none; **List where the Cube has it**,
  in the list only, asking first for the name of a room the list does not have;
  a device the list does not have is listed under the name its field offers,
  which can be changed before Run…: the room's name,
  the device's type in the page's language,
  and the lowest number from 1 that no device of the room takes in a name of
  that form ("Bath radiator thermostat 2") (RadioHealth.D185).
  One longer than the 32 bytes the Cube keeps
  ("Wohnzimmer Heizkörperthermostat 1" is 34) stays in its field as it is,
  outlined in red with the limit in amber above it, as it is typed too,
  and the listing shows no cost and no **Run…** until it is shortened
  (RadioHealth.D201). **Show what it sends** reads the preview again with a name
  changed; **Wake up**, sent at once, as above.
- In a Cube's panel: **Reset the communication errors** of every device.

## Log

Shows the Cube's last 20 events, newest first,
and new ones on top as they arrive: device states,
configuration and name changes, connections to the Cube, pairing,
restores and errors.
A lost connection is one line, however often the server tries again
until the Cube is back.
A connection to the Cube is one line, "connected: 12 devices in 5 rooms,
firmware 1.1.3, duty cycle 3 %, 180 slots free",
after a loss with how long the Cube was lost; what changed meanwhile,
while disconnected or while the server was down, follows it,
a line each ("Room “Bath” renamed “Bathroom” (while disconnected)").
A list or configuration line says what changed: "MEQ0000101 “Window” moved
from Bath to Kitchen", "comfort 21.0 → 21.5", "Monday's program changed".
The server's own lines are there too: its start with its version,
its stop and why,
the settings file read again with the names of what changed (a warning,
in the start's own words, where the next start would refuse a setting,
or the file, one that does not parse or is there but cannot be read,
and a warning of the lines it set aside, after "the settings file: ",
which the start's own line says after its start too:
"settings file read at the start: the settings file:
MASSIMO_HSTS is given on lines 3 and 4; the first wins"), a restart,
a reboot or an update asked for and its outcome,
an automatic update asked for at night ("update v… → v… asked for
automatically") or postponed because the radio stayed busy,
or the next start refused the settings file, until its window closed,
the backups, their prune and the log's, a restore started, and,
at the server's first regular user, what was set up before it and still works,
a warning until a person settles it ("First owner anna;
still in effect from before this user: 1 integration: Kitchen;
roles added or changed: Viewer", "First user bob, Viewer, by the command line;
…" where `massimo user add` made the user);
and a Cube's new address or its leaving the LAN.
A line someone asked for says by whom ("backup 12 taken (by hand), by Anna").
Every change made through the web UI,
the API or `massimo user` is a line of its own, with who made it:
"Cube changed KEQ0000000: name – → Upstairs, by Anna", "setpoint Window:
mode manual, temperature 21.5, by Anna", "user added Zed, by the command line";
a change of a device shows under the device too,
and the Cube's answer follows as its own line.
A command's steps on the radio are lines of the queue ("command acknowledged by the Cube;
duty cycle 3 %, 49 free memory slots"), queued and sent at debug, a discard,
a retry and a failure as warnings,
and so are the queue's holds for the duty cycle and the memory slots.
The room checks (`docs/api-v1.md`, "The room checks") have lines of their own:
**room disagrees**, a room whose thermostats differ for ten minutes,
each named with its setting ("Bedroom:
its thermostats differ in setpoint for 11 min: Window: manual set 21.0, Door:
manual set 18.0"),
then the room's state sent again to them and from where ("as Massimo last set it",
"as most of its thermostats have it", "as the thermostat changed last has it",
"as its master has it", "as its wall thermostat has it",
"as its first radiator thermostat with a state has it"),
or that it is the room's state from before a device was put into it,
with what took it then ("what most of its thermostats showed"), or why not,
and their agreeing again; **programme drift**,
a thermostat that does not follow its week programme while the room's others
follow theirs ("does not follow its week programme:
12.0 instead of 21.0 since the switch point at 18:20, …;
its clock or its programme is suspect"),
with "it shows the programme an hour off" where it does and the radiogram that failed,
and its following again.
A write its devices do not show by its deadline is a **not confirmed** line,
a warning that names the write,
the room and each device with what it shows ("setpoint to Bedroom:
not confirmed after 5 min: Window (mode auto, setpoint 20.0)");
a device that shows it later has a line of its own ("setpoint:
confirmed after 70 s").
A room's setpoint is sent once more then (`docs/api-v1.md`,
"A room setpoint sent once more"), with lines of the same kind:
"setpoint to Bedroom: sent once more to its thermostats",
or why not ("not sent once more: once a day at most, and it was today"),
then "sent once more, confirmed by every thermostat after 25 s",
which settles the warning, or a warning "sent once more,
still not confirmed after 5 min: Window (mode auto, setpoint 20.0)".
The LAN proxy's clients have lines of their own: a client connected or gone,
turned away, its deletes, a pairing for it and the proxy's warnings;
a line a client passes on to the Cube is a command like the web UI's.
Account mail that fails, is refused for one recipient after another or is
paused is a warning line, **mail**,
with the step of the exchange and the reply's code and no address,
and an alert until a line says it goes out again,
or a person settles it ("System settings" sets it up).
The sign-ins, failed ones and lockouts are lines for those who may see the audit alone;
a sign-in that waits for its second step is a **sign-in waiting** line
("anna signed in from 192.0.2.7, waiting for the app's code"), and the line
of one that ends says how its factor passed ("…, with a recovery code"),
which a sign-in without a second step does not;
a sign-in waiting is no alert;
a failed sign-in is also an open alert of a holder of `users` or `guests`
who may settle it (below).
A line of a command has a button, **command 42**,
which opens the command under the line: what was asked and its state, by whom,
its steps with what the Cube made of them,
and for those who may see the audit its audit row;
the button says whether it is open and closes it again.
A device's state line that follows a command sent to it names that command too.
The level choice "debug and above" also shows the debug lines,
such as the greeting's hello, room and device list and configurations,
each with its summary, which the log leaves out at "info and above",
the default; "warnings and above" keeps the lost connections and the failures;
"open alerts", the last, shows the open alerts alone (below).
A line names its device by its room and name ("Kitchen › Window"),
one without a name by its room and type ("Kitchen › Radiator thermostat");
until the rooms are loaded, by the name a state line kept,
else its type or serial number.
The serial number is the name's tooltip and, with the radio address after it,
shows in expert mode only; the Cube's own configuration reads "Cube KEQ0000000".
Expert mode shows each line's id too, such as "#4711",
once the line was read from the log: a line that just came in has none.
A line that counts a proxy client's repeated ones reads
"3 more events like #4711" (`docs/api-v1.md`, "GET /api/v1/cubes/{sn}/events").
A removed device reads "Removed radiator thermostat MEQ0000101 (Window)",
with its name as it was.
A device's state line says what changed ("window opened", "set 18.0 → 21.0",
"mode: manual", "reports again"), whoever changed it, also at the device;
its first line since the server started shows the whole state.
A setpoint of 4.5 °C reads as the devices show it, with its temperature,
"set 18.0 → OFF (4.5 °C)", in every line that writes a setpoint.
A view scrolled down keeps its place when a new line comes in on top.
A new line, the lines drawn again (the rooms came, another language),
the log loaded again and its problems read again leave what the user holds where it was:
a command's detail open, the focus on a line's button,
a selection of text in a line, an open choice and what is typed in the search;
a line that came live keeps its place on the page when a load brings the same event.
A view scrolled down also stays where it is when the lines are drawn again,
which put it back at the top before.
After a line's **Mark seen** the focus goes to the next problem's Mark seen below it,
else to the one above, and after the last to the search.
The choice of how far back, beside the kind and the device,
shows the **last 20 events** (the default), the **last 10 minutes**,
the **last hour**, **today**, **this week** (from Monday), **this month**
or **all events**; it rolls with the time:
the last 20 keep the newest 20 as events come in,
and a time range drops a line once it falls out, checked each minute.
A line of another day shows its date.
For a time range and for all events,
**Older events** under the lines loads the 200 before the oldest shown,
within the range, the view staying where it was,
until the server has nothing older ("No older events").
Older first asks the server for what follows the newest line shown,
by its id (`after=`, `docs/api-v1.md`, "GET /api/v1/cubes/{sn}/log");
where the server's log ends before that line, the log loads again
in place of the page before the oldest:
so for a Cube served for this run whose lines the server kept in memory,
once it gains its row in the store and those lines leave its log,
for a store restored from an older copy,
and for a server without a store restarted with its clock set back.
A line the prune took is not noticed: the prune keeps the log's newest.
The pages fetched stay while new events come in, with room for 2000 more lines;
past that the oldest lines go, and Older fetches them again.
Only a log left open until every fetched line has gone pages on by the time of
the oldest line, where an event of that same millisecond can be missed.
A page that cannot load says so in the log, whatever is chosen;
an answer that comes after **Clear**, another choice or another Cube is dropped,
and another Cube in the header starts the log over with every device.
A sign-out, and another user's sign-in after an expired session,
forget the log of whoever was in but its choices, which are its address:
its lines, the search typed, the users of the who choice, the commands' details,
every Cube's rooms and the open alerts;
the who choice is also asked again where another user comes in without a sign-out,
by a key pasted or as the first owner made on an open server;
an answer still on its way lands nowhere,
and the same user signed in again finds the log as it was.
A Cube's log shown reads on from its newest line when the stream starts over (a `resync`:
after the server's restart, or a gap the server no longer holds),
as every Cube's poll does,
so that the lines the stream missed come in on top without a reload, the lines,
the place and what is open kept; where it holds no line of the server's log,
as after a load that failed while the server was down, or one that found none,
it loads again;
a resync that comes while a page or Older of the user's is on its way waits for it to end,
and where the server's log ends before the newest line, or past ten pages,
the log loads again.

A warning or an error of any Cube's log, or of the server's,
is an open alert until a later line settles it (`docs/api-v1.md`,
"GET /api/v1/log/alerts"):
a lost connection until the next one,
a failed command until the same one is acknowledged,
a failed backup until the next, a hold until it ends,
a setting the next start would refuse, or a note on the settings file,
until the file is read again without it or the server starts without one,
the newest read's line standing for the ones before it,
a room whose thermostats disagree until they agree again,
a thermostat off its week programme until it follows it again,
a room's setpoint not confirmed until every thermostat shows its re-send,
a wall thermostat reset until its room's thermostats agree again;
a device's batteries low, at the line of its level,
until its level is ok again, by new batteries marked or the server's rules;
a device's communication error and link error while the device has them,
at the line that set them;
a communication error's line names the radiogram that failed,
"communication error: TimeInformation (0x03)", as the badge's tooltip does.
One that no later line settles,
a command of a client of the LAN proxy discarded, a delete refused,
a structure change not confirmed,
or what was set up before the server's first regular user,
has **Settle** on its line, for anyone who may read the log,
and so have a failed command,
a write not confirmed and a wall thermostat's mode reset,
whose later line may never come:
the server writes a **settled** line,
"the alert of line 4717 (proxy command discarded), by Anna",
and that settles it for everyone;
a lost connection,
a device's flags and every other kind a later line settles have none,
and a refusal is said on the message line.
After a **Settle** the focus goes to the next line's Settle below it,
else to the one above, and after the last to the search.
A failed sign-in stays open until someone settles it by hand:
no later sign-in of its name does,
since whoever signs in need not be who failed.
It has **Settle** for who may:
a holder of `users`, a holder of `guests` on a guest's name,
and the user of the name (`docs/api-v1.md`, "GET /api/v1/log/alerts").
It is among the open alerts of those who may see the audit,
and also, without the audit,
of a holder of `users` or `guests` who may settle it;
a user's own are not among their open alerts for being their own:
the page tells them of those in a notice (below,
"Failed sign-ins on one's own name").
An open alert not yet seen is highlighted, a bar and its mark in amber or red,
with **Mark seen**; a seen one is drawn plain and stays open.
**Mark shown as seen** beside **Clear** marks the unseen alerts among the lines shown,
one by one, and no other.
While no unseen alert is shown and the log does not show every open alert,
the button reads **Show all alerts**: it chooses "open alerts" and all Cubes,
and clears the kind, the source or device, who and the filter.
Opening the log marks nothing.
The marks follow a signed-in user with `preferences` (the preference `log.seen`);
anyone else's stay in the browser.
☰ and its Log entry count the open alerts:
"2/5" while 2 of the 5 are unseen, "5" once all are seen,
nothing once none is open,
in the worst open alert's colour, amber or red, seen or not,
so that the sign stays until every alert is settled;
a screen reader hears "Log: 2 unseen of 5 open alerts", or "Log: 5 open alerts".
On ☰ the count stands in its badge, straight after the sign,
a number above 99 as "99+";
at the Log entry, after its label, whole.
The page asks at every poll.
The level choice's "open alerts" shows the open alerts' lines alone,
however old, newest first,
through the Cubes, the kind, the source or device, who and the filter,
the unseen highlighted with **Mark seen**, the seen plain;
the range choice and Older are hidden, and no line comes in live:
the list follows the alerts, at every poll and after a mark or a settle.
Under **this Cube** it shows this Cube's alone;
while the other Cubes or the server have open alerts that the other choices show,
the Cubes choice is amber and its all Cubes says how many, "all Cubes (3 more)",
and where this Cube has none to show,
the lines give way to "Check all Cubes for more alerts" with **Show all Cubes**.
With one Cube, and so no Cubes choice, the server's are shown with the Cube's.
**Clear** goes back to "info and above".
A device's battery level, the server's, has a line of its own at each change,
in the badge's words with the level before in a short word:
"Batteries low, replace now (before: weak)";
the device's own flag, `battery_low`,
is the **battery warning** of its state's line, at info like the line,
and no problem of its own: it flickers under the valve motor's load.
A device that reports while its communication error is set is reset by the server,
once a day at most: the log's **communication error reset** line.
Where the error is back within that day,
at the device's next report or later,
the log's **error watch** line says so at warn, once a day,
with the radiogram that failed,
and the server leaves the device alone until the error has stayed away a day;
a communication error or a link error set for 24 hours
is an **error watch** line at error,
also for a device that sends nothing any more;
each stays a problem until the same flag clears,
an **error watch** line at info.
The server keeps its log in its store across restarts and updates,
for the days `log.keep_days` says (30 by default; docs/api-v1.md,
"GET and PUT /api/v1/settings").
With more than one Cube, a **Cubes** choice comes first in the head:
**this Cube**, the header's, with the server's own lines (the default),
or **all Cubes**,
every Cube's lines with the server's own once (`GET /api/v1/log`).
Under all Cubes a line names its Cube first ("Upstairs › Kitchen › Window"),
a Cube's own line, such as its connection, the Cube alone,
and the server's own lines no Cube;
the device choice lists every Cube's devices, a group for each Cube,
and a radio address there names that address on every Cube.
The page then loads every Cube's rooms once, for the names,
and asks for the new lines every 10 seconds while the log is shown,
in place of the header's Cube's stream:
those after the newest line it has, by its id (`after=`),
page after page while a page is full, ten at most,
so that each line comes once, also where a burst brought more than a page,
and none is missed that the server stamped before the newest but kept after it;
past ten pages, as after a computer's sleep with the log open,
and where the server's log ends before that line (as Older finds it, above),
the log loads again.
Another Cube in the header leaves the log as it is.
The choices in the head show one kind of event (all kinds by default,
grouped by their source), one source or one device (all by default: System,
Configuration, the Cube, Devices, the queue, the server, the proxy,
then each device by name and serial number),
the level and above (info by default) and, for those who may see the users,
who made a change (everyone by default); the server answers what matches,
and the new lines follow the choices too.
The filter matches any part of a line (time, kind, the device's room, name,
serial number and radio address, text).
**Clear** sets the filter, the Cubes, the kind, the source or device, the level
and who back to their defaults and loads the log again, the range staying;
it is off while none of them is set.
The choices are in the address after `#log`,
each left out at its default:
`cubes=all`, `range=` one of `10m`, `1h`, `today`, `week`, `month` and `all`,
`kind=` an event's kind, `source=` one of `system`, `config`, `cube`, `device`,
`queue`, `server` and `proxy`,
`device=` a device's serial number
(a link's radio address takes the serial once the devices are loaded),
`level=` `debug`, `warn` or `open`, and `user=` a login name,
so that a reload, a bookmark or a link opens the log with them,
and the log's button opens it with the choices it had.
A choice changes the address in place, so back still leaves the log.
A value the page does not know is dropped from the address,
and so is a device the Cube does not have, once its devices are loaded.
The filter's text is not in the address.

### Setpoint changes

The log has a second view, of the setpoint changes of one room
or one device, the header's Cube's,
shown in the log's place at its own address:
`#log?setpoints=all&room=<room uid>` or `…&device=<serial number>`,
`setpoints=no_program` without the week programme's changes,
its own and those a linked device passes on,
and `range=` as the log's, so that a reload and back show the same view.
Where an apartment is shown it lists the changes of the apartment's rooms,
of every Cube that holds some, read room by room, with the apartment's stream
bringing the new ones;
a user limited to an apartment gets it too.
A change it may not name, another user's or a proxy client's,
reads **Someone else**.
Its room or device that is not in the apartment says that it is not there.
Another apartment chosen ends the view, as another Cube does.
The title names the room or the device.
An entry is one line, newest first:
the time, from → to (the setpoint alone where it did not change),
the mode where it changed, and who or what changed it:

| Source | Reads |
|--------|-------|
| a request of a user | their name; **By Massimo** where it names nobody, as in a house without users |
| a client of the LAN proxy | **Proxy** and its address |
| another user's request, or a proxy client, to a user limited to an apartment | **Someone else** |
| the room check | **Room check** |
| a boost or holiday that ran out | **Boost or holiday ended** |
| a window contact | **Window** |
| the week programme | **Week programme** |
| another device's week programme, followed or set back to | **Follows** and that device, as **Follows WT Window**; **Follows a linked device** where the page does not know it; of an entry of several rows, the one that the first row follows |
| nothing above | **At the device** with the device seen first, "(RT Window)", or WT, and a help tip: found by elimination, and often it cannot be told whether it was the RT or the WT |
| a change nobody watched | **Changed while the server was not watching** |

Where the request went another way than a setpoint, it follows in brackets:
restore, placed in the room, linked device, week programme edit, preset edit.

Rows are folded into one entry
where they are of one room, one source, one asker and one new setpoint
and lie at most five minutes before the newest of them,
where none of their devices changed to another setpoint in between.
A second change of a device's mode or holiday's end,
or another one than the entry's, starts an entry of its own,
and a boost, which asks for no setpoint, is never one with a setpoint change.
An accepted limit: a setpoint,
then **Auto** at the same setpoint by the same person within five minutes,
is one entry.
So it is one entry for
a command to a room, a switch of the week programme,
devices that follow a turn at one of them,
and a device's mode that arrives after its setpoint.
The head has how far back, as the log's, and the switch **Week programme**,
on by default; kind, source, level, who, Cubes and the text filter
are not offered.
**Last 20 events** shows 20 entries, not rows:
the page asks on, a page of 200 rows at a time,
until 20 are complete or the log ends;
an entry that an older row could still join is neither shown nor counted.
A time range and all events have **Older events**.
New changes come in on top as they happen.
A holiday's end set says **holiday until** and the time.
A live line folds with the room its device was in as it came.
A room or device without a change says **No setpoint changes**,
one that is not on the header's Cube (or not in the apartment shown),
or is no uid or serial number at all,
says that it is not there; a deleted room's lines still show.
A load that fails says so as the log does, live lines still coming in,
and at the stream's resync the view reads on from its newest line,
as the log does, what Older fetched kept.
**Whole log** goes back to the log with its own choices,
as does opening the log from another page;
another Cube or apartment in the header ends the view too.

### A reset of one's second factor

The page tells a signed-in user that their second factor was reset
(`factor_resets` of `GET /api/v1/me`; AP SecondFactor v1.8, D94-C):
a notice at the top of every page, above the failed sign-ins' and built as it
is, **Your second factor was reset**,
with each reset's date and time and who did it
("on the server's command line" where nobody signed in did),
and under them "If you did not ask for it, tell whoever manages the users."
**Dismiss**, each reset's own, hides it from this page and settles nothing
(AP SecondFactor v1.20, Block 32): the hiding is kept as the preference
`factor_resets.hidden`, or in the browser where the user has no preferences,
and the focus goes on as with **That was me**.
There is no Hide.
The notice goes once the user sets a new second factor up, which settles no
finding either: only a holder of `audit` settles it, among the log's open
alerts, and not the one who made the reset unless an owner, nor the user it
names, nor one the maker outranks.

My profile keeps a line under the second factor's notice, "2FA reset on
<time> by <name>" ("by an administrator on the server" for the command line),
from `last_factor_reset` of `GET /api/v1/me`, for as long as the last reset
stands, until a holder of `audit` settles the finding, even where a factor has
been set up since; it cannot be dismissed, so that the real user sees it where
someone else closed the notice or set the factor up (D123-A, D129-A).

System settings → Users has the switch **A reset of a second factor is
settled by someone other than whoever made it** (`auth.reset_settle_by_other`,
on by default), which only an owner can use; others see it greyed.

Below it, for a holder of `settings`, the choice **Login names of new users**
(`auth.user_names`): **Any name**, **An e-mail address** or
**An e-mail address whose domain takes mail**, saved at once, with a line that
says when it is checked and that existing names stay.
A user's panel whose name the setting would refuse today carries the badge
**no e-mail address**, for every holder of `users`; nothing is looked up.

### The second factor's warning and its dialog

A notice at the top of every page warns while there is something to do about
your second factor (AP SecondFactor v1.14, Block 18), and the header's pill
with it; it has no Hide:

- the session has capabilities off and you have a factor:
  "Some of what you may do is off until you give your second factor."
  with **Enter code**;
- the session has them off and you have no factor, as after a sign-in with a
  one-time code in place of the password (D113-C):
  "Some of what you may do is off until you enter your one-time code or set up
  a second factor." with **Enter code or set up**;
- you need a factor, have none and no code is asked, signed in through a
  provider too: "You need a second factor, and have none yet."
  with **Set it up**.

Each opens one dialog:

- With a factor it takes the app's code or a recovery code, with **Unlock**.
- Without one, in a session that has capabilities off, it takes your one-time
  code, then **Set up 2FA** (what Enter does), which shows the setup in the
  dialog, or **Only this time**, which shows your next code.
  Where you sign in with codes alone and entered none in the last five minutes,
  **Set up 2FA** takes the code in the password's place too,
  shows your next one, and goes on to the setup.
- Where no code is needed, in a session that has nothing off, or as a user of a
  provider alone who was never given one:
  **Set up now**, or **Later**, which closes the dialog.

A change refused for want of the second factor opens the same dialog by itself,
and is sent again once the session has it.
A code the dialog shows stays until **I have kept it**:
what else would open the dialog waits for that,
and a sign-out leaves the code on the screen, as the password's dialog does,
since it may be the only way back in.
A page signed in with an API key has no session to unlock:
its **Set it up** opens My profile's setup (`#profile?factor`).

### Failed sign-ins on one's own name

The page tells a signed-in user of the failed sign-ins on their own name
that nobody has settled yet (`failed_sign_ins` of `GET /api/v1/me`,
`docs/api-v1.md`; AP FailedSignIns v1.0, D7-A):
a notice at the top of every page, edged as the open server's warning is,
**Failed sign-ins on your name**,
with each attempt's date and time and the address it came from, newest first.
The newest five are listed;
the older ones are counted, "and 2 older",
and listed as those above are settled.
It is read with who is in, after a sign-in and at every load of the page;
an attempt made while the page runs shows at the next.

- **That was me**, each attempt's own (D12-A), settles it for everyone,
  as the log's **Settle** does;
  the page takes it off the notice and reads the log's alerts again.
  The focus goes to the attempt that takes its place,
  else to the one above, and after the last to ☰.
  A refusal is said on the message line;
  an attempt settled elsewhere meanwhile leaves the notice too.
- **Hide** takes the attempts off this person's page, the counted ones too,
  the focus going to ☰:
  they stay open for the admins,
  and a newer one brings the notice back without them (D8-A).
  It is kept as the log's marks are:
  with `preferences` as the preference `signins.hidden`, `{"all": <id>}`,
  which hides every attempt up to that line of the log,
  else in the browser's storage for that user's name.
  No attempt is shown before this has been read,
  so that a hidden one does not flash.
  A save the server does not take is said on the message line,
  and a later one that works takes the line back;
  the page keeps the attempts hidden.
- **Change password** (**Set a password** for a user with keys only), a link,
  opens Personal settings at My profile with that form open (`#profile?password`).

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
  as the notice of failed sign-ins links to it (see Log),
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
  which is outlined in red while it differs (above, at the sign-in);
  a Save the rule refuses says so there, puts the focus in it,
  and sends nothing;
  a Save where the two differ says so under the repetition alone,
  the focus in it (D118-A).
  **Reset** empties the fields;
  a new password typed is marked as the display name is,
  but kept nowhere but in its field, and gone at a sign-out;
  the current one alone, as a password manager fills it in, is no change.
- **E-mail address** (AP Mail v1.0, Block 6; `Email`, `shared/email.tsx`),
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
- **Second factor (2FA)**, for a user with a password or a second factor, or who
  needs one (AP SecondFactor v1.14, Blocks 7 and 18),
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
A setting is saved as it is chosen, Poll every as its field is left,
and a poll being typed stays when your settings arrive from the server.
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
**Shown in full**, **Mode**,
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
A guest, a server without users and the API token keep every setting in the browser,
without the switches.

- **Poll every**:
  how often the page asks the server for the state.
  Device changes arrive in between as they happen.
  Rooms shown from another page polls at once, the rooms with it,
  and the next poll comes a whole interval after it (see Header).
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
  no message at the page's foot goes by itself ("Toasts"),
  off at first;
  a line in a card that says something went well still does.
- **Reading speed**:
  how fast you read, fast, medium (at first) or slow,
  which sets how long a message, and such a line, stays.
- **Shown in full**:
  how much of the window's height the messages at the page's foot may take,
  25, 40 (at first) or 60 %, the pile's front card and its bar included
  ("Toasts", "The limit"); texts that do not fit are shortened and scroll
  inside their cards, and a preview that has no room left goes into the pile.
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
  a switch per kind, with its delay or threshold, each with its help:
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
a notification shows as a message at its foot instead ("Toasts"),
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
(see "The second factor's warning and its dialog").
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

## Cube settings

☰ → **Cube settings** shows the panel of the Cube chosen in the header,
as System settings → Cubes draws it, for a role with `cubes` or with `pair`
(the pairing alone for `pair`).
The page's row, **Cube settings** filled among the settings pages,
stays under the header as the page scrolls, as every page's does,
with **Sections** at its right end: the Cube and Backup and restore.
Under it the panel is open and stays open: its head, the Cube's sign, name,
serial and radio budget, with its pill at the right end of the same box and,
right-most, at the head's top right, the menu **⋯** of its actions,
is its first row, and a click on it folds nothing.
Where the pill does not fit beside the name, serial and radio budget
it goes under ⋯ and ends where ⋯ does (see "The head row").
The page follows the Cube choice and every poll, as the card does,
and what it saves shows in System settings.
The panel is built once and follows every poll in place:
its problem list stays open and follows the data,
a focused button keeps the focus, and what is typed stays,
each field with the "changed meanwhile" of System settings;
Reboot's question names the radiograms pending as the Cube says now,
and a line of the settings file that comes to differ while the panel is shown
gets its notice with **Take the file's value**.
The pairing is part of the panel and follows in place too:
the countdown counts down in its line, a device that joins is added under it,
and stays where an answer of the pairing asked for before it joined comes after it,
and the time typed and a joined device's name and room stay, with the focus,
through the countdown, a pairing event, a device that joins and a poll;
what a joined device's form holds stays while the panel moves
between System settings and Cube settings,
and is forgotten at a sign-out, as the Cubes' rooms are,
and when another user signs in after an expired session.
So does Repair… with its box (Rooms, Repairs).
What is typed in a Cube's settings stays until it is saved or reset:
when the panel closes, from System settings to Cube settings and back,
and when another Cube is chosen, each Cube's with its Cube;
it is forgotten at a sign-out and when the Cube is no longer served.
**Save** says how it stands: off and plain while nothing is changed,
in the accent colour once something is,
with the warning mark before its text once the focus has left the form,
the form was closed or left, or a minute has passed since the last change,
turning while it saves, with the cross after a save that failed,
the server not reached or the value refused (the message line says why,
no field is outlined), until a save goes through or Reset,
and with the check for five seconds after a save.
**Reset**, beside it and off while nothing is changed,
takes the values stored back.
While the settings are unsaved, or a save failed, the Cube's problem list,
in its panel's head and in the header's list of every Cube,
shows the disk with the corner mark, amber, red after a failed save,
"Cube settings: not saved",
as it shows a disk for each of its rooms' unsaved settings (Rooms,
the device list); a click on it opens the settings,
the Cube's panel in System settings, else Cube settings with the Cube chosen,
and puts the focus into them.
A panel is drawn in one place at a time:
while Cube settings is shown, System settings' list does not hold it.
In expert mode the panel, here and in System settings, ends in a row
for a role with `factory.reset`: whether a client of the LAN proxy
may factory-reset the Cube (docs/proxy.md, "Factory reset").
A time, 60 s to begin with and 300 at most, and **Allow factory reset**;
while it is allowed, the countdown and **Stop allowing**.
While a factory reset is on its way to the Cube the row says so,
as **Stop allowing** is too late for it.
The row follows the server each second, so that it goes back
when the Cube has answered a reset or the time is over.
The panel is shown only with `cubes` or `pair`,
so that a role with `factory.reset` and neither of them
has no such row and allows the reset through the API.
A user limited to apartments has no such row, and with an apartment
chosen neither is it drawn.

Under the panel the Cube's **Backup and restore** (with `backup`),
as Maintenance → Cube backups shows it for each Cube.

## System info

☰ → **System info** is for every role with `read`, a viewer's too:
its row stays under the header while the page scrolls,
with the viewer's title in it, the one settings page that role has.
The facts are the server's,
a Cube's in its panel under System settings → **Cubes**.
Where the server accepts common passwords
(`serve -common-passwords=off` or `MASSIMO_COMMON_PASSWORDS=off`),
a warning above the table says so and names both,
and the page's row carries an amber badge, **common passwords accepted**.
Where the server runs in strict FIPS mode (`GODEBUG=fips140=only`,
`fips_only`), a notice in the same place, for a security reviewer,
says that, as an exception to that mode, the server uses SHA-1
for the codes of authenticator apps, which compute them with HMAC-SHA-1,
and to check new passwords against the list of common ones (if enabled),
a public list made of SHA-1 hashes, where SHA-1 protects nothing
([SHA-1 under `fips140=only`](admin/server.md#sha-1-under-fips140only)).
It has no badge, and is shown with the list off too, for the codes.
The page is a table of the server's version and what it was built with,
when it started, as the server's clock read it, to the second in its zone,
then how long ago, the server's time in its own zone, ticking,
with a note where it differs from this browser's clock by more than 5 s,
both times in this browser's zone when the pointer rests on them,
the certificate the browser sees, how it was installed (the Debian package,
Homebrew, the Windows service, a systemd or launchd service, or other: by hand,
a container or another supervisor), the system it runs on with its processor,
the **Processors** the server uses (`cpus`: what Go's runtime takes,
which honours a container's CPU limit, so not always the machine's count),
the **Password checks at once**, as "2 at once, 8 may wait"
(`password_slots` and `password_queue`: a check beyond them is refused,
`password_busy`; a dash on a server without a store),
the host's full name, the host bold and the domain as it is,
the interfaces the server listens on, a line each with the name,
the MAC and the addresses, an asterisk marking the web interface's,
the Cube proxies' listeners, a line each with the Cube's serial,
the address and "listening", or a notice for one that does not listen:
the error, in the page's language by its cause,
with its English text in brackets,
else in English (`refusalText`; AP ErrorCauses),
since when, and the next try when the pointer rests on it,
counted in a badge in the page's row while it fails (docs/proxy.md),
and the address the server sees this browser at (`docs/api-v1.md`,
"GET /api/v1/system").
The certificate is the one the server showed this page (its source, names and expiry;
none on plain HTTP), or, where a trusted proxy serves the page, the proxy's,
"(proxied)": its names, expiry and issuer as the server read it,
"not trusted" where it is not valid,
or, where the reading failed, "not readable" and why,
said as a listener's error is;
with the address the proxy serves,
a link to it in a new window and its copy icon;
"being read…" while the server reads it,
which it does within seconds of the first request:
the page asks again every 2 s while it is shown,
and says "could not be read" when 30 s have not brought it;
where the proxy names no scheme (no `X-Forwarded-Proto`),
the page's own scheme and address,
and that with that header the server reads the proxy's certificate;
a page on HTTPS whose requests reach the server in plain HTTP says "(proxied)" too,
and that `-trusted-proxies` would show more.
The server's version copies on a click, or by its copy icon, whole,
with what it was built with (☰'s does too, closing ☰,
its "Copied" at the window's foot);
so do each Cube proxy's serial, the serial it answers discovery with ("as …",
where it answers discovery) and its address,
which the original software connects to.
A copy says "Copied" in the page's bubble above what it copied
(below it at the window's top, "Signs, texts and buttons");
on a page served over plain HTTP the browser gives no clipboard to the page,
and the copy goes through its copy command instead,
the focus given back to where it was.
Below the facts, for every role, a fold
**The server's certificate authority (CA)**,
on a server whose own CA signs its certificate,
shows the CA certificate's SHA-256 fingerprint,
the key's fingerprint as the app shows it, both copyable,
when the certificate ends, and its name limit:
the names it may sign for, those below which it may not, and the addresses.
Where a browser applies the limit (Windows, macOS, desktop Linux,
and Safari on iOS 27 or newer; [docs/ca.md](ca.md))
it goes on: a warning of what an installed CA can do,
the check of the **downloaded file's** fingerprint
against the line `box CA:` of `massimo tls show` on the server
(the number on the page proves nothing about the file,
which someone in between can replace alone),
the link **Download the CA certificate** (`ca.crt`),
on an iPhone or iPad the step under Certificate Trust Settings,
and in a desktop Firefox the word that it may open a dialog of its own,
where the fingerprint is compared before any trust is ticked.
Anywhere else it offers no download and says why:
on Android use the app and install no CA;
an older iOS, another browser on iOS, ChromeOS,
a Linux with a touch screen or a system the page does not know
get the list of where it is offered;
in the app, which pins the CA's key, none is needed;
and behind a reverse proxy, whose certificate the browser sees,
the server is to be opened at its own address.
What the browser is, is read from what it says of itself,
which a setting of the browser can change.
Then, for every role, a fold **Add to the Android app** shows the link
that adds this server to the app and its QR code
(`GET /api/v1/app-link`, docs/api-v1.md), read each time the fold is opened,
and again, while it is open, as the page is shown,
after the server's restart and after the settings are read again:
the phone's camera opens the link, or it is pasted into the app's Add form,
and the app asks before it adds the server,
comparing no fingerprint, since the link names the server's CA.
The link is shown with its copy icon.
It holds `MASSIMO_PUBLIC_URL` and the server's own names and addresses,
never the address a proxied request names:
a box behind a proxy sets `MASSIMO_PUBLIC_URL` for the link to carry it,
or, where it is not set, gives the proxy's certificate files
(`MASSIMO_PROXY_CERTS`), which name exactly one host;
that address is the host's root, on port 443,
and a proxy that serves under a path prefix
or on another port sets `MASSIMO_PUBLIC_URL`
(docs/reverse-proxy.md, "The link that adds the server to the app").
Where the server has no address a phone could reach it at,
the fold says to set `MASSIMO_PUBLIC_URL` or to listen on the network,
and, where the proxy's certificate names several hosts
or only a wildcard, that this is why;
a read that fails says why, with **Try again**.
`massimo link` prints the same on the box.
At its end, for a holder of `settings`,
**Store** opens to what `massimo store info` shows: the file,
the schema version, the node and tenant and the rows per table,
its head the file, the schema and the rows in all;
**Settings in effect** to what `massimo config` shows: the version,
the settings file, the data directory, the listen address, TLS,
the log level and every `MASSIMO_*` variable with where it came from, a key,
an IV, a token or a password as "set, not shown",
as is a name Massimo does not know, beside "unknown name" (`docs/api-v1.md`,
"GET /api/v1/store, GET /api/v1/config").
Last, for every role, **Credits and licences** lists everything the server includes:
Massimo itself, Go's runtime and standard library, the Go modules it links,
and what the repository vendors (Preact and its signals, Tabler's icons,
the OPAQUE client, the QR encoder of `rsc.io/qr`),
its head the number of entries;
each entry a fold of its own, its head the name, the version and the licence,
Go's and each Go module's the version the server was built with,
none for a module that only another platform's build links,
whose body says it is in another platform's build,
"licence in its text" where the text is known by no name,
and "other licences among its files" where not all its files are under that one;
its body where it comes from, what else it includes where its note names it
(the Rust crates in the OPAQUE client), with the words that it includes
the crates those are built with too,
and that their licence texts, collected for Massimo from the crates' archives,
are among its files,
and each file of its licence (`LICENSE`, `NOTICE`, `PATENTS` and the like)
with the licence it is known by, its text as text in a box that scrolls,
which the file's name labels:
the OPAQUE client's are its own `opaque.LICENSE`, MIT,
and `opaque.LICENSE-3RD-PARTY`, the texts of its crates,
which no one licence names,
so that its head says "MIT, other licences among its files".
The list is `/ui/credits.json`,
the file `make credits` writes into `internal/credits/` and the server embeds,
with the versions of Go and of each module the binary was built with,
which the file leaves out (`tools/credits/README.md`),
served as the page's other files are, revalidated,
with an ETag that holds the list's digest; the data hold names and identifiers,
every sentence around them is the page's;
the page fetches the list as the fold is first opened,
and not again while it holds it; a fetch that fails says why in the fold,
with **Try again**; once the list comes its first entry takes the focus,
and a try that fails again gives it back to **Try again**;
an answer that comes after a sign-out, or after the page has left System info,
changes nothing,
and a fold left open fetches the list when the page is shown again.
`massimo credits` prints the same list (`docs/admin/cli.md`, "Command line").
The page is drawn in place as its facts are read again,
while a certificate is being read and each time the page is shown,
and as its clock ticks:
the folds stay open, a text selected stays selected
and a copy's bubble says "Copied" at it until it fades.
A sign-out forgets the facts, the store, the settings in effect and the credits,
and ends the readings of a certificate;
the next user who opens the page reads them again.
While it is shown, the page follows the server's events:
a `resync` of the stream, after the server's restart, reads the facts,
the store and the settings in effect; `settings_read`,
the settings file read again, the store and the settings in effect;
a `change` that adds, changes or takes away a Cube (`cube.add`, `cube.update`,
`cube.remove`) the facts,
since the proxies' listeners and the interfaces listened on change with it.
No other event changes a fact it shows:
the proxies' events are about their clients, not their listeners,
and the store's rows, which every event adds to,
are read when the page is shown.
The certificate's readings keep their count and their pace through an event's read;
where an event's read finds the certificate being read and nothing reading it,
as after a restart, the readings start anew, their count at none.

## System settings

☰ → **System settings** holds what is the server's,
each part for a role with its capability;
a role with none of them has no such entry in ☰:
the viewer's, a guest's, the operator's.
The Cubes' backups are on Maintenance (**Cube backups**),
so a role with `backup` and none of these, the operator's, has Maintenance
and no System settings.

The page is a card per part, as wide as the page:
Cubes first, then Users, Roles,
and **Capabilities for every role** last;
from 900 px Users, Roles and Capabilities flow in two columns,
none split, the break where their heights put it.
The page's row stays under the header while the page scrolls,
with **Sections** at its right end (a bulleted list):
it lists the cards the role sees, marks the one in view and brings the one
chosen into view, opened.
It opens at ArrowDown and Alt+ArrowDown too, the focus on its first card,
and the arrow keys move between them, as in ☰.
A card folds with the button in its heading,
which also says what it holds at a glance (**up to date**, **1 served**,
**2 users**, **all on**, **3 kept**), also while it is folded;
the browser keeps which cards are folded.
A settings form of Users, Roles, Sign-in providers, E-mail, Integrations and Apartments
(a user's, a role's, an identity's, a provider's,
an integration's name and its maximum, an apartment's key and name, a stay's dates)
keeps what is typed in it until it is saved or reset:
through a change saved in another panel, the list read again,
the panel closed and opened again and another page shown;
its **Save** says its state, with **Reset** beside it,
as Cube settings' does (AP UnsavedMarks).
While one is unsaved, the card's head shows a pill with the disk, amber,
or red after a save that failed, each of its items naming the form,
which opens it, its panel opened and the focus in it, from any page;
and ☰ carries the mark, the worse of it and the log's,
its **System settings** the disk; so do ☰ and its **Cube settings** for a Cube's
settings unsaved (UnsavedMarks D24), which also have their panel's pill and the
header's entry of the Cube.
An item opens its card first where the card is folded.
A switch saved at once (the password sign-in, a capability for every role,
whether integrations may ask, an integration's **Enabled**) shows the position
chosen while its request runs and stays where the focus is; a second change
meanwhile sends nothing; refused, it shows what is stored again.
A switch or a list saved at once whose stored value is read after it is drawn
(**Accept passwords sent to the server**, **Eye button on password fields**,
**Integrations may ask to be registered**, **Announce on the LAN**,
the Cube intervals, the rows of the **Limits** card)
is disabled until a read has given it,
so that nothing is changed from a position the server did not give;
where the read fails it stays disabled until the page is shown again,
and a line says why, beside the row or, in **Users** and **Integrations**,
at the card's foot, for every switch and row named here;
**Users** and **Integrations** read the settings even where their list cannot
be read, and then the list's line stays.
A form that adds an item, the switches saved at once and a restore are no
settings forms and have none of it.

- **Cubes**:
  the Cubes the server serves, kept in its store;
  above them, for a role with `cubes`,
  the button **Search for new Cubes…**, which searches the LAN
  as the Cube choice's entry does and says what it found
  in the same message (AP HomePage, D4-B);
  the card's head counts them, at every poll whether a panel is open or not:
  how many are served, those not connected as their signs show them
  (red "not connected" for a cross, amber "connection held" or "rebooting"
  for a triangle), the proxies that do not listen,
  the Cubes found at another address and those found and not served.
  At the top of the card, for a holder of `settings` and of `cubes` or `pair`,
  which the card itself needs (hidden otherwise),
  the proxy's switch for the server, **Proxy of all Cubes**,
  the setting `proxy.enabled` saved at once,
  with a line under it that says the proxy has no sign-in;
  turning it off asks first, under the switch, that the clients
  connected through the proxy, such as Home Assistant's `maxcube`
  and the original software, are cut off and that it can be turned on again;
  turning it on asks nothing,
  and choosing it on again while the question is open takes the question back
  and sends nothing;
  a refused change says why in the switch's line,
  and the switch is back as stored.
  Where `-proxy` fixes the proxy (`fixed_by`) the switch is disabled
  and its line says that the flag wins over the switch and whether a proxy runs
  (`in_effect`).
  It is read, with its `fixed_by`, each time System settings is shown
  and again where a change event sets `proxy.enabled` or the stream resyncs.
  Each is in a panel whose head shows the cube, the Cube's name,
  the serial and the address without the port, the duty cycle,
  the free slots and the radiograms pending,
  a pill with every problem of the Cube (its proxy,
  its settings file and its devices with theirs, as the header's),
  at the right end of the box that holds the name, the serial and the budget,
  left of the menu **⋯** where the role has one, which stays at the head's
  top right whatever wraps, or, where it does not fit beside them,
  under ⋯ and ending where ⋯ does ("The head row"),
  led by the Cube's network sign,
  which stands for the green check where nothing else is wrong;
  a click on it opens its list and not the panel,
  the Cube's link in words its first row, "connected" too,
  and under them where its settings come from,
  all of it following every poll in place, whether the panel is open or not,
  so that an open problem list stays open, and opens with a click:
  its own badges as its top line (its link where it is not connected,
  a proxy that does not listen, a settings file that differs,
  a Cube found elsewhere than its fixed address, the source),
  a table of its facts for everyone who sees the panel (serial, address, port,
  firmware, radio address, the Cube's clock, duty cycle, free slots,
  pending and queued, following every poll; the serial,
  the address and the radio address copy with a click on them or their copy icon),
  and above the facts a notice with since when where the server knows why it is
  not connected (`link` of `docs/api-v1.md`, "GET /api/v1/cubes"):
  its lost connection held open until a time,
  so that it carries on when the network is back,
  the Cube still holding the server's old connection (it lets go after up to
  about 40 minutes, or a reboot frees it), or the Cube busy with another client;
  for a Cube not connected whose address lies outside this machine's networks
  (`other_network`), a notice as on Rooms, with the `netconfig` line;
  and where discovery finds a Cube with a fixed address at another one
  (`found_elsewhere`), a notice with both addresses and since when,
  and **Use the found address** and **Follow discovery**,
  which save either at once (a Cube of `-addr` or `-sn` has the notice alone);
  the card's badge counts such Cubes;
  where few of the Cube's memory slots stayed free for an hour with nothing of
  the server's on its way (`slots_low`), a badge,
  amber **few memory slots free** below 5, red **memory slots full** below 2,
  and a notice with the free slots and since when,
  that they hold radiograms for devices that do not answer and that radio
  commands wait for free slots, pointing to **Reboot the Cube** in the menu ⋯ above,
  the owner's, which drops them; the log has its **memory slots** line,
  a warning below 5, an error below 2, until the slots are free;
  where the Cube's clock was more than 5 minutes off the server's at a greeting
  (`clock_off`, AP ClockWakeup v1.1, Block 3), an amber badge **clock off**
  and a notice that it was about so many minutes ahead or behind,
  what the Cube and the server said, since when,
  and that its programmes switch early or late,
  pointing to **Set the clocks** in the menu ⋯ above;
  the log has its **Cube clock** line, a warning until a greeting has it right;
  where its settings came from (the settings file, changed here,
  or for this run only), and the fields **Name**, **Address** (empty:
  the address the Cube answers discovery from, shown in grey),
  **Follow the address the Cube answers discovery from**,
  **Proxy address** (the address of this server other programs connect to for this Cube;
  empty: :62910 when it is the only Cube),
  **Serial in discovery replies** and **Show proxy clients the virtual wall
  thermostat of every room** (docs/proxy.md, "Virtual wall thermostats").
  Under the proxy address the panel says where the proxy listens,
  and for a listener that does not, a notice with the error,
  in the page's language as System info says it, and since when,
  the next try when the pointer rests on it:
  the server tries it again until it listens, at most 30 s apart,
  so an address the host takes on later needs no restart (docs/proxy.md);
  the panel's head and the card's badge count such listeners.
  Above the form, in the same cell and outside the form's element,
  for a holder of `cubes`, the Cube's own proxy switch,
  **Proxy for this Cube** (`proxy_enabled`), saved at once,
  so that Enter on it does not submit **Save** of the form's changes;
  turning it off asks first, under the switch, naming the Cube,
  that the clients connected through its proxy, such as Home Assistant's
  `maxcube` and the original software, are cut off,
  and that it can be turned on again; turning it on asks nothing.
  A notice under it says when the listener is stopped,
  by this Cube's switch or by the server's (`proxy_stopped`).
  Where `-proxy` fixes the proxy (`proxy_fixed_by`) the switch is disabled
  and its line says that the flag wins and whether a listener runs.
  **Hidden devices** lists the devices hidden besides those of room 255,
  each with its name, serial number and radio address and **Show again**;
  **Hide** takes a radio address,
  with the Cube's devices to choose from.
  A field not touched follows a value stored meanwhile
  (by another browser or the settings file);
  a field being edited keeps what is typed and says under it that the stored value
  changed, with the new value and **Take theirs**.
  **Save**, off while nothing differs from the Cube's settings,
  sends the changes, which apply at once:
  a hidden device leaves the tiles, the API and the original software,
  and a room that holds only hidden devices goes with it.
  The panel's actions are the items of one menu **⋯** in its head
  (AP Dropdowns v1.3, Block 12, D28-B; v1.4, Block 15),
  the head's right-most item, right of the problems pill
  (at the top right, whatever wraps:
  a pill that does not fit beside the name goes under ⋯,
  "The head row"),
  on Cube settings and in this list alike,
  so that it is there with the list's fold closed too:
  **Pair a device**, **Set the clocks**, **Refresh the Cube**,
  **Search again**, **Repair…**,
  a separator, **Reboot the Cube** and **Remove**,
  each for the roles that hold what it needs,
  the separator only between two groups that both show,
  and no ⋯ for a role that holds none of them.
  A click in its box or in a question folds nothing, and Escape,
  Cancel and the end of what an item opened give the focus back to ⋯.
  **Repair…**, for a role with `repair`,
  opens the Cube's repairs in a row under the panel's facts and settings
  (Rooms, Repairs), marked as current in ⋯ while they are open,
  and closes them again; the reset of every communication error of the Cube.
  **Refresh the Cube**, for a role with `restart`,
  reads the Cube again at once (`POST /api/v1/cubes/{sn}/refresh`):
  the server connects to it anew and reads everything it holds,
  as the periodic refresh does, and nothing goes by radio, so it asks nothing;
  it turns, ⋯ with it, until the answer,
  and the message line says the Cube was read again, or the error.
  **Search again**, for a role with `discover` (which `cubes` includes),
  shows while the Cube is not connected:
  it searches the LAN (`POST /api/v1/cubes/discover`),
  after which the server dials the Cube,
  at once or after the dial already in flight;
  it turns, ⋯ with it, until the Cube is connected
  or about 12 seconds are over,
  and the message line says so:
  the Cube is connected;
  or it is still not found (it did not answer the search),
  answered it but is not connected,
  is found at another address than its fixed one,
  or its connection is held open and no new one is made,
  each with the server's reason where it has one.
  It says nothing where the Cube was removed meanwhile.
  **Set the clocks**, for a role with `cubes`,
  gives the Cube the server's time (`POST /api/v1/cubes/{sn}/clock`),
  which the Cube sends on to its devices by radio:
  it asks first, in a box under ⋯, saying that the Cube and its devices
  take the server's time and what that costs of the radio budget:
  the estimate in points of the duty cycle, and how many devices answer
  (1 point each) and how many do not (3 points each), by the Cube's own
  state of them (`clock_estimate_pct`, `clock_devices_answering` and
  `clock_devices_silent`; AP ClockWakeup v1.3, D19-D),
  next to the points the duty cycle leaves before radio commands wait
  (`clock_room_pct`),
  and, where the estimate uses up what is left,
  that other radio commands then wait until the duty cycle falls again:
  the command waits for the queue's normal holds alone, not for that room,
  so the person decides (AP ClockWakeup v1.2, D16-A);
  the message line then says the Cube took the time,
  with the estimate and the budget, or that it did not take it, or the error;
  the server reads the Cube again 15 s later, and its clock's notice goes once
  a greeting has it right.
  **Reboot the Cube**, for a role with `cubes.reboot`,
  restarts the Cube (`POST /api/v1/cubes/{sn}/reboot`),
  which frees one that still holds the server's old connection at once:
  it asks first, in a box under ⋯, naming the Cube's serial,
  that it is gone for about a minute and its rooms refuse commands for a while,
  the radiograms pending as the Cube last said and when,
  which the restart drops,
  and for a Cube busy with another client that the client may take it back;
  the head's badge then says rebooting until the Cube greets the server.
  When a line of the server's settings file says something else than the panel,
  a notice names the line and **Take the file's value** takes it.
  **Remove**, for a role with `cubes`, once asked, stops serving the Cube;
  its settings and history stay in the store with its removed row,
  and it is listed as found while discovery hears it;
  the focus goes to the ⋯ of the Cube next in the list, else the one before,
  and on Cube settings to the header's Cube choice.
  Under the panels, what discovery found and the server does not serve is one fold,
  **Found on the network, not set up**, closed at first:
  its head the found Cubes' sign and how many Cubes and Massimo proxies; open,
  each Cube with its address, DHCP flag and firmware,
  "via proxy at …" where a massimo proxy answers for it,
  in expert mode its radio and MAC address and the gateway it uses, and **Add**,
  which serves a found Cube at once; a Cube that was removed has **Add as new**,
  a row of its own without the old history,
  and a **Restore** with the date for each removed row of its serial,
  newest first, its name in the label and the tooltip,
  which serves that row again with its settings and history (`removed`,
  `restore`);
  under a Cube whose address lies outside this machine's networks (`other_network`),
  a notice as on Rooms, with the `netconfig` line;
  each Massimo proxy with its address,
  the Cube it serves and the Massimo server serving it,
  its name a link to the address its announcement gives (`host` of `docs/api-v1.md`),
  without **Add**: it is another server's,
  listed so that its Cube is not added twice;
  a Cube a proxy of another server serves names that server too.
  Under them, **Lines for the settings file**, a fold of its own
  with one copy icon for all of them, serve the Cubes too
  (`/etc/massimo/env` for a server installed with `massimo install`,
  otherwise `.env`):
  the server serves a Cube once its `MASSIMO_CUBE_<SERIAL>_ADDRESS`,
  or only a `_NAME`, is there and the server has been restarted;
  with a name alone it takes the address from discovery and follows it.
  With several Cubes each also needs a `_PROXY` address (docs/admin/configuration.md,
  "Every variable").
  A Cube served for this run only (`serve -addr` or `-sn`) cannot be changed here.

  A Cube's panel has two groups under its head: its facts,
  and its settings with **Hidden devices** and **Save**;
  under both, a row with the pairing's progress and the repairs' box,
  there only while one of them shows;
  from 760 px the facts and the settings are side by side.
  **Pair a device**, in ⋯, opens the panel (the list's fold too)
  and shows the pairing time (60 seconds, at most 255,
  the longest a Cube keeps), the focus in it, and **Start**,
  which puts the Cube into pairing mode;
  the item is off while that form or a run shows,
  and the focus goes back to ⋯ at **Cancel**, at **Stop** and where the run ends;
  then the device's pairing button is pressed, as its manual says.
  A time out of range outlines the field in red as it is typed,
  the range in amber before it, and **Start** goes back to the field instead.
  A countdown with **Stop** runs while the Cube pairs,
  and each device that joins is listed with its type and serial
  (in expert mode also its radio address) and a form:
  **Name**, **Room** (one of the Cube's rooms,
  or **New room…** with a field for its name,
  shown at once where the Cube has no room),
  the name offered as a repair's listing offers one (Rooms, Repairs;
  RadioHealth.D200-A), the room's name, the device's type in the page's language
  and the lowest free number ("Bath radiator thermostat 2"),
  following the room chosen until a name is typed;
  a name longer than the 32 bytes the Cube keeps, the one offered included,
  stays as it is, outlined in red with the limit in amber above it,
  and **Put into a room** goes back to the field until it is shortened
  (RadioHealth.D201); a new room's name is offered to the device as a chosen
  room's is, **Put into a room** is held until the new room has a name that
  fits, and there is nothing to copy into it;
  and for a thermostat **Copy the room's settings**, on by default,
  shown where the role has `configure`, which the copy needs.
  **Put into a room** links the device with the room's other devices and lists it there;
  with the copy it also gets the room's state,
  the mode and setpoint its thermostats showed before it came
  (a room in manual stays in manual), and the room's settings,
  setting by setting and day by day of the week programme:
  what most of the room's other thermostats share,
  else its master's, its wall thermostat's or its first radiator thermostat's,
  one the Cube has no state for passed over (RoomMajority, Block 2),
  which costs up to two thirds of an hour's radio budget for a new thermostat
  (the **?** says how);
  the room's other thermostats with a state get its temperatures too.
  Without the copy the device keeps its own state and settings.
  The line under the form says how it went:
  the state the device took, the room's, or Massimo's setpoint to the room
  where one came while the device was linked,
  or auto on the week programme where the room had none;
  or that the Cube did not take it and whether it went to the whole room instead;
  what of the week programme was sent:
  none of it where the device's already was the room's,
  the days that differed with the rest already matching,
  or the whole of it (AP CopiedDays);
  or why no settings were copied,
  the room having no other thermostat or none the Cube has a state for;
  and the end of pairing is said too.
  A role with the capability `pair` but not `cubes`, the manager's by default,
  sees the Cubes' panels with the pairing alone;
  putting a device into a room needs `structure`.
- **Users** (with `users`, `passwords`, `guests` for the regular guests alone,
  or `integrations` for an integration's users, AP AccessEnds, D46-A):
  a user changes only users whose role has no capability its own lacks,
  and a holder of `integrations` also changes an integration's user whatever its
  role but one stored as owner, giving it only a role it outranks (D47-A),
  so nobody but an owner changes an owner, whose panel says so,
  and with `passwords` alone (a manager's) a panel offers the password alone;
  a user's role choice offers the roles the server says may be given to it (`may.roles`,
  AP AccessEnds, D3), so no owner but to an owner,
  and a new user's no `integration`, which no new user is given.
  Every user in a panel whose head shows the display name,
  the login apart from it and, at the right end ("The head row"),
  the badges: **you** first,
  the role, the state, **keys only**, and what the user has of a second factor
  (AP SecondFactor v1.14, Block 19), each saying it in its tooltip:
  **2FA**, green, with a factor;
  **OTP**, amber, with a one-time code that is still good,
  beside **2FA** where the code stands for the password;
  and the second factor's icon, in red,
  where the user needs a factor, or the sign-in asks for a one-time code,
  and the user has neither.
  A user who signs in through a provider alone (`has_provider`) shows the red
  icon where the user needs a factor and has none, and is not "keys only"
  (AP SecondFactor v1.18, Block 28);
  a user with API keys alone and an integration's user have none of them;
  where a user has a second factor, whoever may set its password (`users`,
  `passwords`, or `guests` for a guest) and outranks it,
  signed in with a session (not an API key), has
  **Reset 2FA…** in the menu ⋯ of its panel's head,
  which asks first, saying that the user's sessions end
  and that signing in again takes the one-time code shown
  next; it lists the user's API keys, which go on working, with the switch
  **Remove them too**, off at first; then the code is shown, once
  (AP SecondFactor v1.14, Block 20; who may, v1.20, Block 31);
  one's own is turned off in My profile.
  Signed in with a session, the menu ⋯ at the top right of a panel's head
  (AP Dropdowns v1.3, Block 13) holds, for who may, **Reset password…**
  (for another user whose password the signed-in user may set: never one's own,
  which My profile's Change password sets, never an integration's user's),
  **Prepare 2FA…** (for whoever may set the user's password, for a user
  without a factor),
  which makes a one-time code and shows it once, asking first where it
  replaces a code that is still good,
  **Reset 2FA…**, **Remove the password** of an integration's user and **Remove**.
  A panel holds the fold **E-mail address** (AP Mail v1.0, Block 6; `Email`,
  `shared/email.tsx`, as in My profile) for a user whose address the signed-in
  user may set (`may.email`: an unscoped user who may set that user's password,
  and the user itself): the address with its badge, **Send again** for one that
  waits, **Save** and **Remove address**,
  and **Drop the new address** and the question before a removal of two,
  as in My profile.
  Another user's takes no password in the form; the page's dialog asks for the
  signed-in user's own. Set here, the address is not confirmed:
  only the user confirms it, with the link mailed to it.
  For any other user the panel shows no address.
  **Reset password…** (AP Dropdowns v1.4, Block 17) opens a box that floats from
  ⋯, a form of the same kind as a key's **Change…** (D7-C), with **Cancel** and
  **Save**, the focus in its password; what is typed stays in it while the box
  is closed by Escape, a tap outside or another page, until Cancel, a save or a
  sign-out. **Signs in with** starts at **Password**, which shows the new password
  typed twice, one eye for both, the rule's line under the first, the dice
  beside it and the line that says the two differ under the repetition;
  **Save** is off until the pair is acceptable, then registers it by OPAQUE in
  the browser, never sent, sends it, ends the user's sessions and closes the box.
  **One-time code** takes the pair away and says in its hint that the user's
  password stops working (only where it has one), its sessions end and it signs
  in with the code shown next; **Save** is then on at once, takes the password
  away, ends the sessions and shows the code once.
  **Key only – removes the password** (AP Dropdowns v1.6, Block 17, D56-D) is
  offered for a user who has a password to a holder of `users` who outranks it,
  and to none else (the manager's `passwords` sets a password and does not
  remove one): its hint says that the password, the second factor and a pending
  one-time code of the user are removed, its sessions end and its API keys
  stay, and, where the user has an account at a sign-in provider, that a
  sign-in through a provider stays; **Save** asks first
  (AP Dropdowns v1.7, Block 21, D63-B): a warning floats from **Save** that names
  what the user has and loses, the password, the second factor and a pending
  one-time code where it has them, and says that its sessions end and its API
  keys stay; its **Remove the password** sends an empty password, with no
  password asked, and the server takes all three with it in one step, writing
  the `second_factor_reset` warning where it takes a factor (D64-A), and
  **Cancel** and **Escape** send nothing and give **Save** the focus back.
  When the box is opened again after
  Escape with the code or Key only chosen, the focus is in the choice, the
  password being hidden, and with **Password** chosen it is in the password.
  A password the server asks the signed-in user's own password for is asked in
  the page's dialog, once, and not again for five minutes.
  In the panel the display name, role,
  whether it is disabled and a guest's end, with **Save**,
  off while nothing differs from the user, and **Reset**;
  the form has no password (D41-D): where the signed-in user manages the user
  no more than its password, the panel has the menu alone; **Remove**,
  in the head's ⋯ with the items above, which asks first, under ⋯,
  and opens a closed panel to do so; the user's sessions and API keys,
  a row each as under My profile, **Revoke** in its ⋯,
  which asks first as under My profile,
  a key made by another key naming it,
  and a revoke's message the keys that went with it, as under My profile;
  read when the panel opens and after every change of the users while it is open;
  in one's own panel the session or key the page is signed in with says **this device**,
  the key that session was made from **its key**,
  and Revoke on this device signs out, as **Sign out** does;
  in the app the key the phone keeps for the server says **this device's key**
  in whichever user's panel it is listed, as under My profile:
  the phone may keep a login of another user than the one signed in,
  and an administrator looking at that user's panel sees the phone's key rightly;
  the settings file's key says it comes from there and has no ⋯,
  as under My profile;
  a key's line says its life under the idle limit and its end date,
  as under My profile, and for who manages the user (AP KeyLife,
  D7-A) a key's ⋯ has **Change…**, its form in a box under ⋯ as under My profile,
  whose switch **Keep while unused** keeps it from the limit or holds it to it again,
  and whose field **Ends** sets, moves or removes its end date (Block 4, D4-A),
  with **No end**, the only field on an integration's key's row,
  which a holder of `users` or `integrations` sees in the integration's user's panel,
  and in one's own panel for one who manages nobody; with **Save**,
  off until a field is changed, and **Cancel**,
  the focus on the form's first field as it opens and back on ⋯ once it is
  cancelled or saved,
  never on the settings file's key;
  the key the page is signed in with, or the key its session was made from,
  changed as any, the password asked as under My profile;
  where the page does not manage the user,
  no No end on a key with an end date, nor a date after it (D10-A);
  a live key's ⋯ has **New secret** for who manages the user and in one's own
  panel (AP KeyLife, Block 5), asked first, as under My profile,
  on a key kept while unused for who manages the user alone (D10-A),
  never on an integration's key, a key that ended, the settings file's key,
  the key the page is signed in with, the key its session was made from,
  nor in the app on the phone's key; and the fold **New API key**
  (AP Dropdowns v1.3, Block 9), the first thing under the title, closed at first,
  with **Create key**, the field **Purpose**,
  the same switch for who manages the user and the fields **Ends**,
  empty for no end date, and **Only from**, empty for anywhere,
  with the switch **Manages other users without the password** while it is filled,
  as under My profile, in it; **Create key** shows the new key once,
  above the fold and outside it, and closes the fold again:
  from the read that follows it until the next, in that panel alone,
  kept nowhere; a key's new secret is shown there the same way,
  under its own words; it copies with its copy icon, as under My profile;
  an integration's user has no **New API key**; the fold's state is kept for each
  user's panel, through a redraw, and goes at a sign-out;
  where a sign-in provider is enabled, the user's identities at the providers,
  each with its e-mail, or its user ID there,
  and whether it is bound or waits for its first sign-in,
  what the provider said of it at the last sign-in (name, user name,
  groups) and when,
  **Change** of the e-mail or user ID while no sign-in used it,
  a settings form of its own in a box under it, with **Cancel**,
  closed by a tap outside with what was typed kept, as a key's Change… is,
  and, as that one, left open while it saves, **Remove** off then,
  **Remove**, which asks first,
  and **Assign** to the user, at a provider,
  by an e-mail or by the user ID there.
  **Invite a guest…** (AP Apartments v1.6, Block 15), the second item of the
  card's ⋯, is offered to whoever `POST /api/v1/invitations` takes: a signed-in
  session, not limited for want of a second factor, of a holder of `guests` who
  is bounded by a stay or a maker, or holds `apartments` too.
  Its form takes the name (checked against the rule alone, since a guest may be
  invited again), display name, role (the roles of `me.guest_roles`; where there
  is none it says so), the account's end, how long the code is good for
  (1 day, 7 days, 30 days, and until the account ends where an end within
  30 days is set) and a row per apartment with a switch and the dates, at 15:00
  and 11:00, a group named after the apartment;
  a scoped maker is offered its own current apartments, the only one chosen.
  The zone is named where it is not the browser's.
  A refusal is said under the name, the field or the apartment it is about:
  an account end half typed, a departure not after the arrival or already past
  are refused by the page before anything is sent.
  The card that follows says whether the guest was made, given a new code (the
  old one no longer works) or signs in as always with no code, warns where the
  user is disabled or ended, a stay is over, the address is private or has the
  server's own certificate, and shows the links for app and browser with their
  QR code, each with its copy icon and **Send by mail**.
  **Link without the code** shows the links with the name alone, the code beside
  them with its own Copy, and no QR code; without any link it shows name and
  code. The card says until when the code is good.
  The code is in the page only while the card shows it: a new version of the
  server does not reload the page while a card is open, and a password reset or
  another code closes the card.
  A guest's panel has a badge **Code until** with the code's end, and in its ⋯
  **New one-time code…** (whoever may set its password, signed in with a session;
  it asks first, since the password is removed and the sessions end, and shows
  the same card), in place of **Prepare 2FA…** for a guest with neither a
  password nor an account at a provider,
  and, while its invitation was never used (no sign-in yet, a good code),
  **Revoke** in place of **Remove**, which asks first; a guest's question says
  how to end the access alone, to a holder of `apartments`.
  **Add a user…**, for a holder of `users` or `guests`,
  an item of the menu **⋯** in the card's head
  (AP Dropdowns v1.4, Block 18; no ⋯ for a holder of `passwords` or `integrations` alone),
  opens the card and the form for one, the focus in its first field;
  its name is checked 2 seconds after the last keystroke and when the field is left:
  the letters a to z, digits and `. _ - @ + '`, starting with a letter or a digit,
  at most 254 characters, capitals taken as lower case, and not a name in use;
  spaces alone are no name.
  What the setting **Login names of new users** asks besides is the server's
  to say, at Create: the refusal goes under the name.
  **Signs in with** (AP Dropdowns v1.4, Block 17, the part `CreatePassword`
  Reset password… shares) offers, signed in with a session, a **One-time code**,
  chosen at first, a **Password** and **Key only** (no password: the user acts
  through API keys only; it removes nothing, so a holder of `guests` has it too,
  D58-A); signed in with a key, the last two;
  with the code or Key only there is no password field, and after **Create** the
  code is shown, once (AP SecondFactor v1.14, Block 20).
  **Create** sends nothing while the name is wrong,
  nor while the rule refuses the password, typed twice with its line under it
  and one eye for both, the focus then in it, nor while the two differ, the
  focus then in the repetition, nor with both empty, said as missing; a user with
  keys only is made by choosing **Key only**;
  Create turns until the browser has registered the password and the server has
  added the user.
  With `settings`, **Accept passwords sent to the server** switches off the
  sign-in that sends a password to the server,
  which the page uses for users whose password the server still hashes;
  the line under it says how many those are,
  and they cannot sign in once it is off until a password is set for them here;
  it says too that off, passwords are checked only in the browser (OPAQUE) and
  never leave it.
  Under it, **Eye button on password fields**, on by default (`auth.password_reveal`,
  AP MobileApp D84-A), offers the eye at the end of every password field,
  on every device; off, no field has one,
  and this page's fields lose theirs at once, the others' at their next look
  at the server.
  Under it, **API keys end unused after** so many days (`auth.key_idle_days`,
  AP KeyLife, Block 3), 0 for never, the default (D2-A),
  saved as the field is left, the users' line saying so;
  emptied, it goes back to the value stored,
  and a value that is no whole number of 0 to 3650 is refused in the field,
  its limit saying so, and not sent.
  Its line says that a key unused for longer ends at once, its session with it,
  that a key kept while unused and the settings file's key never end so,
  and an integration's key always does.
  On a server without users (FirstOwner D14),
  an integration's beside it or not (AP LooseEnds, D42;
  its list taken back by AP LooseEnds, D46),
  the head says **No owner yet** in place of the count (AP AccessEnds,
  D8) and the section says so instead,
  once its users are read or their read failed, with **Create the owner…**,
  which opens the sign-in card with its form, and no password sign-in,
  no panels and no Add a user; an integration's users are listed there,
  each a row with the name it is shown by and its badges,
  nothing to open or press,
  since anyone on the local network may change them (D7);
  the line above them says that they act through their integration alone,
  and **Open Integrations** under them shows the card that manages them (D9);
  while the server is kept open (Keep it open… of the sign-in card),
  **Keep this server open without an owner** follows, on: turned off,
  it is saved at once and stays in sight, off, for that showing,
  with the line that the page asks for the owner again at its next load;
  who is in is read again then, by the one read that asks for nobody,
  so nothing more happens at once (FirstOwner D31, D44).
  It is shown only while the server is kept open:
  keeping it open is the card's confirmation alone (FirstOwner D32).
- **Sign-in providers** (with `auth`, the owner's alone by default),
  explained by the ⓘ in its head: the redirect URI to register at a provider,
  the page's address and `api/v1/login/oidc/callback`, with its copy icon;
  every OpenID Connect provider in a panel, its name and key,
  **disabled** and **creates users** as badges, with its name on the button,
  issuer, client ID, client secret (written only:
  the line under it says whether one is set, or that it no longer opens,
  `identity.key` lost, and is to be entered again), scopes,
  **Allowed groups** (comma-separated,
  any where empty) and the **Groups claim** they are read from (`groups` where empty),
  **Enabled**, **Its confirmed e-mail address counts as the user's**
  (`email_counts`, on for a new provider; AP Mail v1.0, Block 6),
  and **Create users who sign in** with their role,
  which holds no administrative capability, and their e-mail domains; **Save**,
  which for an enabled provider first reads its discovery document and says what
  is wrong where the issuer is not reached or named otherwise, **Reset**,
  and, in the menu **⋯** at the top right of its head (AP Dropdowns v1.3,
  Block 10), **Remove**, which asks first, under ⋯, and opens a closed panel to do so;
  where the provider confirmed e-mail addresses of users (AP Mail v1.0, Block 6),
  the question holds a switch, **Also remove the … addresses this provider confirmed**,
  off as it opens,
  with the same line about a kept address under it,
  and **Save** of a change after which the provider vouches for them no more
  (its e-mail no longer counting, another issuer or client id)
  asks first, under the button, with the same switch;
  a client secret typed stays in its field alone, in no draft;
  **Add a provider…**, an item of the menu **⋯** in the card's head
  (AP Dropdowns v1.4, Block 18),
  opens the card and the form for one, with its key.
- **Integrations** (with `integrations`,
  the owner's and the manager's by default; docs/api-v1.md, "Integrations"),
  explained by the ⓘ in its head: with `settings`,
  **Integrations may ask to be registered**;
  each request waiting in a panel whose head shows its code,
  to compare with the one the integration shows,
  and **seen on the LAN** or **not seen on the LAN**; in it where it came from,
  its installation id, address, version and until when it waits,
  a switch per capability of the role `integration`, all on, for its maximum,
  `restart` on and off with why where `update` or `reboot` is on,
  as in a role's set, **Registered before as**,
  where an integration of its kind is registered, the same installation chosen,
  the switches then showing the maximum of the integration chosen,
  and all on again for a new integration;
  switches left as they are follow that integration's maximum and are not sent,
  so that the attach keeps it as stored; where the request's address is known,
  the switch **Take its key only from …**, naming it, off by default,
  which holds the key Home Assistant collects to that address (AP KeyLife v1.3,
  Block 11, D44-A), its line saying that the key is refused from any other;
  **Refuse**, which asks first, and **Approve**.
  Approved, the integration's panel says until when Home Assistant may collect its key,
  and the page reads that integration again, every 3 s in the first minute,
  then every 15 s, until it has: then it says so; once that time has passed,
  **approval expired** as a badge, why, and **Register**.
  After every change here Users is read again where it may be managed,
  so that it lists an integration's users as approved, named and linked,
  with the roles its maximum leaves them, without System settings shown again
  (AP AccessEnds, D10);
  the change's outcome does not wait for that read,
  a sign-out before it starts leaves it unsent,
  and of reads that overlap, the newest asked for is the one shown.
  Every integration in a panel, its name, **disabled**,
  **new installation** and **approval expired** as badges:
  its **Name** with **Save the name**, off while the name is as stored,
  and **Reset**,
  the name its users are shown under (the integration's own user's display name);
  its **Name in Home Assistant** where Home Assistant reports another, its id,
  installation id, address, version,
  when its key was issued and whether the LAN saw it,
  and **Key only from** with the addresses its key is held to, where it is;
  for a call from another installation, **Accept the new installation**;
  **Enabled**, saved at once,
  **Heating units visible to other integrations**, saved at once, off at first
  (`units_to_integrations`; its line says that the integration itself
  never gets its units back;
  switching it on asks for the password),
  its maximum, `restart` held as in a request's,
  with **Save the maximum** and **Reset**,
  its users (read when the panel opens), the system user first,
  each with its id's first eight characters, its level and when it acted last,
  and **Acts as**: its own user or a Massimo user,
  the one of the same name proposed, with **Link**,
  the choice following what is stored until it is changed,
  without the marks of a settings form (UnsavedMarks D25):
  Link also takes a proposal the select already shows,
  so it cannot be off while nothing is changed, and it is a command;
  for a holder of `users`, `guests` or `passwords`,
  which reads the users to link to:
  a holder of `integrations` alone sees who each acts as,
  without Link (AP AccessEnds, D46-A, Users alone); and **Revoke**,
  in the menu **⋯** at the top right of its head (AP Dropdowns v1.3, Block 10),
  which asks first, under ⋯, and opens a closed panel, reading its users,
  to do so; a request has no ⋯, its **Refuse** stays beside **Approve**.
  A request's maximum, once changed, and what it was registered as before
  stay as chosen while the integrations are read again,
  until it is approved or refused.
  Under them the Home Assistant installations the server saw on the LAN,
  each with its address as a link, or as text where it announced none,
  either with a copy icon, and **registered** or **not registered**;
  one not registered has **Register**,
  which opens Home Assistant's page that adds the Massimo integration
  (`<address>/_my_redirect/config_flow_start?domain=massimo`),
  and where Home Assistant announced no address first asks for it,
  filled in with `http://<its IP address>:8123`; with **Look again**,
  an item of the menu **⋯** in the card's head where the server looks
  (AP Dropdowns v1.4, Block 18),
  which turns ⋯ while it asks the LAN again, its line staying here;
  where the server does not look, why,
  naming Announce on the LAN and what to change: Off, Automatic on the loopback,
  a change waiting for the restart, or `-announce` or `MASSIMO_ANNOUNCE`,
  which decides,
  or, on a server an app carries, that **Other devices may connect** is off
  in that app, in words of the page's language (`shared/fixedby.ts`);
  with `settings`, **Open Maintenance**,
  but where the flag, the variable or the app decides;
  nothing of the LAN until the server's answer of what it saw has come.
  Where System settings is shown again before its reads have answered,
  or a panel's integration is read again,
  the integrations, the users to act as, the LAN and the open panels
  show the answers of the newest reads asked for, in whatever order they come;
  a newer read that fails leaves them as they were until the next.
  In **Users**, an integration's user is shown by its chain,
  "<the integration's name> › <its display name>", with ",
  as <login name>" where it is linked (AP StoreRaise v1.2),
  without its login name,
  and carries **integration user** (the integration's own,
  shown by the integration's name, **integration**);
  a linked one **acts as** the user;
  a user that integration users act as counts them as a badge and names them,
  by their chains, at the top of its panel.
  An integration's user acts through its integration alone (AP LooseEnds, D1):
  its panel has no password field,
  no new key and no identity to assign or change,
  a line saying it has no sign-in of its own in their place,
  and **Remove the password**, in the head's ⋯, which asks first,
  where it holds one from before; its role,
  disabled, its display name and Remove stay,
  and a key it holds from before is listed with Revoke;
  the integration's own user and its system user offer no Remove:
  removing the integration in Integrations keeps them.
  Its role choice offers, of the roles the caller outranks,
  those within its integration's maximum, and **integration**,
  which it is given back by a caller that outranks it (AP AccessEnds, D3, D5,
  D47-A); a role stored beyond the maximum stays chosen and offered,
  with the line under it that the user acts within that maximum all the same,
  as the server says (`may.beyond`),
  never under a role within it the caller does not outrank,
  until another is saved,
  and so does a role chosen and not yet saved where the list read again no
  longer offers it (D4).
  A holder of `integrations` without `users` or `passwords`
  sees Users with every integration's user but one stored as owner, and itself,
  each in its panel as above, its controls as the server says (`may`):
  the display name, the roles it outranks within the maximum, disabled,
  the end, Remove, and Revoke and Remove of what it holds from before;
  not Remove the password, which needs `users` or `passwords`,
  and no Add a user (AP AccessEnds, D46-A, D47-A).
  My profile of one, in with such a key,
  says the same line in place of the password,
  and offers no new key and no Link.
  The log's lines, a command's detail and its audit row name who
  started them the same way ("…, by Home › Anna, as anna"), and the
  log's user filter lists the users so.
- **Apartments** (with `apartments`, which the owner holds by default and any role
  given it does, no role seeded with it, and no integration;
  docs/api-v1.md, "Apartments"; AP Apartments v1.4, Block 4),
  between Integrations and Roles, the capability's alone: its card is hidden
  from anyone without it, and nothing is read for them.
  The card's head counts the apartments, and its menu **⋯** holds **Add an apartment…**,
  which opens the card and a form with the focus in its **Key** (1 to 32 lower-case
  letters, digits, `_` and `-`, starting with a letter, sent in lower case)
  and **Name**, **Create** and **Cancel**; a key taken is said in the page's language.
  Each apartment is a panel: its head shows its name, its key and badges for
  its rooms, for lost rooms (a warning), and for the stays now and coming, and a
  menu **⋯** at its right end holding **Remove**, which asks first,
  a warning under ⋯ that names what goes (the rooms leave it, its users' stays keep
  their dates and are listed as "removed apartment"), and opens a closed panel to do so.
  In the body, read top down:
  a notice where a room is lost (its room or its Cube was removed, or a restore left
  it out), which stays until **Take out** has removed the lost room;
  the settings form, **Key**, **Name** and **Time zone**
  (optional: empty takes the server's zone,
  whose name shows as the field's placeholder and in its hint;
  a text field with the zone names the browser knows as its list,
  `Intl.supportedValuesOf`, and any text accepted,
  a name such as `Europe/Zurich` or an offset such as `+01:00`;
  the server says whether it loads, `apartment_zone_bad`;
  the form that adds an apartment has it too)
  with **Reset** and **Save**,
  kept by the apartment's uid like any settings form, so that the unsaved dialog lists it;
  under it a **warning** (a notice) where the apartment's answer carries
  `time_zone_mismatch`: the zone in use does not match the rules of the Cube
  (its name where the Cubes are read, else its serial) and its rule names,
  such as CET/CEST;
  **Rooms**, a row each (its name and, for a lost room, a **lost** badge, with ⋯
  at the end of that line, then its Cube, or for a lost room what is left to do;
  ⋯ holds **Take out**), and **Add a room…**, a picker over the rooms of every
  Cube the server reads now, each Cube a group under its name, the rooms
  the apartment holds left out, a room chosen put in at once;
  and **Stays**, each user's, a row each (the user, the state **now**, **coming** or
  **over**, ⋯ at the end of the line, then its local dates as the server keeps them,
  `2026-12-24 15:00`, no zone arithmetic in the page),
  and the form that adds one: **User** (the login name), **Arrives** and **Leaves**,
  each a date and a time, the times starting at 15:00 and 11:00 so that a changeover
  day has two guests, a date left empty meaning none, and the apartment's zone under them
  (`time_zone` of its answer; the date and the time typed are sent as one local text,
  `starts_local` and `ends_local`, `2026-12-24T15:00`,
  which the server reads in that zone;
  AP Apartments v1.4, Block 4, D51-E).
  A stay's ⋯ holds, top down, **Change dates…** (which fills the form) and
  **End now** for a current one, **Change dates…** and **Remove** for a coming one,
  **Remove from the list** (a purge) for one that is over; each asks first
  but **Change dates…**, a warning under ⋯.
  The stays work (AP Apartments v1.5, Block 12 lifted the guard of Block 4,
  which greyed every stay part): the form's fields, **Add stay** and each ⋯
  item are live, and a stay written ends the guest's open stream at once.
  Everything else works against the server's real routes.
- **Roles** (with `roles`):
  every role in a panel with its display name and its **Capabilities**,
  a fold (a `Foldable`, AP Dropdowns v1.3, Block 9) closed at first,
  its summary saying how many switches show on,
  the capabilities the role holds and those it holds through another
  (restart with update or reboot), following the draft,
  with a switch per capability inside it, the owner's all on and off
  and its fold closed as the others';
  the fold opens by itself where the role's set holds an unsaved change or
  differs from what the server stores meanwhile (its notice **changed
  meanwhile** is inside it), and where the unsaved dialog or a section's pill
  opens the role; **Reset** does not close it; its state is kept for each role,
  through a redraw, and goes at a sign-out;
  a new role's form keeps its grid unfolded,
  `restart` on and off with why where `update` or `reboot` is on,
  since each includes it (docs/api-v1.md, "Authentication"),
  in a new role's form too; what is held alone is not saved,
  `mail`, the owner's alone, has a switch in the owner's fold only,
  and beside the switches the switch **Guest role** (AP Apartments v1.6,
  Block 13), in the new role's form too, with a note that a guest role is
  always limited to its apartments, sees nothing until it is in one and holds
  only the guest capabilities (those outside them show off and cannot be
  changed, and saving takes them out of the set);
  turning it on for a role with users asks first from **Save**, naming how
  many then see only their own apartments, and turning it off asks for the
  password
  (the server's ask),
  **Save**, off while nothing differs from the role, **Reset**,
  and **Add a role…**, an item of the menu **⋯** in the card's head
  (AP Dropdowns v1.4, Block 18); the owner cannot be changed.
  The menu **⋯** at the top right of the role's head
  (AP Dropdowns v1.3, Block 10) holds, in this order,
  **Disable** or **Enable** (with `roles.disable`),
  and **Remove**, which asks first, for a created role nobody has.
  **Disable** asks first, as a warning, where the role has users,
  **Enable** never;
  where the change would make users need a second factor,
  the question of who they are floats from ⋯.
  The owner role has no ⋯, and a role that offers nothing has none;
  a built-in role has none for a holder of `roles` without `roles.disable`;
  an item opens a closed panel to ask in it.
  A role that holds a capability that needs a second factor has the factor's
  icon as a badge in its head, and every such capability has it after its
  label, in a new role's form too (AP SecondFactor v1.14, Block 19);
  the icon is the one chosen under Appearance,
  its tooltip "Needs a second factor".
- **Capabilities for every role** (with `capabilities`):
  a capability a row (none for `mail`, the owner's alone),
  with a switch that switches it off for every role but the
  owner, the second factor's icon after the label of one that needs it,
  and in a column headed **needs 2FA** a switch that says so
  (AP SecondFactor v1.14, Block 20): such a capability is off for a session
  until it has given a second factor, and such a session changes no switch of
  the column.
  Each is saved at once, and off while its request runs;
  refused, it shows the capability as stored again and the roles' line says why.

### A change that makes users need a second factor

Marking a capability, a role's **Save** or **Enable**, enabling a capability
and a user's **Save** can make users need a second factor who have none
(AP SecondFactor v1.14, Block 20).
Where that is you too, a dialog first asks how:
**Set up now**, which sets your factor up there,
or **Later, with a code**, after which the code is shown once and your
sessions have what needs the factor off until you give it;
**Cancel** changes nothing.
Then, where it is others, a question floats from the control that asked,
naming them, with "has a code" or "sets it up at the first sign-in" where that
holds, and how many more you may not see;
**Require it** makes the change, **Cancel** leaves everything as it was.

The card **E-mail** (`#sys-mail`, a part, `ui/src/mail/`; AP Mail),
after Sign-in providers, shows to the owner alone,
and not on a server without users.
Its form has the switches **Send mail** and **Security notices** first
(under the second, while off, a standing line that nobody is told of changes),
then the smarthost, port,
connection, user name, password, CA certificate (PEM text),
sender name and address, reply-to address and the two limits, and **Save**,
which sends the changed fields and, as every change that gives access,
may ask for the password.
A change of where mail goes or in whose name, a password typed,
a limit per hour or day lowered, and switching **Send mail**
or **Security notices** off, ask for it every time,
and a user without a password is told to set one first
(`mail_needs_password`).
The switch **Password reset by mail** shows, while on, its warning
and the roles left out of it; turning it on, or taking a role back in,
by a user without a password is refused,
and the form's line says to set one first (`mail_needs_password`).
A password that is new, or an account newly an owner,
counts for all of these only 24 hours later
(docs/api-v1.md, "Mail", "The wait"):
until then the form's line says from when it does, as a date and time
(`mail_password_too_new`).
Once the server has had a way in, it is said beforehand:
to an owner without a password in **Set a password**,
and in another owner's **Reset password…**,
in **Add a user** with the role owner, other than Key only,
and in a user's form where the role is raised to owner.
The password's field is always empty: the line under it says none is stored,
one is set, or the stored one can no longer be read,
and, while the server's fields differ, that saving forgets it.
Below, **Send a test mail to** takes an address and says
whether the smarthost took the mail or at which step it stopped,
with its reply where it gave one,
or why the server sends none now
(five in ten minutes, twenty a day, or the server's limit used up);
it goes by the saved settings, and says so while the form has changes.
While the server has no `https` public address, a line above the form says
that no mail with a link is sent and names `MASSIMO_PUBLIC_URL`.
After a restore of the users, or of another mail server,
a block above the form says that mail is off
for that reason and how many mails wait, with **Dismiss**
(mail stays off; it asks for the password);
the switch **Send mail** reads off, and switching it on
and saving sends what waited.
The block says that after a restore through a server already in use
an owner whose password or role it changed does either only 24 hours later,
that a restore on the box with the server stopped starts no wait
(docs/api-v1.md, "Mail", "The wait"),
and that `massimo mail off` on the box keeps mail off at once.

The **security notices** (AP Mail v1.0, Block 7; `internal/server/mail_notices.go`)
have no part in the page but the owner's switch above: a user cannot turn them off.
The server mails one to a user's confirmed address,
and for seven days after a change or removal to the old one too,
when the password is set, changed or removed, a one-time code is given,
the second factor is turned on or off, reset, its recovery codes renewed,
one of them used, the code entry closed or a session unlocked by a one-time code,
an API key is made or given a new secret,
a provider's account linked or removed (by removing the provider too),
the address changed or removed,
a provider's account no longer vouching for an address (kept or removed),
the user disabled or enabled, its end later, a limit of it lifted,
its role or its role's rights changed,
an owner added, or an account made an owner or given a way in,
by somebody else (told the other owners),
the second factor after a provider sign-in switched, a key widened,
a provider's issuer or client changed, sessions ended by another or all by the user,
the users restored from a backup,
or a reset of the second factor asked for at the sign-in (Block 8).
It also mails every enabled user one notice of an invalidation for all,
a command's too (`invalidated`; AP IncidentTools v1.3, Block 8;
docs/server.md, "Invalidating for all"),
which goes with the switch off too,
and names no one who acted and no client's address.
It names the account, the time in the server's zone, the client's address
and who acted (a login name, an API key of one, or a sign-in to the account),
in the recipient's language, and holds no secret, no link
and no text a key's maker chose.
A login name stands in quotation marks, with a space on each side
of each dot and `@`, so that no mail program makes a link of it;
a provider is named by its key.
A password's stored form renewed at a sign-in has a subject and intro of its own.
A disabled user is told too.
One wrong code sends none, and a mail that cannot go changes nothing
of what it reports.

A link from a mail opens the page with `#mail=<token>` (AP Mail, Block 5).
The page takes the token out of the address at once, in `<head>`
(`readMailLink`, `boot.js`), asks the server what the link does,
which consumes nothing, and shows it in a dialog (`signin/MailLink.tsx`)
with one button, which alone does it.
A link that confirms an address asks for the user's own sign-in first,
and the dialog names the address.
A link that drops an old address (Block 6) asks for that sign-in too
and names the old address alone;
there **Cancel** is the default button, beside **Drop the old address**.

## Maintenance

☰ → **Maintenance** keeps the server itself going,
in five cards as wide as the page,
**Software update**, **Maintenance**, **Limits**,
**Server backups** and **Cube backups**, the two backup cards together,
under the page's row with **Sections** at its right end, as System settings has.
It is for every role that has System settings,
Software update being for all of them, and for one with `backup`, `update`,
`restart`, `reboot`, `settings`, `backup.server`, `backup.retry`
or `factory.reset` alone;
a viewer has no such entry in ☰.
The server's sign, when it says an update is out, opens it at Software update.

- **Software update**:
  the running version, the update channel and whether a newer release is out.
  A holder of `settings` chooses the channel there:
  the build's own flavour, or devel, nightly, alpha, beta, rc or stable,
  each taking its own releases and those of every more stable one.
  The choice is the setting `update.channel`, none for the build's flavour
  (`docs/api-v1.md`, "GET and PUT /api/v1/settings"),
  and the release check asks again at once.
  On a box apt updates, the first choice is apt's suite,
  and another channel is the one the next update switches apt's source to:
  the note says so, and nothing is downgraded.
  Where something else decides the channel, it is shown fixed, with the reason:
  brew's formula, which another channel's formula replaces
  (the rolling ones from the tap `metaworx/massimo-rolling`);
  or `MASSIMO_UPDATE_CHANNEL`, until it is removed.
  Under it **Automatic updates**, for a holder of `settings`,
  saved at once as the channel is:
  **Off**, the default, says updates are installed only when someone starts one;
  **At night** names its window and shows it, its start and its end
  as two times on the server's clock, 03:00 to 05:00 unless changed,
  each saved as its field is left changed;
  a window the server refuses, one shorter than 30 minutes,
  goes back, and the note says why.
  Under the window, "Next try: 25.11.2026, 03:00, the server's time",
  where an update is due, on the server's clock whatever this browser's zone;
  while the server's next start refuses the settings file,
  "The next try waits until the settings file is fixed:
  the server's next start refuses it." in its place.
  At night the server installs the update itself inside the window,
  once a night, while no command waits for the radio
  and the next start takes the settings file;
  a file fixed inside the window lets it come that night (`docs/api-v1.md`,
  "GET /api/v1/update?refresh=1").
  Where updates cannot be started from here, the choice is off, with the reason.
  Under the version lines the automatic update's question, as under the header,
  with the same three answers, Install now asking first there too
  while the next start refuses the settings file.
  On a box with the update helper installed (packaging/README.md, "Updating"),
  **Update** (with `update`) asks first, then installs it and restarts the server.
  If the new version does not come up, the old one is put back.
  Before it installs, the server takes a backup of itself, kept 30 days,
  which a line under the version says where an update is out (`docs/store.md`,
  "Before an update");
  without a key for the server's backups,
  the line says that an update goes on without one.
  While the backup runs the line under the notes says
  "Backing up the server before the update to v0.17.0 …",
  and both buttons are off, as while the helper works;
  a start that failed after it, at the helper, says why there.
  Where the backup failed, the update does not start:
  the line says why,
  and **Update without a backup** (with `update`) asks as Update does,
  its question saying that no backup is taken first;
  Update tries the backup again.
  While the server's next start refuses the settings file,
  Update's question ends with the sentence that the server stays down
  until the file is fixed, as the restart's and the reboot's do:
  the old version would not start either.
  Update reads that at the press, turning meanwhile,
  and asks once the answer is in (`GET /api/v1/restart`,
  which a holder of `update` reads without `restart`);
  a failed read asks as before.
  On a box the Debian package installed it says "Installed by apt",
  the channel is the suite of the apt source,
  and **Update** has the package's helper run apt; nothing is put back there,
  and the last update says how to go back (packaging/README.md,
  "Debian package").
  Under Homebrew's service it says "Installed by brew",
  and **Update** runs `brew upgrade` as the service's user (packaging/README.md,
  "Homebrew").
  There a release is offered once apt's index or brew's tap has it:
  one out on GitHub that the source has not yet, without **Update**,
  reads "v0.16.0-alpha.2 is out; apt has it not yet",
  and a source that cannot be read says why.
  Every error the section shows,
  why the release check or the package source failed,
  why updates cannot be started from here,
  a package manager's reason among them,
  why a start failed and why its backup did,
  is said in the page's language by its code,
  an error from outside the server by its cause with the English text in brackets,
  and one without a code in the server's words (`docs/api-v1.md`, "Errors").
  A version the helper found nothing to install for,
  "apt has nothing newer yet",
  is held back without **Update** until a check finds it (`docs/api-v1.md`,
  "GET /api/v1/update?refresh=1").
  While the helper works, **Check for updates** and **Update** are greyed out,
  also after a reload of the page, until it reports that it is done.
  **Last updates** lists the last three under the version lines, the date first,
  then the version with its channel in brackets, then who started it,
  "automatically" for one the server started at night,
  or "outside Massimo" with apt or brew where Massimo did not start it,
  then the server's backup it took first, or that it took none: "24.11.2026,
  15:53 · v0.16.0-alpha.1 (devel) · by Anna · backup 54277e08f80e first".
  The version is the one reached, the one apt chose where it is another,
  or the one asked for with "under way" while the update runs;
  the channel is the one the update asked for,
  or, from outside, the one the box followed at the start that found it.
  One the helper ended without its version says how it ended,
  "nothing to install" where apt had nothing newer,
  from the page's next reading, not the next start;
  one it rolled back says "failed and rolled back" after the version reached
  (`docs/api-v1.md`, "GET /api/v1/update?refresh=1").
  The section is drawn in place as a check comes in,
  the header's every half hour, Check for updates,
  the reading while the helper works and Maintenance shown again:
  a line selected stays selected,
  the channel's choice and Update's question stay;
  the question goes where a check finds another release than the one it named,
  the focus back on Update,
  so that it never names a release the page knows to be gone,
  and Update then names the newer one.
  Yes asks the server to install its newest, which it checks again,
  and the line under the versions names the release the server says it asked for.
  The channel is saved as it is chosen and stays on while its request runs,
  so that the focus stays on it and another choice goes out at once;
  the release check on the channel follows outside it,
  and a later choice's check supersedes an earlier one's.
  A sign-out ends the reading while the helper works and takes the question back;
  the next user who opens Maintenance reads it again.
  While Maintenance is shown,
  the section follows the server's events (`docs/api-v1.md`, "GET /api/v1/events"),
  each read drawn in place:

  | Event | When the server sends it | What Software update reads |
  |---|---|---|
  | `resync` | the stream opened again with no replay: after the server's restart, an update's among them | the versions, the helper's state and the last updates (`GET /api/v1/update`), and the setting |
  | `change` of `update.channel`, `update.auto` or `update.auto_window` | the channel, the automatic update or its window set, from any browser | the same |
  | `update` | an update asked for from another browser | nothing at once: the page takes Update's question back and follows it as its own, the reading every 3 s with its 30 s of grace; an event more than a minute old by the server's clock, replayed after a gap of the stream, reads the versions once |

  The server's start and an update's end are written before any stream opens,
  and a stream opened again gets a `resync` with no replay:
  the page learns of them by the `resync`.
  An update this page follows, from its request on and while it reads every 3 s,
  reads at its own pace: an event then reads the versions not at all.
  An event's read of the channel waits while this page's own change of it is under way
  and is made once when it has ended,
  and its answer shows nothing where a choice was made meanwhile.
  Whoever started an update,
  a read that finds the helper at work greys the buttons out,
  and a refused request of this page leaves them so while the reading goes on.
  One `resync` reads the settings twice,
  once for the channel and once for Maintenance's card,
  as showing Maintenance does: two regions do not share their reads.
  A page not shown reads nothing; showing it reads everything, as before.
  Events that come together make one read, and one more after it for those
  that came while it ran.
- **Maintenance** (with `restart`,
  which `update` and `reboot` include (docs/api-v1.md, "Authentication"),
  `reboot` for its reboot, or `settings` for its announcement,
  its time zone, its Cube intervals and its last two parts), in this order:
  **Announce on the LAN**,
  **Time zone** (with `settings`; AP Apartments v1.4, Block 4, D51-E): a text field
  (`#server-zone`) with the zone names the browser knows as its list,
  saved when the field is left or Enter is pressed, its line saying "Saved: {zone}."
  (emptied, it is sent as null and the server writes the system's own zone,
  which the line names),
  disabled until the setting is read; the line under it says what the zone is for,
  and, where the zone names no place (UTC, an offset, GMT, `Etc/…`, CET),
  a **warning** notice that the zone then names no place, so the server cannot know
  the place's rules, summer time among them,
  as the log's alert `time_zone` says (`docs/api-v1.md`, "GET and PUT /api/v1/settings");
  a name Go does not load is refused in the page's language (`setting_zone_bad`);
  **Languages for names** (with `settings`; AP Apartments v1.4, Block 6, D20-A):
  a checkbox for each of the six languages (`#label-languages`), none chosen by default,
  saved at once at each change,
  its line saying "Saved: {languages}."
  (the languages' own names, "none" for an empty list),
  disabled until the setting is read;
  the list is kept in the fixed order whichever box was chosen first,
  and given to the page (`me.label_languages`) as it is saved,
  so that the name fields show their translations at once;
  taking a language off deletes no label (`labels.languages`, `docs/api-v1.md`);
  the Cube intervals with **Refresh the Cubes** after the refresh's,
  **Settings file**, **Restart** and **Reboot the computer**,
  each under a bold title:
  **Restart the server** asks first and restarts the server through its
  service manager (`docs/api-v1.md`, "POST /api/v1/restart");
  the page then asks `/healthz` every two seconds until the server reports a new start,
  reads the data again and says when it started,
  or says after two minutes that it has not come back.
  Where the server cannot be restarted from this page the button is missing
  and the server's reason is shown,
  such as a server in a terminal or an open server asked from elsewhere than the box.
  The settings of the settings file that changed since the start and apply only
  at the next one are listed under it, by name, and counted in the card's head,
  with the card's own settings that wait for it.
  Under them, where the server's last read of the settings file found
  that the next start refuses something, the card says so,
  edged in the warning's colour, with a line each:
  the settings that changed, by name,
  and the refusal's text in the page's language by its code (`refusalText`;
  AP ErrorCauses, D2-A),
  the start's own English text where it has none;
  either may quote a value, a secret's named by its variable.
  The file's refusal stands alone, without a setting,
  where it does not parse or cannot be read (`docs/api-v1.md`,
  "GET /api/v1/restart, POST /api/v1/restart"):
  a line that is not `KEY=VALUE`, UTF-16 text and a line too long to read
  are said with the file and the line's number,
  and a certificate and a key that do not load by their settings,
  the check's English text in brackets (AP ErrorCauses, D6-A).
  It stands there, beside what waits for the next start and above the reboot,
  because a restart, an update or a reboot then leaves the server down
  until the file is fixed:
  the owner reads it where the restart is asked for.
  Meanwhile the card's head says so in a badge of its own, amber,
  **next start fails**, beside the count of what waits, where something does,
  also while the card is folded;
  and the restart's question and the reboot's,
  which otherwise promise a server back,
  end with a sentence of their own:
  the server's next start refuses the settings file as it is,
  and the server does not come back until the file is fixed.
  The card reads what the next start refuses only with `restart`,
  which `reboot` includes,
  so the reboot's question says it to every holder of `reboot`
  but where `restart` is disabled for every role.
  The notice blocks nothing, and the restart is offered all the same;
  a read that finds nothing refused, Reload now's among them,
  takes it away, with the badge and the sentence.
  **Announce on the LAN** (with `settings`) chooses **Automatic**,
  **On** or **Off** for the setting `announce`:
  the announcement by mDNS for `massimo discover`, the apps and Home Assistant,
  Automatic on unless the server listens on the loopback,
  as behind a reverse proxy.
  The line under it, which the list names as its description,
  says whether the server announces itself now,
  or that a change waits for the next restart;
  where `-announce`, `MASSIMO_ANNOUNCE` or the app that carries the server
  decides, the choice is read-only and names it, the app in words of the
  page's language (`docs/api-v1.md`,
  "GET and PUT /api/v1/settings").
  **Poll the Cubes every**,
  **Refresh the Cubes every** and **Look for Cubes every** (with `settings`)
  choose the intervals `poll_interval` (10 s to 1 h, 10 s by default),
  `refresh_interval` (Off, 30 min to 7 days,
  6 h by default) and `discover_interval` (Off, 1 min to 1 day,
  30 min by default) from a list of steps,
  and **Re-read the radio budget after a hold every** the duty cycle's hold
  `duty_wait` (1 min to 1 h, 10 min by default).
  Each is the list of steps the Limits card's rows are (below):
  first **Default** with the server's value, "Default (6 hr)",
  which is sent as none, so that the store keeps no copy of it,
  then the steps, the default's own among them, which the store then holds;
  a value set through the API that is none of them is listed as well.
  The line under each, which the list names as its description,
  says what it does: the device list asked for,
  which costs the Cube no radio time;
  a new connection that reads everything the Cube holds;
  the search for Cubes on the LAN;
  how long radio commands wait at a used-up duty cycle before the Cube's budget
  is read again.
  It then gives this run's value,
  or says that a change waits for the next restart; where `-poll`,
  `-refresh` or `-discover-interval` decides,
  the choice is read-only and names the flag.
  **Refresh the Cubes** (with `restart`,
  so that a manager has it without the intervals)
  reads every Cube the server serves again at once, one after the other,
  with **Refresh now** (`POST /api/v1/cubes/{sn}/refresh` for each):
  a new connection that reads everything the Cube holds,
  what its devices and their batteries last reported among it,
  and nothing goes by radio.
  The button turns until the last Cube has answered,
  and under the row each Cube's line says, as its answer comes,
  that it was read again and when, or the error;
  then the page reads its data again.
  Showing Maintenance again takes the lines back, but not while a run goes on,
  and a sign-out ends the run with nothing shown.
  **Settings file** names the file and when the server last read it;
  **Reload now** reads it again at once, as SIGHUP does (`docs/api-v1.md`,
  "POST /api/v1/reload"), and says what changed,
  or why the file was not read, in the page's language where the server knows
  the kind of the error (AP ErrorCauses, D6-A).
  **Reboot the computer** (with `reboot`, the owner's) has a delay in seconds,
  60 to begin with, 0 to 3600, and asks first,
  naming the delay, before it asks the server (`docs/api-v1.md`,
  "GET /api/v1/reboot, …");
  while the reboot waits the row says when it comes,
  and **Take the reboot back** takes it back;
  from its time the page follows `/healthz` as for the restart,
  for up to five minutes,
  and says when the computer is back, that it has not come back,
  or why the reboot failed while the old server still answers.
  Where the computer cannot be rebooted from here
  the delay and the button are missing and the server's reason is shown:
  the switch is off, the helper is not installed, a server in a terminal
  (`packaging/README.md`, "Rebooting from the web UI").
  **Factory reset of a Cube** (with `factory.reset`, the owner's)
  has the Cube to choose and **Factory reset …**,
  off for a Cube the server is not connected to.
  It asks under the row, naming the Cube:
  its rooms, devices and programmes are lost, make a backup first,
  and type the Cube's serial, the button off until it is typed;
  **Cancel** takes the question back.
  The row says that the Cube answered that it accepts the reset,
  which it says only where the Cube answered `A:`,
  or why not (`docs/api-v1.md`, "Factory reset").
  A user limited to apartments has no such row, and with an apartment
  chosen neither is it drawn.
  The card is drawn in place each time Maintenance is shown and after each of its changes:
  the delay typed, a question and the focus stay.
  The announcement and the intervals are saved as they are chosen,
  each staying on with the choice in it while its request, the PUT alone, runs,
  so that the focus stays on it,
  and showing what is stored once it has answered.
  The line under each then says "Saved:" with the choice as its list names it,
  "Saved: 1 hr.", "Saved: On.", in green, and goes by itself once read ("Toasts");
  a change that failed says why, in red, and stays until the next choice,
  which starts with the line empty, so that a screen reader is told of each.
  The line keeps its place while it is empty,
  so that no row below it moves at a save, while it runs, or at its fade,
  and stands a little below the line that says what the row does,
  apart from it, not only by its colour.
  A read of the settings that fails says so on each of these rows,
  but on one whose line says already that its own change failed;
  the next read that succeeds takes that back.
  The restart's question goes where the restart is no longer offered,
  the reboot's where the reboot is not, or a reboot waits, asked for elsewhere.
  A sign-out ends the following of a restart or a reboot,
  takes the questions back and forgets the delay typed.
  While Maintenance is shown, the card follows the server's events too:

  | Event | When the server sends it | What Maintenance reads |
  |---|---|---|
  | `change` of `announce`, an interval or a limit | the setting set, from any browser | the settings (`GET /api/v1/settings`), Limits' with them; for a window limit or a stale threshold the rooms too, whatever page is shown |
  | `settings_read` | the settings file read again: changed on disk, SIGHUP, Reload now; and at the start, after `server_started`, where the start found notes on the file | at `info` nothing: the event names what waits for the next start, its time is when the file was read, and the next start refuses nothing, so the card takes a refusal away; at `warn` the restart's row (`GET /api/v1/restart`): the read found the next start refuses something, or a note on the file, and the row names what the next start refuses, never a note |
  | `reboot` | a reboot asked for, begun or failed | the reboot's state (`GET /api/v1/reboot`) |
  | `reboot_cancelled` | a reboot taken back, or the owner's switch turned off | the same |
  | `resync` | the stream opened again with no replay: after the server's restart | the settings, the restart's row and the reboot's |

  A `change` of a window limit or a stale threshold reads the rooms on every page,
  not only here:
  the server sends a `change` to every stream, which needs `read` alone,
  so the rooms are read again for every role, `settings` held or not.
  `restart` reads nothing: the server is going away,
  and its start says what it is like when it is back.
  A restart or a reboot this page follows reads at its own pace,
  `/healthz` every 2 s, and an event reads its row not at all meanwhile;
  a reboot that waits keeps its timer through a read that finds the same reboot,
  and ends it where the read finds it taken back.
  An event's read of the settings or of the reboot waits
  while this page's own request of them is under way and is made once when it has ended,
  and its answer shows nothing where one was made meanwhile.
  After **Reboot the computer** and before **Factory reset of a Cube**,
  for an owner, **Maintenance mode** with its **Switch on**
  ("Maintenance mode").
- **Limits** (with `settings`, AP ServerLimits), after Maintenance:
  how long a thing may last before the page warns of it,
  and how long the log, the audit and the finished commands are kept,
  with its help in the card's head.
  **Window open: warning after** and **Window open: alert after**
  choose the settings `window_warn_after` and `window_alert_after` (`docs/api-v1.md`,
  "GET and PUT /api/v1/settings"):
  how long a window may stay open before its sign on its room's tile,
  in the room's list and in the Cube's problems turns amber with a triangle,
  and then red with a cross.
  Each is a list saved as it is chosen, as the Cube intervals are,
  staying on with the choice in it while its request runs:
  first **Default** with the server's value,
  "Default (5 min)" and "Default (10 min)",
  which is sent as none, so that the store keeps no copy of it;
  then the steps 1, 2, 3, 5, 10, 15, 20, 30 and 45 minutes,
  1, 2, 4, 8, 12 and 24 hours,
  and a value set through the API that is none of them, listed as itself.
  The line under each says what it does, and names the steps it cannot take.
  The server refuses an alert under the warning, equal allowed,
  and the steps it would refuse are listed but off,
  by the other's value in effect as the page last read it:
  in the warning's list each step above the alert in effect,
  in the alert's each step under the warning in effect,
  Default too where its value would be refused.
  The line under the row says "Saved:" with the value as its list names it,
  "Saved: 3 min.", "Saved: Default (5 min).", and goes by itself,
  or why it was not, the server's refusal in the page's language
  (`setting_alert_under_warning`, `docs/api-v1.md`, "Error codes"),
  its two times named as the lists name them, "15 min", not "15m",
  which stays until the next choice;
  a change that failed reads the settings again,
  so that the steps that are off follow what the server holds.
  A read that fails says so on each row,
  but on one whose line says already that its own change failed,
  as it does under **Announce on the LAN** and the Cube intervals;
  the next read that succeeds takes that back from every row it was said on,
  theirs too, and leaves a change's own line.
  **Radiator thermostat unreachable after** and **Wall thermostat unreachable after**
  choose `stale_after` and `stale_after_wall`:
  how long a thermostat may report nothing new before its values count as out of date,
  its room's tile shows the clock and its entry says how long:
  Rooms, "Values may be old".
  A radiator thermostat's steps are 12, 24, 36 and 50 hours,
  3, 4, 5, 7, 14 and 30 days, 50 hours by default;
  a wall thermostat's 6, 12, 24, 36 and 48 hours, 3 and 7 days,
  24 hours by default.
  Where `-stale-after` fixes them for the run (`fixed_by`), both are read-only,
  and their lines name the flag and its value;
  a value set through the API meanwhile is the one a start without the flag takes.
  **Keep the log** chooses `log.keep_days`:
  14, 30, 60, 90, 180 and 365 days, 2, 5 and 10 years, and **Forever**,
  30 days by default.
  A time shorter than the one in effect removes the older entries at once,
  so it asks first, under the list, naming the time, the choice shown meanwhile,
  and the focus stays on the list:
  the arrow keys, which a closed list takes at once in Chromium off the Mac,
  move on through the times, the question following the choice,
  and one that shortens nothing takes it back.
  Tab reaches **Cancel** and **Shorten**;
  **Shorten** saves the time,
  off while the row's save of an earlier choice runs,
  and **Cancel** or Escape leaves the value as it was, the focus on the list,
  as a click outside does, the focus going where the click went.
  A read or a save after which the choice shortens nothing takes the question back,
  another browser's shorter time among them.
  Forever and a longer time are saved at once.
  **Keep the audit** chooses `audit.keep_days`:
  30, 60, 90, 180 and 365 days, 2, 5 and 10 years, and **Forever**,
  365 days by default;
  the page offers it only to who holds `audit` as well,
  who may read the audit,
  and the server refuses the setting to anyone else (`docs/api-v1.md`,
  `capability_required_to_set`; AP ServerLimits v1.2, Block 7).
  **Keep finished commands** chooses `commands.keep_days`,
  how long a command a line of the log opens is kept with its steps:
  the log's steps, **Forever** by default,
  so that any number of days asks first.
  A shorter time in either asks first as the log's does,
  since the older entries go at once (`docs/api-v1.md`,
  "GET and PUT /api/v1/settings").
  Each row's question is its own (AP ServerLimits v1.1, Block 6),
  and one is open at a time, as every box that floats is:
  a choice in another row that asks closes the first.
  A row the page stops showing, its role having lost `audit`,
  takes its question with it.
  Every list of the card and of the Cube intervals names its times by one rule,
  in the page's short units, as the browser writes them (`shared/duration.ts`):
  seconds under a minute, minutes under an hour,
  hours up to and including 48 hours, days up to 366 days, years beyond,
  "10 sec", "30 min", "24 hr", "48 hr", "3 days";
  a value not whole in its unit, which only the API sets,
  adds the units below it ("1 hr, 30 min", "2 days, 2 hr");
  the log's days read in days up to 366, then in years ("2 yrs"),
  and 0 is the row's own word, Off or Forever.
  A closed list opens at Space in every browser.
  Firefox on Windows closes a list opened by Alt+ArrowDown at once,
  a plain list on another page too, while Chrome keeps it open:
  the browser's own behaviour, which the page does not change
  (the owner's test of 2026-11-29).
  At a change of a window limit or a stale threshold,
  made on this page or another, the page reads its rooms again,
  whatever page is shown:
  the server gives each open window its times and each thermostat its stale flag
  by them (`docs/api-v1.md`, a device's `window`),
  and the tiles' signs follow at once.
  The server sends the `change` to every stream,
  so the rooms are read again for every role, `settings` held or not.
  The card is read with Maintenance's settings, in one read,
  each time Maintenance is shown and at the events that read them (above),
  and is drawn in place, the focus where it was.
- **Server backups** (with `backup.retry`, which `backup.server` includes;
  `docs/api-v1.md`, "Server backups"):
  the server's own store and the files beside it, encrypted for the keys set,
  made each night and copied to the targets.
  At its top, while no key is set,
  a note that server backups are off until one is, the server making none,
  and to the owner that one is added under Keys; once one is,
  when the server backs itself up, at `serverbackup.time` on its own clock.
  After all passwords were removed (docs/server.md, "Invalidating for all"),
  a holder of `audit` sees there a warning:
  all passwords were removed on <day>,
  and a backup made before that restores no password.
  It stands while the log's alert `invalidated`
  of the step `passwords` or `keys` is open
  (`GET /api/v1/log/alerts`, with its lines, which name the step;
  the newest one's day),
  and goes once it is settled under **Log**;
  ending the sessions alone brings none.
  The card reads the alerts each time Maintenance is shown,
  and at a `settled` or `invalidated` event and a `resync`
  while it is shown.
  With `backup.server` beside it **Upload a backup…**, a file made elsewhere,
  taken to the local target and kept until it is deleted,
  and **Back up now**, off while no key is set, which makes one for every target
  that takes it and says when, and on which target a copy failed and why.
  The card's head says **off** while no key is set,
  counts the backups and the failures, a backup or a copy,
  and says **behind** where a target is.
  The errors of a backup, a copy, a job's steps, a target's test and scan,
  and a restore are said in the page's language by their codes (`refusalText`;
  AP ErrorCauses, D3-A), one without a code in the server's words.
  Where the server took an action and the read that follows it fails,
  the action's line says how it went, then why the list cannot be loaded,
  and that once; a target or a key added,
  a target or a key's label saved and a key confirmed stand all the same,
  put into the list as the server answered them,
  so that the next save does not send what was,
  and a key made has its row, where its secret part shows.
  A read that follows no action says why under the targets or the keys,
  the list of backups' at the card's top.
  A read of the targets or of the keys that a newer one,
  or a change's answer, overtook is dropped.
  - **Backups**:
    a fold per backup, newest first, its head when it was made, its size,
    its SHA-256 shortened, which a click copies whole without unfolding,
    why (scheduled, by hand, before an update, before a restore, uploaded),
    and its marks: failed, a copy failed, pinned or pinned until a date,
    made by another box;
    top right its menu **⋯** (AP ServerBackup, D28-A):
    with `backup.server` **Download**,
    **Check all** (each copy read back for its size and hash, without the key),
    **Pin** or **Unpin**,
    for the owner alone **Restore…** and **Check with the key…** (below),
    and with `backup.server` **Delete** where no target holds a copy of it (it failed,
    or its copies are missing), which asks first, under **⋯**,
    and the backup goes from the list, the focus going to the **⋯** of the next backup,
    else of the one before, else to **Back up now**, **Upload a backup…**
    or the card's title.
    A choice of it gives the focus back to **⋯**;
    Check all, Pin and Delete open the fold, whose line says how they went,
    Download only where it failed, and Restore… and Check with the key…,
    whose dialog says it, leave it as it is.
    Inside, who asked, the version that made it, its label,
    a failed one's error and next try,
    and a menu button per target named after it,
    its copy's state in its colour, an icon and a word:
    there (green, ✓), not there (amber, the triangle: it never went there),
    missing or failed (red, the cross), and pulled where it was.
    Its menu shows the copy's file, a local copy's full path on this box,
    and the SHA-256 where it is there, each copiable,
    when it was pushed and last checked,
    and a failed or missing one's error and next try;
    with `backup.server` then **Push** where it is not there,
    **Pull** to this box from another target,
    **Verify**, that copy alone read back as Check all reads each,
    and **Delete**, which asks first, under the copy's menu button,
    saying so where no other copy of the backup is there,
    and the backup goes from the list with its last copy.
    The menus open and close as the page's others do,
    the arrow keys moving between their items,
    and a choice gives the focus back to the menu's button.
    With `backup.retry` **Retry** stands under the copies where something of it failed.
    A holder of `backup.retry` alone sees the backups,
    their copies and the targets' state, each copy's menu without its actions,
    with **Retry**, and nothing more.
    Each action says how it went under its backup.
  - **Restore…** (the owner's; AP ServerBackup, D6-A,
    D7-A) opens a dialog over the page, named by the backup's time.
    First the key, the secret key of one of the keys the backup was made for:
    pasted, or read from its file in the browser (**Read a key file…**,
    its text not shown, **Forget the file**).
    The page holds it while the dialog is open,
    sends it in each request's body and stores it nowhere: closing the dialog,
    another page shown and a sign-out clear it.
    **Open the backup** asks the server's plan of every scope
    (`POST …/server-backups/{id}/restore/plan`); a key that does not open it
    is refused with why.
    Then what the backup holds: when and by which version it was made,
    that another box made it, that its store is brought to this version's;
    a switch per scope, System settings, Users and sign-in and
    Integrations, then a switch per Cube by its name and serial,
    saying whether this server has it, then Apartments and History
    (the server's order, the Cubes between: `RestoreScopes`),
    each scope with its rows from the backup and this server's that go,
    nothing ticked;
    for a backup of another box **Take the backup's identity** with its warning,
    and that the other box still answers on the network;
    **The env file** and **The TLS files**,
    each off with the server's reason where it cannot put them in place (`env_refused`,
    `tls_refused`); where the server cannot restart itself, a note,
    and users and sign-in and the identity off.
    What every scope together would refuse is said, with the rows missing.
    **Restore…** asks the plan of what is ticked,
    the switches and **Back** off meanwhile,
    and stays there with its refusal and the rows missing,
    or goes on to a confirmation that names what it replaces,
    that a backup is taken first and kept pinned for 30 days,
    and whether the server then restarts; **Back** returns to the choice.
    For a backup from before this server's key (docs/store.md,
    "A backup from before the box's key") a note says that nothing in it
    that lets someone in comes back, and the identity is off with the reason.
    With users and sign-in or integrations ticked,
    **Restore…** then shows **What is added**:
    every account with the role it gets here
    (one that comes with it marked as new and without any right),
    every sign-in provider with its issuer, client id and restrictions,
    every integration with its address and users, and the roles added;
    **Add these** confirms that list and goes on,
    and a list that changed meanwhile goes back to the choice.
    **Restore** sends it (`POST …/{id}/restore`);
    the dialog stays open meanwhile,
    but for another page shown (the browser's Back),
    which takes it away until Maintenance is shown again.
    A refusal (`409`, rows missing or no owner left) goes back to the choice
    with its list.
    Done, the dialog lists what it restored, an error after the store changed,
    the secrets to enter again,
    and that what the server wrote between the backup taken first and the
    restore is in neither;
    the server's restart is followed as Maintenance's Restart the server is
    (`/healthz` every 2 s), saying when it is back, or why it did not restart;
    then each Cube whose configuration the Cube restore could write is a link to it:
    Cube settings, that Cube chosen, at its Backup and restore.
    The key goes from the page once the restore is done or the check has given
    its verdict.
    A restore that ends while another page is shown closes the dialog,
    and the card's top says how it went at the next showing of Maintenance.
    While the dialog is closed, the card's top says how the restart goes,
    until Maintenance is shown again, or the showing after where it ended
    while another page was shown.
  - **Check with the key…** (the owner's) takes the key as Restore… does,
    then **Check** (`POST …/{id}/check-key`) gives the verdict:
    whether the key opens the backup and its store is whole,
    which box made it, and the files it holds.
  - **Targets**:
    with `backup.server` a panel per target, its name,
    its kind and its marks (**active** where backups are pushed to it by themselves,
    named by the switch's words, else off;
    behind: no copy for two of its periods; its secret lost),
    then what it takes, what it keeps and its last copy;
    its form is drawn from what the server says of the target's kind
    (`GET /api/v1/server-backup-targets/kinds`): a text,
    a path of this box (under the data directory where relative), a number,
    a switch or a choice,
    and a secret as a password field that never shows what is stored,
    saying whether one is kept, written only,
    sent where one is typed and only for a kind that has one,
    another kind chosen forgetting it,
    and required again where one is kept and a change would send it elsewhere
    (AP ServerBackup v1.1, D26-A: a field's `where`,
    a WebDAV URL's or a Nextcloud server's scheme, host or port,
    an SMB host, port or domain, a `user@domain`'s among them),
    with a note under it in place of whether one is kept, amber with its mark,
    naming the fields and saying why:
    the server takes such a change only with it;
    where the server refuses a save for want of it (`backup_target_secret_again`)
    though the page read the place as the same (a host the browser writes otherwise,
    an IDN or `127.1`), the note names the fields of a `where`,
    until a save goes through;
    a new folder, user or schedule asks for nothing;
    a switch and a choice show the field's default where nothing is set;
    a text has its hint `serverbackup.hint.<kind>.<key>` under it,
    where the kind has one (WebDAV's whole folder URL with an example,
    Nextcloud's server, user and folder);
    while a field's value matches the `warn` the server gives it (plain `http:`
    to a WebDAV target),
    its note `serverbackup.warn.<kind>.<key>` stands under it,
    a general one where a kind has none, amber with its mark,
    describing the control, and Save stays on.
    While the page does not know a target's kind (its kinds not read,
    or a kind of a server newer than the page), its fields are shown off,
    with why, and Save leaves them as they are; then **Takes** (every backup,
    or the first of each day, week or month), **Keeps** (the last so many,
    and so many daily, weekly, monthly and yearly, 7 days,
    4 weeks and 6 months for a new one),
    and **Backups are pushed here automatically**, whether copies go to it.
    A local target says that a backup on the same disk does not survive the disk.
    The form keeps its changes as a settings form does,
    with its disk in the card's pill and ☰'s, **Test**,
    which has the server reach the target as saved and write to it,
    and so is off while the form holds changes,
    **Save first** beside it and describing it (v1.1, D27-A), Reset and Save;
    **Test**, which opens a closed panel to show its result, and **Remove**,
    which asks under ⋯, the files staying, are items of the menu ⋯ at the top
    right of the target's head (AP Dropdowns v1.3, Block 13), and a Remove
    answered Yes gives the focus to a neighbour's ⋯.
    A target saved, tested or trusted well clears the line under the targets,
    which said how an earlier action went (an add whose read failed).
    **Add a target** chooses the kind first,
    with the kind's note under it where it has one (`serverbackup.kindNote.<kind>`:
    SFTP's, that the server makes its key;
    Nextcloud's, where its app password is made);
    added, the target is read for the backups it holds,
    and the line says how many it found.
    An SFTP target shows the public line of the key the server made for it,
    which copies itself, to put into the host's `authorized_keys` for its user
    (AP ServerBackup, D8-A).
    The host's key that **Test** or the add's read stopped at stands under the form
    until Maintenance is shown again, the target is saved,
    or it names another host or port than the one reached, whose key it is not:
    one not trusted yet with its fingerprint and **Trust this host key**,
    which saves it as the target's Host key,
    its other fields as stored, not as the form holds them,
    puts it into the form's changes not saved, so that their Save keeps it,
    and gives the focus to ⋯, whose Test stays on offer, or to Save where the form
    holds changes;
    one other than the key trusted, in red beside that one, with no button,
    since only the host tells a host set up anew from someone standing between:
    a key changed on purpose goes into Host key by hand.
    A kind's name and its fields' names are the texts `serverbackup.kind.<kind>`
    and `serverbackup.field.<kind>.<key>`;
    a kind added later needs no form of its own.
    A holder of `backup.retry` alone sees each target's name, kind,
    marks and line.
  - **Keys** (with `backup.server`, which reads them;
    the owner alone changes them): a row per key, its label,
    its kind (post-quantum, classic or SSH),
    its fingerprint and a copy of its public key, long for a post-quantum one,
    and for the owner its **Label** in place (AP ServerBackup, Block 14),
    a settings form of its own with its draft,
    its disk in the card's pill and ☰'s,
    Reset and **Save the label**, off while the label is as stored,
    an empty one naming the key by its fingerprint,
    and, at the right end of the key's first line, its menu ⋯ with **Remove**
    for the owner, which asks first, under ⋯; a key that goes with the focus in it
    gives it to the next key's ⋯, the one before's, **Add a key** or the title.
    The owner's **Add a key** takes a label and asks how:
    **Make a post-quantum key**, which lasts against a quantum computer,
    its public key about 2000 characters, or **Make a classic key**, short,
    beside an `ssh-ed25519` key (AP ServerBackup, D17-C),
    the kind the keys set take offered first and the other one off,
    the choice's line saying why;
    or **Paste a public key of my own**, `age1pq1…`, `age1…` or `ssh-ed25519`,
    an `ssh-ed25519` line without a label named by its comment,
    a fingerprint in it left out, which the label's line says.
    A key made is shown once, as text with its copy and with **Save as a file**,
    until it is confirmed, its hour is over, another page is shown,
    the card is folded or the user signs out; its row says until when it waits,
    an hour, encrypting nothing meanwhile, and asks for its last six characters,
    or the whole key pasted, which **Confirm** sends;
    a confirmation after its hour reads the keys again, and the row goes.
    A key of the other kind than those set is refused with why:
    age puts no two kinds of key into one file.
    The card is read each time Maintenance is shown (the list; the targets,
    the keys and, once,
    the kinds with `backup.server`) and after each of its actions;
    while Maintenance is shown,
    a `server_backup` event of the server's jobs reads the list and the targets again,
    not while an action of this page runs, and a `resync` reads it all.
  A fold, a panel, a question and what is typed stay through a read.
- **Cube backups** (with `backup`):
  a fold per Cube, the cube, its name and serial, its sign,
  and how many backups the server keeps of it in its head, a single Cube's open;
  the card's head counts them all.
  In each, and on Cube settings for the chosen Cube,
  **Download backup** saves the Cube as it is now, as YAML or JSON (**Format**).
  The server keeps the Cube's backups in its store,
  listed newest first with why each was taken (after a change, by hand,
  before a restore, or the file a restore was sent), its size and who asked:
  one follows by itself an hour after the Cube's configuration last changed,
  at the latest two hours after the first change (the settings `backups.*`,
  docs/api-v1.md, "Backups"), also across a restart of the server,
  which takes a pending one as it stops,
  and a line says when while one is pending;
  while none is, a line under a list of backups says that nothing changed
  since the newest one, and that the server takes one after a change.
  Each list is read when its page is shown,
  and after a load onto the page once the page knows its Cubes.
  **Take a backup now** keeps one by hand.
  Each row has a menu **⋯** at the right end of its first line (AP Dropdowns v1.2,
  Block 5) with **Download**,
  with `restore` **Restore…**,
  **Compare with the one before**,
  which lists what changed as the restore would send it,
  and, with `restore`, **Delete**, which asks first, under ⋯.
  ⋯ turns while one of them is under way.
  **Restore from file…** (with `restore`) takes a backup file instead.
  A restore first shows its plan, the steps with the radio ones marked,
  the notes and what the radio commands cost of the hourly budget,
  and sends nothing until **Send N commands**, which asks first
  (AP Dropdowns v1.3, D35-A, Block 14), for a stored backup's plan and a file's alike:
  a warning under the button that the Cube's settings become the backup's or the file's,
  and, once the Cube's list is read and the server keeps backups of it,
  that its present ones are kept first as a backup,
  and the answer that goes on is named like the button and has the focus.
  Cancel, Escape, a tap outside and a change of page send nothing;
  Cancel and Escape give **Send N commands** the focus back.
  While the answer is sent **Send N commands** stays, off, and the question with it;
  once the Cube has taken the restore both go and the plan's title has the focus,
  and where the server refuses it, the plan stays, the box says it was not sent,
  and **Send N commands** is back with the focus.
  Then each step is marked as the Cube took it, and the end is said.
  A Cube's boxes on both pages show the same restore, and a fold open,
  a deletion asking,
  the format chosen and a restore shown stay while the lists are read again;
  while a restore runs,
  its Cube's **Restore…** and **Restore from file…** are off in both places,
  so that it stays in sight,
  and a stored backup's plan closes once the list no longer has the backup;
  where the page's connection to the server was cut so long that the server
  answers a resync,
  a restore still running is shown as one whose end the page did not see,
  the log saying how it ended, and the buttons are back.
  A Cube that is not in the server's store (a run with `-addr`) has no list;
  its download and the restore from a file work as before.
  After the served Cubes' folds,
  each Cube the server keeps backups of and does not serve,
  one taken out of the configuration or only found on the network,
  also one no longer on the network,
  has a fold of its own (`GET /api/v1/backups/unserved`,
  read when the page is shown and after a delete),
  closed at first, with its name where it has one, marked **not served**,
  with its count kept;
  the card's head counts its backups too.
  Its box has the format,
  its backups, each with **Download**, **Compare with the one before** and,
  with `restore`, **Delete** in its ⋯,
  and a note that a backup of it goes onto another Cube by downloading it
  and that Cube's **Restore from file…**;
  it has no **Download backup**, **Take a backup now**,
  **Restore…** or **Restore from file…**.
  A Cube without backups has no such fold,
  and the last backup deleted takes it away.

## The app is older than the server needs

In the app (a bridge whose `massimo.version` is a number; none in a browser),
the server's page compares that number with the `app_contract.min` of the
`/healthz` answer `checkVersion` reads at each look (AP AppPages v1.4, Block
22, D30-F), and while the number is below it a note, `This app is older than
this server needs. Update the app; until then some things may not work.`,
stays at the top of the page (`#app-old-slot`, `header/AppOld.tsx`, the shared
`Notice`, `role="note"`): no Hide, and nothing is blocked.
The page is hidden while signed out, so the sign-in card draws the same note
(`#login-app-old`, `signin/Card.tsx`) from the same signal (`appMin`,
`appOld` of `shared/app.ts`, set by `MassimoParts.chrome.appMin`); an app
before this check ignores the field at its list, and the page still says it.
The field only shows the message: the unsigned `/healthz` allows, loosens and
hides nothing.

## Maintenance mode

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

**The owner's switch** (AP IncidentTools v1.1, Block 10;
`ui/src/maintenance/Switch.tsx`)
is the row of the Maintenance card after **Reboot the computer**,
there where `GET /api/v1/me` says `maintenance_switch`:
**Maintenance mode**, a tick box **keep the Cube proxies open**, unticked,
and **Switch on**, which asks what the mode shuts and how it ends;
the server then asks for the password where none was entered in the last
5 minutes.
The answered maintenance key takes the row's place, shown once,
with its copy and **Enter with the key**, which enters as the card does.
The page keeps the key in no storage.
If the page is reloaded, the tab closed, the network drops,
or somebody signs out or in in that tab before the key is copied,
the mode is on, nobody holds the key, and only the box ends it.
While the key is shown the page asks `/healthz` every 5 s,
and loads itself anew once it says the mode is over,
so that a dead key does not stay on the screen.
From before the request until a load of the page or a sign-out,
`app.js` holds the maintenance card back (`holdMaintenance`):
the first refusal stops the poll and the stream, and the key stays;
where the switch fails, the card comes then.

**For all users** (AP IncidentTools v1.3,
Block 7; `ui/src/maintenance/ForAll.tsx`) follows the switch in the Maintenance card,
for an owner signed in by their own session, the maintenance session among them;
not for a key, and not on a server without users.
**End all sessions…** reads what the step would end
(`GET /api/v1/auth/invalidation`) and asks with those counts;
the server then asks for the password,
and the row's line says how many sessions ended.
**Remove all passwords…** opens the fields of the owner's new password,
twice, held to the rule as every new password is;
**Remove all passwords** asks with the counts and the other users' ways back,
and the server for the current password.
An owner who has no password is asked through the sign-in provider instead,
as for every such action.
Below the fields, **Reset by mail afterwards** (Block 13)
offers three choices: for addresses confirmed more than 30 days ago,
the one chosen at the start; confirmed before a date; and no reset by mail.
The question says the choice and how many accounts it admits,
how many addresses confirmed since which date must be confirmed again,
and, where reset by mail is not on, that no link is sent until it is;
the row's line says both numbers after the step.
**Confirm addresses again…** (Block 9) reads how many verified addresses
it would set back (`?step=addresses`),
says in the question what the address still receives
and what stops working until each user has confirmed,
and the server asks for the password.
It spares nobody, the owner's own address included.
The row's line says how many addresses are to be confirmed.
The other owners' one-time codes then stand under the row,
each with its copy and its end,
until **I have kept them** or a sign-out;
the page keeps them in no storage, so a reload loses them too.
A lost answer loses the other owners' codes,
which are then given anew from the Users page.
In maintenance mode a line says they sign in once it is off.
Nothing is read until a button is pressed.
The **Server backups** card's warning comes as after the command.

The apps' connect page lists a server whose probe says `maintenance` as
**in maintenance**, and its ⋯ then offers no sign-in and no page of the server;
a tap opens it, to the card.

## In the apps

The Android app (docs/app.md) opens on a page of its own,
`ui/connect.html`, or on the server marked **Open at start**,
its cards at the page's full width, up to 1100 px: the servers the app keeps,
sorted by the name shown, case and accents ignored and numbers by their value,
each with what it found when it last looked (on the LAN, remote, not reachable,
a changed certificate) and, as a green badge,
the user the app is signed in as there, checked at each look,
grey while the server answers at neither address (a look still running keeps
what the last one found), a warning badge **Update the app** where the server's
`/healthz` names a contract version (`app_contract.min`) above the app's, and
**This server is too old for this app** once the app needs a feature (none
yet) that its `features` lack, both again as a line in Server info, said
before the server is opened and blocking nothing, a tap opening the server,
the app asking for the fingerprint first where it keeps a login (docs/app.md,
"Opening from the list"), a cancel opening the server's sign-in card,
its ⋯ (a long press opens it) with Open as, Sign in another way…,
Sign out, Forget login…, the settings at a tab and Remove server…, and, for
a server whose session is held and checked, under a rule the pages of the
server's ☰ that the session may open ("A server's pages in the row's ⋯",
below);
the page links **Servers**, **Add server** and **Settings** above the list;
the list's ☰ in the header at the logo's right,
where a server's page has its ☰: the app's version first,
Massimo's mark and the version with its copy icon,
a tap copying it whole and closing ☰, then **Sign out of all**,
**Forget all stored credentials** where a login is kept, asked first
in the shared box, a warning under the ☰ (**Sign out of all** asks so too),
which revokes each login's key at its server and signs out there,
as **Forget login…** does, its message naming the servers that keep a key,
and **Exit**,
which ends the app as a swipe from the recent apps does,
the sessions it held ended by their codes at the next start;
the Servers card keeps ↻,
and pulling the list down in the app does what it does;
the page of the **Add server** link, shown first while the list is empty,
until a server is added or another link is chosen: the servers on the network,
searched for as it opens, and an address typed;
and, for a new server whose certificate the phone does not trust,
the sheet where the password confirms it, or else its link or fingerprint
(docs/app.md, "The sign-in at a new server").
A server's settings take the focus themselves, not a field,
so that a phone's keyboard stays closed:
a head with the server's name and ✕, and three sections switched by tabs,
as the settings pages are, their names alone, Connection first.
**Connection** holds the name and the addresses,
**Open at start** (one server at most), notifications,
and when the fingerprint is asked, Cancel and Save,
off while nothing differs from what is kept,
its tab marked with the disk of unsaved changes while something does;
Remove is no part of the panel but of the row's ⋯ (AP AppPages v1.2,
Block 12): **Remove server…**, whose question says what it does, which forgets
a kept login first, or signs out first, and names a key or a session left, as
its message does.
**Login**, each line acting at once, holds the session with **Sign out**,
whose line says, while the server does not answer, that Sign out ends the
session there the next time the app reaches the server,
the login by fingerprint with **Forget login…**, asked first in the shared box,
which revokes its key and signs out,
and a line under it, **Bound to this phone**,
**Kept before binding: the next sign-in binds it**
or **This server cannot bind the login**,
and, where the server found the phone's time for it off,
a line with the offset, ahead or behind (AP MobileApp, Block 22; D161-C),
or **Store login** where the app holds a session there and keeps no login,
which keeps one made with that session after one prompt,
off while the server does not answer, its title saying why,
asking for the password first in the dialog of a server's page
where the server asks for it (AP MobileApp, D162-A),
a line for each key of the phone's still valid there with **Show in My profile**,
which checks the server first and opens its page at My profile with the key marked,
or says it does not answer,
off while the server does not answer, its title saying why,
a line for each session of the phone's still valid there,
which the app forgot without the server ending it,
the server not answering, and ends at the next sign-in there as its user,
a key or a session whose revoke code waits saying instead that it ends the
next time the app reaches the server (docs/app.md, "The revoke codes"),
its line gone once the server took the code;
its tab has a dot while a key or a session is left there;
the toasts of Sign out, Forget login and Remove that left a code say so.
**Certificate** shows the certificate in place: its address, subject, issuer,
names, validity, fingerprint and since when it is trusted,
the fingerprint pinned while the server does not answer,
and over plain HTTP that there is none.
The **Settings** link's page, the app's settings,
holds the **Appearance**, as the phone, light or dark,
for that page and for every server's page set to "as the system";
it is disabled until the app has answered what it keeps.
A server's page that fails to load gives way to the list,
which says that the server does not answer and why.
Back closes the open menu first, then the panel opened last,
a server's settings with changes asking once, Discard or Stay,
and leaves the app from the bare list.
A browser that opens that page sees a line saying it is the app's.
A server's page in the app is this page,
except that the app keeps its session in place of the browser,
behind the phone's fingerprint or PIN where the server's settings in the app ask for it,
the sign-in card names the server above its title,
☰ has **App settings**, **This server's settings** and **Select server**,
which show the app's page,
the first two with App settings or that server's settings open,
and **Sign out** shows the app's list (AP MobileApp, Block 20).

## How the page is built

This section is for changing the UI;
its rules are in the project contract (`AGENTS.md`, "The web UI").
The page is HTML, CSS and JavaScript under `internal/server/ui/`,
embedded in the binary: a skeleton, the parts drawn into it,
and the plain scripts beside them.
Every URL the page and the scripts use is relative to the page (`ui/style.css`,
`api/v1/cubes`, `healthz`),
so that a reverse proxy may serve the UI under a path prefix it strips
(docs/reverse-proxy.md); `go test ./internal/server` refuses an absolute one.

### The skeleton

`index.html` is the skeleton: the head, the icons, the sections of the page,
the places the parts draw into and the scripts, with marker comments.
At start the server replaces each marker, such as `<!-- partials: system -->`,
with its frames from `ui/partials/`,
in the order `uiPartials` in `internal/server/ui.go` lists them,
and serves the result at `/`: the header, My settings' notes,
System settings' section cards (in two markers,
before and in the cards that flow in two columns), Maintenance's cards,
the server's own and Limits first, then Server backups and Cube backups,
System info's card, the Cube page, the devices without a room
and the messages' region.
A frame that would be one element, the place a part draws into,
is in `index.html` itself.
So is, in `connect.html` too, the warning of a browser too old,
`#browser-warning` ("The plain scripts"): hidden, a child of `body` outside
`div#page-root` and before `#boot`, at the top of the window over the
loading state when shown, with what is missing and a **Close** button that
hides it until the next load.
The page's own content is in one element, `div#page-root`:
the header, the sections, the sign-in's card and the messages,
all but the loading state (`#boot`), the warning of a browser too old
and the places the dialogs are drawn into
(`#leaving`, `#password-ask`, `#unlock-ask`, `#handover-ask`, `#mail-link`),
so that a dialog outside the browser's top layer can make it inert
(`PageModal`, "The password asked again"); `connect.html` has one alike.
A long page is a grid of section cards (`section.section-card`,
its heading's `button.section-fold` folding it):
the parts fold them and keep the fold in the browser,
and draw what a card holds in its head (`ui/src/shared/card.ts`,
`ui/src/chrome/`).
The skeleton's static texts take `data-i18n` and `data-i18n-attr`,
which `applyI18n` of `i18n.js` fills at the start and at a change of language,
and nothing else does: no script writes one (`TestUINoHTMLInjection`),
a part calls `t()`.
A `data-help` slot of a card's head gets its help button from `app.js` (`initHelpSlots`),
again at a change of language;
the head's last place, `span.section-menu`, is the chrome's for the card's menu ⋯
(`cardMenu`), right of the ?, the ⋯ the head's right-most item,
at the top right of the head at 390 px,
where it has an item, and an empty place hidden where it has none.
Slots of one key show one state:
a press on either button shows or hides the explanation in all of them.
`go test ./internal/server` holds every id a plain script looks up to the
skeleton's (`TestUIPage`),
and refuses a plain script's `document.querySelector`
and `document.querySelectorAll` but of what every element of a kind shares,
a part's too: the help slots of the cards' heads (`[data-help]`,
`initHelpSlots` of `app.js`).
Through a `root` the document is by default, two more look over the whole page,
which the test does not see: `applyI18n` (`[data-i18n]` and the templates'),
which finds none in a part, and `brandMarks` (`[data-brand]`),
which passes over a mark a part has drawn already.
Anything else of a part a plain script is handed by the part (an element of
the part's own, which it passes to `closeMenu` and its like)
or reaches through `window.MassimoParts`.

### The parts

A region of the page is a part: Preact with its signals,
written in TSX under `ui/src/<region>/`, built once and updated in place.
`make ui` bundles them with esbuild (as a Go tool,
`tools/uibundle`) into `ui/parts.js`, which is not committed;
`make ui-check` type-checks them and checks their hooks.
`ui/src/index.ts` is the entry point:
it imports `shared/data.ts` first (the web page's data as signals,
which write `state` of `app.js`: that page's alone)
and registers `window.MassimoParts`,
by region the functions the plain code calls,
which are also the UI tests' one handle (UiParts D220).
A region's root is drawn once into its place in the skeleton (`mounter` of
`shared/region.ts`):

| Region | Directory | Where it draws | What the plain code calls (`MassimoParts.…`) |
|---|---|---|---|
| the header | `header/` | `#header-pile`, `#header-cube`, `#header-times`, `#tls-slot`, `#home-notice`, `#app-old-slot` (the notice that the app is older than the server needs, `AppOld.tsx`) | `header.render`, `header.tls` (app.js, header.js, home.js, theme.js) |
| the page's chrome | `chrome/` | ☰ in `#nav`, each page's `[data-bar]` row, the cards' heads, ↑ | `chrome.version`, `chrome.reveal` and `chrome.appMin` (header.js), `chrome.showCard` (components.js), `chrome.log` (the log's part) |
| the rooms | `rooms/` | `#rooms`, `#house-slot`, `#unlisted-devices` | `rooms.render`, `rooms.loaded`, `rooms.result`, `rooms.ui`, `rooms.route`, `rooms.houseOpen`, `rooms.closeHouse` (app.js, rooms.js, tiles.js, header.js, login.js) |
| the Cubes | `cubes/` | `#cubes-list`, `#cube-page-body` | `cubes.render`, `cubes.polled`, `cubes.openFound`, `cubes.pairingEvent`, `cubes.pairingJoined` (app.js, home.js) |
| the users, roles and providers | `admin/` | `#sys-users-body`, `#sys-roles-body`, `#sys-caps-body`, `#sys-providers-body` | `users.load` (My profile) |
| the e-mail settings | `mail/` | `#sys-mail-body` | — |
| the integrations | `integrations/` | `#sys-integrations-body` | — |
| the Cubes' backups: Cube backups, and Cube settings' Backup and restore | `backups/` | `#backups-cubes`, `#cube-backup-body` | `backups.cubeChanged`, `backups.restoreEvent`, `backups.resynced` (app.js) |
| the log | `log/` | `#logview` | `log.mount`, `log.event`, `log.render`, `log.load`, `log.poll`, `log.prune`, `log.cubesPolled`, `log.cubeChanged`, `log.selects`, `log.choicesChanged`, `log.loadAlerts`, `log.sign`, `log.kinds` (app.js); `log.focusHead` (the sign-in's first owner's toast); `log.state`, `log.alerts`, `log.matches`, `log.ofChoices`, `log.rangeStart`, `log.upperFirst` (the UI tests) |
| Software update | `software/` | `#sys-software-body` | `software.load` (header.js) |
| Maintenance and Limits | `maintenance/` | `#sys-maint-body`, `#sys-limits-body` | — |
| Server backups | `serverbackups/` | `#sys-server-backups-body` | — |
| System info | `sysinfo/` | `#sys-info-body` | — |
| My settings | `prefs/` | `#prefs-rows`, `#appearance` | — |
| Notifications | `notify/` | `#notify-sec` | `notify.render`, `notify.save`, `notify.takeSave`, `notify.sendNow`, `notify.ruleChanges`, `notify.canKeep`, `notify.rulesOf`, `notify.keepRules` (app.js, login.js) |
| My profile | `profile/` | `#profile-sec` | — |
| My stays, and what Rooms says to a user a stay bounds | `stays/` | `#stays-sec`, `#stay-home` | `stays.follow` (app.js followScope) |
| the sign-in | `signin/` | `#login-dialog` (the first owner's form in it), `#factor-reset-slot` (the notice of a second factor's reset, `FactorReset.tsx`), `#failed-sign-ins-slot` (the notice of failed sign-ins, `FailedSignIns.tsx`), `#factor-missing-slot` (the second factor's warning, `FactorMissing.tsx`), `#kept-changes-slot` (the notice of the changes a sign-in did not save, `KeptChanges.tsx`), `#open-banner-slot`, `#unlock-ask` (the dialog that unlocks a session or sets a factor up, `Unlock.tsx`), `#handover-ask` (the question of a session handed over, `Handover.tsx`), `#mail-link` (what a link from a mail does, `MailLink.tsx`) | `signIn.open`, `signIn.closed`, `signIn.providers`, `signIn.readApp`, `signIn.selfSigned`, `signIn.asksOwner`, `signIn.toSignIn`, `signIn.keptNotice`, `signIn.providerStep`, `askUnlock` (login.js, header.js), `askHandover` (login.js), `signIn.mailLink` (login.js) |
| leaving the page | `leaving/` | `#leaving` | `leaving.changes`, `leaving.signOut` (header.js, login.js) |

Beside them, `MassimoParts` carries what every part shares:
`language` and `icons` (the page's language and the icons chosen,
raised by `applyLanguage` and `redrawSigns`), `signedOut` (a sign-out,
or another user's sign-in after a 401:
every region forgets what it kept of the user who was,
the session's number first), `serverEvent` (a server's event of the stream,
for the parts that follow the server while their page is shown),
`pages` (the pages' store of `shared/pages.ts`: `showView`, `isShown`,
`mayShow`, `showAddress`, `shown`),
`askPassword` (the password asked again, `shared/passwordask.tsx`,
which `api()` and `apiRaw()` of `app.js` open),
`session` and `stillSession` (the session's number,
which a plain load takes before its request,
UiParts D212) and `minute` (the page's minute at once,
which the ages and the log's time range follow,
the UI tests' handle of the clock).
An entry only the UI tests call is named so in `index.ts` and in the table;
it carries no property of a part made for a test.

`make ui` makes a second bundle for the apps' connect page,
`ui/connect-parts.js`, from `ui/src/connect.tsx` (AP Dropdowns v1.2, Block 6):
the page's own code, below, and the shared parts it draws with,
no region of the web page and none of its data,
the floating box and its confirmation, and Info's facts (`KvList` with a
fingerprint that copies itself, `kv.tsx`, `copy.tsx`, `icon.tsx`), with what they import.
The app's Gradle build runs the same bundler before it copies the page's files,
so that building the app needs Go (docs/app.md).
The connect page's own code is that bundle too: typed modules under
`ui/src/connect/`, a section a module (AP AppPages v2.1, Block 23, which moved
the script `connect.js` there; every function kept its name, body and calls):
`state.ts` (the model `conn`, the bridge, Back's state and the messages;
`conn`'s data fields are signals underneath since Block 24, made by `shared/adopt.ts`'
`adopt`, which `shared/data.ts` uses for `state` too, and written whole like the
web page's: `TestStateWrittenWhole` reads them; its handles stay plain),
`addresses.ts`, `probe.ts`, `move.ts`,
`list.ts` (the list's logic; its drawing is
the part `serverlist.tsx`) and `open.ts`, `settings.ts`
(a server's settings: opening, closing, saving, the take-on; its panel is the part
`settingspanel.tsx`), `login.ts` (its Login
section's logic: the keys and sessions left, Show in My profile, Store login;
the section's drawing is the part `loginsection.tsx`), `password.ts`
(the password asked again and its proof), `signout.ts`
(sign out and forget), `info.ts` (its Info section's logic: the time, the probe seen,
the link asked; the drawing is the part `infosection.tsx`), `remove.ts`, `pages.ts`
(the page links), `app.ts` (the app's appearance, ☰ and version), `back.ts`,
`trust.ts` (the question whether to trust a certificate), `add.ts` (adding a
server), `link.ts` (the link that adds one), `found.ts` (discovery), `core.ts`
(the server on the phone), `fragment.ts` (what the page's address says) and
`start.ts` (the page's start), beside the three parts the page already had;
and, since AP AppPages v2.2, Block 34, `queue.ts` (the sheets' queue),
`remote.ts` (the question of a public address) and `failures.ts`
(where a failure of an action from a server's settings is said, and taken back).
The page's four sheets are parts since AP AppPages v2.1, Block 25
(`sheets.tsx`): the fingerprint sheet (`#fp-dialog`), the move sheet
(`#move-dialog`), the question of a link (`#link-dialog`) and, since AP AppPages
v2.2, Block 31, the sign-in that confirms a new server (`#signin-dialog`,
its content `signin.tsx`: the shared `SignInForm` and `StepForm`,
or the comparison), each a modal
`<dialog>` drawn from its signals into `#sheets` of `connect.html` (`mountSheets`,
at the page's start, by `mounter` of `shared/region.ts`), with the ids, classes
and texts they had as markup.
`askTrust`, `askLink` and `askMove` stay promises in `trust.ts`, `link.ts` and
`move.ts`, and `askRemote` (`remote.ts`) asks in the move sheet, with words of its own
(`askSheet` of `move.ts`),
as the Add form's question of plain HTTP does (`add.ts`, its answer amber).
One sheet is asked at a time, through the queue (`inSheets` of `queue.ts`;
docs/app.md, "One sheet at a time"): at its turn an ask sets its sheet's signals,
the part opens the dialog in the drawing that shows it
(the focus on Cancel, Not now on the move sheet) and resolves the promise from its buttons
or from the dialog's own `close` event (Escape, Back),
which also tells the app what is open (`syncBack`);
the fingerprint sheet and the link's resolve true at Trust and Add and false else,
the move sheet `"yes"` or `"no"` for the button pressed and `""` for Escape or Back.
A sheet whose part throws while it draws, or whose dialog does not open,
rejects its ask, shows nothing and draws anew at its next one
(`Sheet.fail` and the boundary `Guard` of `sheets.tsx`), and the next that waits opens.
Each dialog's content lies on a `.sheet-card`, with the frames and the line of what waits
in its `.sheet-waiting` (`SheetWait`).
`back.ts` reads `sheetOpen` and the queue and closes the open sheet with `closeSheet`.
The fingerprints in the sheet and in Info are the one shared `Fingerprint` part.
A server's Login section is a part since AP AppPages v2.1, Block 26
(`loginsection.tsx`), which follows the data it draws from
(`servers`, `probes`, `can`; AP AppPages v2.2, Block 35),
patched in place as they are written.
Its ids, classes, texts and order are those `fillLogin` drew: `.server-session`
with Sign out, `.server-login-kept` with Forget login and the bound, unbound
or old line, `.server-clock-off`, `.server-store-login`, `.server-key-left` with
`.server-key-show`, `.server-session-left` and `.server-login-none`.
Its buttons call the logic as before (`signOut`, `turnOff`, `storeLogin`,
`showInProfile`) with the element, which the logic turns while it works; the part
sets only whether it is off and its title.
A server's settings panel is one part since Block 27 (`settingspanel.tsx`,
`MassimoParts.settingsPanel`): its head, the tabs and Connection's form
(`connection.tsx`), the Login section and Info (`infosection.tsx`),
drawn into the element `settings.ts` makes
(`settingsPanel`), which gives the handle of Connection's form (`conn.form`);
`destroy` takes the whole panel off, the Login section's line let go of with it.
Its parts follow the signals they read (Block 35): an element that stays
is patched in place, so that the focus, an open question
and a line's text stay through a redraw;
only the link's fold is made anew for another session or address.
Info's fact lists are the shared `KvList`
(`factList` of `infosection.tsx` makes its facts,
which `MassimoParts.facts` uses too, for the link's body).
The list of servers is a part since Block 28 (`serverlist.tsx`): its rows,
`li.server-row[data-id]` each with its head's slot `.server-head`,
which `serverHead` draws, mounted into the emptied `#server-list` of `connect.html`
(`mountList`, at the page's start, by `mounter`; a list that is not empty is an error,
as is a page without the element)
and drawn by `drawList`, which `renderServers` of `list.ts` calls
with what it worked out of `servers` and `probes` then
(`rowState`, in the order of `byName`).
`followList` (Block 35) calls `renderServers` at each write of `servers`
and `probes`, in the write's own task,
so that what follows a write finds its rows (the focus on a server added);
`followMenu` does the same for the ☰.
The logic calls `renderServers` itself only for what is no signal:
the open panel (`toggleSettings`) and the sign-outs that run (`signout.ts`),
whose ⋯ is drawn in a task of its own.
A row is kept by its server's id and made anew where there is none,
its head (`serverHead`) made with it and destroyed with it while the row still stands,
so that the focus goes on as the row goes.
The rows are drawn in the order they were made in and placed in the order of the names
by the steps the hand-drawn list took (each after the one before it, a row in its place
not touched, a new row last until it is placed),
so that the focus is lost where a row is moved, and only there, as it was.
Rows that go in one drawing are taken before it, in the page's order, each with its head's
hand-over made while the rows beside it still stand, as the hand-drawn loop took them
(the unmount that follows finds them gone).
The open settings panel is no child of the part:
`settle` (`list.ts`) puts its element at its row's end and takes it from any other row
as the row is drawn, and calls `fillFacts` there.
`<template id="tpl-server">` is gone from `connect.html`.
The cards of the page are parts since Block 29 (`cards.ts`): the Add card
(`addcard.tsx`, with the servers found, `foundlist.tsx`, and the Add form, `addform.tsx`),
App settings (`appcard.tsx`) and the server on the phone (`corecard.tsx`,
its state and calls in `core.ts`; its two dialogs, the server's first owner
and a forgotten password, are parts of `coredialogs.tsx` drawn into `#phone-ask`,
AP MobileApp v2.0, Block 7).
Each is drawn into its section of `connect.html`, which stays in the skeleton
with its `hidden` class (`#add`, `#app-card`, `#core-card`; `showPage` shows
and hides them), by `mounter` once at the page's start (`mountCards`, after the
list; a section that is not empty is an error, as is a page without it),
and `TestUIPage` holds the five mounts to the page's ids.
The ids and classes, the order and the texts are the markup's;
a text is `t()`'s at its drawing, no `data-i18n` (a part carries none),
so that a language set after the page's start is followed only where the card is drawn again:
the Add card as the found list or the search changes,
the server on the phone at each status,
App settings not (it is drawn once), which the app never does, the page being loaded anew.
The Add form is a child of the Add card, drawn again with it,
its texts worked out again (`t()`) and only its elements kept; App settings is drawn once.
What stays is patched in place, the focus staying but where its row itself moves:
the Add form's elements and App settings are the page's for as long
as it lives, so that what is typed, its caret and its focus, a busy submit or select
and the lines' classes stay where the logic puts them (`showResult`, `warnPlain`,
`whileBusy`); the logic reaches the elements through `addEls` and `appEls`,
the ids standing in no markup.
The Add card follows `conn`'s found list and search state,
and the server on the phone what `card` of `core.ts` keeps: the status
(`showCore`), the value a call is saving and the redraws asked
(AP AppPages v2.2, Block 35):
a found row is kept by its address, which the list holds one entry of
(`found.ts`: one entry an address and a server, a saved server's gone;
AP AppPages v2.2, Block 32, D43-A), and made anew where there is none,
new rows last and none moved;
a row's name and address are written at each drawing (`showWhere`),
and its Add adds the entry the list holds for the row's address at the tap,
with the name and the node last heard;
the state lines say a state through `plainState`,
the search's button turns busy (`setBusy`),
and the server on the phone's two buttons beside its state, which `whileBusy` turns,
are hidden by a class set on the element (`classList`),
which a part's own `class` would take the busy class with.
`<template id="tpl-found">` and `fromTemplate` of `components.js` are gone.
The entry starts the page as the document is read (`DOMContentLoaded`).
The modules call each other by import; only the names the UI tests and the
Android tests read by name are on `window`, each at the end of its module and
all listed in the entry's header (`ui/src/connect.tsx`).
That page's `window.MassimoParts` holds seventeen entries (docs/app.md,
"A confirmation on the connect page"): `confirm`,
a `Question` under an element the page's modules name (with its `no` label and
`focusNo`); `facts`, the rows of the link's body
(`askAppLink` of `info.ts`, through `infoFacts`) drawn into an element of the page
(docs/app.md, Info, AP AppPages, Block 9);
`pageLinks`, the list's row of page links (Servers, Add server and Settings;
AP AppPages v1.1, Block 11);
`takeOn`, the form of the take-on of another server, the shared `TypedConfirm`
(AP AppPages v1.1, Block 7);
`menu`, the list's ☰, the shared `Dropdown`, `MenuItem` and `VersionRow`
(`ui/src/connect/listmenu.tsx`, AP AppPages v1.1, Block 6; docs/app.md, "The list's ☰");
`serverHead`, a server's row head, the shared `RowHead` (`main` `"button"`)
with the ⋯'s `Dots` and `MenuItem`s and `useHandover` (`ui/src/connect/serverhead.tsx`,
AP AppPages v1.2, Block 12; Block 14, D27-D; docs/app.md, the servers of
the list): the handle it returns has `show(state)` (the name, the address, the
badges and what the ⋯ holds), `button()`
(the questions' anchor and the focus's place), `open()` (a long press),
`run(fn)` (the ⋯ turns while it runs,
one action at a time,
every item that would start a second one off meanwhile,
Open as, Sign in, Sign out, Forget login…, Remove server…
and the server's pages; Stored logins, Server info and Settings stay on:
AP AppPages v2.2, D52-A, D54-A) and `destroy()`, which hands the focus on
as the row goes; the row's frame is the head's (AP AppPages v1.4, Block 21,
F12): the open button and the ⋯ have none of their own, the ⋯ is the head's
right end, as tall as the row, set apart by a hairline, and keeps its tooltip;
`askPassword`, the shared password dialog with the page's own host (Block 5,
below); `reveal(on)`, whether that dialog's password field offers its eye
(AP AppPages v1.4, Block 18);
and `open`, `closeTop` and `watch` (AP AppPages v1.1, Block 3),
the count of floating boxes and open dialogs of the shared parts still in the page,
the close of the one opened last as Escape does, a held one staying,
and a listener of the stack, which the page's Back reads
(the web page registers `closeTop` too, AP AppPages v1.4, Block 15: the app's
Back on a server's page runs `MassimoParts.closeTop()` in the page shown,
which answers `true` for a held box and leaves it open); and
`settingsPanel` (AP AppPages v1.1, Block 8; v2.1, Block 27), a server's settings
panel: its head, tabs and Connection's form, drawn by `Tabs`, `TextField`, `Select`,
`Switch` and `FormFooter` with a `useDraft` of each field (`ui/src/connect/connection.tsx`),
the Login section and Info (`ui/src/connect/settingspanel.tsx`,
docs/app.md, "A server's settings"); `toast`, the messages at the page's
foot (`shared/toast.ts`, "Toasts"); `result`, the line of an element of the
page that its script owns, as `showResult` hands it over (`shared/result.tsx`
`resultIn`, AP UiCleanup, Block 5; "Signs, texts and buttons"); and
`resultOut`, which lets go of such a line's element where it leaves the page
(`resultOut`, a server's settings closed); and `phoneOwner` and `phonePassword`
(AP MobileApp v2.0, Block 7), the dialogs of the server on the phone,
`PageModal`s drawn into `#phone-ask` (`ui/src/connect/coredialogs.tsx`,
docs/app.md, "Run the server on this phone").
A shared part that bundle takes, `popup.ts`, `float.tsx`, `question.tsx`,
`kv.tsx`, `copy.tsx`, `icon.tsx`, `pagelinks.tsx`, `typedconfirm.tsx`, `field.tsx`,
`tabs.tsx`, `badge.tsx`, `menupages.ts`, `me.ts` and their imports,
calls no plain script's global
but those that page loads (`i18n.js`, `components.js`),
and imports nothing that writes the web page's state:
`tools/uibundle` enforces it, and `make ui` fails, naming the global and the
files that mention it, where the bundle holds one
(`tools/uibundle/README.md`, "The guard").
The page's clock, the minute that an age follows and an open window's
next time, is `shared/clock.ts`, which touches no global of the web page,
so that `Badge` can take it;
`shared/data.ts` stays the web page's.
The password's dialog and the second step's forms
(`shared/passwordask.tsx`, `second.tsx`, `setupcode.tsx`) ask their page
through a host (`shared/host.ts`, `AskHost`; AP AppPages v1.1, Block 5),
so that they reach no global of it:
the sign-in of a proof (`prove`), a step's request (`send`),
the one-time code's call and the second factor's flag (`oneTimeCode`, `factor`),
the request to a manager (`askManager`, the web page's host's alone),
the clock's skew (the server's less the browser's; the connect page's is the
`skew` its pending step carries, AP AppPages, Block 13 (D25-A)), whether nobody is
signed in and whether the page is in the app.
The web page's host is registered by `index.ts` (`setWebHost`)
and a part takes it where it is not given one;
the connect page passes its own with each ask
(`MassimoParts.askPassword(params, host)`, docs/app.md).
What only the web page answers (`endSession`, `passwordAt`, `loadMe`,
`setFirstPassword`, `providers`, `startProvider`) is optional,
and a host's `ways` leave out the way that needs it.
A setting's help keeps the keys of the explanations shown in a host
that the web page registers (`helpHost` of `shared/help.tsx`, called by
`index.ts` with `helpOpen` of `app.js`);
the connect page registers none.
**A server's pages in the row's ⋯** (AP AppPages v1.4, Block 20, F7, D32-A):
the six pages of the server's ☰, their addresses, their entries' ids, icons
and name keys and who may open them, are ONE list, `MENU_ENTRIES` of
`ui/src/shared/menupages.ts`, which the server's ☰ (`chrome/pages.ts`:
`MENU_PAGES`, `PAGE_VIEWS`) and the app's ⋯ (`serverhead.tsx`, through
`menuPagesOf`) both read, so that they cannot differ.
Who may open a page is asked by the capability tests of `shared/me.ts` (`can`,
`settingsPageOf`, `systemOf`) of an answer built as `{mode: "users",
capabilities}` from the server's field `capabilities` (docs/app.md): a
session is held in users mode only.
A Go test (`TestMenuPagesMatchTheApp`) holds the addresses equal to the
fragments the Android adapter's `open` takes (`ServerStore.PAGES`), as
`TestConnectSpriteMatchesIndex` holds the sprite.

A helper of the plain scripts that a shared part needs moves into shared TS
and the plain scripts reach it as `MassimoParts.<name>`
(`fmtShortTime` of `shared/time.ts`); a part never copies it.

What the parts share is under `ui/src/shared/` (the table below);
read it before writing a part.
A region uses these and writes no copy of their markup.
A shared part knows no region:
its data come as properties or signals, its texts as text or as its own keys.
Two regions never import from each other (`TestRegionsKnowNoOtherRegion`:
every directory of `ui/src/` but `shared`, `model` and `plain` is a region,
and imports from itself, `shared`, `model`, Preact and the API's types alone).
A part calls the plain scripts' globals,
each declared to TypeScript in `ui/src/plain/<script>.d.ts`,
with what the parts call alone.

### The data

The page's data are signals (UiParts D123-A).
`app.js`' `state` and `theme.js`' `themeState` stay the plain objects the plain
scripts read and write, and `shared/data.ts`, imported first by the bundle,
makes their fields signals underneath as `parts.js` loads, before `init` runs
(`shared/adopt.ts`' `adopt` does it,
which the connect page's model `conn` uses too for its data fields,
as `connect/state.ts` starts: `conn.servers`, `probes`, `probeSeq`,
`seen`, `heard`, `found`, `app`, `panels` and the flags and texts beside them,
its handles plain):
a plain write is an assignment, as before,
and a part that reads a field in its drawing is drawn again when it is written.
A field is written whole, never in place (`TestStateWrittenWhole`,
which reads the written name alone: `state`, `themeState`,
the log's and `conn`'s fields; assignments of any kind, `++` and `--`,
brackets in brackets and a `window.` before the name;
a property of an item taken through `find`, `for … of`
or a local name it does not see), by the places the table names,
each of them (the table is of the web page's; `conn`'s are in `connect/`):

| Field | Written by | A part reads it as |
|---|---|---|
| `state.cubes`, `state.found` | `loadCubes`, `addFound` (home.js, the stream's `cube_found`), `clearCubeData` | a signal: the header, the Cubes, Cube backups' folds, the log's choices, the House tile's name |
| `state.serial`, `state.tz`, `state.serverDown`, `state.newVersion` | `state.serial` by `init` (the Cube stored), `loadCubes` and `selectCube`; `state.tz` by `loadTimeZone`, false for a Cube without daylight-saving rules, nothing while they are not known; `state.serverDown` by `serverReached`, `state.newVersion` by `checkVersion` (header.js) | a signal |
| `state.rooms` | `loadRooms`, `clearCubeData`; a room's `devices`, `vwt`, `ready`, `stale` by `updateDevice` (rooms.js) | the list a signal, each room a `live` item, so that a state event draws its tile alone; a reader across all rooms (the House tile, a room's copy, the log's names, `rfLabel`) reads the devices `untracked` and follows the list; the House tile's lowest and highest read each room's `vwt`, in a part of their own |
| `state.unlisted`, `state.roomsOf` | `loadRooms`, `clearCubeData`; `state.unlisted` also by `updateDevice` (rooms.js) | a signal |
| `state.settings` | `loadSettings` (at the start and at every applying of the settings), `setSetting` | a `live` object, a signal per setting |
| `state.device` | `loadSettings` (as this browser keeps them), `storeDeviceOverrides` | the settings kept for this device alone, a signal |
| `state.me` | `loadMe` and a sign-out's `forgetSession` (login.js); `shareLanguages` of `maintenance/store.ts` sets its `label_languages` where the setting changes (`me.ts` has no setter, the signal is written whole) | the signal `me` of `shared/me.ts` itself |
| `themeState.custom`, `.draft`, `.base` | `themeState.custom` by theme.js (the schemes taken, saved, imported, forgotten, taken back at a refused push) and the scheme editor's Delete; `.draft` and `.base` by the scheme editor (`prefs/scheme.ts`) | signals |

What stays plain, and why: `state.details` (a cache of a device's detail
by its path in the API, which names its Cube,
as two Cubes can give one radio address;
no part draws from it;
`deviceDetail` fills it, taking the read of a device under way,
and a write that changes one calls `forgetDetails`,
so that no read begun before it is kept or taken),
`state.repliedAt` and `state.lastPoll` (written at every request and poll;
the header's clock reads them at its tick and at `MassimoParts.header.render`),
`state.version` (null until `/healthz` answers;
`MassimoParts.chrome.version` writes the signal `version` of `shared/server.tsx`),
the token, the stream and the poll's timer.
An open window's state changes by the clock alone:
`windowNow` of `shared/clock.ts` is raised at the next warning or alert time,
and `windowState` reads it.
A value's age moves on with the page's minute: `minuteNow` of `shared/clock.ts`,
raised once a minute by `minuteTick` (`MassimoParts.minute`,
the UI tests' handle),
which `Age` reads and at which the log drops the lines its time range no longer holds.
Their timers raise both through `clockTick`,
which a UI test that counts what the page draws by itself holds
(`MassimoParts.clock.hold`, `held_timers` of `tools/ui-test/helpers.py`):
a raise held is noted,
and made once at the hold's end (`MassimoParts.clock.release`).
Who is in is `shared/me.ts`' (`me`, and the rules `can`, `isMe`,
`canManageUsersOf`, `systemOf`, `settingsPageOf`,
line for line with login.js' `hasCap` and its like,
which the plain scripts keep, and `ownerOf`, the routes of the owner's alone):
a part's drawing that asks follows who is in,
a handler asks at that moment (UiParts D214).
The language is `lang` of `shared/lang.ts`,
empty until the page's language has loaded,
and the icons chosen `useIcons` of `shared/look.ts`;
a part reads both with `useLook()`, beside its data (rule 2 of AP UiParts).
A region's own data are its store's `live` objects and signals (`<region>/store.ts`),
written whole after each load;
a `liveMap`'s `forget` and `clear` tell the parts too.
Whatever a store keeps of a user, a question or a typed value is forgotten in
`MassimoParts.signedOut()`, and every write, message and timer that follows an
`await` takes the session's number first (`shared/session.ts`: `session`,
`stillSession`; `actionRunner`'s `bound`), and so does every plain load
(`MassimoParts.session()`, UiParts D212).
The UI tests count what each data source reads on each page (`test_data_updates.py`)
and what each showing of a page reads (`test_shell_updates.py`), and the guard
applies every source in every region (docs/ui-testing.md, sections 1 and 2).

### The plain scripts

The plain scripts are classic scripts sharing the page's global scope,
in the order the page loads them:

- `browser-probe.js`, loaded first in `<head>`, on the connect page too:
  one small use of each syntax the parts' bundles hold (ES2022,
  `tools/uibundle`), then `window.massimoSyntax = true`,
  which a browser that cannot parse the file never reaches;
  a raised target of the bundler brings its new syntax into this file,
  and so does a part's first use of a syntax that ES2022 lets through
  and this file lacks (private `#x` members, `static {}` blocks);
- `browser-check.js`, next, on both pages, in ES5 so that an old browser
  runs it: it asks by presence for what the page needs
  (the probe's flag, the library, the page's and the elements' calls,
  `WebAssembly`, the style sheet's `:has()`, `dialog:modal` and `inset`;
  nothing cosmetic, no list of versions), and where something is missing
  shows the skeleton's warning (`#browser-warning`) with its names;
  where the page cannot translate it (no probe flag, `fetch`, `Promise`
  or `String.prototype.matchAll`), it reads the language's JSON itself;
  its one name on the page is `window.massimoBrowser`, `{missing}`;
- `boot.js`, loaded in `<head>`: the stored Light or Dark choice on `<html>`
  before the first paint, and the error of the loading state after 15 s.
  Until `login.js` knows who is in (`endLoading`) the body is `loading`
  and shows only `#boot`, Massimo's mark in the middle of the window (`style.css`);
  no answer to the read of who is in in 15 s shows the error there, with Retry;
  a read that fails ends the state as it always did;
  and the link of a session handed over, `#handover=…&user=…`,
  read and removed from the address bar before any other script reads the address
  (`handedOver`);
- `i18n.js`, the texts, `t()` and `tn()`, and `applyI18n` for the skeleton;
  the connect page loads it too;
- `components.js`, the builders the connect page, `login.js`,
  `config.js`' kit and `app.js`' help build with,
  and what the parts call of the page's: the menus' arrow keys,
  a copy, a bubble, an icon-only button's tooltip text (`iconButton`,
  `button`'s `icon` option, `tipped`: `data-tip`, which `shared/tooltip.tsx` shows),
  the messages at the foot (`showToast` and
  `clearToasts`, over `MassimoParts.toast`, which keep a call made before the
  parts have run), a sign's blinking and a plain result line (`showResult`,
  which hands its element to `MassimoParts.result`: "Signs, texts and buttons");
  every menu is a part's (`Dropdown`), a floating box of `shared/popup.ts`,
  the connect page's ☰ too (AP AppPages v1.1, Block 6);
- `app.js`, the core: the state, the storage and the settings with their scopes,
  the API with the token and the 401,
  the helpers the plain scripts and the parts share (a temperature, help,
  the Cube clock), and a setpoint as the devices show it, OFF for 4.5 °C,
  for the plain scripts (`fmtSetpoint`, the week programme's kit;
  the parts' is `shared/setpoint.tsx`'), the loads, the poll,
  Rooms' poll when it is shown from another page (`homeShown`),
  the event stream's connection and its kinds, each handed to its part,
  the language and `init`;
- `header.js`, what stays plain of the header:
  the chosen Cube's radio budget line, the server's clock and its last answer,
  a Cube's link's sign and word, the version check, the certificate's text,
  the server's state, the address at home and the session's handover token
  (`loadHomeAddress`, `keepHandover`, `homeLink`);
  `home.js`, the home notice's place shown or hidden,
  the Cubes a `cube_found` event adds and the way to them,
  and what a Cube's address outside the networks needs;
- `rooms.js` and `tiles.js`,
  the rooms' actions (the stepper's setpoint and its timer,
  a setpoint chosen from SET's list, a tile's writes,
  a room's setpoint waiting for its thermostats (`awaitMembers`), the presets,
  the locks, the holiday form,
  Escape) and the room's facts they use (UiParts D218;
  the others are `ui/src/model/room.ts`'),
  among them the room thermostat (`roomThermostat`, whose state is the room's,
  as its virtual wall thermostat names it) and the room's presets (`roomPresets`,
  the room's entry's);
- `week-program.js`, the week programme editor, an element of its own,
  `<massimo-week-program>`,
  so that a Home Assistant card can use the same editor:
  it holds the editor's behaviour, works on a model the page keeps,
  builds its controls with a kit the page gives it (`components.js`, `t()`,
  `weekKit` of `config.js`),
  and tells the page of every edit with a `change` event; the programme tab,
  a part (`ui/src/rooms/Config.tsx`),
  makes it once in an element it leaves to it and puts its two resets beside
  Cancel and Send;
- `login.js`, the session: who is in, `askLogin` and what follows a sign-in,
  the sign-in by OPAQUE and through a provider,
  the question and the exchange of a session handed over (`takeHandover`),
  the pushes,
  the settings that follow the user,
  the first owner asked for at a read of who is in (`askLogin("owner")`) and a
  running page held still behind the card the user opened (its poll stopped,
  its stream closed, both started again where the card is left); its card,
  the first owner's form in it and the open server's banner are parts (`ui/src/signin/`);
  `providers.js`, the enabled sign-in providers,
  which the sign-in and two parts read;
- `theme.js`, the mode and the colour schemes, applied as the script loads,
  the appearance applied (`applyAppearance`) and the system's changes it follows;
- `notifytext.js`, a notification's text; `notify.js`,
  the service worker's language and the message of a notification,
  from the stream or the service worker;
- `parts.js`, the bundle.

A script's top-level code runs as it loads, and the `DOMContentLoaded`
listeners in the order the scripts register them,
so the order of the tags matters where one script's top-level code needs
another's (`theme.js` after `app.js`, `config.js` after `week-program.js`,
`parts.js` last).
`go test ./internal/server` refuses a top-level name that two scripts declare,
and a script embedded that the page does not load
(but those of `uiScriptsOffPage` in `ui_test.go`).
The connect page (`connect.html`) loads `i18n.js`, `components.js`
and its bundle `connect-parts.js` ("The parts"),
and no `parts.js` and no script of its own:
what it draws, it draws as parts (the list, the cards, the sheets, a server's settings);
no script uses `innerHTML`.

### The stream

`app.js` opens the event stream with a ticket,
none while a card the user opened holds a running page still (`connectEvents`,
AP FirstOwner D35);
a ticket opens the stream of the Cube it was asked for alone:
where another Cube is shown once it comes, chosen meanwhile
or the one asked for gone from the list,
the page drops it and asks for the shown Cube's (AP SteadyTests v1.2, Block 20).
It hands each kind on:
`state` to `updateDevice` and the log; `battery` to `updateBattery` (rooms.js,
the device's level alone), the log and `MassimoParts.serverEvent`; `hello`,
`disconnected` and `slots` to `loadCubes`, `metadata`, `device_forgotten`,
`unconfirmed` and `mismatch` to `loadRooms`,
`connected` and `resync` to `refresh` (with `resync` to
`MassimoParts.backups.resynced` and `MassimoParts.serverEvent`);
the pairing's kinds to `MassimoParts.cubes`,
a restore's to `MassimoParts.backups`, `cube_found` to `addFound`,
`notification`, of any Cube, to `notifyToast`,
and every other kind the log knows (`MassimoParts.log.kinds`) to the log and to
`MassimoParts.serverEvent`.
A `change` of a window limit or a stale threshold has the maintenance region
call `loadRooms` on every page,
so that the tiles' signs follow at once (AP ServerLimits, D5-A):
the server sends a `change` to every stream, whatever the role holds.
Rooms shown from another page reads them too, in a whole poll,
`poll(true)`, then `restartPolling`,
in `homeShown`, on the page store's `onView` (D17-A);
the `change`'s read stays for a page that stays on Rooms,
whose poll reads no rooms while the stream is open.
An event's read of a thing waits for the page's own request for it to end,
and reads once (`burstReader` of `shared/burst.ts`).

### Signs, texts and buttons

A state is a sign, a colour and a mark, so that it reads without its colour:
nothing for a state that is fine, a triangle for a warning (amber),
a cross for a failure (red).
`Sign` of `shared/icon.tsx`
draw a kind of thing in a state (`signOf` of `components.js`:
the radio and the window as the person chooses, `ICON_CHOICES`,
the Wi-Fi fan or the tower,
the opening sash with the mark inside its frame or the paned window with it at
the bottom right, as the original MAX! software has it; `SIGNS`:
the network of a Cube's link with it on top, the cog for the settings,
the disk for a form's unsaved changes), the drawing and the mark two parts,
so that the mark alone blinks;
`Badge` leads a warning's or a failure's badge with its mark (`Mark`) and sets it in bold,
while a badge that names a state, such as a mode, stays regular;
`keepBlink` keeps a mark's blinking where it was across the drawings that make a
new element of it.
The icons draw in the token `warn-mark`,
a brighter amber than the text's `warn`, at a contrast of 3 on a tile,
the text at 4.5 (`TestUIDefaultSchemeMatchesCSS`); the filled amber,
`fill-warn`, is the Manual mode's alone.
The list of what is wrong in a place is the shared part `Problems`,
wherever it is put, its entries one format at every level:
the icon in a column of its own, the name and a grey detail beside it,
the badges under the name,
and the entries under it (`subs`) indented to the name,
a line down from its icon.
A line that says how an action went is one component (`Result`,
`shared/result.tsx`; AP UiCleanup v1.0, D68-E):
a success line, green, has a **×** and goes by itself,
after the time it takes to read its text ("Toasts"),
counted while the line can be seen;
an error, red, has a **×** and stays;
a state or a field's hint ("waiting", a write under way, a read that failed,
"Restarting…", the range under a field) has neither and stands until it changes.
The time starts when the line is first shown, does not run
while its page, card or fold is hidden or the window is in the background,
and stands while the pointer or the keyboard focus is on the line.
A closed line stays closed when the page draws again,
and × gives the focus back to the control that caused the line,
or, where that control is gone or outside the line's card,
to the title of the card.
The lines the plain scripts write are the same component:
`showResult(el, text, ok, state, from)` of `components.js`
(`from` an element, or a function that finds it when the × is pressed,
as an `Outcome`'s `from`) hands the element
to `MassimoParts.result` (`resultIn`, on both pages), which draws the line
in the element itself, keeping its id and classes and giving its `role`
to the text:
the page's message line (`#message`), the Cubes' lines (`#cubes-msg`,
`#cube-page-msg`) and the line under the devices without a room
(`#unlisted-msg`), and on the app's connect page `#app-msg` and a server
panel's `.server-msg` (errors), `#add-msg` (a hint), and `#found-state` and
`#core-status`, the search's state and the server on the phone's status, which
are states in the colours of their own classes: `plain`, a sixth parameter of
`showResult` and the fourth of `resultIn`, leaves a line neither green nor red.
A text says an error or a success by `ok`, and `state` marks a state or a hint,
which has neither × nor end: "cannot load" on the message line is one,
which a read that works takes back (`takeBackState`),
and so does a write that was not sent, which waited for the sign-in the read follows,
except one kept for a Cube not shown.
Any other result stays until its time or its × takes it away,
or until the page's script takes it back by name,
as a runner's empty text does, a field's next valid entry,
a save of App settings that works and leaving them,
and a failed save of the user's settings or of the log's marks
(`prefs.saveFailed`, `log.markFailed`), which a later save of the same thing
that works takes back:
`showResult` and `showMessage` return what takes their text back, and it does
so only while the line still says that text, so that another message the shared
line has been given meanwhile stays, and a line closed by its × or its time is
left alone.
A user who is gone takes back every line the plain scripts wrote
(`forgetLines`, called by `forgetSession`), so that the next user sees nothing
of what the page said to the one before, a success's time included,
which runs only while its line is seen;
a Cube chosen (`selectCube`) takes back the message line alone,
since it is about the Cube left, but for the outcomes that name their Cube;
a read that works and a reconnect of the stream leave it.
A server's settings let go of their line as they close (`dropResult`,
`MassimoParts.resultOut`).
Before the parts have run it writes the text and the classes as it did.
The check on a form's **Save** and the bubble below are no result lines.

A short text that says what was done, such as "Copied",
shows for a moment in the page's bubble (`showBubble` of `components.js`,
which `copied` calls):
above the control the user acted on, centred on it as far as the window lets it,
8 px inside the window's edges at most,
and below the control where the window has no room above it;
at the window's bottom centre, above the safe area, where no control is given:
the version rows of the server's ☰ and of the app's list's ☰ say it there,
since a tap on them closes the menu that holds them (AP MobileApp, D115-D;
`copyable`'s and `copyIcon`'s `foot`, the parts' `Copy` with `foot`).
It stays 1.4 s, unless told otherwise, and a newer bubble takes its place;
it goes earlier at a scroll that moves its control, the page's or a box's,
and once the control has left the page or is hidden,
so that it never says over a new element what was done to the one before
(a suggested password's Copy, drawn anew at each suggestion).
It is one element, made at the first bubble,
on the page and the connect page alike,
over the toast and everything else of the page, hidden from a screen reader;
it sits in the page's body, or, for a control inside an open modal dialog,
which the top layer puts above the body,
or one that says it is (`aria-modal`, the password's,
which lies over the body by its z-index), in that dialog, with its live region
(a copy in the dialogs of the second factor shows and says "Copied");
its text is said once in the page's polite live region beside it.
A button that sends a request is busy from its click until the answer: off,
with a turning ring after its text, and `aria-busy` (`BusyButton`, `useBusy`),
so that a second click or Enter sends nothing.
Each request of the page (`apiRequest`, `apiRaw`) sends the language the page shows
as `Accept-Language`, and the event stream as `?lang=`,
since an `EventSource` sets no header,
so that the server resolves a room's, a device's, an apartment's and a role's name
(`docs/api-v1.md`, "Labels") in the language of the page where the user's setting
is `auto` and this device has its own; a user's own language setting decides over both.
A role's form edits its `stored_name`, the name the role holds itself, not `name`,
which is the one the caller reads (its label, else its text).
The name fields of a room (Room tab), a device (Devices tab), an apartment and a role
are `NameField`s (AP Apartments v1.4, Block 6, D20-A): the field edits the stored name,
and the translations of the languages `labels.languages` lists are written by the
form's own Save after the name, a PUT of the label route for each changed row;
the owner's role, whose name cannot be changed, and a room's virtual wall thermostat
have none, and a built-in role's field is what it was.
A request waits about 20 seconds for its answer (`apiRequest` of `app.js`,
AP MobileApp, D82-A),
so that a link that stalls leaves no button turning for good:
then it fails as "no answer from the server",
a write adding that it may have been done all the same;
the routes that wait longer by design have limits of their own (`waitOf`),
each a little longer than the server's own:
a repair's run ten and a half minutes, the server's being ten;
every other write to a Cube, its rooms or its devices, and a Cube added,
five and a half minutes, a device's settings,
its removal and the configurations and week programs taking up to five,
a setpoint up to two; the search for Cubes a minute and a half;
the look for an update, also as an update is started, 75 seconds,
the server's look taking up to 30 under a lock another look may hold as long;
the look for integrations on the LAN and the end of a sign-in through a provider
45 seconds; a job of the server's backups,
which has no limit of its own and waits for the one that runs (a backup made,
copied, checked or retried, a copy deleted, a target added and read),
a quarter of an hour, and a target's test 75 seconds,
the server's taking up to one minute;
the stream's ticket the 20 seconds of every other request.
The event stream and what the page sends as it is left (`keepalive`) have none,
and neither has what goes as a file (`apiRaw`):
a backup's download, a server backup's download and upload,
and a restore's plan and its run.
A refusal of the server is said in the page's language (AP ErrorCodes):
the error `apiRequest` and `apiRaw` throw (`refusalError`)
has as its message the text of the answer's `code` in the page's tables (`err.<code>`),
with its `params` filled in,
a room and a device by the names the page has for them
where the request was for the chosen Cube
(a room so for a parameter whose name ends in `_room` too),
a duration as the page's lists name it, "15 min" for the API's "15m",
where the code's params are durations (`REFUSAL_DURATIONS`:
the window rule's `alert` and `warning`; `MassimoParts.apiDuration`),
a token, a parameter's word such as `stayed` or `room0`,
by the code's text of it, `err.<code>.<token>`, where the tables have one,
else as given, a list's tokens each so,
and a refusal that stopped this one, its `reason`, by its own text;
the move's `life_error` is such a refusal,
"the move went through, its new life did not start":
its `reason` (`stayed`, `ended`, `unanswered`, `store`)
is said by `err.device_life_not_started.<token>`,
and the Devices tab offers to start the new life (AP Apartments v1.4, Block 3);
the server's English `error` where English has no text for the code,
or the answer no code;
the status line where it has no `error` either.
So every line that shows an error's message shows it in the page's language,
and the error keeps the answer's `status`, `data`, `code` and `params`.
`refusalText` of `app.js` gives the same text for a refusal kept with a result,
which is no thrown error,
such as why a repair's preview has nothing to send or would be refused now,
its `nothing` or its `refused` by the preview's `code` and `params`;
and for an error kept with a step or a run, by its `error`, `code` and `params`:
a restore that stopped (`backups/`), the last failed reboot and why the reboot
and the restart are not offered (`maintenance/`, their `blocked_code`),
what the next start refuses of the settings (`maintenance/`,
a refusal's `code`),
why updates cannot be started, and why a release check, a package source,
a start or the backup before an update failed (`software/`),
a device a room's configuration did not reach (`rooms/configuration.ts`),
a log line's error and a command's step (`log/`),
a Cube's proxy that does not listen and the certificate
of the proxy in front of the server (`sysinfo/`, `cubes/`,
their `error_code`),
and the server backups' errors, stored and live, a restore's refusals
and errors among them (`serverbackups/`, `signin/FromBackup.tsx`);
one kept before the codes by its English `error`;
it is text, set as text, never markup.
A refusal shows where the user acted, on its tile's or its card's line,
as before: a code makes no toast of it (D5-A).
A part gives the focus in the handler of the user's action,
or in a layout effect, in the drawing that shows the thing, never in an effect,
which runs a frame later, when a user may be typing elsewhere;
a handler that must let a listener of the page run first sets a timer for it (a
tile's problem list opened from its line,
after the click outside that closes an open menu:
`NotReadyLine` of `rooms/Tile.tsx`);
a card's badges are set from a layout effect,
or from an effect of the data they count.
The texts are in `ui/i18n/<lang>.json`, one flat table per language,
English the base; a new text is a key in all six files,
which `go test ./internal/server` checks against the skeleton and the parts.

The server writes the account mails from the same files:
the keys `mail.<kind>.*` of a kind of mail (`mailKinds`),
its subject `mail.<kind>.subject` without a placeholder,
laid out by `internal/server/mail/<kind>.tmpl`,
a Go `text/template` that names them with `{{t "<kind>.<key>"}}`
(`mail_texts.go`).
`TestMailTexts` holds every `mail.*` key to all six languages
with the same placeholders;
a text missing in a language is sent in English, with a warning line.
A name a user set is shown as letters, digits and spaces,
at most 40 characters, at the end of its line after fixed words.

A new region is a directory under `ui/src/`, its place in the skeleton,
its row in the table above and a section of this document;
a new frame is a partial, listed in `uiPartials`.

### The model

What several regions read of the API's data beside its fields is under
`ui/src/model/` (`capLabel` of `cap.ts`, what a capability allows,
and `includedHint`,
why a switch of one that another includes is held on (`CAP_INCLUDES`,
the server's includes), for the roles and the integrations, and `event.ts`,
a server's event of the stream (`ServerEvent`) and the settings a change event
set (`settingsChanged`), for the parts that follow the server, among it):
it knows the API's data and no region,
holds no state and no part with hooks of its own,
and may put shared parts together into a small piece of that data;
it imports from itself, the shared parts,
Preact and the API's types alone (`TestModelKnowsNoRegion`).
What one region alone reads stays in the region, anything with state too,
and what is not about the API's data is a shared part.
A part with state that two regions draw is a shared part too (UiParts D193),
since `model/` holds no state and no region imports another:
the form that puts a device into a room (`put.tsx`) and the repairs (`repair.tsx`),
with how long a name may be and the name a device is offered (`name.ts`),
which they read; the update's state (`update.ts`, UiParts D219),
which Software update writes and the server's sign reads.
Such a part knows the API's data and sends its own requests,
and still knows no region:
it imports none, its texts are keys of its own (`put.…`, `repair.…`, `name.…`),
and it reads no id or class of a region's markup it does not draw itself.
`cube.tsx` holds the Cube chosen in the header (`chosenCube`),
a Cube's address split into host and port (`hostPort`),
the cube before its name (`CubeIcon`), its network sign (`CubeSign`),
its link's row in its own pill's list (`CubeLink`) and its problems as an entry
of `Problems` (`cubeEntry`,
`cubeSettingItems`) with the label naming their kinds and the Cubes found
(`problemsLabelOf`),
and the keys its settings' forms are kept by (`cubeFormKey`, `roomFormKey`);
`found.tsx` what a Cube or a Massimo proxy found is and who serves it (`foundWhat`);
`device.ts` a device by its radio address as the page names it (`rfLabel`),
a room by its name, else its number (`roomName`),
a failed radiogram's name (`radiogramName`) and a finding's words (`mismatchArgs`,
`mismatchText`), a device's type as its icon (`deviceIcon`),
an open window's state by the page's clock (`windowState`,
`WINDOW_TONE`) and what is wrong with a device as items of `Problems` (`deviceProblems`),
and a device as an entry of `Problems` (`deviceEntry`),
which the rooms list in a tile and a device's row,
and a Cube's entry under the Cube;
`room.ts` the device whose temperature stands for the room (`roomActualDevice`,
`roomActual`), a stale device's warning (`staleText`),
a holiday's end as the API takes it (`apiUntil`) and what a device has not shown
of the writes to it (`confirmItem`, `confirmFieldsText`, `confirmFieldName`);
a value's age it takes from `received` of `rooms.js`, as the rooms do;
`opensetup.ts` what an open server left to its first owner in words (`openSetupText`),
for the first owner's toast and the log's `open_setup` line.

### The head row

A Cube's head (Cube settings and System settings), a device's row,
and the head of a user's, a role's and a server backup's panel
are one layout, the class `head-row` in `style.css`
(AP HomePage v1.0, Block 2, D15-A), and so are the other panels with a ⋯
(a provider's, a server backup target's, an integration's):
the name and its signs at the left, the badges, or a Cube's pill, at the right
(the class `head-end`),
and the menu **⋯** at the top right.
The badges stay left of ⋯ where they fit beside the name;
where they do not, they go under ⋯ and end where ⋯ ends.
No script measures:
the row is a box of its own whose name and signs float left,
whose end floats right after a spacer that keeps ⋯'s place on the first line,
and ⋯ lies over the spacer.
⋯ follows the badges in the markup, so that the Tab key reaches it after them.
The line's height is ⋯'s own and the place kept is ⋯'s width,
both from its font size in rem, so that they grow with the text,
and the gap is smaller up to 480 px.
A head asks for another size with `--head-line`, `--head-dots`
and `--head-gap`, set on an element around the row and its ⋯,
and ⋯ takes the line and the width with the row,
as a card's 36 px head is to do.
A head without ⋯ keeps no place for it.
A Cube's source badge in System settings keeps a line of its own at the left,
and a card's badges stay where they were.

### Headers and their levels

The pages' headings have four levels, each with one element and one look
(AP UiCleanup, Block 8; D70-A), and none is skipped: a page's outline falls
by any steps and rises by one,
so that a screen reader's list of headings is in order.

| Level | What it titles | Element | Look |
|---|---|---|---|
| Page | a page | `h2` | the page bar's title |
| Card | a section of the page that folds or stands alone, a tile included | `h3` | the cards' titles |
| Group | a titled part of a card | `h4` | `GroupTitle`: muted, 1 rem, weight 600, a line above it |
| Caption | a small title over a list or a set of fields, in a group, a panel or a form | `h4`, inside a group `h5` | `Caption`: 0.9 rem, weight 600, no line |

The product's name in the header is the page's `h1`.
A page's title is the page bar's (`chrome/Bar.tsx`); the log's, which has
a tile of its own, is the `h2` in its head; the app's page has Servers, an
`h2` that only a screen reader meets, and Rooms has one too
(`h2#rooms-title`, the class `visually-hidden`, the text of the Rooms
button's name, shown with the page, and before the home notice that says why
the page is empty, so that a screen reader that jumps to it passes no reason):
the House tile, the room tiles and
Devices without a room are cards, so that the page has its `h2` also where
the House tile is not shown (a Cube without a thermostat).
Cube settings draws the Cube's panel in no card, under the page's `h2`, so
that the panel has a card's title for the screen reader alone:
`h3.cube-page-name`, the class `visually-hidden`, the Cube's name as the panel
names it (`src/cubes/index.tsx`, before the panel, and only where the page shows a
Cube), so that the Cube's repairs, a group, follow an `h3` as a room's do; the
focus a line gives back to the first title shown (`shared/result.tsx`) skips
every title of the class `visually-hidden`.
A card's title is the `h3` of its head, in the HTML partials
(`button.section-fold` folds it) or, for a tile (the House tile, a room's,
Devices without a room, the app's phone card), the `h3` of its
`header.tile-head`, drawn as the `h2` it was (`.tile-head:not(.section-head) h3`
in `style.css`); the app's Add page has no head, and its **On this network**
is its one `h3`, as it was.
A group is `GroupTitle` (`shared/grouptitle.tsx`): My profile's **Sessions and keys**
and **Linked accounts**, Notifications' three groups, Appearance, the server
backups' three, Integrations' **Waiting for approval** and **Seen on the LAN**,
**Last updates** in Software update and the repair box's title (the box's Close is its `end`);
its text is the heading's name alone, and it has a line above it, but for
Notifications' first group (`.notify > .group-title:first-child`), the repair box's
title (`.repair-box > .group-title`) and a column's group row
(`.col-group > .group-title`), which draw none; **Waiting for approval**,
**Last updates** and **Sessions and keys** keep it.
A caption is `Caption` (`shared/caption.tsx`), an `h4`, or with `group` an `h5`
for one that stands under a group's title, a repair's name under the repair
box's title; where it stands, `style.css` gives it its place by the context
(`.config-body .caption`, `.choices-head .caption`) and never another look.
The plain scripts write the same element and class, `h4.caption`
(`week-program.js`, which cannot import a part),
as the app's connect page's Info does (`ui/src/connect/infosection.tsx`):
a plain script's title takes one of the four levels and its class too,
and `tools/ui-test/test_headings.py` fails on a heading of none.
What stays what it is: a fold's summary, a panel's name (`.server-panel-title`,
the scheme editor's), a row's label, and the titles of a dialog and of
its steps (`dialog.tsx`, `Restore.tsx`'s `sb-restore-h`, the sign-in card, the
help of the messages): each is a page of its own, its own `h3` first, and a
caption inside takes the caption's look.

### The shared parts


| Part or helper | File | For | Properties or arguments |
|---|---|---|---|
| `register`, `mounter` | `region.ts` | a region's functions as `MassimoParts.<name>`; its root drawn once into the page's container | `name`, `fns`; `id`, `root` |
| `adopt` | `adopt.ts` | the fields of a plain object made signals underneath, each from its plain value: a write is an assignment, a read tracks (`state`, `themeState` and the like in `data.ts`, the connect page's `conn` in `connect/state.ts`) | the object; the names of its fields |
| `live`, `liveMap` | `live.ts` | objects whose properties are signals, for what a region keeps per place; the plain code reads and writes them as before | `init`; `make`, then `of(key)`, `forget(key)` (what it was kept for is gone), `clear()` |
| `lang`, `useLang`, `languageChanged`, `tParts`, `joinParts`, `languageOptions` | `lang.ts` | the page's language as a signal, raised by `applyLanguage` (`MassimoParts.language`, `languageChanged`); a text with parts in it (`tNodes`); parts joined with " · ", the empty ones left out; the choices of the language, from the browser first (My settings, the sign-in's ☰) | `key`, `texts`, `parts`; `parts`, `lead` (" · " before the first too) |
| `PageLinks`, `PageLink` | `pagelinks.tsx` | the row of page links (AP AppPages v1.1, Block 11; the page-switch of `chrome/Bar.tsx` before): a button per page with its icon and its name (`.page-link-label`), the page shown filled and `aria-current`, a click on it opening nothing, all as wide as the longest name among those shown (`--tab-name`, measured while the row is shown); the icon alone below 900 px but for the page shown (style.css). The settings pages of a server's page (`chrome/Bar.tsx`) and the app's list (`connect.tsx`, `MassimoParts.pageLinks`, Servers, Add server and Settings) draw it; it takes no global of the web page | `pages` (`view`, `icon`, `key`, `needs`), `current`, `onPick`, `shown`, `watch` |
| `ModeChoice` | `mode.tsx` | the mode's choice, light, dark or as the system, `state.settings.theme`, a choice to `chooseMode`, a `SlideChoice` (Appearance, the sign-in's ☰) | `id`, `label`, `help`, `wide` |
| `SlideChoice` | `slide.tsx` | a choice of two to five short options as a sliding switch: a `Field` whose control is a radio group (`id` its own, named by the row's words, `<id>-label`), the chosen one filled by a second copy of the labels clipped to it, placed by measuring (one `ResizeObserver`), the chosen label filled itself until then and where nothing can be measured; options that do not fit in one row wrap, none cut; no dragging | `id`, `label`, `help`, `wide`, `value`, `options` (`[value, label]`), `onChange` |
| `version`, `VersionRow`, `splitVersion` | `server.tsx` | the server's version as `/healthz` gave it when the page loaded (`MassimoParts.chrome.version`), the sign-in card's foot reading it; a ☰'s first row, Massimo's mark and the short version, always copying the whole with its copy icon, closing ☰ and saying it at the window's foot (AP MobileApp, D115-D; AP AppPages v1.1, Block 6): the web page's ☰, the sign-in card's and the app list's (`MassimoParts.menu`, with the app's version and its own name for the copy); `splitVersion` separates the short version ("v0.1.0-alpha.4") from what it was built with, and is what `SysInfo.tsx` and `signin/Card.tsx` read, no global of the web page | `id` (the version's element), `value` (another version than the server's), `named` (the name of its copy, completed as "Copy …") |
| `update`, `updateOut`, `updateLatest` | `update.ts` | the update's state as Software update last read it, null before (UiParts D219): whether a newer version is out and which, for the server's sign in the header and Software update's card | — |
| `useLook`, `useIcons`, `iconsChanged` | `look.ts` | what every part's drawing reads beside its data, the language and the icons chosen (`useLook`); the icons chosen for the window and the radio alone, as a signal raised by `redrawSigns` (`MassimoParts.icons`, `iconsChanged`), which `Sign` reads | – |
| `Island` | `island.tsx` | a plain piece inside a part: an element the part draws empty and plain code fills, again where a key or the language changed | `tag` (div, p, span), `cls`, `keys`, `fill(el)` |
| `Fold`, `FoldHead` | `fold.tsx` | a details that opens and closes, the toggle of its making not passed on; a panel's head | `id` (the plain markup's id, which a region keeps: System info's two folds), `cls`, `open`, `onToggle(open)`, `summary`, `summaryProps`, `data`, the body as children; `before`, `name`, `mono`, `after` (after the monospaced part, a sign of the thing's state), `badges`, `menu` (a `Dots` at the head's top right: the head is then a head row of the class `panel-head` with the menu over its top right, which keeps the panel from folding through `keepFold`); `Fold`'s `leaveTo`, for a fold in a list of folds: the elements a panel taken from the page with the focus in it gives it to after the next panel's ⋯ and the one before's (`useHandover`) |
| `useHandover`, `useFocusTrail`, `useFocusReturn`, `cardHead` | `handover.ts` | where the focus goes when what holds it goes (AP Dropdowns v1.3, Blocks 10 to 13): the one hand-over for a panel of a list of panels (`Fold`'s `leaveTo`) and a row of a list of rows, taken from the page by a Yes, a poll or another browser, or as a list goes with its last row; the focus counts as the item's where it is in it as it goes or was last put there (`useFocusTrail`: a press counts, a click on plain text takes it out) and is on the body now, as a Yes leaves it; it goes, without scrolling the page where the target is in view, to the first of these that is in the page, not off and drawn: the next sibling's ⋯, its head where the item is a panel, the previous sibling's, and then the elements `fallback` gives, in order (the list's Add button, its title, `cardHead` of what stays of its card); a sibling is of the item's kind, its ⋯ found under it by `dots` read with the item as `:scope` (`:scope > summary > details.dots > summary` for a panel), so that a row that holds rows of its own gives its own selector (a `ListRow`'s head's, `:scope > .list-row-head > details.dots > summary`, is the one of the device rows, a device head of a room's settings, a server backup key's and a device of Your devices); the item is judged as it goes and the focus given in a microtask, after the drawing, to the first candidate still in the page; `useFocusReturn` gives the focus back to `to` as a box that held it closes (a repairs box, its Close pressed) where it is on the body | `item` (the item's ref), `dots`, `fallback()`, `on`; `shown`, `within`, `to`; `within`, `on` (`useFocusTrail`'s: the hook's ref holds whether the focus was last put in the element); `el` |
| `Foldable` | `fold.tsx` | a plain fold of one class, `foldable` (AP Dropdowns v1.3, Block 8): a `Fold` with a muted summary of 0.9 rem and the chevron of a panel's head, which turns as it opens, for what is rarely used and sits in a card's flow: My profile's **Change password** and **Second factor (2FA)**, **New API key** at the top of Sessions and keys (`Tokens`, class `key-new`) and a role's **Capabilities** (`RoleForm`, class `role-caps-fold`; AP Dropdowns v1.3, Block 9), whose state each caller keeps live, per place and user, or per role (`profile.keyOpen`, `userUI`'s `keyOpen`, `roleUI`'s `capsOpen`); the plain fold of `sys-sub` is another class; it reads no global of the web page | `Fold`'s, but `cls` is the caller's classes beside `foldable` |
| `GroupTitle` | `grouptitle.tsx` | the group's title, the third level of the headers (AP Dropdowns v1.3, Block 8; AP UiCleanup, Block 8, "Headers and their levels"): one `h4` of the class `group-title`, muted, 1 rem, weight 600, a line above it (none above the first of Notifications' groups, the repair box's title nor in a column's group row, which draws its own), named by its text alone; it takes `tabIndex` -1, so that a part can give it the focus by script where the row that held it goes, without its being a stop of the Tab key; used by My profile's **Sessions and keys** and **Linked accounts** (a user's panel's and an integration's user's too), Notifications' **On this device**, **What notifies you** and **Your devices**, My settings' **Appearance** (`ColumnGroup`), Maintenance's **Backups**, **Targets** and **Keys** of the server backups, Integrations' **Waiting for approval** and **Seen on the LAN**, Software update's **Last updates** and the repair box's title (with its Close as `end`); not the cards' own titles (`section-title`, an `h3`), `ColumnHead`, nor a caption (`Caption`); it reads no global of the web page | `title` (its text), `id` (a section's `aria-labelledby`), `end` (content at the right end of its row, an ⓘ or a ⋯; the title is then the heading's name alone, by an id of its text from a counter, since `useId` restarts in each root the page draws), `titleRef` (the heading's element, a component's own `ref` being no prop: where the row that held the focus goes, the part gives it to the title) |
| `Caption` | `caption.tsx` | the caption, the fourth level of the headers (AP UiCleanup, Block 8, "Headers and their levels"): the small title over a list or a set of fields, in a group, a panel, a form or a box, an `h4` of the class `caption` (0.9 rem, weight 600, no line; its place is the context's, in `style.css`), or with `group` an `h5` for one that stands under a group's title; used by a room's configuration (**Radiator thermostats of the room**, **Devices**, the week program's day copy, the copy's choices), the users inside an Integrations panel, a repair's name, the sections of the help of the messages; the plain scripts write the same `h4.caption`; it reads no global of the web page | `title` (its text), `group` (an `h5`), `cls` (a class of the caller's, besides `caption`), `id` |
| `mainMenuButton` | `menu.tsx` | the header's ☰ button, filled by the page's chrome, for a part that gives the focus back there (the open server's Hide, ☰'s Create the owner…) | |
| `Dropdown` | `menu.tsx` | a menu that drops down, a `details.menu` whose list is a floating box (`float`) while it is open, with `arrows` its arrow keys (`menuArrows`): open, ArrowDown and ArrowUp move between its entries alone, those shown (a box, and not hidden by visibility), round at the ends, while a list, a field or a radio button in it keeps its own arrow keys; closed, ArrowDown and Alt+ArrowDown on its summary open it, the focus on its first item, the key's scroll of the page prevented (AP ServerLimits, D16-A); with no item on, it opens all the same, the focus staying on its summary, where the arrow keys then scroll nothing; with `focusCurrent` the focus on its current item when it opens (among `arrows`' items, else its list's buttons that are on), and with `arrows` too it opens as a choice, at Alt+ArrowUp and F4 as well, the focus on that item at every key; it is placed again, the page not scrolled, where its list changes its size while it is open; a click on any button of its list closes it, but on one marked `data-keep-open` (`MenuItem`'s `keepOpen`); with `greyed` (`useTipOn`'s) it cannot be used now: its summary greyed, its click and its arrow keys opening nothing but the reason, and a menu left open closed (a tile's MORE without an RT or WT); with `focusBack` a click on a button of its list, but one marked `data-keep-open`, gives its summary the focus before the button's own handler runs, which may open what takes it from there | `id`, `cls`, `summaryId`, `summaryCls`, `label` (without it the summary is named by its text), `title` (where the tooltip is not the label), `icon` (the summary shows an icon or a character and no word: its tooltip is the page's, `data-tip`, and it has no `title`; ☰, Sections, ⋯ and the Cube choice at its narrow widths), `summary`, `listCls`, `arrows` (a selector of its items; `MENU_BUTTONS`, the list's own buttons that are on, for a menu of `MenuItem`s: ☰, Sections, the `Picker`), `focusCurrent`, `focusBack`, `busy` (the summary turning while a request sent from its list runs), `greyed`, `onClick`, `onOpen` (told each time it opens), `onClose` (told each time it closes), the items as children |
| `MenuItem` | `menu.tsx` | a menu's button, its icon, label, the icons after it and a grey second line | `icon`, `blank`, `label`, `icons`, `sub` (the second line, a text or elements, there whenever given, empty too), `subCls` (its class), `cls`, `value` (its `data-value`), `current`, `disabled`, `busy`, `keepOpen` (a click on it leaves the menu open, for an item whose result shows in the list), `greyed` (`useTipOn`'s: an item that cannot be used now is shown, `aria-disabled`, its reason its description and its click showing it in a tip, the menu staying open: a device's Replaces… and Restore settings), `onClick`; for an item with a floating box of its own, `buttonRef` (the box's button) and `box` (`{ id, open }`, which gives it `aria-haspopup`, `aria-expanded` and `aria-controls`), with `keepOpen`; `current` "page" for the entry of the page shown (☰'s), `id`, `title`, `aria` (its name for a screen reader), `describedBy` (the id of a line that describes it: Test's "Save first"), `labelId` and `after` (a mark at its end) where the page names them |
| `Dots` | `dots.tsx` | the menu **⋯** of what can be done with a row, a tile or a box (AP Dropdowns v1.2, Block 5): a `Dropdown` whose summary is ⋯ and whose list is its `MenuItem`s, the arrow keys between them; an item chosen gives ⋯ the focus (`focusBack`), and a question or a form that the item opens floats from ⋯ (`summaryRef` is the button of its `useAsk` or `Float`), takes the focus from there and gives it back; ⋯ turns while a request sent from it runs; its button is filled with the grey of the section heads (`--card-head`) and outlined by `--line`, a step toward the text colour (`--fg`) hovered or open (`.menu.dots` in `style.css`: AP Dropdowns v1.3, Block 7); with no item there is no ⋯; a room tile's, a row's of a user's sessions and keys, a Cube backup's row's, a linked account's, a device's of Your devices and Appearance's title row's, a room's device rows' and a device without a room's, a device's head in a room's settings, a server's row in the app's list (`MassimoParts.serverHead`, AP AppPages v1.2, Block 12; Block 14), whose ⋯ sits in the row's frame instead (AP AppPages v1.4, Block 21), a server backup key's first line (the device rows', the device head's, the key's and Your devices' through `ListRow`, AP Dropdowns v1.5, Block 19), and the head of a server backup's, a user's, a server backup target's, a provider's, a role's, an integration's and a Cube's panel (`FoldHead`'s `menu`, or the Cube head's own; `keepFold` keeps a click in ⋯, or in a question drawn beside it, from folding the panel) | `label` (its name, after what it acts on), `title`, `cls`, `summaryCls`, `summaryRef`, `busy`, `onClick`, `onOpen`, `onClose` (told as it opens and closes), the items as children |
| `ListRow`, `RowHead` | `listrow.tsx` | a list row's head as one part (AP Dropdowns v1.5, Block 19; D54-A, D55-B): the head's left to right, the icon (a sprite symbol in a `span` of the class `iconCls`; with an `iconLabel` the span is an image named by it: its `title`, `aria-label` and `role="img"`, as the device row's type icon; without one, or with the empty text, the icon is decorative, the span `aria-hidden="true"` with no role, `title` or `aria-label`, which a screen reader skips and axe's `role-img-alt` has no image to ask a name for, as the app's server row's (AP Dropdowns v1.5, Block 19; D60-A), so that its button's name begins with the server's name; the same span either way, the attributes alone differ; no `icon`, none drawn), the who (`title`, then `badges`; a `title` given as a text, which is the plain code's, is drawn in a `span` of the classes `titleCls` and `list-row-title`, a node is drawn as it is and never wrapped, so that the five rows' markup is as it was) and the menu **⋯** (`Dots` of the caller's `items`, `label`, `busy`, `menuRef`, `menuCls`, `menuSummaryCls`; no item, no ⋯), which is always the head's right-most item, stated once in style.css (`.list-row-head`, `.list-row-who`, `.list-row-icon`); the sub-line (`sub`) under the head, a sibling of it (a text in a `span` of the classes `subCls` and `list-row-sub`, as the title); with `main` `"button"` and `onOpen` the icon, the title, the sub-line and the badges are ONE `button` (`openCls`, `.list-row-open`) with ⋯ beside it, outside it, so that the sub-line is phrasing content there; `headCls` and `whoCls` beside the part's own. `RowHead` is the head alone, and the sub-line after it where the head is plain; `ListRow` is the root, the head and what follows it as children: `as` (`div`, `li` or `form`), `cls` (the root's classes, first, the part's `list-row` after them), `rootRef`, `rootProps` (its other attributes: `data-…`, a form's `onSubmit` and `useForm`'s props but the ref), and the row's focus, `useHandover` with `dots` (the head's own ⋯ where not given) and `fallback`, and `useFocusReturn` for `focusBack`, so that no row keeps its own selector. A redraw is an update in place: every slot keeps its place, so that the same nodes, the focus on ⋯ and an open ⋯ stay. The app's server row (`serverhead.tsx`, AP AppPages, Block 14, D27-D: `main` `"button"`, its own `Dots` items and hand-over), the device row (`rooms/Devices.tsx`), a device's head in a room's settings (`rooms/ConfigDevices.tsx`), a server backup key's row (`serverbackups/Keys.tsx`), a device of Your devices (`notify/Notify.tsx`, whose head gained `div.notify-device-head`) and a target's state (`TargetState`, `serverbackups/Targets.tsx`, whose who gained `span.sb-target-what`; it has no ⋯) draw it, each with the classes it had. | `icon`, `iconCls`, `iconLabel`, `title`, `titleCls`, `badges`, `sub`, `subCls`, `items`, `label`, `busy`, `menuRef`, `menuCls`, `menuSummaryCls`, `onMenu` (told, true and false, as ⋯'s menu opens and closes: a device row reads what greys its life items only while it is open), `main`, `onOpen`, `openCls`, `headCls`, `whoCls`; `ListRow`: `as`, `cls`, `rootRef`, `rootProps`, `dots`, `fallback`, `focusBack`, the row's children |
| `Picker` | `menu.tsx` | a menu that chooses one item, its summary the chosen one; closed, it opens at ArrowDown, Alt+ArrowDown, Alt+ArrowUp and F4, the focus on the chosen item (`Dropdown`'s `arrows` and `focusCurrent`) | `id`, `cls`, `summaryId`, `summaryCls`, `entries` (an item `{ value, label, sub, icon, icons, disabled }`, `{ group }` or `{ separator: true }`), `value`, `onPick(value)`, `onOpen` (told each time it opens, `Dropdown`'s: the Cube choice reads the apartments with it), `shown` (`{ icon, label, title, aria }`) |
| `useTipOn` | `tip.tsx` | a tip for buttons that are there already, which cannot be used now and say why (a room tile's controls without an RT or WT, its configuration's tabs, `Tabs`; AP Dropdowns v1.0, Block 1): `greyed`, spread on each of them in place of what it does, makes it greyed with `aria-disabled` (never `disabled`, which would swallow the tap), names the tip as its description and opens the tip under the button pressed, by a click, a tap, Enter or Space, the same button closing it; the tip is placed again at every drawing while open, and what holds its box (a tile, the tabs' row) is positioned meanwhile, so that it follows its button; the click goes no further, a menu's summary opening nothing; `box` is the one tip, drawn once near the buttons; a floating box as `Tip`'s | `text` (the tip's, "" for none: the box left out and an open tip closed); gives `{ greyed, box }`; a `Greyed` is what `greyed` is |
| `Tip` | `tip.tsx` | a button with a short label that shows a text in a small box under itself while open, its first letter a capital (the label's full term: a room tile's IS and SET, the House tile's), named by its label and then the text (`aria-labelledby`, the box's text in the name while hidden too: "IS measured temperature"); a floating box (`usePopup`): one open at a time, the menus among them, Escape closing it alone, the focus staying on the button, a click outside, a change of page and a sign-out closing it; the button says whether it is open (`aria-expanded`) and names the box as what it controls; no menu, it has no items and takes no focus | `keepOpen` (in a menu's box: its click leaves the menu open), `text` (the box's text), `label` (the short label, after the children in the button), `labelCls` (its class), `cls` (the button's classes beside `tip-btn`), the button's content before the label as children (an icon) |
| `usePopup`, `useFloating`, `float`, `across`, `modalOf`, `placePopups`, `dismissPopups`, `closePopups`, `openPopups`, `closeTopPopup`, `onTopPopup`, `watchPopups`, `joinDialog` | `popup.ts` | the floating box (AP Dropdowns v1.0, Block 2), which every menu, tip and a room tile's SET list is: a box that floats from a button, in its caller's markup beside it, taken while it is open. One is open at a time, but for one opened from a button inside another, which stays. A click outside closes it and, with `leave`, the focus moving out of it, and a Tab without Shift on its last control; Escape closes the one opened last and nothing else (seen first and stopped there), the focus back on its button where it was in it, but is left to a modal dialog the box is not in (the password prompt over a box that has sent), whose clicks are not outside it either, so that the prompt's Cancel leaves the form that asked; a change of page (`dismissPopups`, which `showView` calls) and a sign-out (`closePopups`, `MassimoParts.signedOut`) close them; while `held` (something is being sent) a sign-out alone does, an Escape pressed in it doing nothing. A box whose button is gone from the page is closed as it would be placed. It is placed under its button, kept 16 px inside the window's sides, one placed `under` lined up with its button's left edge, or with `align: "right"` its right one, and moved from there just far enough to be inside; where it does not fit above the window's bottom the page scrolls until it does, lengthened by an empty element where the box ends it, at most until the button is just under what is pinned at the window's top (`header.top`, `.page-bar`), and only then does it scroll inside, in `scroll`'s element where one is given, 160 px at least; a button that is pinned itself scrolls no page; no box of the stack opens upward (`across`, its placing, is exported for the tooltip, which is placed above its button where there is room, centred on it, in the modal dialog the button is in: `modalOf`), but one placed `under` whose button is in a modal dialog, which would cut it off at its edge: it is fixed in the window there, past that edge, placed again as the dialog scrolls or changes its size, and moved up where it would end below the window. It is placed again, the page not scrolled (but where it fitted the window and not even its 160 px do any more, grown or the window shrunk: then as at the opening), at a resize, by `placePopups` (the header's row folded) and by `place`. The app's Back reads the stack (AP AppPages v1.1, Block 3): `openPopups()` counts the boxes shown and still in the page (an entry whose box has gone, as after a redraw that removed its button, is not counted) and the open dialogs that joined; `closeTopPopup()` closes the one opened last as Escape does, the focus back on its button where it was in it, a held one staying open, and says whether there was one; `placed` of a `Floating` is told after every placing whether the box took the whole window over its button (`whole`), and with false when it is taken off where it did, so that its part draws a button of its own there; `watchPopups(fn)` calls `fn` whenever a box opens or goes, returning what stops it; `joinDialog({ box, backdrop, close, held })` puts a modal dialog on the stack for those three alone (`Modal` and `PageModal` do while they are shown; `close` is what Back does to it, the dialog's own `close()` where not given; `backdrop` gives the element of its own that dims the page behind it, where it draws one, a click on which is one on the dialog): no click, focus or change of page closes or places it. A dialog that joined counts as modal for the rest of the file as one in the top layer (`:modal`) does, so that `PageModal`, which is not in it, keeps its Escape and its clicks from the boxes it is not over and has the boxes opened in it placed in the window; `onTopPopup(box)` says whether a box is the one opened last that is counted. `popup.ts` imports Preact and its signals alone, so that a bundle of its own can have it | `usePopup(prefix, { button, box, scroll, held, leave, under, align })` for a part whose own button opens it (`button`, `box` and `scroll` functions giving elements; `under` puts a box under the button wherever the markup holds it, else the style sheet places it), giving `{ id, open, toggle, close, place }`; `useFloating(open, { …, close, placed })` where the state is the caller's, giving `place`; `float({ …, close })` outside a drawing (a menu's `details`), giving `{ place(page), off() }`; `place(true)` scrolls the page as at the opening; `placePopups(root)`; `openPopups()`, `closeTopPopup()`, `watchPopups(fn)`, `joinDialog({ box, backdrop, close, held })`, `onTopPopup(box)` |
| `Tooltip`, `mountTooltip` | `tooltip.tsx` | the tooltip of every icon-only button (AP UiCleanup, Block 9; D83-B, D114-A), one box that shows an element's `data-tip` ("Menus and tips"), on hover 0.4 s after a real move of the mouse, at once on keyboard focus and after a hold of 0.5 s on a touch screen, above the button and under it where there is no room above, in the modal dialog the button is in; no part of the popup stack, so that it closes no menu and no Back; each page's entry point calls `mountTooltip` once (`index.ts`, `connect.tsx`), and it listens on the window, so that a button of the plain scripts is served as one of a part | none |
| `Float` | `float.tsx` | the floating box for any content, on `useFloating`: a `div.float` in the caller's markup beside its button, shown while `open`, lined up with its button's right edge, or with `align="left"` the left one, and moved just far enough where the window lacks the room; its children scroll where the box does not fit the window, `foot` (a question's answers) staying in view under them; `onClose` is asked by Escape, a click outside, a change of page, a sign-out and another box opening, by a sign-out alone while `held`. The caller sets its button's `aria-expanded` and `aria-controls`, and moves the focus back where one of its actions closes it. The focus moves into it as it opens by `focus`, a selector of what in it takes it, or by a layout effect of the component that draws `Float` (the parent's: one of its content would run before the box is placed). With `keep` its content stays drawn, hidden, while it is closed, so that what was typed is there when it opens again, until a sign-out drops it. With `above` it lies over a button at the window's foot; with `whole` (px) it takes the whole window, 16 px inside it, over its button where the room above the button is less than that; `leave` closes it where the focus moves out of it to anything but its button, and where Tab, without Shift, is pressed on its last control, which may leave the page for the browser's own controls (the focus is not given back); `placed` is told after each placing whether it took the whole window, over its button; `scrolls` puts its body in the Tab order, for a text without a control of its own, which a keyboard could not scroll else; `quiet` sets `aria-live="off"`, so that a box that opens in a live region (the column of messages) is not read out as it comes. It imports `popup.ts` and `cls.ts` alone beside Preact | `button` (a ref), `boxRef` (holds the box), `align` ("right" by default), `above`, `whole`, `open`, `onClose`, `held`, `keep`, `focus` (a selector), `leave`, `placed`, `grown` (a value whose change scrolls the page for the box again, for content read after it opened), `scrolls`, `quiet`, `id`, `cls`, `role` ("dialog" by default), `label`, `labelledBy`, `foot`, the content as children |
| `boxArrows` | `boxarrows.ts` | the arrow keys of a box that a menu's item opens (More's Eco and Comfort, Setpoint changes): between its buttons, round, kept from the menu's own arrows | the box's `onKeyDown` |
| `actionRunner` | `action.ts` | a request, a reload, and its outcome (`Outcome`, `{ text, ok, state, from }`: `state` marks a state or a field's hint, no result, `from` is the control that caused it, or a function that finds it when the × is pressed, for one drawn after the line or in the place of the one that was pressed: the restore's refusal and its outcome) in the region's message line (`showResult`) or in a part's state that a `ResultLine` draws, a reload that fails after a request taken leaving it a success, said with why the load failed; `taken` hands a write's answer to the store's entry before that reload, so that no control shows what was | `where()`, `set(res)`, `reload()`, `bound` (an answer after a sign-out reloads and says nothing, `session.ts`); gives `run(fn, ok, fail)`, `ok` a text or a function that makes it once `fn` is done, from what it learnt, `fn`'s outcome knowing the control last used as the run started (`lastUsed`), and `say(text, ok, state)`; `set`; `send`, `write(answer)` |
| `Icon` | `icon.tsx` | a symbol of the page (`iconEl`) | `symbol`, `cls`, `mark` (the symbol is a mark, which blinks where the style makes it), `useId` (its `use` element's id, where the page names it) |
| `Sign` | `icon.tsx` | a kind of `SIGNS` in a state, its mark blinking; the connect page's "changed here" mark is one, drawn in its tab by `connection.tsx` | `kind`, `state` ("", ok, warn, bad, open), `cls`, `blink` (the mark's key), `label` (named for a screen reader, else hidden) |
| `Mark` | `icon.tsx` | a mark alone | `state` (warn, bad), `blink` |
| `CountIcon` | `icon.tsx` | an icon with a number in its corner | `symbol`, `n`, `cls` |
| `IconButton`, `tipAttrs` | `icon.tsx` | a button that is an icon (`symbol`) or a character (`glyph`: a ×, a − or a ⌃) and no word, named for a screen reader (`iconButton`) and with the page's tooltip, `data-tip`, never a `title` ("Menus and tips"): a tile's info and cog and its steps, the copy icon, help's question mark, the password's eye and dice, a message's ×; `tipAttrs(label, title)` gives that text and `aria-description` for a button built by hand (a summary, a ×) | `symbol` or `glyph`, `label` (its name, and its tooltip without `title`), `title`, `buttonRef`, `cls`, `iconCls` (the icon's class, `ni` by default, `hi` for help's line drawing), `mark`, and the button's own attributes (`id`, `aria-expanded`, `aria-controls`, `data-…`, the handlers) |
| `Badge` | `badge.tsx` | a `.flag` led by its mark for a warning or a failure; a state, never a control | `kind`, `text`, `blink`, `title` (its tooltip, null for none), `sign` (a drawing that is the badge's whole content, named for a screen reader by `title`), children after the text |
| `FactorBadge` | `badge.tsx` | the second factor's icon as a `Badge`, in the drawing chosen under Appearance: that a role or a capability needs a factor, or, of kind `bad`, that a user needs one and has none | `kind` (`mode` by default), `title` |
| `ColumnHead`, `ColumnRow`, `ColumnGroup` | `column.tsx` | a column of its own at the right of rows, a tinted band with a heading: My settings' **only on this device** (`DevRow`) and Capabilities for every role's **needs 2FA**; a group's title is the shared `GroupTitle` alone in the row's first cell, and the column's cell, the row's right end, holds the group's ⋯, centred in it above the rows' switches and tinted half as strong as theirs (AP Dropdowns v1.3, D27-B); where the column goes away (My settings with no sync) the cell stays for the ⋯, flush right and without a tint | `label`, `title` (the heading's tooltip); `cell` (the column's content, none for an empty cell), `last` (the column's rounded foot), children on the left; `title` (a group's), `cell` (the group's content in the column's cell of its title row, a ⋯) and `titleRef` (the title's element); `cls`, `cellCls` (the caller's classes on the row and on the cell) |
| `Notice` | `badge.tsx` | a lasting warning with since when | `text`, `since`, `next`, `cls`, `id`, `role`, `hidden` (the class `hidden`, the line kept in its place), children after |
| `Age` | `badge.tsx` | how old a value is, by the page's minute (`minuteNow` of `shared/clock.ts`), its exact time in expert mode and as its tooltip | `at`, `stale`, `plain` |
| `Since` | `badge.tsx` | from when a badge's state holds, after its text (a problem list's item) | `at` |
| `Result`, `resultIn`, `lastUsed` | `result.tsx` | the one component of a line that says how something went (AP UiCleanup v1.0, D68-E): its text, green or red, hidden while there is none; with `x` a **×**, named Close to a screen reader and without a text of its own, following the text, 24 px to press and making no line taller; with `timeout` the line goes by itself: 0 or none never, -1 the reading time (`autoMs`, `time.ts`), else that many milliseconds; the time starts as the line is first shown, runs only while it can be seen (`checkVisibility`, looked at every quarter second: not in a hidden page, card or fold, nor with the window in the background) and stands while the pointer or the keyboard focus is on it; a new outcome of the same words puts its text anew into the line, so that a screen reader is told again; the time run and "closed" are kept with the outcome object, so that a redraw, or the line drawn in another place, neither starts the time anew nor brings a closed line back, a new outcome with the same words being a new line, and an outcome that has a × or a time is one stored object, not one made in the drawing; × gives the focus to the control that caused the line, the outcome's `from`, else the one last used as the line was first drawn (`lastUsed`: a control clicked or changed by the user, a menu's item or a floating box's control standing for what opened it), where that control is in the line's card, and else, or where it is gone, to the card's title; of the web page's globals it takes `t` alone, which `i18n.js` gives the connect page too; `resultIn` draws the same line in an element the plain scripts own, at once, the element itself being the line (its classes `hidden`, `ok`, `bad` and `result-closable`, its hold on its own events, its `role` handed to the text, and the text and the × drawn in it): `showResult` of `components.js` calls it as `MassimoParts.result`, on both pages, with a × and the automatic time for a success, a × for an error and neither for a state, and says when the line is closed; `plain` makes the line neither green nor red (a state in the colours of its element's own classes); `resultOut` lets go of the line of an element that leaves the page: its tree is unmounted | `res` (an `Outcome` or null), `x`, `timeout`, `cls`, `role` (on the text, not on the line, so that a screen reader is told the text alone), `id`, `kept`, `plain` (neither green nor red: no `ok` and no `bad` in the class, for a fact or a hint), `as` (its element where that is not a paragraph: `li` in a list, `span` in a line of text), what stands beside the text as children (a button, a sign); `lastUsed()`; `closedOf(res)` and `closeResult(res)`, for what closes with the line (My profile's error at the page's foot), and `focusOn(el)`; `resultIn(el, res, gone, plain)`, `resultOut(el)` |
| `ResultLine` | `badge.tsx` | the line that says how an action went, as an `actionRunner`'s `set` gives it: a `Result` whose × and time come from the outcome: a success has a × and goes after the automatic time, an error has a × and stays, and is in the error colour (`--bad`: each class a `ResultLine` is drawn with has its own `.bad` rule in `style.css`, but the two that keep other colours, the new box's refusal in its notice and the update question's answer in the warning's), a state or a field's hint (`state`: "waiting", a write under way, a failed load, a hint under a field) has neither; with `kept`, there while there is none, empty, so that its status stays in the accessibility tree and a screen reader is told of the next (a row that saves at once, `useSetRow`) | `res` (an `Outcome` or null), `cls`, `role` (`status`, a screen reader told of each; `alert`, at once: the sign-in's lines), `id` (a section's message line the page names, a field's message it describes), `kept` |
| `StateLine` | `badge.tsx` | a line that says a state or a field's hint, no result (AP UiCleanup, Block 7): a `Result` with neither × nor time, that stands until its text changes and is gone while there is none ("Restarting…", a read that failed with its button, the limit before a field, the rule under a new password); `ok` gives it green or red, left out it is neither (a fact or a hint: the class holds no `ok` and no `bad`), so that a line drawn by hand before keeps its class and its look | `text` (none hides it), `ok`, `cls`, `role`, `id`, `kept` (stays in its place, empty, as a line the page always has), `as` (`li`, `span`), what stands beside the text as children |
| `useError` | `badge.tsx` | the error line of a form or a dialog (AP UiCleanup, Block 6), the state a `ResultLine` draws: the error as the `Outcome` of an error, a new one at each error set, so that the same words said again are a new line that a × closed before does not hold shut, and none for an empty text, as a new try takes it away; drawn with `kept` where the line stands empty in its place until it is needed (the password's dialog, the second step's forms, the unlock dialog, My profile's factor), so that its alert stays in the accessibility tree, taking no room (the style gives the empty line no margin); `setError(text, field)` names the field the × gives the focus back to, since a wrong code empties it (and the user may empty a password's) and so turns the submit button, the control last used, off | gives `[error, setError(text, from)]`; `setError("")` for none |
| `outcomeOf` | `action.ts` | the outcome of a line drawn from a state object, a plan, a result or a stored failure, made again at each drawing: one `Outcome` for as long as the object stands, its text taken anew in the page's language, so that the × and the time kept with an outcome (`Result`) stay with the line drawn again, and a new object is a new line, which a closed one does not hold shut; one line to an object (the restore's refusal and its error, the start from a backup's refusal, a preview refused for now, the update question's refused answer, a restore's end on a Cube's backups) | the object, the `Outcome` made now |
| `Countdown`, `useHold` | `countdown.ts` | a time that runs only while what shows it can be seen and nobody holds it, a result line's and a message's (AP UiCleanup): counted each quarter second while one of the elements it watches is drawn, and the window shown; `useHold` holds it while the pointer or the focus is on an element, with `most` at most that long since either last moved (a message's 30 s; a result line's has none) | `ended`, then `start(ms)`, `restart(ms)`, `watch(el, view)`, `hold()`, `stop()`, `elapsed`; `clock`, `ref`, `there`, `most` |
| `autoMs`, `msOf`, `speedHost` | `time.ts` | how long reading a text takes, at the speed the user chose, at least 2 s and at most 15 s ("Toasts"); a `timeout` as milliseconds, -1 the reading time; where the web page says the speed is read (`index.ts`) | `text`; `timeout`, `text`; `read` |
| `createToast`, `toastParts` | `toast.ts` | a message at the page's foot ("Toasts"; AP UiCleanup, D85-A), added, and its handle; `toastParts` is `MassimoParts.toast` (`create`, `clear(all)`, `hold()`, `inspect()`, what the column holds, `fractions`, the two fractions of D81-A that a test may set, and `durations`, the moves' times that the style sheet takes from the column's custom properties, the last four for the UI tests), which `showToast` and `clearToasts` of `components.js` call, on both pages | `text` (a string, or the parts of `tTags`), `title`, `kind`, `buttons` (`label`, `run`), `links` (`label`, `href`), `key`, `timeout` |
| `messages`, `leaving`, `addMessage`, `removeMessage`, `clearMessages`, `holdMessages`, `stashOne`, `pressHide`, `openPile`, `closePile`, `togglePile`, `clearKinds`, `pileOpen`, `inspect`, `plainText`, `stayHost`, `shownHost` | `toaststore.ts` | the messages as a signal, the oldest first, and the state, time plan, holds, guards, height limit and ladder of the column ("The column"), apart from the handle, the geometry and the parts that draw them; `holdMessages` holds every time (the UI tests); `setHelp` holds them while the help is open, `messagesStay` and `shownPercent` read the two settings the help names; `stayHost` and `shownHost` register where "Messages stay until closed" and "Shown in full" are read | `message`, `key`, `timeout`, `from`; `entry`, `why`; `all`; `text`, `br` |
| `arrange`, `arrangeOpen`, `seating`, `fits`, `Direction` | `toastlayout.ts` | where each card of the column stands (y, height, side, place), and in the open pile its rank, the pile's seating and the shrink of the texts; the direction the column grows is one parameter, only the foot is built | `env`, `cards`, `pile` |
| `pointing`, `focusedNode`, `touching`, `touchMenu`, `startInput`, `byTab`, `inColumn`, `enteredFrom`, `holdFocus`, `drawing` | `toastinput.ts` | where the mouse is and when it last moved, the node with the focus, the fingers on the column, and whether a `contextmenu` is a long press by touch or pen; whether Tab is down, whether a node is in the column, and the element outside that had the focus before it entered; what settles the focus once the column is drawn again (a cell that moved gets it back, what is gone or hidden hands it to that element, else lets it go, "hide previews" pressed by the keyboard to the front card's bar first); `drawing` says the column is being drawn, which the keyboard's `focusout` listener leaves alone | `ev` |
| `mountGestures`, `swipeable`, `focusCard` | `toastgesture.ts` | the taps, clicks, keys and Tab of the column (opening and closing the open pile) and a card's swipe to the right | `root`; `el`, `entry` |
| `moreUp`, `moreDown`, `arrows`, `page`, `keepPlace`, `wheel`, `ghosted` | `toastscroll.ts` | the open column's scroll: where the arrows show, one page's move, the tapped card's kept place, the wheel and the bounce, a click where an arrow has just gone | `up`, `k`, `e` |
| `ClearBox`, `clearOpen`, `toggleClear`, `closeClear`, `defaults` | `toastclear.tsx` | Clear all's box and its state: the kinds checked by default (all but questions, unless only questions are there) | `present` |
| `HelpBox`, `helpOpen`, `helpButton`, `toggleHelp`, `closeHelp`, `HELP_ID` | `toasthelp.tsx` | the help of the messages: the box the bar's **?** opens and its state; it holds every time while open (`setHelp` of `toaststore.ts`), shuts with the bar, and gives the focus back to the **?** where it was in the box or nowhere; its numbers are the constants' and the settings' (`HOLD_MOST_MS`, `PRESS_MS`, `GUARD_MS`, `ROUND_MS`, `EDGES`, `shownPercent`, `messagesStay`) | `on` |
| `Tagged` | `toasttagged.tsx` | the parts of `tTags` drawn as elements (`<b>`, `<i>`, `<code>`, `<br>`, a copy pair for a code); a card's text and the help's | `parts` |
| `watchOver` | `toastover.ts` | keeps the column's element where it belongs among the boxes (outside `#page-root`, in the topmost modal dialog while one is open) and steps it aside for a question box | `box` |
| `CHARS_PER_SECOND`, `READING_LEAST_MS`, `READING_MOST_MS`, `FRACTIONS`, `DURATIONS`, `SHOWN_PERCENTS` and the named times and sizes of the column | `toastconst.ts` | the reading speeds and the bounds of the reading time; the times (5 s, 10 s, 15 s, 0.5 s, 1 s, 0.25 s) and sizes (`GAP`, `STEP`, `EDGES`, `HELP_ROOM`) of the column; `FRACTIONS`, which a test may set; the durations the style sheet shares | – |
| `TOAST_KINDS`, `kindOf`, `timesOut` | `toastkinds.ts` | the five kinds of message in their order; a name as a kind, info where none; whether a kind has a time | `kind` |
| `ToastCard` | `toastcard.tsx` | a message's card: when it came, its title, its text with its tags and copy icons, its buttons and links, × and the focus handed on as it goes, the time line along its foot | `entry`, `message`, `at` |
| `PileFront` | `pilefront.tsx` | a card's wrapper: the card, its bar and the frames of the hidden cards ("The column") | `behind`, `card`, `bar` |
| `PileFrames` | `pileframes.tsx` | the layer behind a front element and its two frames, a frame with a kind's left mark for each element hidden behind it (`.toast-shadow`, `.toast-strip`); `PileFront` and `SheetWait` draw it, and the layout (steps `--s1`, `--s2`, the layer's place) is the caller's CSS | `behind` |
| `SheetWait` | `sheetwait.tsx` | what the connect page's open sheet shows while others wait behind it (AP AppPages v2.2, Block 33): `PileFrames` for each that waits, two at most, behind the sheet's opaque card (`.sheet-card`, in the dialog's flow), so that only their 6 and 12 px steps show, above it and to its right, in 12 px of the dialog's own padding that the dialog takes as a sheet joins (12 px wider where its maximum width allows, else the text column is 12 px narrower); they pulse once as an ask joins the queue and not where less motion is asked for; and a line that says how many, a polite status that is in the tree while it is empty; the page's queue (`ui/src/connect/queue.ts`) gives the sheets' part (`sheets.tsx`), which draws it into each sheet, the id of the open sheet, the count and the number of asks that have joined; `sheets.tsx` makes the text (AP AppPages v2.2, Block 34) | `n`, `text`, `joined` |
| `ToastBar`, `words` | `toastbar.tsx` | the bar under the front card: the help **?**, the counts per kind, "send to the back" or Clear all, and the toggle | – |
| `ToastSign` | `toastsign.tsx` | the sign of a kind, drawn as elements | `kind` |
| `mountToasts` | `toasts.tsx` | the column of the cards, drawn into `#toasts` once, on both pages | – |
| `Problems` | `problems.tsx` | the problem list, entries under entries, an item with an action a button | `entries`, `label`, `ok` (the green check's label where nothing is wrong), `always` (the list there where nothing is wrong too; where `ok` is given, its summary the green check and `ok` a line of its list), `lead` (drawn first in the summary, a sign of the place's own state), `head` (drawn first in the list, items that act on the place or a row of its own state), `onClick`, `onOpen`, `onClose` (as `Dropdown`'s); an entry's `tail` is drawn after its name (a sign of its state where its icon says what it is) |
| `KindIcons`, `problemKinds`, `kindsLabel`, `entryItems` | `problems.tsx` | the kinds' icons of entries without the list; an entry's items, those of the entries under it too; the kinds themselves, to know whether there are any; the label naming the kinds among items in an order of kinds, "" for none | `entries`, `skip`; `entries`, `skip`; `items`, `kinds` |
| `OkPill` | `problems.tsx` | the green check in a list's place | `label` |
| `useHelp` | `help.tsx` | a setting's or a group's help as a pair, the button and its explanation of an id of their own (`help-<key>-…`), which a field's row, a switch and a group of My profile draw where each belongs | `help` (the key), `label` (the name the button is named after); gives `button`, `text` |
| `HelpButton`, `HelpText` | `help.tsx` | a setting's help (`helpParts`): the question mark that shows and hides its explanation (with `box`, a `HelpFloat` of the caller's `open`, `toggle` (given the click), `buttonRef`, `title`, `cls` and `inert`, it opens that box instead, as the messages' bar's **?** does: `aria-haspopup="dialog"`, `key` not read), `help.<key>` of the texts, shown by its key wherever it is drawn again, in the page's one set of keys shown, a host the web page registers (`helpHost` of `help.tsx`, with `helpOpen` of `app.js`), the parts drawn again by a signal of their own, so a key is drawn by one side only; `Field` and `Switch` draw both from their `help` | `help` (the key), `id` (the explanation's, which the button controls), `label` (the setting's name), `box`; `help`, `id` |
| `Field` | `field.tsx` | a label and its control, `.field` or `.field.wide` (`fieldRow`); with `limit`, what the field takes, said in amber just before the control while a value is refused, the box outlined in red and the limit its description (`TextField` and `NumberField` mark their input for it; a control of the caller's inside a `Field` with a limit has no marking of its own yet) | `label`, `group` (the control is a group of its own, which a label element cannot be for: the words take the id `<id>-label`, which names it), `id`, `wide`, `unit`, `hint`, `hintId` (the hint's id, which a `Select` names as its description), `help` (the key of the setting's help: its button after the label, its explanation under the control), `cls` (classes the row adds, a capability's `needs-…`), `labelCls` (the label's class, `action-title` for a row's title in bold: Maintenance's settings; `Select` passes it on), `limit` (`{ text, over, cls }`: the text, whether the value is refused, the line's class beside `field-limit`; in the unit's line where there is one, else on a line of its own above the box), `draft`, `show`, `words` (`{ text, take }`: the keys of the "changed meanwhile" notice's text, with `{value}`, and of its button, where the stored value is not the server's: the connect page's `connect.keptMeanwhile`, `connect.takeKept`), the control as children |
| `TextField` | `field.tsx` | a row with a text input that shows a stored text, from its draft, or a free text (a name offered) by `value` and `set`, or, with neither, a field not controlled that its caller reads through `inputRef` (the sign-in card's, UiParts D210); with `row={false}` the input alone, standing in a tile's head (the log's search), as plain as written: `aria` its name for a screen reader, no name, `autocomplete` or `spellcheck` of its own | `label`, `id`, `name`, `draft` and `show`, or `value` and `set`, or `inputRef` alone; `wide` (on by default), `unit`, `hint`, `help`, `cls`, `limit`, `placeholder`, `type` (`password` too, by `value` and `set` or not controlled, never a draft; `search`), `words` (as `Field`'s), `autocomplete`, `inputMode` and `autocapitalize` (an address's: `url`, `none`), `inputCls` (the input's class, `mono` for a key), `maxLength`, `pattern`, `required`, `disabled`, `inputRef`, `row`, `aria`, `describedBy` (the ids of a note the caller draws under the row that describes the input: a target's field warned of) |
| `NameField`, `useLabels` | `names.tsx` | a name's text field (a `TextField` with its draft) with, under it, the globe button "Translations: n of m" and, while it is open, one row per language `labels.languages` lists (AP Apartments v1.4, Block 6, D20-A): the language's code before a text field, and where a label is stored a **Delete** button, which asks first, a warning `Question` under the button. The name input itself edits the stored name (`stored_name`); there is no row for the label of no language (`default`), which stays the API's. The globe is hidden while the list is empty, for a user without the target's label capability and for a target that has no labels (a room's virtual wall thermostat, the owner's role); the list is `me.label_languages` (`GET /api/v1/me`), so that a user who may rename but not read the settings has it. A target's labels are read by `GET …/labels` once, as its field is first drawn, so that n is known, and again after a write; a poll reads nothing. The rows' texts are a draft of their own, kept in the form with the name's (`useDraft`, `form.place("labels")`), and the form's own save writes the changed rows after the name, each a `PUT …/labels/{lang}` (`labels.save()`, whose text the form's result line says); a row emptied is refused in place (`names.rowEmpty`) and keeps Save off (`labels.invalid`), a label being removed by its delete button alone; a row with a change keeps the rows open. The list's narrowing deletes nothing: the labels of a language no longer listed stay stored and still resolve, and the field shows no row for them. `useLabels(form, target)` is called with the form, and with `{ path, cap }` for the target or `null`; its `changed`, `invalid` and `taker` go to the form's `track`, Save's `off` and `form.track`'s drafts. The rows are not a `Picker`: there is one per listed language, so no language is chosen | `labels` (from `useLabels`), `label`, `id`, `name`, `draft`, `help`, `cls`, `maxLength`, `required`, `placeholder`, `disabled`, `hint`, `limit` (as `TextField`'s) |
| `NumberField`, `numberNorm` | `field.tsx` | a number input that shows a stored number (`numberInput`), its draft the input's text, "" for none, or a free number (a time) by `value` and `set`; with `row={false}` the input alone, in a row of the caller's, which draws its notice (`Meanwhile`); how such a draft compares, as a number | `label`, `id`, `name`, `min`, `max`, `step`, `draft` and `show`, or `value` and `set`; `aria` (its name where no label names it), `disabled`, `inputMode` (the keyboard a phone offers: `numeric` for the reboot's delay), `inputRef`, `onChange` (told of the value as the field is left changed: My settings' poll, saved then), `row`, and a row's `wide`, `unit`, `hint`, `help`, `cls`, `limit`, `describedBy` (as `TextField`'s); `v` |
| `Select` | `field.tsx` | a row with a select, its options (`SelectOption`) each kept while it is the same; with `row={false}` the select alone, in a row of the caller's, which draws its notice, or standing in a tile's head (the log's choices) | `label`, `id`, `name`, `options` (`[value, label, disabled]` or `{ group, options }`), `value` and `onChange`, or `draft` and `show`; `words` (`{ text, take }`: the keys of the "changed meanwhile" notice's text, with `{value}`, and of its button, where the stored value is not the server's: the connect page's `connect.keptMeanwhile`, `connect.takeKept`), `row`, `wide`, `unit`, `hint`, `hintId` (the hint's id, which the select names as its description: the update channel's note, which changes with the choice), `help`, `cls`, `disabled`, `before` (between the label with its help and the select: a drawing's preview), `after` (after the select in its row: the language's note of a machine translation); without a row `aria` (its name for a screen reader) and `selectCls` (its own class, `hidden` for a choice left out); `describedBy` (as `TextField`'s, beside the hint) |
| `RoomChoice`, `roomChosen`, `roomValid`, `NEW_ROOM` | `roomchoice.tsx` | the choice of the room a device goes into: a `Select` with a last entry **New room…** (`NEW_ROOM`, which no room's id is) that shows a `TextField` for the new room's name, at most `NAME_BYTES` bytes, the next control, the focus left on the select; `roomChosen` gives what `PUT …/devices/{rf}` takes, `room_id` or `room_name`, `roomValid` whether it can be sent | `label`, `id` (the field's with `-new`), `name`, `help`, `cls` (both rows'), `wide`, `rooms` (`[id, name]`, undefined while not read: nothing to choose), `draft` or `value` and `onChange`, `newName` (`value` and `set`, a draft fits) |
| `StepSelect`, `stepOf` | `steps.tsx` | a setting's row with its list of steps, saved at once (`useSetRow`; AP ServerLimits v1.1, D14-A): **Default** first, named with its value and sent as null, then the steps and a stored value that is none of them, named by one rule (`durationLabel`, `daysLabel`); the steps the server would refuse off, the default too, by `allowed`, read at each drawing, so that a closed list the arrow keys move skips them; the line under it, which the list names as its description; read-only where the setting's `fixed_by` names what decides it; disabled until the setting is read (`useSetRow`'s `unread`); the row's line, and its question where a choice asks first (the Limits card's rows, the Cube intervals); a choice as it is saved, a step, null for the default, NaN for no choice | `id` (the list's; its hint's with `-text`, its line's with `-msg`), `title`, `cls` (the row's), `setting` (as the API gives it, null before it is read), `read` (its values in the list's unit), `steps`, `kind` (`duration`, in seconds, or `days`), `zero` (the row's word for 0: Off, Forever), `allowed(n)`, `hint`, `save(n \| null)`, `line`, `failed`, `ask` (`{ held, when(n \| null), text(value), yes, kind }`); `choice` |
| `DateTime` | `field.tsx` | a date and time field (`datetime-local`), its value as the input takes it; with a limit, the limit's line before it and the field marked while the value is refused, as a number field's | `value`, `set`, `id`, `cls`, `step`, `required`, `disabled`, `inputRef`, `limit` (needs `id`) |
| `localOf`, `isoOf` | `time.ts` | a `DateTime`'s value and the API's time as each other, for a field that shows a stored end and sends it (a user's end); the draft compares the field's minute, all it holds | `iso`; `local` |
| `fmtLocal` | `time.ts` | a stay's local date-time (`YYYY-MM-DDTHH:MM`, in its apartment's zone) as date and time in the page's language, the hour of 24, the digits as given and shifted by no zone (My stays, the home screen's next stay) | `local` |
| `fmtWhen` | `time.ts` | an API time as date and time in the page's language, the hour of 24 (a backup's time, a device's in Notifications, a message's) | `iso` |
| `fmtShortTime` | `time.ts` | an instant (ms) as day, month and time in the page's language, the hour of 24 (a badge's "since", a time in a notice); the plain scripts call `MassimoParts.fmtShortTime` | `ms` |
| `minuteNow`, `windowNow`, `clockTick`, `holdClock` | `clock.ts` | the page's clock as signals, raised by its timer: the minute an age follows and an open window's next time; it touches no global of the web page, so the connect page's bundle can take it (`data.ts` is the web page's) | — |
| `durationLabel`, `daysLabel`, `parseGoDuration`, `apiDurationLabel` | `duration.ts` | how long a setting lasts, as a list of steps names it, by one rule in the page's short units (`fmtUnit`; AP ServerLimits v1.1, D13-A): seconds under a minute, minutes under an hour, hours up to and including 48 hours, days up to 366 days, years beyond, a value not whole in its unit with the units below it ("1 hr, 30 min", "2 days, 2 hr"); a count of days in days up to 366, then in years; 0 the row's word; a duration as the API writes it ("1h30m") in seconds, NaN for none, and named by the same rule, a text that is none as it is (`MassimoParts.apiDuration`, a refusal's durations in `refusalText` of `app.js`) | `sec`, `zero`; `days`, `zero`; `text`; `text` |
| `Switch` | `field.tsx` | a checkbox drawn as a switch (`switchEl`), in its own row with its help where asked (`fieldRow` without a label) | `name`, `label`, `checked` and `onChange`, or `draft` and `show`; `words` (`{ text, take }`: the keys of the "changed meanwhile" notice's text, with `{value}`, and of its button, where the stored value is not the server's: the connect page's `connect.keptMeanwhile`, `connect.takeKept`), `row`, `help`, `rowCls` (classes its own row adds, a capability's `needs-…`), `cls` (the switch's classes), `id`, `disabled`, `title`, `aria` (its name where `label` is empty, which draws no text: My settings' "only on this device"), `data` (the checkbox's `data-` attributes), `badge` (inside the switch after its label, a capability's state), `inputRef` (the checkbox's, which a question's `useSetRow` gives the focus back to), children after the switch |
| `Choices` | `choices.tsx` | a choice of several among a list: a group of switches under its heading, All and None as buttons where asked (the configuration's Copy tab), under a legend (an integration's maximum) or without a heading (a role's capabilities, Capabilities for every role), or of checkboxes, All a checkbox first (`look` `check`, the House panel); an option locked shows whether it is chosen and is off (the owner's set, a capability while its request runs), an option held shows chosen and is off whatever is chosen, its why in a badge, and All chooses it not (a capability another chosen one includes) | `title`, `legend` (a fieldset under it), `label` (the group's name for a screen reader), `id`, `cls` (a class the group adds, `cap-grid`, `integration-caps`), `options` (`[value, label, disabled, { title, badge, lock, held }]`, the last for switches alone, `held` the why), `chosen`, `set(chosen)`, `all` (`{ all, none }`, their labels, `none` left out for All alone), `empty` (said where there is no option), `look` (`switch`, the default, or `check`) |
| `ChoiceGroup` | `choices.tsx` | the frame of a choice of several drawn as switches, which `Choices` is drawn with and a region uses where each switch is a part of its own (Capabilities for every role, each switch saved at once) | `id`, `cls`, `label` (the group's name for a screen reader), `legend` (a fieldset under it), `head`, the switches as children |
| `Tabs` | `tabs.tsx` | a row of tabs: a tab list of buttons, each with its key in `data-tab`, the one shown active and selected, a `mark` drawn inside it after its label (the connect page's "changed here" disk and Login's dot), its `id` and the `aria-controls` of the panel it controls, and what follows the list (a close button); a tab marked `off` is unavailable, greyed with `aria-disabled`, and a click, a tap, Enter or Space on it picks nothing and shows `why` in a tip under it (`useTipOn`; a room's configuration without an RT or WT) | `cls` (the row's class), `listCls`, `label` (the list's name), `tabs` (`{ key, label, cls, off, id, controls, mark }`), `current`, `onPick(key)`, `why`, `tabCls` (the button's class, `tab` where not given; the connect page's `page-link server-tab`), `currentCls` (the shown one's, `active`; `current` there), `labelCls` (wraps each label in a span of that class: `page-link-label`), children after the list |
| `Stepper` | `field.tsx` | a number field between − and +, the step within its range; its buttons are named for a temperature, half a degree less and more, and the first user of another unit adds their names | `value`, `set`, `min`, `max`, `step`, `id` and `cls` of the field, `hidden` (the whole kept in its place unseen), `disabled` (the field and its buttons off, the field no part of its form's check: one hidden with a value off its step), children after the + (a unit) |
| `useDraft`, `Meanwhile` | `field.tsx` | a field that shows stored data keeps a draft: untouched it follows, changed it says "changed meanwhile" with Take theirs (D59-A); with a place, a form's (`useForm`), the draft is kept there | `stored`, `norm`, `place`; gives `value`, `stored`, `set`, `changed`, `meanwhile`, `take`; `draft`, `show` |
| `SaveButton` | `field.tsx` | a form's Save by its state, as `FormFooter` draws it, for a Save that stands elsewhere (the scheme editor's Save as, inline with the name) | `label`, `look`, `busy`, `off`, `type` (submit unless given), `onClick`, `buttonRef` (where a question floats from the button) |
| `FormFooter` | `field.tsx` | a form's row of actions (the plain `formFooter` is gone with its last user, the connect page's Connection form); with `look`, Save shows the form's state | `submit`, `busy`, `off`, `cancel` (its button of the class `form-cancel`, as the plain footer's), `cancelOff` (Cancel off, as `off` turns the submit button: Connection's, while the form holds what is kept), `cancelLabel`, `reset` (Reset, of the class `form-reset`, one fixed class per footer button as Cancel's `form-cancel`, off while clean), `look` (a `FormLook` of `useForm`), `held` (Reset, Cancel and Save off while what a question of the form asked is being sent), `submitRef` (the submit button, for a question that floats from it), `extra`, `after` (after the submit button: My profile's ⓘ) |
| `useForm` | `forms.ts` | a settings form that keeps its changes until they are saved or reset, kept by a key the region chooses beyond the part, and its state: clean, changed, unsaved (the focus left it, it was taken away, or a minute passed since the last change), saving, failed, saved | `key`, `name` (a text key and its arguments, naming it in the problem list), `open` (shows it and calls `focusForm`); gives `look`, `props` (the form element's), `place(field)` (for `useDraft`; its `known()` the stored value its draft holds, undefined before it has one), `track(changed, drafts)` (after the fields, at each drawing), `save(fn)`, `reset()` |
| `hasChanges` | `forms.ts` | whether a form, or one under it, has changes not saved: changed, saving, unsaved or failed (a row shown while it holds such a form, otherwise for expert mode alone) | `key` |
| `isSaving` | `forms.ts` | whether a form's save is under way, for what stands beside the form: its box is then not closed, nor another opened beside it (a key's and an identity's Change…) | the form's key |
| `unsavedItems`, `focusForm`, `forgetForms` | `forms.ts` | the unsaved and the failed forms as items of `Problems`, the disk naming the form, a click opening it (the registry they come from, a signal inside `forms.ts`, holds the forms merely changed too, for the question on leaving the page); the focus put into a form once it is shown; a form's drafts forgotten, what it belongs to gone, or all at a sign-out (`MassimoParts.signedOut`, `logout` of `login.js`) | `key` (that form's and those under it, `key:…`); `key`; `key` ("" for all) |
| `unsavedTone` | `forms.ts` | the worse state of the unsaved and the failed forms under keys, as their disks show it: `bad` after a failed save, else `warn`, else ""; a section's pill and ☰'s mark | `keys` |
| `changedItems`, `leaveForms` | `forms.ts` | every form with changes not saved, the merely changed and the saving ones too, as `unsavedItems` draws them: what leaving the page drops; every changed form counted as left, unsaved, at an attempt to leave the page | – |
| `FormsDialog` | `dialog.tsx` | a modal `<dialog>` that lists forms with changes, each a button that closes it and opens its form, with a button that stays (Escape too, and any close without a button of its own) and one that goes on, of the classes `dialog-stay` and `dialog-go` in every use; the focus on the one that stays, given back where it was when it closes | `shown`, `title`, `text`, `forms` (items, as `changedItems` gives them), `stay` (its label), `onStay`, `go` (`{ label, onGo }`, none without) |
| `ConfirmBox`, `Kind`, `ButtonType`, `ButtonColour`, `Answer` | `question.tsx` | the box of a confirmation, a `Float` under a button, shown while it is drawn (AP Dropdowns v1.2, Block 4; the example below the table): the mark of its `kind` (none for `normal`, an amber triangle for `warning`, a red cross for `error`), the text, the children, then the `answers` in the box's foot, in their order, the escape button first (the type requires it, as nothing else would close the box). Each answer has a `type`: `default`, which gets the focus as the box comes, so that Enter presses it, unless the focus is by then on something other than the button, what is in the box or what had it as the question was asked (`from`), so that a question that comes late takes it from no field the user has gone to; `escape`, which Escape, a click outside and a change of page press (`press(false)`, the focus left where it went); or `normal`, where none is given. And a `colour`: `normal` (white), `warning` (amber) or `default` (the accent); where none is given, white, but for the default answer, amber on a warning and the accent otherwise. Neither a held-down Enter nor the second click of a double click presses an answer. A `warning` and an `error` are named for a screen reader with their kind first, "Warning:" or "Error:" (`question.kindWarning`, `question.kindError`), from an element that is not drawn and stands after the text, which the box's `aria-labelledby` names before the text's own element; a `normal` one is named by its text. `Question` is the box with Cancel and Yes; a box with other answers draws this one (the password that could not be checked) | `button` (a ref), `from` (an element), `align` (`Float`'s), `kind`, `text`, `answers`, `held` (a sign-out alone closes it), `stay` (the focus stays where it was), `focusNo` (the escape answer has the focus as the box comes, in the default one's place; D14-A), `step`, `boxRef`, `cls`, `textCls`, the children; an `Answer`: `label`, `cls` (names it, one of its own in the box), `type`, `colour`, `press(clicked)`, `off`, `busy` (where not off too, it keeps the focus and a press does nothing), `described` (by the box's text) |
| `Question` | `question.tsx` | the question before an action, a `ConfirmBox` under the button that asked, which stays where it is (AP Dropdowns v1.0, Block 3, D3-C; "Questions before an action"): the text, then the children where given, then Cancel, the escape button, white, and Yes, the default button, amber on a warning and the accent otherwise. The caller draws it beside its button while it asks: `{ask.asking && <Question ask={ask} kind="warning" text={…} yes={…} onYes={…} />}`. Yes (`.confirm-yes`) gets the focus as it comes (by `ConfirmBox`'s rule), so that Enter presses it; Cancel (`.confirm-no`) is also what Escape, a click outside, a change of page, a sign-out and another box opening do, and what the app's Back does (the box closes, the panel under it staying; D3-A). `no` labels that button where "Cancel" is not the word ("Stay", D4-A); `focusNo` gives it the focus as the box comes, in Yes's place, for a question whose Yes is not to be pressed by an Enter (D14-A). `onYes` returns the request's promise and takes the question back (`ask.done`) once answered; meanwhile both answers are off, a sign-out alone closes the box, and the caller keeps the other buttons of its form off by `ask.sending.busy`. With `stay` the focus stays where it was: on a list whose choice the question follows as the arrow keys move through it (the Limits card's log), Cancel and Yes reached by Tab. `step` names the question where one box asks more than one in turn (a repair's warning, then its confirmation): the focus goes to Yes at each. The children are content between the text and the answers, such as a read-only list of what the action would end | `ask` (what `useAsk` gives), `kind` (`"normal"` where not given, `"warning"`, `"error"`), `align` (`Float`'s), `text`, `yes`, `no` (the escape button's label, Cancel where not given), `focusNo`, `onYes`, `stay`, `off` (Yes off while what it waits for runs: the row's own save), `step`, `cls` (added to `float confirm-box`), the children |
| `useAsk` | `question.tsx` | the state of a button that asks before it acts (`Question`): `ask` shows the question, keeping in `from` what has the focus then, `done` takes it back, the focus on the button (`ref`) in the drawing's own turn (a layout effect), or with `done(false)` left where it is; `sending` is the request Yes sends (`useBusy`); with `held`, whether it asks is a store's live state, which the store takes back where what it asked about changed and at a sign-out (a part drawn once for the page's life: Software update, Maintenance); a question the store takes back while the focus is in its box (`box`) gives it back to the button, or to the row where the button cannot take it, in the same turn | `held` (`{ asking }`); gives `asking`, `ask`, `done`, `sending`, `ref`, `row` (the row of the caller's, which holds the focus with `tabindex` -1 until it leaves, where the button cannot), `box`, `from` |
| `useAskWhat` | `question.tsx` | the one question a part with several actions asks (AP Dropdowns v1.3, Block 13): a `useAsk` and what it asks, `asks(which)` setting what and asking in one step, so that a Yes acts on what the question named, never on a toggle read when it is pressed, and a choice made while a question is shown replaces it; what is kept in state, so that it draws again (a ref would not); adopted by a role's panel, a user's panel and a Cube's menu (`useCubeAsk`) | `first` (what the question is of before one is asked); gives `ask` (a `useAsk`), `what`, `asks(which)` |
| `useBusy`, `busyProps` | `question.tsx` | a button's request under way: busy, off, `aria-busy` (`whileBusy`, `setBusy`); with an epoch, a request belongs to the epoch it ran in, the button ready again in a later one (the sign-in card's opening) | `useBusy(epoch)`, `run(fn)`; `busyProps(cls, busy, off)` |
| `useSetAtOnce` | `question.tsx` | a setting saved at once, a switch without a Save: the user's choice shown while its request runs, the control on so that the focus stays on it, a change meanwhile sending nothing and drawn back, then what is stored, the old value where it was refused (a capability for every role, an integration's Enabled and its heating units' switch; for one read after it is drawn, `useSetOnceRead`) | `stored`; gives `value`, `busy`, `set(v, fn)` |
| `useSetOnceRead` | `question.tsx` | `useSetAtOnce` for a setting whose stored value is read after its control is drawn: unread until a read has given it, the control disabled meanwhile (the password sign-in, the password fields' eye, whether integrations may ask; through `useSetRow`, the announcement, and through `StepSelect` the Cube intervals and the Limits card's rows) | `stored` (null until read), `blank` (what the control shows meanwhile); gives what `useSetAtOnce` gives and `unread` |
| `useSetRow`, `RowLine`, `RowAsk` | `question.tsx` | a row whose control saves its choice at once (`useSetAtOnce`; AP ServerLimits v1.1, D18-A), giving each place of the row what it draws: the control its value, change and ref; the line, "Saved: {value}." with the choice as `named` names it, or `failed`'s text of the error, each with its × and, the success, its time (`ResultLine`), each try starting with the line empty; with `ask`, a `Question`'s properties while a choice asks first, under the control, which keeps the focus; Cancel, Escape or a click outside leaves the value as it was; the line kept by the row's store (`RowLine`), which says there too that a read failed and takes it back as its page is shown again and at a sign-out; until a read has given the stored value, `blank` shown and the control disabled (`useSetOnceRead`'s `unread`) (a `StepSelect`, the announcement on the LAN) | `stored` (null until read), `save(v)` (fails with the error), `{ blank, line, named, failed, ask }`; gives `value`, `change`, `ref`, `row`, `line`, `question`, `unread`; `get()`, `set(res)`; `held`, `when(v)`, `text(v)`, `yes`, `kind` (`Question`'s) |
| `BusyButton` | `question.tsx` | a button that sends a request and turns until its answer (`useBusy`, `busyProps`), a click meanwhile sending nothing | `id`, `cls`, `label`, `run`, `aria` (its name where the text is not enough), `off` (kept off: a request that may not be sent now), `data` (its `data-` attributes: a Link button's provider), `epoch` (`useBusy`'s: the sign-in card's opening) |
| `PageModal` | `dialog.tsx` | `Modal`'s twin for a form a password manager fills (the password asked again), modal in look and behaviour but not in the browser's top layer, which would hide and block the icon and the entries its extension adds to the body: a `<dialog>` opened with `show()` (`dialog.page-modal`, fixed in the middle of the window, scrolling inside where it is taller, z-index 1001), a backdrop element under it (`.page-backdrop`, the dim of `dialog::backdrop`, z-index 1000, which a click leaves alone and which takes no focus), the page's own content (`#page-root`, never the body) inert while it shows, `role="dialog"` and `aria-modal`; what `Modal` does it does: on the stack of Back (`joinDialog`), the focus on `focusRef`'s element and given back to where it was, `held` (Escape and Back leave it open), `onClose` once, a late close event unheard; Escape is heard on the page (a `show()` dialog gets no `cancel` event for it), from the box or from no field at all, never from a node an extension added to the body, for the topmost box alone (`onTopPopup`, and none while a modal dialog of the top layer is open over it), and every Escape so answered is kept from being a close request too; the browser's own close requests, the Back of a phone's browser among them, it takes by `closedby="closerequest"`, as `cancel` and `close`; a click on the backdrop is one on the box for the boxes under it (`joinDialog`'s `backdrop`); where a modal dialog of the top layer is open already, or the page has no `#page-root` or the browser no `inert`, it is opened as `Modal` is, in the top layer | as `Modal` |
| `Modal` | `dialog.tsx` | a modal `<dialog>` whose content is its caller's, open while `shown` and on `popup.ts`'s stack then (`joinDialog`), so that the app's Back closes it as Escape does, a `held` one staying, the focus on `focusRef`'s element as it opens, else where the browser puts it, given back where it was when it closes; a close of the browser's, Escape among it, runs `onClose`, and while `held` (a request under way) Escape leaves it open and a close all the same opens it again (a server backup's restore) | `shown`, `title` (its heading, which names it), `cls`, `held`, `focusRef`, `onClose` |
| `askPassword`, `closeAsk` | `passwordask.tsx` | the password asked again (AP KeyLife v1.3, Block 9): for a refusal `403 password_needed` that `api()` and `apiRaw()` of `app.js` meet, a `PageModal` (`dialog.password-ask`) drawn into `#password-ask` at the first ask, by the refusal's `way`, the bodies of `password`, `provider` and `none` leading with one line of their own, `p.password-ask-lead`, "This change requires your authorization." (`passwordAsk.lead`), outside the `p.password-ask-text` under it, which holds its one key's text alone, and the bodies of `first` and `code` and the second step's form drawing none (AP Dropdowns v1.4, Block 16): `password`, the user's password (`PasswordField`), a wrong one said in the dialog (`login.wrong`; with the password sign-in off, `passwordAsk.wrongOrOld`, that one of the old kind is changed in My profile first), kept in the field, masked by the submit's capture listener and selected (a wrong password, or the one whose code's step ended; AP AppPages v1.4, Block 16), whose proof (`signIn` with the purpose proof) sends the change once more with `X-Massimo-Password-Proof`; `first`, the server's first password (`NewPassword` with its suggestion), set by `PUT …/me/profile` (`index.ts`) and then proved, a failed sign-in after a set password tried again alone; `provider`, a sign-in through each provider the user has an account at, which leaves the page and comes back signed in anew, the change to be made again, in the app the line to sign out and in again; `none`, who can give the user a password, a manager or `massimo user passwd` on the box; the focus on the field of `password`, `first` and `code` as the box is drawn (a layout effect, not a frame later); Cancel, Escape and a sign-out (`closeAsk`, `MassimoParts.signedOut`) answer none, and the change fails with the refusal's text; one ask at a time, a second waiting for the first; what it asks of its page goes through a host (`host.ts`, "How the page is built"); `MassimoParts.askPassword`, on the web page and, with the page's own host, on the apps' connect page | `params` (`{ user, way }`), `host` (the connect page's) |
| `askCode` | `passwordask.tsx` | the code of a second factor asked in the same dialog (`dialog.password-ask`, AP SecondFactor v1.4, Block 6), for a sign-in with no place of its own for it, the current password of one's own change (`currentPassword` of `login.js`): `MassimoParts.askCode`, answering what the code gave, null for Cancel, Escape and a sign-out | `step` (the pending step) |
| `SignInForm` | `signinform.tsx` | the password way's form of the sign-in card (AP AppPages v2.2, Block 31): `form#login-form` with the name and the password with its eye, the line that says how it went, a state or what went wrong, and Sign in, its ids `login-user`, `login-password` and `login-error`; fields not controlled, read at the submit (the name trimmed), a submit while busy or off doing nothing, as last drawn, the caller's `useBusy` stopping a second one in the same task; the buttons given in its slots are `type="button"`; it knows nothing of sessions and reaches no state of its page: its caller empties the fields through the refs it holds and gives the focus | `hidden`, `busy`, `off`, `said`, `reset` (hides the eye), `userRef`, `passRef`, `onSubmit(user, password)`; `lead`, `cancel`, `after`, the children |
| `StepForm`, `codeWait`, `stepTitle` | `second.tsx` | the steps of a sign-in (AP SecondFactor v1.14, Blocks 6 and 18): `codeWait` makes the wait for a pending step, which follows the server from step to step and settles once, passed with the server's last answer, ended with why (too many wrong codes, too late) or left (Back, Cancel, the card or dialog closed), a session that comes after it, or one held while codes show, ended at the server; `StepForm` is the form of the step: the factor's code or a recovery code in one field (`autocomplete="one-time-code"`), the one-time code after a reset, a new password or one-time codes, or the setup of a factor, now or later, with the reset that led there; at the factor's code, where the step offers it and the host has `askManager`, the button Ask a manager to reset my factor, which gives the same line whoever is reached (AP Mail v1.0, Block 8); then the recovery codes and the new one-time code until each is kept; the sign-in card's (`signin/`) and the password dialog's; `stepTitle` is the title a step has of its own | `wait`, `id` (the first field's), `submit`, `cancel` (the buttons' labels), `onCancel`; `step` |
| `Secret`, `RecoveryCodes`, `Enrol` | `factor.tsx` | a new secret of a second factor, as a QR code, as text that copies and as an `otpauth` link; the recovery codes, shown once, with Copy and I have kept them; and `Enrol`, the secret with the field for its first code and the choice to end the other sessions and keys (My profile's `Factor`, `StepForm`'s setup, the unlock dialog) | `secret`, `id`, `top` (the line above, for the focus); `codes`, `endFailed`, `done`; `id`, `secret`, `send`, `onCancel` |
| `NewCode` | `setupcode.tsx` | a one-time code shown the one time the server gives it, with the time it ends, Copy and I have kept it | `code`, `until`, `text` (whose it is, in place of the line for one's own), `done`, `quiet` (takes no focus) |
| `useAffected` | `affected.tsx` | a change that makes users need a second factor: `send` sends it, asks what the server asks first, in the sign-in region's dialog for oneself (`dialogs`) and in a `Question` naming the others, and fails it as `Cancelled` (`action.ts`), which says nothing, where either is called off; `question` is drawn beside the control | `from` (the element the question floats from) |
| `startedAt`, `followStart`, `serverBack` | `restart.ts` | the page following the server through a restart (Maintenance's Restart the server, a server backup's restore): the server's start from `/healthz`, which needs no sign-in, read before the request; then read every 2 s until it is another, when `back` runs and the data are read and the stream opened again (`serverBack`), or after `until` `lost`; a sign-out ends it, and so does the function it returns | –; `before`, `until`, `back(now)`, `lost`; – |
| `burstReader` | `burst.ts` | one read for a burst of the stream's events: a read in flight and at most one more after it, which reads what the events meanwhile asked for, none asked for in the session before (the parts that follow the server while shown) | `read(what)`, the reads by name; gives `ask(...what)` |
| `sharedReader` | `burst.ts` | one read where several loads ask for the same: a load that reads only what the page does not hold takes the read under way instead of asking again, never one of the session before, whichever of their requests is answered first; a showing or a change reads anew, and after a write `forget` leaves no read under way to be taken (the roles, for the roles card and the user list's role choice; a Cube's backups and its devices; the kinds of server backup target; the plain scripts', as `MassimoParts.sharedReader`: a device's detail, a Cube's daylight-saving rules and the sign-in providers) | `read(key)`, which reads and keeps what it read, or answers it; gives `fresh(key)`, `take(key)`, `forget()` |
| `session`, `stillSession`, `newSession` | `session.ts` | the session's number, raised by `MassimoParts.signedOut` before anything is forgotten: a store takes it before an await and drops the answer, its message and its next timer where it changed; `actionRunner`'s `bound` does so for a runner, and a plain load takes it as `MassimoParts.session()` | –; `n`; – |
| `me`, `own` | `me.ts` | who the page is signed in as, `state.me` underneath (`shared/data.ts`), which `applyCaps` of `login.js` writes at every read of it, null from a sign-out on; the token it is signed in with, by which a user's sessions say "this device" and "its key" | — |
| `can`, `isMe`, `canManageUsersOf`, `systemOf`, `settingsPageOf`, `profileOf` | `me.ts` | what who is in may do, the rules of `login.js` (`hasCap`, `isSelf`, `canManageUsers`, `hasSystem`, `hasSettingsPage`) line for line, and whether My profile is there for them (a user alone), nobody known answering as `hasCap` does: a drawing that asks follows who is in, a handler asks at that moment | `c` or `name`, and `m` (who is in by default) |
| `ownerOf` | `me.ts` | whether who is in passes a route of the owner's alone (`capOwner` of `auth.go`): everyone outside users mode, else a user of the role owner not through an integration's key; the server backups' keys | `m` (who is in by default) |
| `keptOpen`, `askOwner`, `takeAsker` | `owner.ts` | the ways to the first owner: whether the server is kept open, from who is in, for every place that asks; askOwner opens the sign-in card with the first owner's form and keeps the control that asked, which the card gives the focus back to (the banner, ☰, Users) | `m`, `from` |
| `firstOwnerOf` | `me.ts` | whether the first owner can be created from here: an open server, which has a store, where who is in says `setup`; the sign-in card asks for the owner by it where the server is not kept open | `m` |
| `whoOf`, `Who` | `me.ts` | who is in in the page's words, for the personal page's row, ☰'s Sign out and Personal settings' tooltip and the question before a sign-out alike: the row's line, Sign out or Forget key (none on an open server) with its icon, whether it only forgets a key (`keyOnly`, which ☰ asks before), the name for the tooltip, and whether My profile is there | `me` |
| `cardBadges`, `badgesOf`, `BadgeSpec` | `card.ts` | what a section card's head shows at a glance, also while it is folded: a region gives a card's badges by its id from its drawing's effect, `[]` for none, and the page's chrome draws them (`ui/src/chrome/Cards.tsx`) | `id`, `list` of `{ text, kind }` |
| `cardMenu`, `cardMenuOf`, `CardItem`, `CardMenu`, `cardMenuButton`, `unfoldCard` | `card.ts` | the menu **⋯** of a section card's head (AP Dropdowns v1.4, Block 18), in the head's `span.section-menu`, right of the ?, as the head's right-most item: a region gives the items by the card's id from a layout effect of its drawing, as it gives its badges, `[]` for none, which leaves the head without ⋯; the chrome draws a `Dots` of `MenuItem`s into the place (`ui/src/chrome/Cards.tsx`, named by `card.menuLabel`, "Actions of {title}"); the items' texts and ids make the menu, so that a drawing of the same items changes nothing in the page, and each item calls the action the region gave last; `busy` turns ⋯ while a request sent from an item runs (Look again); `cardMenuButton` is the ⋯ of a card, where the focus goes back as a form that an item opened closes, `unfoldCard` opens a card as its fold does, without the scroll and the focus of `showCard`; the signal reads no global of the web page | `id`, `items` of `{ id, label, run }` (the id is the item's button's: `user-add`, `role-add`, `provider-add`, `integrations-look`), `busy` |
| `showCard`, `wireCards`, `keepInView` | `card.ts` | a section card brought into view, unfolded, the focus on its heading's button, kept there for two seconds where its page has just been opened (`instant`); the cards' folds wired once, each kept in this browser (`massimo.fold.<card id>`), set on the skeleton at once; an element kept in view while the page's content changes size, for `ms` or until the user scrolls, a card at the top, a row in the middle (`block` `"center"`: My profile's marked key), keeping another ending the last | `id`, `instant`; `el`, `ms`, `block` |
| `onFold` | `card.ts` | something a region has run each time its card is folded, by its button or as the page loads it folded: a key made's secret part taken away (Server backups) | `id`, `fn` |
| `Brand`, `BrandName` | `brand.tsx` | Massimo's logo and small mark from the sprite (`brandMarks` of `components.js`, which draws them over the skeleton's `data-brand`), of which the place's style shows one, hidden from screen readers: ☰'s first row; `BrandName`, the big name under the logo, the first owner's form and the sign-in's card | |
| `page`, `isShown`, `showView`, `onView`, `mayShow`, `setAddress`, `definePages`, `pagesPart` | `pages.ts` | the page of the main area shown, a signal: a drawing that reads `page.value` follows it, `isShown` asks at that moment and follows nothing (a handler, a reader, a timer), so that no request is sent again at a change of page; showing a page puts it into the address, as a new entry of the history or in place of the current one, and brings each page back at the scroll it was left at; `onView` runs at each showing, on the `viewshown` event, told the page it was shown in place of, null where it was shown already (Rooms' poll, `homeShown` of `app.js`); `mayShow` says who may open which, reading who is in; a page with an address of its own (the log's, `ui/src/log/index.tsx`) hands it over with `ownAddress`, a card's region what the card's address holds after its `?` with `readCardAddress` (My profile's key to mark), told of every address read, null for another, before the page is shown; the page's chrome hands over the pages at the start (`definePages`, `chrome/pages.ts`), the log puts its choices into the address in place (`setAddress`), and the plain code calls these as `MassimoParts.pages` (`pagesPart`) | `view`, `address`, `card`; `view`, `fn(left)`; `card`, `read(q)` |
| `userPath`, `accountPath`, `Run`, `loadTokens`, `revokeToken`, `revokeOwn`, `createKey`, `setTokenLife`, `rekeyToken`, `loadIdentities`, `addIdentity`, `changeIdentity`, `removeIdentity` | `account.ts` | what a user's sessions, keys and identities read and send (`…/tokens`, `…/identities`), for System settings → Users and My profile alike, by `accountPath`: for the signed-in user's own name (compared in lower case, as the server's `selfOf` does) under `/api/v1/me/profile` (AP Apartments v1.5, Block 10, part 10c), for another's name under `/api/v1/users/{name}` (`userPath`, which the removal of a user keeps for its own name too); where the page has no user, nothing is its own; a change through the caller's runner (`Run`), which reloads what it shows and says how it went in its own line, a text or one made from the answer once it came (a revoke's, which names the keys that went with it, `heirs`); a key made, or a key's new secret (`rekeyToken`, AP KeyLife, Block 5), handed to the caller alone before it reads again; Revoke of the token in use signs out | `name`, `rest`; `run`, `name`, and what each sends |
| `Tokens` | `tokens.tsx` | a user's sessions and keys (a user's panel, My profile) under the title **Sessions and keys** (a `GroupTitle`), the fold **New API key** first, closed (a `Foldable` of the class `key-new`, AP Dropdowns v1.3, Block 9; none where `listOnly`), then a row each with a line after it, read top down (AP Dropdowns v1.2, Block 5): the kind, the id and the tag with the row's menu ⋯ (`Dots`) at the right end of that line, the name, the details (from key, made by, ends, only from, bound to a phone, from the settings file) and "last used"; ⋯ holds Change…, New secret and Revoke, each only where offered, and a row that offers none, the settings file's key's, has no ⋯; Revoke asks first, under ⋯ (AP Dropdowns v1.0, N1): that the key is refused from then on, or whoever uses the session signed out, how many keys it made end with it, and of this device, its key or this device's key that revoking signs out here; a key made by a key naming its maker (`made_by`) by the list's label, else its id, the settings file's key (`from_settings`) saying so among its details, "this device" and "its key" by `own`, in the app "this device's key" by the app's status (`app.ts`), Create key, in the fold, which closes it again once a key is made and gives the focus to the box's `Copy` as the key shows (a refusal leaves the fold open with what was typed), and the key just made, shown once by the read that follows, or at once where the caller's reload failed and none does, and kept in the part's own state alone, in a box above the fold and outside it, a `Copy` of it with its icon, keyed by the key, both named Copy the key, not by the key (AP KeyLife, D1-A); what a key's details say of its life under the idle limit and of its end date (`keyLife`: ends …, ends … unless used where that comes first, kept while unused, or the badge Ended and unused since … or ended …) and, where `keeps` or `ends`, a key's Change… (`KeyChange`, a settings form in a `Float` under ⋯: where `keeps` the switch Keep while unused, where `ends` the field Ends with No end, each with its draft, Save off until one is changed and sending what changed, Cancel, which drops what was typed, the focus on the form's first field as it opens and back on ⋯ after Cancel or a save; while the save is sent ⋯ turns, Change… leaves the box open and New secret and Revoke are off; a tap outside, Escape or a change of page closes it and keeps what was typed (AP Dropdowns v1.0, D7-C), the form kept by the key under `forms.under`, so that the unsaved dialog lists it and opens it through `forms.show`, and forgotten once the list read again lacks its key) on any API key but the settings file's, the page's own key among them, the password asked by `api()` where the server asks (`passwordask.tsx`; AP KeyLife v1.3, D39-A), an integration's key's with the end alone, where `manages` is not set no No end on a key with an end date and no date after it (`max`, AP KeyLife, D10-A); and Create key's switch Keep while unused and field Ends, the part's own state (AP KeyLife, Blocks 3 and 4); a date half typed in either Ends (`halfTyped`, the input's `badInput`: its value reads as empty) sends nothing, `say` telling why and the focus back in it, Change…'s form checking it itself (`noValidate`) and No end emptying its input whole; where `ends` and not `listOnly`, a live API key's New secret, asked first (`Question`, `useAsk`), the question saying that the keys made with it stay, by number where the list holds some (`made_by`), the focus back on ⋯ as the question goes, on none of a key that ended, the settings file's, the one the page is signed in with, the one its session was made from or, in the app, the phone's key, nor where `manages` is not set of a key kept while unused (D10-A); the new secret shown in the box of the key just made, under The new secret of key … (AP KeyLife, Block 5); read when its place opens and again at each change of the caller's counter while open, in the app once the last sign-in's revoke is done (`signInRevoked`); an answer after a sign-out dropped; the API key the caller names tinted (`token-marked`), and the caller told of each read drawn with that row (My profile's key of its address) | `u`, `off`, `open`, `reads` (the caller's counter), `run`, `say` (the caller's message line), `labelId` (the new key's field's id), `forms` (`{ under, show() }`: a key's Change… form is kept as `<under>:<id>`, and `show` brings its place into sight), `keyOpen` and `onKeyOpen` (the fold New API key open, and told of every change of it: the caller's live state, one for each place and user, `profile.keyOpen` and `userUI`'s `keyOpen`, forgotten at a sign-out), `help` (the group's ⓘ, My profile's: its button at the right end of the title's row and its explanation under the title, AP Dropdowns v1.3, Block 8; none with `listOnly`, whose buttons it explains are not offered), `marked` (the id of the API key marked), `drawn(row)` (told of each read drawn, with the row marked or null), `listOnly` (the list, no new key: an integration's user's), `keeps` (the caller may keep the user's keys from the idle limit, who manages the user: AP KeyLife, D7-A), `ends` (the caller may move the user's keys' end dates, the user itself or who manages it: Block 4, D4-A), `manages` (the caller manages the user, who may move an end later or remove it and give a kept key a new secret: D10-A; `keeps` where not given) |
| `Email`, `emailSaid` | `email.tsx` | a user's e-mail address (My profile, a user's panel; AP Mail v1.0, Block 6): a `Foldable` whose summary carries the badge "confirmed" or "not confirmed", the confirmed address, the one that waits with **Send again**, and a settings form with the address (a draft at the form's place), for one's own the current password (the part's own state), Reset, Save **Remove address** and, with a confirmed address and a waiting one, **Drop the new address** and a question before the removal of both, all drawn only while the fold is open, the address typed kept at the form's place meanwhile; a user without a password, for its own, gets a line in place of the form; `emailSaid` is what a change taken says, by the answer's `email_mail`; it sends nothing itself and reads no global of the web page but `t` | `u`, `id` (the fold's, the prefix of its fields'), `own`, `open`, `onToggle`, `formKey`, `formName`, `show`, `save(address, current, drop?)`, `resend()`, `say` |
| `Identities`, `Changes` | `identities.tsx` | a user's identities at the sign-in providers (a user's panel, My profile) under `title` (a `GroupTitle`): each with what the provider said and its ⋯ (AP Dropdowns v1.3, Block 11), at the right end of the first line, holding Remove, last, which asks first under ⋯; with `changes`, Change… first, of one no sign-in used, a settings form in a `Float` under ⋯ (it is drawn before ⋯, so that ⋯'s list lies over it), closed by a tap outside with what was typed kept (D7-C), Cancel and Escape giving the focus back to ⋯, left open while it saves, ⋯ turning and Remove off then, and kept by its key, the forms of identities gone or made unchangeable forgotten, and all of them where the box goes off; with `link`, Link {name} again before Remove for a bound identity at an enabled provider, which turns ⋯ while the link starts; with `help`, the group's ⓘ in the title's row (in place of `end`) and its text under it; a row that goes while its menu is open closes it, and the focus goes to the next row's ⋯, else to the title, or to the card's head (`cardHead`) where the box draws nothing once its list is empty (`quiet`, no `offer`) and the title goes with it (`useHandover`); with `assign`, Assign; `after` what follows the list once read (My profile's Link buttons, for a provider with no linked account); `quiet` draws nothing while the list is empty and the caller offers nothing after it (`offer`: My profile's Link buttons, none in the app, where the rows are still named from every provider) | `u`, `off`, `open`, `reads`, `providers` (the enabled ones), `run`, `say`, `title`, `end` (content at the right end of the title's row), `none`, `cls`, `changes` (`key(id)`, `under`, `ui(key)`, `forget(key)`, `show(key)`: the caller's forms and how one is brought into sight), `assign`, `link(provider)`, `help` (the key of the group's help), `after(list)`, `quiet`, `offer` |
| `FileButton` | `file.tsx` | a button that opens the browser's choice of a file of the types it accepts, the same file again too | `id` (the button's), `cls`, `label`, `accept`, `off`, `inputId` and `inputLabel` (the input's id and its name in the page's language), `onFile(file)` |
| `FileInput` | `file.tsx` | the hidden input of a `FileButton` by itself, for a choice that is not a button: it stays in the page, outside a menu's list that closes, and a menu's item clicks it by `input` (the Appearance card's Import…, AP Dropdowns v1.3, Block 11); it is emptied after a file is chosen, so that the same file again is a choice | `input` (its ref), `accept`, `inputId`, `inputLabel`, `onFile(file)` |
| `saveResponse`, `saveText` | `save.ts` | a file the browser saves: an answer of `apiRaw` under the name its `Content-Disposition` gives (a Cube's backup, the server's), and a text the page holds (a key made for the server's backups), through `downloadBlob` of `components.js` | `resp`, `fallback`, `still` (whether the file is still wanted once it has come: the session it was asked in); `name`, `text` |
| `Adder`, `showAdder` | `adder.tsx` | the end of a list that adds an item: the new item's form in its place while shown, the button that shows it hidden meanwhile, the focus in the form's first field when it comes, in the drawing's own turn, and back on the button when it goes (Server backups' targets and keys); with `card`, the id of the section card whose menu ⋯ holds the item that shows the form (Users, Roles, Sign-in providers; AP Dropdowns v1.4, Block 18), no button and the focus back on the card's ⋯; `showAdder` is that item's action: the card unfolded, the form shown, and the focus in its first field where it is shown already | `id` (the button's), `formId` (the form's place), `label`, `card`, `shown`, `set(shown)`, the form as children; `showAdder(card, formId, shown, set)` |
| `UserNameField`, `useNameCheck`, `wordNameError`, `userNamesRefusal` | `username.tsx` | a new user's login name (Add a user, the first owner's form): checked 2 s after the last keystroke and when left, the store's rule and the names in use; a fixed name clears the line at once; the server's refusal worded alike (a 409, the code `user_name_bad`), and what `auth.user_names` refuses said as the server words it; a name of spaces alone refused by the rule where `blank` is given (Add a user; the first owner's form says its own words) | `label`, `id`, `msgId` (the line under it, which describes it), `value` and `set` (Add a user's), or neither, the field not controlled and read through `inputRef` (the first owner's, UiParts D210), `nc` (`useNameCheck(taken, blank)`: `problem`, `say`, `check(v)`, `typed(v)`), `name` (the input's, Add a user's alone), `autocomplete`, `placeholder`, `inputRef`, `typed` (told of each keystroke and change event: the first owner's password line, whose rule takes the name) |
| `PasswordInput`, `PasswordField`, `reveal` | `password.tsx` | a password's input with its eye, every password field's (AP MobileApp, D84-A): the button at the field's right end, beside the input in its box (`.pw-box`, the field's one frame: the border, the fill, the `:focus-within` ring and the red of an invalid field are the box's, the input in it has none; the eye and the dice are in the box's flow after the input, none laid over it, so that a password manager's icon, which an extension draws at the input's right edge, sits left of them: AP Dropdowns v1.4, Block 16), labelled Show password and Hide password, `aria-pressed`, that turns the type between `password` and `text`, the value, the caret and the `autocomplete` kept, the click keeping the focus in the field; hidden again at each change of `reset` (the card's openings, a fold's open state) and at the form's submit, in the capture before the form's handler, and when switched off, the type never turned inside a closed fold, but as it opens; no eye while `reveal`, the setting `auth.password_reveal` as `/healthz` says it (`MassimoParts.chrome.reveal`, on the connect page `MassimoParts.reveal`), is not `true`; the field in its row | `id`, `name`, `autocomplete`, `value` and `set`, or `inputRef`, `required`, `disabled`, `placeholder`, `reset`, `describedBy` (the line that describes it), `typed` (told of each keystroke and change event), `invalid`, `shown` (the state whether the password shows, held by the caller, so that two fields turn together), `eye` (false: no eye of its own), `controls` (the other fields its eye turns), `onEye` (told of each press of the eye, with what it turns the password to, in the press's own event: NewPassword's copy and its emptying); the row's `label`, `hint`, `cls`, `rule` (the rule's context words: given, its line under the field, following the value, or the keystrokes, change events and the value at each refusal of a field not controlled, empty again at each change of `reset`), `refused` (the caller's count of the submits the rule refused: the line says so until the next key, the field marked invalid, while its value is still refused), `suggest` (with `rule`, and given by `NewPassword` to its first field alone: `get` reads the repetition, `fill` fills it with the suggestion and shows the pair as the eye does, `end` hides a pair the dice showed, AP Dropdowns v1.7, Block 21, D62-A, and `replaced` is told of a change that replaced the whole password or left a character or none of it, D74-D; the dice before the eye, labelled by what its next press gives, Suggest five words or Suggest twenty characters: a press fills the field with a suggestion, `shared/suggest.ts`, five words at the first press and at each new start, then twenty characters and five words by turns, each press turning it whatever it fills and a key leaving it, drawn again where the rule refuses it, a controlled field by `set`, one not controlled by its element and an input event, shows the pair as text, a key leaving it shown, until the eye hides it, a submit, a new start, the form's change, the dialog's close or, with no eye, the password's replacement, and the suggestion whole in a line right under the field (`<id>-shown`, `translate="no"`), a `Copy` of it with its icon, `quiet`, keyed by the suggestion, both named Copy the password, and writes the rule's line anew; the shown line's place, two lines tall, comes with the first press, empty while the suggestion is not shown, the line emptied as the dialog the field is in closes; a suggestion drawn while another press, a key, a submit, a change from outside (Reset, a save), a new start or a sign-out came, or after either field changed, fills nothing; the line's place, once there, stays through keys; the list not had says so, any other failure that no suggestion could be made), `problem` (what is wrong with the value now, "" for nothing: a red line under the field, `<id>-problem`, its description, the field marked invalid while it says something), `room` (the longest text that line may say, whose place it keeps while empty) |
| `NewPassword`, `newPasswordProblem` | `password.tsx` | a new password typed twice (My profile's Change password, the first owner's form, and through `CreatePassword` Add a user and Reset password…), one eye, the first field's, showing and hiding both (`PasswordInput`'s `shown`, `eye={false}` on the second, AP MobileApp, Block 20), a press of the first field's dice showing the pair as the eye's press does (AP Dropdowns v1.7, Block 21, D62-A), and with no eye such a pair hidden again, the second emptied, as one change replaces the whole password or leaves a character or none of it (AP Dropdowns, D74-D); while the pair shows, the second is hidden and not required where `required` is given, and holds the first's value, copied in the event that changes it (a key, a fill, the eye's press) through `setAgain` or the field's element, so that a caller's `newPasswordProblem` passes unchanged even at a submit a frame later; the focus the repetition holds as the pair shows moves to the first field; the eye hiding the password again brings it back empty and required where `required` is given, while a hiding by the submit, a fold's closing, a new start, or the form's change or the dialog's close after the dice, keeps what it holds (AP AppPages, Block 10), the second outlined in red with "The two passwords differ." under it (`PasswordField`'s `problem`) while it is not empty and differs (D98-A), the rule's line under the first, free fields of the caller's own state, never a draft, or fields not controlled, read through their refs (the first owner's, UiParts D210); the pair's one check, the rule first (its line says it, the focus then in the first field), then the mismatch (`again` where the repetition is typed: its line says it, the form's line nothing, the focus then in the repetition, D118-A), then none typed | `ids` (the two inputs'), `names` (their name attributes, My profile's alone), `label` (the first's), `value`, `set`, `again`, `setAgain`, `inputRef` (the first's) and `againRef` (the second's), or instead `inputRefs` (the two inputs' refs), `required`, `reset`, `context` (the rule's words), `refused` (the submits the rule refused), `suggest` (the first field's dice, its suggestion filling the second too and showing the pair), `cls` (both rows' classes: `hidden` for a pair whose form chose something else); `password`, `again`, `context` |
| `CreatePassword`, `useCreatePassword` | `createpassword.tsx` | how a user signs in, chosen where one is made or a password is reset (AP Dropdowns v1.4, Block 17; Add a user and a user's Reset password…, one part with `variant` `new` or `reset`, D44-A, D52-C): the select **Signs in with**, `<id>-how` with its hint `<id>-how-hint`, whose options are **One-time code** (where `code`: a page signed in with a session), **Password** and **Key only** (where `keys`: always for a new user, for a reset only where the user has a password, then named **Key only – removes the password**), and for **Password** the pair of `NewPassword` of the ids `<id>-password` and `<id>-password-again`, its dice and its eye showing the pair alike (D62-A), kept in its place, hidden, while another choice is made; the hint of the code or of Key only says what happens (a new user: the code is shown once after Create, or the user acts through API keys only; a reset: the password stops working, said only for a user who has one, the sessions end, and the code is shown next, or the password, the second factor and a pending one-time code are removed, the sessions end and the API keys stay, with a sentence that a sign-in through a provider stays where the user has one; the question before a reset's Key only is its caller's, Reset password…, AP Dropdowns v1.7, Block 21, D63-B); `useCreatePassword`, the caller's state: the choice (`how`, `oneTime`, `keysOnly`), `password` and `again`, `typed` (what the choice sends: the password alone), `changed` (whether the form differs from how it started, for `useForm`'s `track`), `problem(context)` (null for the code, Key only and an acceptable pair), `refuses(context, say)` (its check at a submit: the rule's refusal in the first field's line, two that differ in the repetition's, else, an empty pair, in the words `say` is given, the focus in the field to change) and `clear()`; it reads no global of the web page, so that the app's bundle may take it | `state`, `id`, `variant`, `name` (the user's, for a reset's hints), `hasPassword` and `provider` (what the reset's hints say of the user), `context`, `reset`; `code`, `keys`, `first` |
| `passwordProblem`, `passwordRefusal`, `serverNames`, `hostWord`, `passwordSaid`, `PasswordRule` | `password.tsx` | the rule of a new password, as Go's `internal/password` holds it (AP PasswordRules, D7-A, D50-A): `too_short` below 8 code points, `too_long` above 64, then `common` where it is on the server's list of common passwords as typed or lower-cased (where `commonOn` and the list has come), then `context` where it contains a word of the names given, `massimo` or `maxcube` (each name and each run of letters in it, of 4 letters or more, compared lower-cased a code point at a time), `""` where it may be set, the answers of its `testdata/cases.json`, which the UI test gives it through `MassimoParts.passwordProblem`; `passwordRefusal`, the rule with the server's names beside the user's, which every form asks; `serverNames`, the first label of the page's host (`hostWord`, none for an IP address or `localhost`, as Go's `HostWord` answers the hosts of `cases.json` through `MassimoParts.hostWord`) and in the app the name it gives the server; a refusal's words, while typed or for a refused submit; the line under a new password's field (D6-A), drawn by `PasswordField`'s `rule`: the hint with an i while empty, the refusal with a warning's sign or a tick, a refused submit until the next key, what it says of a suggestion (shown, the list not loaded, none found), never the password, a status region written only when what it says changes, its place the tallest of its texts | `password`, `context`; `password`, `names`; `host`; `answer`, `refused`; `id`, `value`, `context`, `refused`, `note`, `fresh` (raised at each suggestion: the line emptied and written again) |
| `commonPasswords`, `commonOn`, `useListWait` | `password.tsx` | the list of common passwords (AP CommonPasswords): `/ui/common-passwords.bin` fetched once, a fetch running shared, taken only as entries of 5 bytes in order, one that fails tried again at the next call; `commonOn`, whether such are to be refused, as `/healthz` says it (`common_passwords`, `MassimoParts.chrome.commonPasswords`); `PasswordField`'s `rule` asks for the list at the first key; `useListWait`, for a form that sets a new password: `stops`, which its submit handler asks with the event, the new password as its field holds it and `refuses`, the form's own checks, which say what is wrong and answer true; true where they refuse (nothing waited for or asked, D14-B) and while the password cannot be checked yet, the form submitted again once it can, a password changed and submitted meanwhile held in the first one's place; `question`, which the form draws by its buttons where the list was not had within 5 s, its fetch failed or `/healthz` has not answered (D13-C): `.pw-ask`, a warning (`ConfirmBox`) under the submit button with Cancel (the escape button; the form as typed, the focus then on the submit button, as at Escape; a click outside leaves the form as typed too), Use it anyway (amber; the form submitted, the rest of the rule checked) and Try again (the default button, in the accent, with the focus as the question comes unless the user has gone to another field since the submit; submitting the form, busy while it fetches anew, keeping the focus; what was missing coming meanwhile answering the question as a try that got it); nothing sent or asked where the password changed meanwhile, the form is refused, gone or hidden, its fold or dialog closed, another page of the app shown (a form in no dialog), or the session ended, and nothing at all with the list turned off; `MassimoParts.commonPasswords`, so that the UI test loads it | —; —; `stops(ev, password(), refuses())`, `question` |
| `sha1`, `sha1Hex` | `sha1.ts` | SHA-1 (FIPS 180-4) of a text's UTF-8 bytes, synchronous, for the list of common passwords alone, since `crypto.subtle` is a secure context's; a lone surrogate hashed as U+FFFD, as the server reads it; `MassimoParts.sha1Hex`, so that the UI test gives it the texts Go is tested with | `text` |
| `suggestPassword`, `words`, `chars`, `wordList` | `suggest.ts` | a suggested password (AP PasswordRules, D14-A to D19-A): five words of EFF's long list joined by "-" or twenty characters of the 56 letters and digits without `0 O o 1 l I`, picked by `crypto.getRandomValues` without bias (a word's 32-bit number at or above floor(2^32 / 7776) × 7776, a character's byte at or above 224, drawn again), drawn again where the rule given refuses it, at most 20 times, null after; the list `/ui/words-en.txt` fetched once at the first suggestion of words, a fetch running shared, taken only as 7,776 lines of the list's form (`a-z`, `-` inside, none twice), one that fails a `ListError`, tried again at the next; which kind a press asks for is its field's (`PasswordField`), nothing kept in the browser; `MassimoParts.suggestPassword`, so that the UI test draws a thousand | `kind`, `refused(password)`; `list`; —; — |
| `toServers` | `app.ts` | back to the app's servers where the page is in the app (`appConnect` of `login.js`): ☰'s Select server, the sign-in's ☰ and Cancels, the first owner's Cancel | |
| `toServerSettings`, `toAppSettings` | `app.ts` | to this server's settings and to the app's on the app's own page (`appServerSettings` and `appAppSettings` of `login.js`, contract version 5): ☰'s two entries before Select server | |
| `app`, `readApp`, `appKeyId`, `signInRevoked` | `app.ts` | the app's status of the login by fingerprint, a signal read again at each opening of the sign-in, a fingerprint refused, the first owner's form and My profile shown (`login.status`), null in a browser; its key of this device's id, 0 for none; the ids of what the last sign-in's `setToken` revoked, `[]` in a browser (`tokenAnswer` of `login.js`) | `st` (the status) |
| `KvList`, `CountList` | `kv.tsx` | a list of facts, a name and its value each (a text, or a node that draws itself: Info's fingerprint, which copies itself), every fact given, the caller leaving out those it does not show, a fact's value in the monospaced font or with a class of its own (`.server-version`, which the tests read); a list of counts by name, sorted, in columns | `facts` (`[name, value, mono, cls]`); `counts` |
| `Fingerprint` | `fingerprint.tsx` | a certificate's fingerprint as the bare text a user compares (AP AppPages v2.1, Block 25): its lines break after a colon only, it copies its colon form on a tap, Enter or Space, with its copy icon (`CopyPair`) beside it; its own text is its accessible name (no `aria-label`), its title and its icon's name are `name`. The connect page's fingerprint sheet (`sheets.tsx`) and Info's facts (`infosection.tsx`, through `factList`) draw it | `fp`, `name`, `cls` (a class of its element: `ca-key`, `cert-fp-old`), `id` |
| `Copy`, `CopyIcon`, `CopyPair`, `copyHandlers` | `copy.tsx` | a text that copies itself, a copy icon (`copyEl`, `copyIcon`); something with its copy icon after it, a text or a link (an address served: an integration's, System info's) | `text`, `value` (what it copies, where it is not the text), `label` (named "Copy …"), `name` (its whole name in its place: the server's version, a suggested password's Copy the password, the key just made's Copy the key), `icon`, `quiet` (the text hidden from a screen reader inside it, the name alone told, given only with `name`: a suggested password), `cls`, `id`, `foot` (the bubble at the window's foot, where the copy closes the menu its control is in: a ☰'s version row, AP MobileApp, D115-D), `after` (told of the control once the copy has started: the version row's, which closes its menu); `get`, `label`, `foot`, `after`; `get`, `label`, `foot`, `after`, what it follows as children; `copyHandlers(get, { foot, after })` the click, Enter and Space handlers alone, for a text that is its own name (`Fingerprint`) |
| `TypedConfirm` | `typedconfirm.tsx` | the body of a form that asks for an id to be typed before it goes on (AP AppPages v1.1, Block 7, D7-A), out of the sign-in card's keep-open step: the warning (`.notice`, a note), what going on means, the id as a `Copy` with its icon, a wide `Field` to enter it into, the line under it (`hint`) while what is typed is not the id, `aria-invalid` and a description naming the warning and the line, then the buttons: the `before` ones, and the confirming submit button, off until `matches(value)` holds (and turning while `busy`). It draws no form, holds nothing and reads nothing of the page it is on (`make ui`'s guard checks that for the app's connect page): the caller draws the `<form noValidate>`, keeps what is typed (`value`, `setValue`) and does what the button does in its submit handler, which checks `matches` again so that Enter with another id sends nothing. The sign-in card's `KeepOpen` takes it with `sameAddress` of `signin/store.ts` and keeps its own `askLogin` call; the app's take-on takes it through `MassimoParts.takeOn` (`connect.tsx`, docs/app.md) with the id of the server answering and the spaces at its ends aside | `name` (the prefix of its elements' classes: `name-warning`, `name-id`, `name-input`, `name-confirm`; the line under the field is the `Field`'s `.field-hint`), `ids` (`warning`, `text`, `origin`, `field`, `hint`, `confirm`, where the page names them), `warning`, `text`, `shown` (the id), `copyLabel` (the copy's name, "Copy …" with the id where not given), `enter`, `differs`, `confirm`, `value`, `setValue`, `matches`, `busy`, `type` (`"url"` for an address), `msg` (the line of what the request said, after the field), `before`, `warnRef`, `fieldRef` (the focus, which the caller asks for) |
| `TlsCommand`, `TLS_COMMAND` | `tlscommand.tsx` | the command that prints the server's certificate, `massimo tls show`, as code with its copy icon, for the `{command}` of `header.selfSigned` (the header's line, the sign-in card, the first owner's card; AP MobileApp v1.7, D194-D) | none |
| `Link` | `link.tsx` | a link in a tab of its own, the text alone for a url that is not http(s) | `url`, `text`, `cls` |
| `DeviceIds` | `device.tsx` | a device's serial and radio address | `serial`, `rf`, `always` |
| `SetpointLine`, `deviceSeen` | `setpointline.tsx` | one setpoint change as a line (time, from → to, mode, who or what, the help of "At the device"), as the log's view of setpoint changes and the list in a menu ⋯ show it; `deviceSeen` names the device seen first, RT or WT | `entry` (of `setpoints.ts`), `device`, `name` (the line's device, where the list is of no one), `menu` |
| `fmtSetpoint`, `TEMP_OFF` | `setpoint.tsx` | a setpoint as the devices' displays show it, OFF for 4.5 °C without a unit, else as `fmtTemp` gives it, no ON for 30.5 °C, in every text that shows one (a tile's SET, a device row, More, a write's result, the log's "OFF (4.5 °C)"); the number fields keep 4.5; `fmtSetpoint` of `app.js` is the plain scripts' | `v`, `unit` |
| `presetOf`, `presetMarkLabel`, `PresetMark` | `setpoint.tsx` | a setpoint at a thermostat's presets (a device's `eco_temp` and `comfort_temp`): eco, comfort, or both where the two are the same, null otherwise; its name, in the configuration's words; its mark, the moon, the sun or the two (`icon-eco`, `icon-comfort`, `icon-eco-comfort`), an image named by its label and with it as its tooltip (a tile's SET and its members' line, a device row's Set) | `setpoint`, `eco`, `comfort`; `preset`; `preset`, `cls` (its icon's class: `ti`, `di`) |
| `cubePath` | `path.ts` | a Cube's path in the API, which every part's request about a Cube starts from, Backup and restore's too; the plain code's writes go by `roomPath` and `devicePath` of `app.js`, which name the Cube of the room or the device; `base()` there is the chosen Cube's, for what is of that one, such as the log | `serial` |
| `hid` | `cls.ts` | the class `hidden`, with its space, for an element kept in its place and hidden | `off` |
| `PutForm`, `newPut` | `put.tsx` | the form that puts a device in no room into one (with `structure`), wherever such a device is shown, a device that joined while its Cube pairs or one of the devices without a room: its name (with `rename`), offered for the room chosen until one is typed (RadioHealth.D200-A) and marked where it is too long for the Cube (RadioHealth.D201), the room or a new one by its name (`RoomChoice`), offered at once where there is no room and, while the rooms are not read, a line saying so, for a thermostat put into a room that is there the copy of the room's settings (with `configure`), on by default, then `PUT …/devices/{rf}` and its outcome; what the caller keeps of it, live; the room chosen is pinned at its first drawing, the first of the rooms, and moves only where it is gone; a part with state that two regions draw, its texts its own (`put.…`, `help.putCopy`, and `name.long` for the name's limit) | `id` (its fields' ids' beginning), `serial`, `dev`, `rooms`, `put` (what `newPut` makes: the name typed, the room, the new room's name and the copy, the request under way, the outcome, done), `reload` (what follows the request, before `onDone` or `onFail`), `onDone`, `onFail`, `onCancel` (its Cancel, of the class `form-cancel`, none without), `focus` (its first field takes the focus when it comes) |
| `RepairBox`, `toggleRepair`, `repairOpen`, `repairScope`, `forgetRepairs` | `repair.tsx` | the repairs of a Cube, a room or a device (with `repair`), wherever it is shown (Rooms, Repairs): the box of a scope while it is open, opened and closed by `toggleRepair` from an item of a menu ⋯ (a Cube's, a room tile's, a device row's: Repair…, marked current by `repairOpen(scope)`), each repair with its preview (`GET`, which sends nothing), its cost, its lines in expert mode, a name it asks for, and Run… that asks first (`Question`, a warning where the run overwrites a device's settings, takes it out of its room or unlinks, normal where it only resets or adds) before it sends (`POST` with the preview's plan), "unlink all and re-link" warning first and asking twice in one box (`step`); a device's Wake up without a preview, its button sending it at once; a box's state kept by its scope, live, across its being drawn again, a question gone wherever its preview is read again, nothing read for a box closed meanwhile; the box opened from an item of ⋯ (a tile's, a Cube's, a device row's, whose item reads `repairOpen(scope)` to mark itself current); a box's scope; every box forgotten at a sign-out and for another user after a 401 (`MassimoParts.signedOut`); a part with state that two regions draw, its texts its own (`repair.…`, and `name.long` for the name's limit) | `scope`; `scope`, `kind` (`cube`, `room`, `device`), `path` (the API path its routes hang off), `{ skip (the repairs it leaves out), names(room) (the names of a room's devices, for the name a listing offers) }`; `scope` (whether its box is open); `serial`, `kind`, `id`; – |
| `PlanPreview`, `repairCost`, `repairOutcome` | `preview.tsx` | what a radio write shows before it is sent, a part of its own since AP Apartments v1.4, Block 3 (D32-A): a preview's cost, its notes, the lines of its steps in expert mode, a refusal for now and Run…, which asks first (`Question`, normal or a warning by its `kind`, the question's text and Yes its own where the run says more than "Run it now?", "unlink all and re-link" asking twice in one box with `warn`); the question is gone wherever the caller sets `st.ask` to "" (its preview read again), so that a changed choice asks again; the repair box (`repair.tsx`) and the device lives' boxes (`lives.tsx`) draw it, each from its route's preview and under its own capability | `p` (the preview), `st` (its `ask` and `lines`, live), `what`, `kind`, `warn`, `question` (`{text, yes}`), `refused`, `busy`, `run`; `p`; `res` |
| `LifeBox`, `toggleLife`, `lifeOpen`, `lifeScope`, `useCandidates`, `forgetLives`, `LifePrompts` | `lives.tsx` | a device's lives (AP Apartments v1.4, Block 3, D48-A): the box of **Replaces…** (with `structure`), of **Restore settings** (with `configure`) and of **Life history** (every role), items of a device's menu ⋯ in a row of Rooms and Devices without a room, all three greyed with their reason in a tip (`useTipOn`) where they need what is not there (the server offers no life of the device's type family, on any Cube the store keeps, to replace, `GET …/predecessors`; no settings to restore, `restorable` false; no life of the device in the store), read only as the row's ⋯ opens (`onMenu` of `ListRow`), and none needing `repair`; the replacement lists the candidates the server offers, each with its state (active, hidden and still in its room, no longer paired, hidden, ended) and, where its Cube is not the device's own, with its Cube (its name as the page knows it, its serial else) in the choice and in the question; a pick the server no longer offers after a read of the candidates is cleared, with its preview, and removes the page's own same-type picker; for an active candidate, or a hidden one still in its room (`hidden_in_room`, D50-D, which is asked just so), it asks what happens to it, "out of its room" or "off the Cube", none preselected (an unpaired one, whose removal stopped halfway, "off the Cube" alone), reads the preview (`GET …/life/replace`) once both are chosen, says what the new device takes, and asks a warning for both choices (D33-A) before it runs (`POST` with the preview's plan); for an ended or a hidden candidate it has nothing to choose: its preview is read at once from the same route, without a choice, and says the name and room the new device takes and the cost, then asks a question: normal for an ended one, a warning for a hidden one, whose life ends with the link; a restore reads `GET …/life/restore` and asks as a repair does; the history lists `GET …/lives`, oldest first, in a box under the row (its Cube, start, end, room, replaced or replaced by); a changed choice reads the preview again and asks again; and the two questions a newly paired device is asked in the pairing's card, "This device was here before" (continue its life or keep it new, with `pair`) and "Does this device replace one?" (the replacement's box, with `structure`, where the server offers a candidate); a box's state kept by its scope, live; every box forgotten at a sign-out | `scope`; `scope`, `kind` (`replace`, `restore`, `history`), `serial`, `dev`, `at`; `scope`; `serial`, `rf`, `kind`; `serial`, `dev`, `wanted`, `stamp` (what changes the answer: the Cube's devices); –; `serial`, `dev`, `placed` |
| `NAME_BYTES`, `byteLength`, `nameFits`, `defaultDeviceName` | `name.ts` | a name as the Cube keeps it, at most 32 bytes of UTF-8; the name a device is offered in a room, "<room> <type> <n>" with the lowest free number whatever the case (RadioHealth.D185, RadioHealth.D200-A), as the server's default; the text of the limit, `name.long`, is the shared parts' | –; `s`; `s`; `room`, `word`, `taken` |

What the table cannot say:

- An entry of `Problems` is
  `{ icon, sign, node, title, sub, items, subs, info, summary }`: its icon,
  or `sign` (`{ kind, state }`) where its own state shows, or `node`,
  a part of its own with the class `problem-icon`; its name,
  a grey detail (a text, monospaced, or parts that are not), its items,
  the entries under it, `info` to list it and those under it without an item,
  and `summary`, shown in the list's summary after the icons.
  An item is `{ kind, icon, sign, tone, mark, text, title, at, stale, since, action }`,
  one badge: `kind` groups the summary's icons (`sign` draws it as a sign),
  an item without one adds no icon; `tone` is the badge's kind,
  `mark` how its icon is coloured where that differs; `title` its tooltip,
  `at` and `stale` its age, `since` from when its state holds,
  said after its text; `action`, where given,
  makes the badge a button that runs it (an unsaved form's item,
  which opens the form).
- `Field` draws the row and the label for `id`; its control comes as children
  and carries that id and, without a unit, the class `field-control`.
  `TextField` makes the input itself.
- `Switch` draws its own `.field` row;
  with `row={false}` it is the switch alone, inside a row of the caller's.
- An action that asks first takes `useAsk` and `Question`,
  and says its `kind`: `"warning"` where it removes, ends,
  restarts or overwrites something, or goes against advice,
  none where nothing is lost, `"error"` for a failure.
  The kind sets the mark and the buttons:

  ```tsx
  const ask = useAsk<HTMLButtonElement>();
  …
  <button ref={ask.ref} type="button" onClick={ask.ask}>{t("x.remove")}</button>
  {ask.asking && (
    <Question ask={ask} kind="warning" text={t("x.removeAsk")} yes={t("x.remove")}
      onYes={async () => {
        await remove();
        ask.done();
      }} />
  )}
  ```

  A box that needs other buttons than Cancel and Yes draws `ConfirmBox`,
  the escape button first,
  each button with its `type` (`"default"`: focused, Enter presses it;
  `"escape"`: Escape and a click outside press it; else `"normal"`)
  and, where the kind's own choice is not it, its `colour`
  (`"normal"` white, `"warning"` amber, `"default"` the accent):

  ```tsx
  <ConfirmBox button={ref} kind="warning" text={t("x.unchecked")} answers={[
    { type: "escape", cls: "x-cancel", label: t("action.cancel"), press: close },
    { colour: "warning", cls: "x-anyway", label: t("x.anyway"), press: anyway },
    { type: "default", colour: "default", cls: "x-retry", label: t("x.retry"), press: retry },
  ]} />
  ```

  `press(false)` of the escape button is Escape, a click outside
  or a change of page: close without moving the focus.
- `useDraft` and `useBusy` are the component's state and go with it;
  what must outlive the component (a request a tile keeps across its being
  drawn again) is live state (`live`), and a settings form's drafts are kept
  by its `useForm`, at the place each field is given.
- A settings form with `useForm`: its fields' `useDraft` at `form.place(field)`,
  then `form.track(changed, drafts)`, `form.props` on the form element,
  `form.save(fn)` in its submit, and `look={form.look}` and `reset={form.reset}`
  on its `FormFooter`; its region lists `unsavedItems(key)` among the items of
  the problem list nearest the form, and forgets the form's key (`forgetForms`)
  when what it belongs to is gone.
  Save's states: clean, plain and off; changed, primary; unsaved, primary
  with the warning mark before its text; saving, turning as every busy button,
  its ring after the text; failed, the cross, until a save goes through, Reset,
  or nothing is left to send; saved, the check, plain and off, for as long as
  `RESULT_FADE_MS`, five seconds, then clean.
  A key in an unsaved form makes it changed again; a failed one stays red.
  The minute is one constant of `forms.ts`,
  which the UI suite moves on with Playwright's clock (the marker `clock`).
  A form without `look` keeps Save's one look, primary.
  One `useForm` per form element; a form of tabs takes a key per tab
  under its owner's key (`<owner>:<tab>`),
  which also gives a section its prefix.
  A form whose stored values load later (the virtual thermostat's settings)
  draws its fields from their places at once where `known()` gives their
  stored values (a form drawn again), and otherwise takes no place,
  calls no `track` and keeps its fields off (`disabled`) until they have come,
  so that its drafts start from them and nothing typed meanwhile is lost.

A part that counts what a card holds gives it by the card's id (`cardBadges`)
from a layout effect, in its drawing's own turn,
so that the card's head and body agree whenever either is read;
the items of a card's menu ⋯ (`cardMenu`) are given the same way.
Known gaps, for the blocks that meet them: a device's type and identifiers,
drawn twice: in a device row's line of expert mode (`rooms/Devices.tsx`,
`.device-sub`, grey,
with when it was last seen and a virtual thermostat's sources) and in a joined
device's head (`cubes/Pairing.tsx`, the type bold, the serial always),
each `typeName` and the shared `DeviceIds`,
so what is left to make one piece is the two spans' markup,
which differs in its classes and what follows;
a Cube's rooms read by a part of their own beside the page's,
the pairing's `cubeRooms` (`cubes/flow.ts`),
the log's `logState.cubeRooms` and `fetchRooms` of `app.js`,
which could be one store of them beside `state.rooms`;
a room's write's outcome in words,
built in three places (`House.tsx` `houseRequests`, `rooms.js` `resultText`,
`configuration.ts` `sendCopy`);
a failed save's error with its unsaved form's item (its tooltip),
which `actionRunner`'s `run` does not hand back:
it says only whether the request was taken,
and the error is in the message line;
a sign-in through a provider after a 401 leaves the page while drafts are kept,
so the browser's prompt asks there too,
and staying shows the dialog above the sign-in,
whose forms cannot be shown while signed out.
The block that first needs one writes it under `ui/src/shared/`,
knowing no region, and adds its row to the table above;
no region writes its own.
A section card's badges and its menu ⋯ are the page's chrome's (`ui/src/chrome/Cards.tsx`):
a region gives them by the card's id,
a part with `cardBadges` and `cardMenu` from a layout effect, the Cubes' list too.

A region's parts call these, in this order:

- `useLook()` at the top of each part's drawing, beside the signals it reads
  (the page's data of `shared/data.ts`, its store's `live` objects);
- `register` for `MassimoParts.<region>`, whose functions the plain scripts
  and the UI tests call (UiParts D220),
  and `mounter` for each root, drawn into the container the page has for it;
- `liveMap` for what it keeps per item and place (a panel open, by its key);
- `Fold` for a panel or a fold, `Island` for a plain piece it keeps inside;
- `actionRunner` for its requests and their message line,
  `useBusy` for the button;
- `useDraft` with `TextField`,
  `Switch` or `Field` for a field that shows stored data,
  `FormFooter` for its Save,
  `useForm` for a settings form that keeps its changes and marks them unsaved,
  `useAsk` and `Question` for an action that asks first.

The Cubes (`ui/src/cubes/`) are the first such region:
`index.tsx` mounts System settings' list in `#cubes-list` and Cube settings' panel
in `#cube-page-body`, a panel in one place at a time,
and registers `render`, `polled`, `openFound`,
`pairingEvent` and `pairingJoined`,
which `app.js` calls at a load of the list and at the stream's pairing events,
and `home.js` where a Cube found is to be shown;
the list itself is `state.cubes`, a signal (`shared/data.ts`);
`store.ts` holds each panel's `open` by serial, the folds
and the devices loaded for the hide choice;
`send.ts` holds its requests, run by its action runner;
`flow.ts` a Cube's pairing (AP UiParts Block 9), live by its serial:
the form shown, the time typed, the server's state, the devices that joined,
the last outcome, Start's or Stop's request under way,
the seconds left, which its timer moves on every second,
asking for the state every third second where the stream does not report it,
and what each joined device's form keeps, made where the device is listed;
a read's answer lists its devices and keeps those listed since it was asked for
that it lacks, a paired event's among them (AP SteadyTests v1.2, Block 21);
the Cube's rooms its forms offer, read from `GET …/rooms` for every Cube,
the shown one too;
and what it sends, as `pairing.js` sent it;
at a sign-out,
and for another user's sign-in after a 401 (`MassimoParts.signedOut`,
by `forgetSession` of `login.js`),
`index.tsx` forgets them all, the countdowns stopped;
`Pairing.tsx` draws it in the panel's `.cube-pairing`, its time a `NumberField`
with its `limit`, Start and Cancel a `FormFooter`,
the outcome a `ResultLine`, each joined device its type, a `DeviceIds`
and the shared `PutForm`;
`Actions.tsx` a Cube's menu ⋯ (`CubeMenu`, in the panel's head, with the items
Pair a device, Set the clocks, Refresh the Cube, Repair…, Reboot the Cube and Remove,
each gated by `can()`) and its three questions (`useCubeAsk`: one `useAsk` of ⋯'s button
and the question it is asked, as Block 10's role panel does), and the row under the
groups (`Work`): the pairing and the shared `RepairBox`,
which `repairOpen(scope)` of `shared/repair.tsx` says is open;
`Form.tsx` a Cube's settings as a `useForm` of the key `cubeFormKey(serial)`
(`model/cube.tsx`, which lists its `unsavedItems` in `cubeEntry`,
so in the panel head's pill and in the header's entry of the Cube),
`ProxySwitch.tsx` the proxy's two switches,
a Cube's among its form's fields and the server's on the Cubes card,
each a `useSetRow` of `proxyRows` (`store.ts`, by serial)
with its question on turning off,
and `index.tsx` forgets a Cube's form when the list no longer gives the Cube.
The header (`ui/src/header/`) is the second:
`index.tsx` draws the pile in `#header-pile` (`Pile.tsx`: every Cube's problems,
`CubeProblems.tsx`, led by the server's sign, `ServerSign.tsx`,
with Refresh now and the reads' times, `Times.tsx`),
the Cube choice in `#header-cube`,
the reads' times of expert mode's line in `#header-times`,
the certificate's line in `#tls-slot` and the home notice inside `#home-notice`,
and registers `render`, `tls` and `loadApartments`,
which the plain code calls where a plain field the header shows changed (`app.js`' loads,
`header.js`' `renderHeader`, `renderServerSign` and `renderTLS`,
`home.js`' `renderHomeNotice` and `addFound`,
a change of language or of the icons);
`store.ts` holds the search under way, the certificate
and the apartments the choice lists, `send.ts` the search,
and `clock.ts` the header's one clock, a signal that moves on each second,
which every time the header shows reads, and `fmtAgo`,
how long ago in the page's language;
`fold.ts` measures the row and folds it where it is short (`data-fold` on `.top-line`),
and after each measure places an open list of the row in the window again
(`placePopups` of `shared/popup.ts`).
The choice is a `Picker`, the problems a `Problems` with `lead`,
`always` and `head`,
Refresh now a `MenuItem` with `keepOpen` and its times as `sub`,
the certificate's line a `Notice`.
The logo and the sign-in card's version stay plain,
around the parts' places and not in them; ☰ with its version, and ↑,
are the page's chrome's (`ui/src/chrome/`),
and the home notice's place is shown and hidden by the plain code (and by the
pages' store, `ui/src/shared/pages.ts`), the part drawing inside it.
The rooms (`ui/src/rooms/`) are the third:
`index.tsx` draws the House tile's modes and panel in `#house-slot`,
a tile per room of the chosen Cube or apartment in `#rooms`,
kept by the Cube and the room's key (`roomKey`, below),
and the devices without a room in `#unlisted-devices`, and registers `render`,
`result`, `ui`, `route`, `loaded`, `houseOpen` and `closeHouse`,
which `rooms.js` calls in `renderRooms`, `showTileResult` and `roomUI`,
`app.js` after a load of the rooms,
`header.js` and `login.js` for the House tile; the rooms are `state.rooms`,
a signal of `live` rooms (UiParts D216),
so that a state event of a device draws its room's tile alone;
`route.ts` is where a room's and a device's requests go
(AP Apartments v1.4, Block 7c):
`roomRoute(room)` and `deviceRoute(d)` give the chosen Cube's paths for a room
of a Cube's view and the apartment's for a room of an apartment's view
(`…/apartments/{id}/rooms/{room_uid}` and `…/apartments/{id}/devices/{uid}`),
by the room and the device, never by what the page has chosen now
(a Cube's view takes the Cube chosen, as before):
a room of an apartment's view carries `cube`, the keyed part of its Cube,
and `apt`, the uid of the apartment it was read through,
which the page also gives its devices (`app.js` `stampCube`) for their route;
`roomKey(room)` is what a room's tile and everything the page keeps of it
are kept by, its Cube's serial and its number (`<serial>:<number>`)
in a Cube's view and its `room_uid` in an apartment's,
since the Cubes' room numbers repeat
(`state.ui`, `roomOf`, `showTileResult`,
the configuration's state, the House tile's ticks);
`roomDom(room)` is the tile's `data-id` and the pickers' values,
the number or the `room_uid`;
`roomScope(room)` is the first half of its form keys
(`roomFormKey`, `cfgFormKey`), the Cube's serial or `apt:<uid>:<part>`,
and `roomView(room)` what `openRoom` names a room's view by,
the Cube's serial or `apt:<uid>`, so that a form's disk
(`useConfigForm`, whose view is taken when the form is drawn)
chooses that Cube or that apartment again where another is shown;
the plain scripts reach it as `MassimoParts.rooms.route`;
`store.ts` holds what a tile keeps (`newUI`,
the live object `roomUI` gives the plain actions,
which set it as before) and what the House tile's panel keeps (`house`:
the mode, the duration, the temperature and the end,
whether the user changed either, the rooms unticked, the last result),
across its close too, and the timer of an open window's next state by the clock;
`facts.ts` what the rooms alone read of a room and its devices (a mode's badge,
the problems of a tile's head and of a device's row with their label,
the room's notices among them, a device's badges in words); `Tile.tsx` the tile,
`SetValue.tsx` its SET with the chevron and its list,
`Presets.tsx` MORE's Eco and Comfort with their boxes,
and the next switch point they name (`useNextSwitch`),
`Devices.tsx` a device's row and a tile's device list,
`Config.tsx` a tile's configuration with its tabs,
`ConfigDevices.tsx` its Devices tab,
`configuration.ts` what the configuration keeps and sends,
`House.tsx` the House tile, its temperature a `Stepper`, its end a `DateTime`,
its mode and its duration a choice of radio buttons side by side of its own (`Segments`),
the mode's choice giving the others their defaults (`choose`),
its lowest and highest a part of their own (`Range`),
which reads each room's virtual wall thermostat,
so that a state event draws them alone, IS and SET each a `Tip`,
its rooms a `Choices` of checkboxes with All,
its Send and Cancel a `FormFooter`; `Unlisted.tsx` the devices without a room,
each row a device's row (`DeviceRow`),
its menu ⋯ with Put into a room…, Remove from the Cube and Repair…,
the question under ⋯;
the section of the devices without a room is shown and hidden by `rooms.js`,
its message line, `#unlisted-msg` of the partial, an `actionRunner`'s,
and the House tile's section is shown and hidden by `rooms.js` too,
its title the part's.
**The apartment's view** (AP Apartments v1.4, Block 7c) shows an apartment's rooms
with the one tile and the one House tile, not copies.
The Cube choice (`header/Choice.tsx`) lists the apartments
(`GET /api/v1/apartments`, read by `header/store.ts` each time the choice opens
and where the page restores an apartment, through `MassimoParts.header.loadApartments`;
not with the poll, which reads the Cubes and the rooms alone)
in a group of their own after the Cubes, for a holder of `apartments` and `read`
(the routes need both), or, for a user a stay or its maker bounds
(`me.scope` is not null; see "The page of a user a stay bounds" below),
the apartments of `me.scope.apartments` alone, which the choice reads from who is in
(`listed()` of `header/store.ts`) and never from the list route,
each value `apt:<uid>`, its icon the window
(`APARTMENT_ICON` of `shared/icon.tsx`: the house is the Rooms button's,
beside the choice, and the House tile shows the same).
Choosing one calls `selectApartment(uid, name)` of `app.js`,
which sets `state.apt` (`{uid, name}`, a signal;
`state.serial` stays the Cube chosen last)
and keeps the choice under `massimo.apt` and its name under `massimo.aptName`
beside `massimo.serial`, so that a reload restores either, with the name shown
before the list is read (`selectCube` clears `state.apt` and both keys).
`setApartmentName` gives it the name the list has now: the choice's list and
the Apartments card (after a rename) call it.
A sign-out forgets `state.apt` with the rest of the data (`clearCubeData`),
its choice stored; the page's start, a sign-in and the sign-in after a sign-out
settle it by who is in (`settleApartment`): kept for a holder of `apartments`
and `read`, dropped for another; for a user `me.scope` bounds, kept while it is
among `me.scope.apartments`, else the one apartment it has where it has one alone,
else none.
The home notice of the Cube chosen last is hidden above an apartment's rooms.
`state.roomsOf` is `apt:<uid>` then, and `loadRooms` reads
`GET …/apartments/{id}/rooms?devices=all` (`fetchApartmentRooms`:
no devices without a room, `#unlisted` hidden) in place of the Cube's.
A read or ticket answered 404, or 403 with the code `capability_required`
(the apartment is gone or no longer the caller's), leaves the view
(`leavesApartment`): `apartmentGone` reads who is in and the choice's list again
and shows the one apartment a bounded user has now, else the Cube chosen last;
any other 403 keeps the choice.
**The page of a user a stay bounds** (AP Apartments v1.4, Block 9, part 9f)
is drawn from `me.scope`, `me.scope_until` and `me.has_stays` of `GET /api/v1/me`
and from `GET /api/v1/me/stays`
(`scopeOf` of `shared/me.ts`: the apartments, null for a user not bounded;
an empty list is a bounded user with no current stay).
Such a user never calls `GET /api/v1/apartments`, which is a holder of `apartments`'.
Where it is in the page:

- **Landing.**
  `settleApartment` puts a bounded user into its apartment:
  the one stored (`massimo.apt`) while it is still among `me.scope.apartments`
  (its name from `me.scope`, the name stored beside it is not read),
  else the one it has alone.
  With several and none stored, it is in none, and a user with `read` is shown
  **Choose your apartment**, a button per apartment
  (`#stay-choice`, `stays/Home.tsx`, drawn into `#stay-home` above the rooms;
  `selectApartment` on a click).
  The Cube choice lists the same apartments.
  With none, Rooms shows **You have no current stay.** (`#stay-none`),
  with **Your next stay is in … Start: …** where `me/stays` lists a coming one,
  the soonest, its start in the local time of its apartment (the zone named),
  and **Show my stays** (`#stay-show`, to My stays) where the user has stays.
  A user with no stay at all reads **You have no apartment yet.** and sees no button.
  The notice is for a user in no apartment alone:
  it is empty in an apartment and for a user not bounded.
  The Cube's own views are not hidden by it: the server fences them in Block 10.
- **My stays.**
  A card of the personal page (`#stays`, address `#stays`, `stays/Stays.tsx`,
  `needs-stays`)
  is hidden by the body class `no-stays`,
  and by `CARD_ADDRESSES`, unless `me.has_stays`.
  It lists the user's own stays, read-only:
  current first, then the coming ones soonest first, then the past ones latest first.
  Each row has the apartment's name (**Removed apartment** where `apartment` is null),
  a badge (current, coming, past),
  the dates as **From … / Until … / … to …** in the apartment's local time,
  and the zone under them.
  The dates are `fmtLocal` of `shared/time.ts`: the digits as the server gives them,
  shifted by no zone of the browser.
  `GET /api/v1/me/stays` is read for a user that has stays
  each time who is in is read (`followScope`, `MassimoParts.stays.follow`)
  and as the personal page is shown.
  The card never writes.
- **The clock and the streams.**
  `followScope` of `app.js` is called at each read of who is in (`takeMe` of `login.js`)
  and at a sign-out, and sets one timer for `me.scope_until`.
  `scopeDelay` computes the wait by the server's clock
  (`serverSkew` of `header.js`, the server's clock less the browser's),
  at most `setTimeout`'s 2^31-1 ms, after which the timer sets itself again.
  An instant already past, which a read that failed leaves (`loadMe` keeps who was in)
  or a server whose clock is behind the page's has not yet reached,
  is waited for by a backoff that starts at 2 s and doubles to 5 minutes;
  a new instant resets it.
  When the timer fires, `rereadScope` reads who is in.
  It leaves the apartment shown if it is no longer among the user's
  (`apartmentGone`, which then shows the one apartment the user has alone,
  else the Cube's view),
  and shows the apartment a user has alone where it had none.
  A scope that grew shows in the Cube choice at once.
  The end of either stream
  (the server ends a bounded user's streams where its scope changed)
  reads who is in once through the same function.
  A read running for a session that ended is not shared with the next user's.
  There is no poll of who is in.

The tile hides what has no apartment route:
Delete, Wake up and Repair… of its ⋯
(and ⋯ itself for a room without a thermostat),
the device rows' New batteries, Repair…, Replaces…, Restore settings
and the life history, the virtual thermostat's row, a device's detail,
and the configuration's Room, Devices and Copy tabs
(`tabHidden` of `configuration.ts`);
what is left is Boost, Lock and Unlock, the modes, the presets, Holiday,
a device's Lock, and the Temperatures and Week programme tabs.

**A user a stay bounds asks for no Cube**
(AP Apartments v1.5, Block 10, part 10a).
Where `me.scope` is not null, `cubeless()` of `app.js` is true
(`cubelessOf` of `shared/me.ts` for the parts: one rule, two spellings),
and every place that would read a Cube route asks it first.
Its guards are a second line:
the capabilities that Block 9 (D4-A) drops from a scoped user's role
already hide most controls that need a Cube,
and Block 10's route table (part 10e) refuses what the page no longer asks.
The page of such a user calls only these routes:
- `/healthz`, and the public sign-in routes (`/api/v1/login/…`);
- who is in and what is its own:
  `/api/v1/me` and everything under it (preferences, push, stays,
  the second factor, `password-mark`),
  `/api/v1/push/vapid` and `/api/v1/logout`;
- where the box is at home, `/api/v1/app-link`, as any user's page does,
  for "Open at home address" and its handover token (`/api/v1/me/handover`)
  (AP Apartments v1.5, D67-C; "A session taken to the home address");
- for a maker, `/api/v1/users` and `/api/v1/users/{name}/…` of another's name;
  the own account's calls (My profile, the unlock's factor set-up, the sign-in's
  password change, the password dialog's first password and its list of
  providers, which reads the user's identities) go to `/api/v1/me/profile/…`;
- the apartment's: `/api/v1/apartments/{uid}/…` (its rooms, its ticket,
  its stream);
- the log and what settles it:
  `/api/v1/log`, `/api/v1/log/alerts`, its settle and `/api/v1/commands/{id}`;
- `GET /api/v1/update` only for a holder of `settings` or `update`.

It makes no request under `/api/v1/cubes` and none to `/api/v1/system`,
and takes no Cube's ticket:
- `loadCubes` keeps no Cube (`forgetCubes`:
  `state.cubes` and `state.found` empty, `state.serial` null), so the start,
  every poll, a stream's end and the apartment's view read no list,
  no Cube's rooms and no Cube's time zone;
- until who is in has been read, no user is known to be unbounded:
  a first read of `/me` that fails is tried again (2 s, doubling to 5 minutes),
  and no Cube route is read meanwhile;
- `connectCubeEvents` opens nothing:
  the apartment's stream (`connectAptEvents`) is the only stream it has;
- a read of who is in that finds the user bounded or unbounded meanwhile
  (the end of the Cube's stream reads it, and so does a `404` of the Cubes
  or of a ticket) closes the Cube's stream and forgets the Cubes,
  or reads them and opens the stream as the start does;
- System info and Cube settings are not offered:
  their entries in ☰ (`needs-cube-route`,
  hidden by `body.cubeless`) and their addresses,
  which show Rooms instead (`PAGE_VIEWS`);
  `loadSystemInfo` and `loadAppLink` read nothing for it;
- the log is read through `/api/v1/log`, as under All Cubes,
  with no Cubes choice and no Cube to follow (`logAll` of `log/state.ts`);
- the apartment chosen is kept under keys of its own (`massimo.scopedApt`,
  `massimo.scopedAptName`, taken away at a sign-out), never under `massimo.apt`,
  which the next user on the page restores,
  and the Cube stored last (`massimo.serial`) stays for it;
- the home notice about a missing Cube and an empty Cube choice are not shown.

What else would show a broken control is hidden:
the search for Cubes in the Cube choice,
Maintenance's Cube backups card and its Refresh now row (`needs-cube-route`),
and the room picker of the Apartments card, which reads the Cubes' rooms.
The Connect page of the app (`src/connect/`) cannot tell a bounded user
and need not: it asks `GET /api/v1/app-link` for every user.

The notification toasts of such a user come on the apartment's stream
(AP Apartments v1.5, Block 11: `on("notification")` of `connectAptEvents`,
the same `notifyToast`), those of the rooms of the apartment shown, its own
account's, and a Cube offline or back for a Cube holding a room of the
apartment (D63-B), which names no Cube and reads "Heating out of reach" or
"Heating back" (`notify.<kind>.scoped.*`); the "Heating out of reach" stays
until the heating is back, as a Cube offline does, kept under the keyed part of
the Cube that the event carries (`notifyToast(n, part)`, the part never a
serial) and taken back by the "Heating back" of the same part; the push's copy
(no part) shows nothing twice, and one that came first is taken the place of by
the stream's; the push's are not affected. A page that missed the "Heating
back" (the rule switched off, or a stream gap) keeps the message until it is
closed, as a guest has no read of the Cubes to take it back by.
What it loses is what came over the Cube's stream alone:
the log's live lines (the log's poll reads it every few seconds,
and on opening), a pairing, a restore's progress, and the header's Cube events.
Rooms follow the apartment's stream and the poll as before.

The page follows the server by two streams while an apartment is shown,
each with its own cursor, its own retry and its own close and reconnect:
the Cube's (`connectCubeEvents`, `state.events`, `state.eventsOpen`),
which is the Cube chosen last, and the apartment's
(`connectAptEvents`, `state.aptEvents`, `state.aptEventsOpen`).
The Cube's stream is open as in the Cube's view, for the same capability,
and serves what follows the Cube:
the log's live lines, a pairing (`cubes/flow.ts`), the notification toasts,
a restore's steps, the header's Cube-level events (`hello`, `connected`,
`slots`, `cube_clock`), and the parts that follow the server;
its room and device events (`state`, `battery`, `config`, `metadata`, `paired`,
`device_forgotten`, `unconfirmed`, `clock`, `mismatch`) are ignored
while an apartment is shown, the tiles taking theirs from the apartment's
stream alone.
The apartment's stream is the ticket from `POST …/apartments/{id}/events/ticket`
and `…/events?devices=all`, its events found by their `cube` and room
(`updateDevice(d, cube)`, which keeps a device's `uid` and `apt`);
its `state`, `battery` and `config` events are followed in place,
the other room events
(`unconfirmed`, `clock`, `device_forgotten`, `device_revived`, `disagree`,
`drift`, `wall_reset`, `error_reset`, `error_watch`) and `resync`
read the rooms again;
its id is the whole cursor of every Cube, kept as `apt:<uid>` apart from the
Cube's cursor and sent back as `last_event_id`;
nothing of it goes to the log or to the Cubes' parts, and a stream the server
ends (a change of the apartment's rooms or Cubes) is opened again
with a new ticket and the cursor.
It carries no Cube-level event (a Cube's connection, its metadata),
so the poll reads the rooms at each interval in an apartment's view
even with the stream open.
An apartment's view holds two event streams, so over plain HTTP/1.1 it takes two of the
browser's six connections per host, shared by all its tabs;
over HTTP/2 (a TLS reverse proxy, `docs/reverse-proxy.md`) there is no such limit.
Each stream's handler drops an event when the view it was opened for is no
longer the shown one (the Cube chosen, the apartment chosen),
and choosing a Cube closes both streams at once (`selectCube`),
choosing an apartment closes the apartment's (`selectApartment`),
so that an event of the view left, which arrives in the moment of the switch,
is not applied by the new view's rules; the Cube's stream stays open
beside the apartment's, and is opened where it is not.
The log's device choice follows the Cube the log follows:
where an apartment's rooms are the page's, the log reads that Cube's rooms for it
(`log.cubeRooms`).
The tile's actions stay plain (`rooms.js`, `tiles.js`) and set `roomUI`,
which the tile follows:
a write running turns its button and keeps the others off,
a stepper value waiting to be sent shows with Save and Cancel.
The configuration (AP UiParts Block 8) is a part of the tile,
open while `roomUI`'s `config` says so:
`configuration.ts` keeps per room of its Cube, live,
the tab shown and the Copy tab's choice, kept across a close,
the configuration and the week programme as loaded with the programme's tag,
which a Send of the programme makes the one it sent,
reading what differs after it as **Make them match** does,
and the problem list that opens its tab loads again,
the result line and the write under way, and sends what each tab sends,
as `config.js` sent it; its tabs are `Tabs`, its fields `TextField`s,
`NumberField`s, `Select`s and `Switch`es with their drafts and their help,
the Copy tab's rooms and settings `Choices`, a move and a removal `Question`s,
each footer a `FormFooter`, the result line a `ResultLine`,
followed by Load the current programme where the programme changed elsewhere;
the week programme editor stays the element it is (`week-program.js`),
made once in an `Island`, its two resets in another.
Each tab but Copy, a command,
is a `useForm` (`useConfigForm` of `configuration.ts`) of the key
`cfgFormKey(serial, id, form)` of `store.ts`,
`<room>:cfg:<form>` under the room's `roomFormKey` beside the virtual thermostat's `:vwt`,
the form `room`, `temps` or `program`,
and on the Devices tab `valves` and `device:<radio address>`;
a write the Cube discarded or a device did not take leaves the stored values as they were,
so the form stays changed and failed;
its Cancel resets the form and closes (`cancelOf`),
and the programme's draft is the programme kept in its form's place,
a later load taking its place only where nothing of it differs or the user
loaded it again.
The room's own entry in the tile's problem list lists their `unsavedItems`
(`cfgFormKey(serial, id)`, `facts.ts`),
so the virtual thermostat's are listed once, under its own entry;
a click opens the tab from anywhere (`openForm`), by `openRoom` of `store.ts`,
which `openSettings` uses too and which keeps the request until the Cube's rooms
have loaded;
`loaded` forgets a device's form when the room no longer has the device.
A room's repairs and a device's Repair… are the shared `RepairBox`,
the room's opened from its tile's ⋯ by `toggleRepair`,
a device's from the Repair… item of its row's ⋯, its box under its row,
its listing offering the name its room's devices leave free;
the form that puts a device without a room into one is the shared `PutForm`,
over the chosen Cube's rooms, what it holds kept while it is open.
The menus are `Dropdown`s, their items `MenuItem`s, the problems a `Problems`,
the info and the cog `IconButton`s,
the holiday form's temperature a `Stepper` and its end a `DateTime`,
the deletion's question a `Question`, the line of a refused room a `Notice`,
the result lines `ResultLine`s, a device's badges `Badge`s with their `Age`,
its identifiers a `DeviceIds`,
the virtual thermostat's two settings a `Select` and a `TextField` with their
drafts (`useDraft`),
a `FormFooter` and a `ResultLine` that its `actionRunner` sets,
a `useForm` of the key `vwtFormKey(id)` (`store.ts`),
under the room's `roomFormKey(serial, id)` of `model/cube.tsx`,
which the room's configuration's tabs take keys under too:
`facts.ts` lists its `unsavedItems` in the row's and the tile's problem list (`vwtItems`),
`cubeEntry` those of every room of the Cube (`unsavedItems(roomFormKey(serial))`),
the row shows outside expert mode while `hasChanges` says so,
and `openSettings` (`store.ts`) chooses the Cube,
shows the rooms and keeps the request until that Cube's rooms have loaded;
`index.tsx` registers `loaded`,
which `loadRooms` of `app.js` calls after a load that went through and before
the rooms are drawn: it forgets a room's forms when the load,
from a Cube connected with its greeting,
no longer gives the room or its virtual thermostat (a Cube the server has
not greeted answers no rooms at all), and opens the settings asked for;
the Cubes' `index.tsx` forgets `roomFormKey(serial)` with the Cube;
the tile's result line is a `ResultLine` too.
System settings' lists of users, roles and sign-in providers (`ui/src/admin/`,
AP UiParts Block 10) are one directory for four regions of the guard,
Users, Roles, Capabilities for every role and Sign-in providers,
since they read each other's data and no region imports another:
the role choice reads the roles,
taking the read the roles card has under way where there is one
(`takeRoles` of `sendRoles.ts`),
a user's identities the enabled providers, a provider's role the roles.
`index.tsx` draws each into its card's body, `#sys-users-body`,
`#sys-roles-body`, `#sys-caps-body` and `#sys-providers-body`,
reads it each time System settings is shown, and registers `users` (`load`, `codeShown`),
of which My profile calls `users.load` after a change made there,
and Integrations after each of its changes (AP AccessEnds, D10);
`store.ts` holds the lists as the last load that went through gave them,
each panel's `open` by its item's key, each new item's form shown,
the message lines' outcomes and `reads`, the users' change counter,
at which an open user's panel reads its sessions, keys and identities again,
as every redraw of the plain list did; `sendUsers.ts`,
`sendRoles.ts` and `sendProviders.ts` what each reads and sends,
line for line as the plain scripts did, through an `actionRunner` per list;
`Users.tsx`, `Roles.tsx` and `Providers.tsx` the parts,
on a server without users the Users card a section of its own (`OpenServer` of
`Users.tsx`): the line,
an integration's users as rows with nothing to press (`OpenUsers`),
with Open Integrations (`showCard`),
Create the owner… (`askOwner` of `shared/owner.ts`, the focus given back to it),
and while the server is kept open its switch,
saved at once (`keepOpenOff` of `sendUsers.ts`), which stays in sight, off,
for that showing (`keptOff` of `store.ts`),
a user's sessions and keys and its identities the shared `Tokens`
and `Identities` (`shared/tokens.tsx`, `shared/identities.tsx`,
AP UiParts Block 13), drawn with this list's runner,
`reads` and its forms of an identity's change:
a panel a `Fold` with its `FoldHead`,
its settings form a `useForm` of the key `users:<name>` (an identity's change
`users:<name>:identity:<id>` under it), `roles:<key>` or `providers:<key>`,
its footer a `FormFooter` with Reset,
a user's menu ⋯ (`UserMenu`: Reset password…, Prepare 2FA…,
Reset 2FA…, Remove the password and Remove, each gated by `can()` and by
what the user and the session allow) is the `menu` of its `FoldHead` too, asking
through the panel's `useAskWhat` (one `useAsk` of ⋯'s button and what it asks) and
a `Question` in the panel's body; a target's `TargetMenu` (Test, Remove) the same,
its Test off while the form holds changes (`hasChanges`), `describedBy` the "Save
first" line; a key's ⋯ is a `Dots` in the first line of its row, its Remove asking
in the row;
a provider's and a role's Remove, and a role's Disable where it has users,
are items of the `Dots` that is the `menu` of the panel's `FoldHead`
(`ProviderMenu`, `RoleMenu`), asking through the panel's `useAsk`
and a `Question` in its body, and the item opens the fold first (`ui.open = true`),
so that the question has its place,
the new item's form under an `Adder` that has no button of its own,
the card's ⋯ holding the item that shows it (`cardMenu`),
a role's set and the capabilities a `Choices` of the class `cap-grid`,
inside the role's fold Capabilities (`roleUI`'s `capsOpen`, a `Foldable` that opens by
itself where the set holds an unsaved change or differs from the stored one,
and where the unsaved dialog opens the role), a user's New API key a `Foldable`
(`userUI`'s `keyOpen`; My profile's `profile.keyOpen`), both forgotten at a sign-out.
A user's new password, one's current one,
a provider's client secret and a key just made are a part's own state,
never a draft of the forms' store;
a load that went through forgets the forms of the users,
roles and providers it no longer gives; at a sign-out,
and for another user after a 401 (`MassimoParts.signedOut`), every list, panel,
new item's form and message is forgotten.
The log (`ui/src/log/`, AP UiParts Block 11) is drawn once into its section,
`section#logview`, the skeleton's alone, at the page's start (`log.mount`,
from `init`), and updated in place;
`index.tsx` hands the pages' store the log's address of its own (`ownAddress`:
`address.ts`' `logHash` and `readLogHash`,
the address unchanged to the character) and registers `log`,
which `app.js` and `header.js` call (the loads, the poll, the stream,
the Cubes' changes) and the UI tests read; `state.ts` holds `logState`,
a `live` object, the lines the API's events as plain objects;
`lines.ts` a line made of an event (`logLine`),
its type `LogEvent` the file's own,
since the API file has no schema of a log line (only `LogCursorBeyond`),
a summary's fields read by name as each kind has them;
`text.ts` the line's words; `store.ts` the reads (the first page,
the poll under All Cubes with `after=` and its 409, Older with its question,
a command's detail, the users, every Cube's rooms), the stream's live lines,
the matching, the choices' changes, `view` (the lines drawn, newest first,
followed in place: a new line on top, the oldest out,
worked out again only at a change of the choices or a load) and the scroll of
the lines' box: the first line in view, among those that stay,
put back where it stood as lines come in on top, the scroll kept at a full draw;
`choices.ts` the choices' options and the device chosen put right against the devices;
`alerts.ts` the open alerts, `logAlerts`, each with whether it is seen,
☰'s sign and the marks, and the settle;
under "open alerts" `store.ts` draws the alerts' lines (`openLines`)
in place of the log's;
`blocks.ts` the lines in blocks of about 200,
cut over the lines' own order (not over what the filter shows) and kept by the
lines' keys, so that a new line draws its block alone, not every line,
and a line keeps its block, and so its element, through any filter or load;
`index.tsx`' `signedOut`, which `MassimoParts.signedOut` calls,
forgets the log of whoever was in but its choices (UiParts D209),
and its `serverEvent`, which `MassimoParts.serverEvent` calls,
has a Cube's log shown read on from its newest line at the stream's `resync`,
once the page's own load or Older has ended (UiParts D208);
`Log.tsx` and `Line.tsx` the parts, with the markup,
classes and ids of the partial and the template they replace,
a line's alert and its command's detail read by the line itself.
A line keeps its key while it is the same event: its id with its Cube's serial,
a live line its count,
which a page loaded afterwards takes on for the same event, by its time,
kind and device, as the load decides which live lines it holds already.
The page's chrome says where they are unsaved (`ui/src/chrome/`,
AP UnsavedMarks Block 5), a region of its own drawn once as `parts.js` loads:
a section's pill in its `span.section-pill` beside the badges (`Cards.tsx`),
the forms it shows the beginnings of their keys in `data-forms`,
its entry's name the text key in `data-title`;
a ☰ entry's disk after its name (`Menu.tsx`,
the forms of each page in `chrome/pages.ts`:
System settings' `users roles providers integrations`; Cube settings' `cube`;
Personal settings' `profile scheme`);
☰'s badge at its bottom corner (`span.menu-badge`,
there while it holds a mark or a count):
its mark, the worse of the log's,
which the log's part (`ui/src/log/alerts.ts`) hands it as
`MassimoParts.chrome.log(unseen, open, tone)`,
and the forms' of every entry (`unsavedTone`),
named in ☰'s name and tooltip,
then the log's count, "2/5" or "5" (`LogCount`),
which its Log entry shows at its end too.
☰ and the header's page buttons are the chrome's too (AP UiParts Block 14,
`ui/src/chrome/Menu.tsx`),
drawn into the header's `nav#nav`: ↑, Rooms and ☰,
its first row Massimo's mark (the shared `Brand`) and the server's version,
which `header.js` hands it as `MassimoParts.chrome.version(v)`,
and its entries from the shared list of the pages of ☰
(`ui/src/shared/menupages.ts`), the pages' store (`ui/src/shared/pages.ts`) and
who is in (`ui/src/shared/me.ts`), worded by its `whoOf`,
as the personal page's row words it: Sign out or Forget key,
and whose Personal settings they are;
in the app App settings and This server's settings,
by its `appAppSettings` and `appServerSettings`, and Select server,
by `appConnect` of `login.js`, between two rules, one in a browser,
and Sign out by its `logout`,
which in the app shows the app's list by `appConnect`.
My settings (`ui/src/prefs/`,
AP UiParts Block 13) draws their rows into `#prefs-rows` as `parts.js` loads,
before `init` applies the settings; the rows read `state.settings`,
a `live` object of `shared/data.ts`, and `state.device`,
the settings kept for this device alone,
which `setSetting` and `storeDeviceOverrides` write as before,
so that a row follows its setting alone; no plain script calls it;
`rows.tsx` a row with its switch that keeps the setting on this device alone (`DevRow`),
`Settings.tsx` the rows: each saved as it is changed, the poll as it is left,
a poll being typed kept as a draft through the settings applied again (without
the "changed meanwhile" notice, which the plain field had not:
leaving the field for Take theirs would save it).
The Appearance card is drawn into `#appearance` the same way,
`theme.js` keeping `applyAppearance`, which `app.js` calls,
and the system's changes it follows: `Appearance.tsx` its rows,
its ⋯ in the column's cell at the right end of the title's row
(Customise…, Export, Import…, with the file input beside it),
the line of what came of them and the editor while it is open,
and beside the window's and the radio's choice their drawing as the page shows it (`Icon`,
`Sign`), drawn again by the icons' signal;
`theme.js` applies the choices to the page and writes into none of it;
`scheme.ts` the editor's state beside `theme.js`' `themeState.draft` and `base`,
signals of `shared/data.ts`, which the page applies as the draft changes,
and what Save as, Delete, Export and Import do; `Editor.tsx` the editor,
a `useForm` of the key `scheme`,
its changes the draft's colours and the name typed against the scheme it started from,
Save as a `SaveButton` beside the name, off while the editor holds no change,
Enter in the name saving only where it would (UiParts D204),
Reset putting both back, a hex field's text typed or refused kept by the field;
closing the editor drops the draft and forgets its form, and so does a sign-out.
Notifications (`ui/src/notify/`, AP UiParts Block 13) is a part alone,
drawn into `#notify-sec` as `parts.js` loads and read each time the personal
page is shown, the line emptied first, as `notify.js` read it;
it registers `notify` (`render`, `save`, `takeSave`, `sendNow`),
which `app.js` calls at a change of language,
`login.js`' `holdPushes` and `resumePushes` around a sign-in,
holding a save that waits and sending it again,
and its `logout` before the session ends;
`store.ts` holds the kinds with their defaults, the rules once read,
the devices, this browser's endpoint,
the name of this device typed and the line with whose outcome it shows;
`send.ts` what it reads and sends, line for line as `notify.js` did,
a read that finds a change of the rules waiting keeping the rules shown,
which that change sends; `Notify.tsx` the card: a device's ⋯ with its Remove,
a rule's switch,
saved a second after the last change,
its delay or threshold a draft of the rule shown with its limit,
taken as the field is left; a rule has no Save,
so the card has no marks (UnsavedMarks D6-A).
The rules are off until this session's first read has answered, so that a
change does not send the defaults over the rules the user has.
Sign out sends a change still waiting at once, under the user's own token,
as it sends the waiting settings (`sendNow`, UiParts D205);
for another user after a 401 `holdPushes` takes it and drops it,
for the same user sends it again.
At a sign-out, and for another user after a 401, the rules, the devices, the
name typed and the line are forgotten; an answer after it is dropped.
The toast and the service worker's language stay plain in `notify.js`.
My profile (`ui/src/profile/`, AP UiParts Block 13) is a part alone,
drawn into `#profile-sec` as `parts.js` loads,
for the user who is in names (`me` of `shared/me.ts`, `state.me` underneath,
which `applyCaps` of `login.js` writes at every read of who is in),
and read each time the personal page is shown, as `profile.js` read it:
the user (`GET …/me/profile`), the enabled providers where none are known yet,
then its sessions and keys and its identities,
and after every change made there the users again where the signed-in user may read them,
then My profile; `store.ts` holds the user as that read gave it, the providers,
`reads`, the link come back shown to confirm, Change password open,
the two message lines' outcomes and the API key marked, `marked`:
the pages' store hands `index.tsx` what the card's address holds after its `?`
as it reads an address, before the page is shown,
null for another address (`readCardAddress` of `shared/pages.ts`),
which sets the key `#profile?key=<id>` names, or none (`markKey`),
and asks the second factor's fold to start the setup for `#profile?factor`
(`askFactor`);
the first drawing of the keys after it brings its row into the middle of the
window and keeps it there for two seconds (`keysDrawn` of `Profile.tsx`,
`keepInView` of `shared/card.ts`), and the next page shown after that,
My profile again among them, takes it away (`viewshown`); in the app,
a key marked among those the last sign-in's `setToken` answered as revoked
(`signInRevoked` of `shared/app.ts`) is marked no more as the page is shown,
a toast naming it, and the app's status is read again then (`readApp`),
for the key of this device;
`send.ts` what it reads and sends through its runner,
the requests of `profile.js`, `linked.js` and `login.js`' `changeOwnPassword`,
in the order: the user, the providers where none are known yet,
then the sessions and keys and the identities together; `Profile.tsx` the parts:
the display name a `useForm` of the key `profile:name` and the own password one
of `profile:password`, each with Reset and Save by its state,
the password's three fields its part's own state,
never a draft and kept by no key,
the form's marks knowing only that a new password is typed,
the current one alone, as a password manager fills it in,
being none (UnsavedMarks D28); the shared `Tokens` and `Identities`,
the latter `quiet` and with the Link buttons after it,
and the link come back above it, its title taking the focus as it comes.
Another user signed in draws all of it from nothing: at a sign-out,
and for another user after a 401,
`MassimoParts.signedOut` sets who is in to null,
which takes the parts and what is typed in them away, and forgets the user read,
the link shown and the messages; an answer after it is dropped (`session.ts`);
the key marked stays, the page's address having named it.
No plain script calls it.
Integrations (`ui/src/integrations/`) is a part alone,
drawn into `#sys-integrations-body` and read each time System settings is shown;
no plain script calls it:
`store.ts` holds what it shows as the last loads gave it,
the newest read of each kind, a number per kind,
and per integration for its panel,
beside the session's dropping the answer of a read that a later one of its kind
was asked after, whether the LAN's answer has come (`seen`), each panel open,
each request closed, the message line and the readings of an approval again,
every 3 s in its first minute and every 15 s after,
stopped while the list is not visible (another page,
the card folded) and at a sign-out,
and started again by every load of the list that went through,
which says a key collected meanwhile, and what it sends;
`Integrations.tsx` its parts, the facts a `KvList`,
a request's maximum and an integration's a `Choices` under a legend,
of the class `integration-caps`,
an integration's name and its maximum each a `useForm` of the key
`integrations:<uuid>:name` and `:max`,
Acts as a `Select` with its draft beside Link,
Refuse a `useAsk` with a `Question` beside Approve,
Revoke the same, an item of the `Dots` in the panel's head
(`IntegrationMenu`), which opens a closed panel
and reads its users first, as its opening does;
a request's maximum has chosen at first what whoever approves has themselves,
of what an integration may have (AP SecondFactor, D108-C).
Apartments (`ui/src/apartments/`) is a part alone,
drawn into `#sys-apartments-body` and read each time System settings is shown
with `apartments`; no plain script calls it:
`store.ts` holds the apartments, the stays of those whose panel is open,
the Cubes with their rooms (for the picker and the rooms' names),
and the requests, a read of each kind dropped where a later one was asked
(and after a sign-out); the page does no zone arithmetic (D51-E; `zone.ts` is gone):
a stay's date and time typed are sent as one local text, the defaults 15:00 and 11:00
are constants of `Apartments.tsx`, and `shared/zones.tsx` only offers the zone names
(`ZoneList`, a datalist) and says whether a zone names a place (`zoneNamed`, the server's
rule); `Apartments.tsx` its parts, each apartment a `Fold`
whose head has a `Dots` (**Remove**, a `Question` of the kind warning),
the rooms and the stays `ListRow`s with their own ⋯, the room picker a `Picker`
with a group per Cube, the stay form's greyed button and items by `useTipOn`.
The Cubes' backups (`ui/src/backups/`) draw Maintenance's folds, Cube backups,
into `#backups-cubes`, when Maintenance is shown, and Cube settings' box,
Backup and restore, into `#cube-backup-body`, a box per Cube and place,
and registers `cubeChanged`, `restoreEvent` and `resynced`,
which `app.js` calls at a change of the Cube chosen,
at the stream's restore events and at its resync;
`store.ts` keeps what a Cube has by its serial, live,
so that its boxes on both pages show the same: its list,
whether the server keeps it, the comparisons,
the restore shown and the one sent,
a running one shown as unseen at a resync (`app.js`'s resync handler calls `resynced`);
each box's message line and format by its place and serial; each fold open,
a single Cube's at first; the Cubes not served that keep backups,
as `GET /api/v1/backups/unserved` last listed them (`unserved`,
read at the page's showing and after a delete, not `state.found`);
and what it reads and sends; `Backups.tsx` the box,
a fold a `Fold` whose `FoldHead` has the Cube's sign `after` its serial,
a backup's actions a `Dots` of `MenuItem`s, the `menu` of its `FoldHead`,
its deletion a `useAsk` with a `Question` under it;
a restore's plan (`PlanBox`) has Send as the button of a `useAsk` with a warning `Question`
(AP Dropdowns v1.3, Block 14): Send stays drawn, off, while Yes is sent,
so that the question stays with it, and the plan's title is the `row` that takes the focus
once the restore is taken and Send has gone;
a Cube not served has a fold whose head has a `Badge` in place of the sign,
and a box drawn with `served` false.
Leaving the page (`ui/src/leaving/`) is a region of its own,
a dialog without a place in any page's region:
it is no part of the page's chrome, and no region imports another,
so it knows the forms only through `forms.ts`.
`index.tsx` draws a `FormsDialog` into `#leaving` at the end of the page as soon
as `parts.js` loads,
and adds its `beforeunload` and `pagehide` listeners only while `changedItems` has any,
removed once none has,
since a page with a `beforeunload` listener can lose the browser's back and forward cache:
at the prompt it counts the forms left (`leaveForms`),
and the dialog with Close comes `STAY_AFTER_MS` (a second) later where the page
is still there: a browser does not tell the page the user's answer,
and a page that is left runs on until the next one comes (a Pi 1 is slow to send it),
so the dialog shown at once would come on a page that is leaving;
`pagehide` takes back the dialog of a stay, and one that waits to come,
so that a page kept for the back button comes back without it;
once the last form is saved, reset or forgotten,
the dialog closes and a sign-out's question is answered as a sign-out;
it registers `signOut(label)`, which `logout` of `login.js` awaits first,
the dialog with Stay and the label of the page's own button,
resolving true at once where no form has changes, and `changes()`,
which `somethingOpen` of `header.js` asks,
so that a newer server's reload waits.
After a 401, the sign-in of `askLogin` forgets every form (`settleSignIn` of `login.js`,
which calls `forgetSession`, the page's part of `logout`,
and with it `MassimoParts.signedOut`) where the user who signs in is not the one who was,
by `/me`'s user or mode, before the reads that waited for it are sent again.
Moving inside the page (the pages' store, the Cube choice) unloads nothing,
so nothing asks there.
The sign-in is a region of its own (`ui/src/signin/`, AP UiParts' Block 14),
drawn once as `parts.js` loads and from then on by its signals:
its card into the skeleton's `<dialog id="login-dialog">`,
which `askLogin` of `login.js` shows, not modal, and closes;
`askLogin` hands the card the way to open on,
a provider's refusal and the sign-in it answers (`MassimoParts.signIn.open`),
the card empties its fields,
chooses the way and gives the focus in the drawing that follows, and each way,
the password, a key or the fingerprint,
sets the token and goes on to `finishSignIn`, which settles the sign-in,
closes the dialog and starts the page as the plain handlers did.
Each way, and a provider's button,
takes the card's opening and the session's number as it is used
(`opening` of `signin/store.ts`),
and after each answer acts only while both hold (AP LooseEnds, D44):
the same session, the same opening still the card's, open,
and not taken by a way that has set its token in it (`still`, `take`;
a provider's start takes none: it sets no token,
and a navigation it starts that leaves the page standing
leaves the opening to the other ways).
An answer that comes later writes no line, asks for no focus and sets no token;
a session it made is ended (AP AccessEnds, D2),
by `POST /api/v1/logout` with it (`endSession` of `login.js`),
and the app's bridge, which keeps the fingerprint's as `setToken` would,
is left with none where the page holds no token, as after a sign-out
(where it still holds a session, which only a script's close of the card leaves,
the app has ended that session already and keeps the fingerprint's, ended);
and a provider's address, which `startProvider` answers, is not opened.
The password's and the key's Sign in and the providers' buttons turn for a request
of their opening alone (`useBusy`'s epoch, the card's `opened`).
The login by fingerprint keeps the card working (`card.working`)
from its press until the card has closed,
and starts only while no other way's request of the opening runs:
the app ends the session it held as it keeps the fingerprint's,
so that a session another way made meanwhile would be ended under the page.
Its fields are not controlled (UiParts D210): no draw sets what a name,
a password or a key field holds, so that a password manager's fill stays;
they are read at the submit and emptied at each opening;
once the card has closed on a sign-in or a new owner (`done(true)` of `askLogin`,
`MassimoParts.signIn.closed(ok)`) and the page's first reads after it have settled,
answered or failed (`afterLogin`, `loadMeAndPreferences`,
`MassimoParts.signIn.settled`, `card.succeeded`), the password,
Again and the API key are emptied too,
and an eye that shows a password is hidden again;
the name stays until the next opening (AP LooseEnds, D13, D41-A,
which changes UiParts D210 and FirstOwner D43).
A refusal, Skip for now, Back to the page, Escape,
Keep it open and the app's Cancel empty nothing;
a card opened again before the reads settle has emptied its fields at the opening,
and nothing empties what is typed in it then.
The app's status of the login by fingerprint is read at each opening and after a
fingerprint refused (`app.ts`),
and with it the server the line above the title names (`Server.tsx`,
`serverOf` of `signin/app.ts`), its ⓘ closed at each opening;
the fingerprint's button and Sign in turn until the sign-in has settled,
and the button stays the same element while the system's prompt is open;
a login not kept shows its box, the focus on Try again,
and the sign-in waits for the choice.
The providers' list comes from `renderLoginProviders`,
the self-signed certificate's line from `renderTLS` of `header.js`;
a change of language draws the card's texts again and reads the providers no more.
A sign-out, and another user's sign-in after a 401 (`forgetSession` of `login.js`),
clears who is in for the plain code and for the parts in one turn (`state.me`,
then `MassimoParts.signedOut`, which raises the session's number first),
then forgets the settings that followed the user,
the lines saying a write was not sent, the House's panel,
the stream and the Cubes' data, shows the tiles,
and only then awaits the signed-out language's table (UiParts D211):
nothing of the user who left is drawn, shown, read or answered while it loads.
Every region drops an answer that comes after a sign-out:
it takes the session's number (`shared/session.ts`) before its request and writes, says,
reloads and sends nothing after it where the number has changed,
also no second request of its own after the first one's answer (a device's
settings and its name, a copy's programme after its settings,
a setpoint after the read of a preset),
as Blocks 10 to 13 built it and as the regions moved before them do since (UiParts D212):
the Cubes' pairing and rooms, a Cube's devices and the Cubes' actions,
a room's configuration, a device's detail and the virtual thermostat's settings,
the devices without a room,
the House panel's writes (which stop at the next room), the repairs,
the form that puts a device into a room and the header's search for Cubes.
The plain loads hold the rule too: the Cubes (`loadCubes`, `loadTimeZone`),
the rooms (`loadRooms`, `refresh`), a device's detail (`deviceDetail`),
a tile's writes (`setpointRequest`, `setLock`, `deleteRoom`),
who is in (`loadMe`) and the settings (`loadPreferences`,
`pushPreferences`) take the number as `MassimoParts.session()` and ask
`MassimoParts.stillSession(n)` after the answer and after its error;
a late answer writes, draws and says nothing and still settles, the Cubes',
the rooms' and `refresh` to `false`,
which a plain chain tests before it goes on,
so that every awaiter's `finally` runs and nothing of the next session waits on
the one before; a part's awaiter asks its own session.
Two requests of the sign-in card take no number:
Create the owner (`Owner.tsx`) and Keep it open (`KeepOpen.tsx`) are bound to
the card's ask instead,
which is ended once and does nothing for an ask closed already (`done`,
`finishSignIn`), and they run on an open server,
where no sign-out ends a session and another user signs in only through this card,
which they themselves end in.
Create the owner needs no check of its opening either (AP AccessEnds, D1):
while it turns, `card.working` keeps every way out of the card off,
and `card.creating` keeps another request's 401 from turning the card,
so that only a script's close of the dialog could end its opening before its `setToken`.
Who is in (`shared/me.ts`) draws the open server's warning into `#open-banner-slot`.
The first owner's form is the sign-in card's other state (`Owner.tsx`),
which `loadMe` opens through `askLogin("owner")` (AP FirstOwner),
drawn once with the card and only hidden,
its fields not controlled as the card's;
the app's status of the login by fingerprint is read at each opening (`app.ts`),
for its switch;
its Create the owner turns until the card has closed,
through the app's keeping of the login and the read of who is in after it,
so that a second tap creates nothing (UiParts D213).
Keep it open… shows the card's other step in the form's place (`KeepOpen.tsx`,
the store's `card.ownerStep`):
the confirmation with the page's address to enter,
whose Keep it open writes `auth.keep_open`, reads who is in and closes the card,
the card's `card.working` keeping Back and Select server off meanwhile;
`keepAsk` and `keepBack` of `signin/store.ts` go there and back,
what is typed in both kept.
Start from a backup… shows the third step (`FromBackup.tsx`,
`card.ownerStep` `backup`) in place of both,
outside their one place of one height,
since what it shows grows with the backup;
`backupAsk` and `backupBack` go there and back, the key's field emptied,
a sign-out's `forgetCard` empties the whole step (`card.forgot`),
and `restoring` marks a restore sent,
so that the turn to the sign-in that follows the restart (`toSignIn`) says that
the backup's users sign in now.
Its requests take no session's number, as the card's other two:
they run on an open server,
`card.working` keeping every way out of the card off.
A part's place among plain siblings is an element of the class `part-slot`,
which takes no box of its own (`display: contents`),
so that the part's element is laid out as if it stood there itself.
`make ui` bundles it with esbuild, through esbuild's Go API (`tools/uibundle`,
a module of its own, its `README.md`),
into `ui/parts.js`: one classic script, minified, for ES2022,
with the vendored packages' licence comments at its end.
The page loads it after the plain scripts, whose globals a part calls.
git does not keep the bundle:
every target of the Makefile that compiles Go makes it first,
and so do the scripts of the UI suite, the LAN test and the store fixture,
CI and the Homebrew formula;
`go build` without it stops at the `go:embed` line of `ui.go`, which names it.
Preact 11.2.0 and @preact/signals 2.11.4 are vendored under
`third_party/preact/` (its `README.md`);
the bundler takes them from there and refuses any other import.
`make ui-check` type-checks `ui/src/` with `tsc --noEmit` (its `tsconfig.json`:
strict, the vendored types by `paths`),
then checks its hooks with Biome's two rules (`tools/ui-check/biome.jsonc`):
a hook at the top of a part's drawing,
never after an early return or in a branch,
and an effect that lists what it reads,
or says why not in a `biome-ignore` comment with its reason;
with the TypeScript and the Biome `tools/ui-check/` locks (its `README.md`),
and CI's job UI types runs it.
What a part reads from the API is typed by `ui/src/api.d.ts`,
one declaration per schema of `docs/api-v1-openapi.yaml`,
`Cube`, `Room` or `Device`, which a part imports with `import type`:
`make api-types` writes it (`tools/apitypes`, its `README.md`),
git keeps it, and `go test` fails while it does not follow the OpenAPI file.

Two tests hold the files of both kinds of region to the contract.
`TestUIFileHeaders`: every `ui/*.js` and `ui/*.css` opens with the SPDX line
and the copyright line, and every file under `ui/src/` with both as `//` lines,
then its `@file` header, which names its own path from the repository root
and says what the file is for.
`TestUINoHTMLInjection`: no script and no part puts markup into the page from a
string (`innerHTML`, `outerHTML`, `insertAdjacentHTML`, `document.write`,
`dangerouslySetInnerHTML`) or sets an inline handler (`setAttribute("on…")`,
an `on…=` attribute in `ui/*.html` or a partial),
and no part carries a `data-i18n`, which `applyI18n` would write over;
comments are left out, so that prose may name them.

`ui/connect.html` is a second page, the apps' (docs/app.md),
served at `/ui/connect.html` as it is, not assembled:
its markup, its templates and `<base href="../">`,
so that its URLs resolve as those of the page at `/`;
it loads `browser-probe.js` and `browser-check.js` in `<head>`, then `i18n.js`,
`components.js` and its bundle `connect-parts.js`, not `app.js`.
`go test ./internal/server` checks the ids and templates its modules look up
(`ui/src/connect.tsx` and `ui/src/connect/`, read as sources, the bundle being
minified) against it (`uiPageScripts` in `ui_test.go`) and its texts as the page's.

One file is not the project's: `ui/vendor/opaque.js`,
`@serenity-kit/opaque` as published, the OPAQUE client in WebAssembly,
which the sign-in needs and which the browser does not offer
(`ui/vendor/README.md` says which version, its licence and how to update it;
`ui/vendor/opaque.LICENSE-3RD-PARTY` the licence texts of the Rust crates in it,
which the credits carry and the page does not serve).
`components.js` imports it when a sign-in first needs it, not with the page,
for `login.js` and for the connect page's password ask (AP MobileApp, D162-A),
and the page's `Content-Security-Policy` allows WebAssembly to compile
(`'wasm-unsafe-eval'`) for it, the connect page's too;
`go test ./internal/server` checks the file's SHA-256.
Nor is the Preact the bundle holds, which `go test ./internal/server`
checks the same way (`third_party/preact/README.md`).
