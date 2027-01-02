# The login by fingerprint in the app

How to sign in to a server in the app without typing your password each time.

The Massimo app for Android can sign you in to a server with your fingerprint,
so that you type your password once.

## Turning it on

1. Open the app and choose the server.
2. On the sign-in form, switch on **Enable login by fingerprint**,
   then sign in with your name and password as usual.
3. The phone asks for your fingerprint.
   Touch the sensor.

The app now keeps a key for you on the phone, locked by your fingerprint.
If you cancel the fingerprint, you are still signed in,
and the form offers **Try again** or **Sign in without it**.

The switch shows only where the phone has a fingerprint enrolled.

## Signing in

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

## The login is bound to the phone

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
- The [server's settings](app-servers.md#a-servers-settings) in the app
  say **Bound to this phone** for such a login.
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

## The phone's clock

The phone signs for the server by the server's own time,
which it learns from the server's answers,
so that a phone whose clock is wrong still works.
If the server finds the phone's time for it more than 30 seconds off even so,
the app says by how much, and whether it is ahead or behind:
**This phone's time for the server is … s ahead of the server's clock.
Try again.**
Try again, and if it stays, set the phone's clock to automatic time.

## When the fingerprint is asked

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

## The PIN, and a new fingerprint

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

## Not encrypted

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

## Forgetting a login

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
