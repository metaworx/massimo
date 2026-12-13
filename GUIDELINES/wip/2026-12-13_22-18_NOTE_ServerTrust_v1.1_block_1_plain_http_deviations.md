# NOTE ServerTrust v1.1: block 1 plain http deviations

Block 1, "The app sends nothing by itself over plain HTTP",
ships on `maint/0.18`.
Where it differs from the plan's wording, or leaves a finding open,
this NOTE holds it.

## Deviations

- **The key proof and the clock are not in 0.18.**
  Block 1's bullets for the key proof (`ServerApi.exchange`) and for the clock
  learnt from a plain answer's `Date` (`KeyProof.note`) cannot be done on
  `maint/0.18`: that code arrived on `main` only.
  They are a follow-up on `main`, after the upward merge.
  There an open conflict waits for the owner:
  a bound login must sign every request, so "no proof over plain HTTP"
  conflicts with "a tap works as today".
  It is put to the owner when the follow-up starts.

- **D26-A (the owner's): no kept key over any `http://` address.**
  The plan says to read what `fingerprint` and `plainOutside` allow and to
  "bring them under the same rule".
  The owner decided more:
  the login by fingerprint is refused over every `http://` address,
  the home network's private ranges included,
  whether the user's tap or the page starts it.
  A server with a plain address alone signs in by password.
  - One rule, `Origins.keyAllowed`,
    sits next to `Origins.plain` and `Origins.byItself`;
    `ServerApi.loginKey` and `ServerApi.revokeSelf` refuse to send the key where
    it fails (`KeyOverPlain`), and the Bridge's `fingerprint`, its tap rule,
    `login.status`'s `plain` and the Revoker's revoke by the key (Turn off,
    Remove, Forget all) ask it first.
  - Beyond the plan, the app now warns where the login is refused:
    the sign-in card's notice (`login.fingerprintPlain`, all six languages)
    and the bridge's refusal (`err_plain_login`, all six languages) say that
    the fingerprint sign-in needs an `https://` address, that the server is to
    be upgraded to speak https, and that address used.
  - The bridge's contract version is unchanged:
    `login.status`'s `plain` keeps its name and type and now means every
    `http://` address; `open` and `login.fingerprint` reject with the error
    shape they had.

## Findings left open

- **Store login and the sign-in's switch over a private `http://` address.**
  They still make a key there (only outside the private ranges they are refused,
  `Origins.plainOutside`), so the key arrives in the clear and, under D26-A,
  cannot be used at that address, only at an `https://` one.
  The sign-in card no longer offers the switch there (`plain` is now true),
  but the connect page's Store login still does, and its UI test relies on it.
  A decision for the owner: close it with the same rule, and change that test.

- **A WebView restored after a process kill** reloads a plain page an earlier
  tap opened, with the sealed session available to it.
  For Block 8.

- **An open plain page's own requests keep carrying the token after a network
  change.**
  For Block 8.
