# NOTE IncidentTools v1.1: blocks 10 and 11 as built

## Decisions

Taken by the owner since v1.1 was written, 2026-12-26.
P7 to P10 are closed by D21 to D24.

- **D21-A** (was P7):
  only an owner's session switches the mode on;
  an API key, the settings file's key and a maintenance session are refused.
- **D22-A** (was P8):
  the page shows the key once, and a button enters with it;
  the owner's ordinary session is refused from then on.
- **D23-B** (was P9):
  a tick box beside the button keeps the Cube proxies open,
  unticked by default.
- **D24-A** (was P10):
  the warning reads the open `invalidated` log alerts;
  holders of `audit` see it.
- **D25,** open: a session the app made from a key, at the switch.
  - D25-A (as built; the security review judged it sound):
    it counts as a session and must give the password.
  - D25-B: it is refused outright.

The register's next decision is D26.

## Deviation

Block 11: none.

Block 10:

- `POST /api/v1/maintenance/on` takes a field, `keep_proxies` (D23-B),
  where the plan has none.
- A second press while the mode is on gets the mode's `503` and no key,
  while a second `massimo maintenance on` on the box replaces the key:
  the box wins.
- The switch spends the password mark, after the security review:
  one entry of the password switches on once.
- A key of a mode ended on the box leaves the screen:
  the page asks `/healthz` every 5 s while the key is shown.
- `ui/header.js` and a shared `ui/src/shared/maintkey.ts`
  changed beyond what the plan names.

## Findings left open

Block 11:

- A removal run on the command line may reach an open page only at the next
  showing of Maintenance (not checked).
- With an older removal alert still open after the newest is settled,
  the warning shows the older day.

Block 10:

- A reload, closed tab, dropped network or sign-out before the key is copied
  leaves the mode on, with only the box to end it (in the documents).
- Sessions are ended before the mode is switched off (in the documents).
- The switch's event line carries `by` twice:
  the general event line adds it for every kind,
  and the UI's text reads the summary's.
- A stolen session with a fresh mark (5 minutes,
  sliding to at most 30) switches on once without the password being typed:
  the standing rule of the mark (D7-D).
- Older than this block:
  a wrong key at `maintenance/enter` counts against the address,
  so clients behind one untrusted reverse proxy can lock each other out of the
  entry.

Not tested:

- Not run on Blocks 10 and 11: the whole Go suite, the UI suite but for
  `test_maintenance.py` and `test_server_backups.py` in the 1100-en case,
  the emulator test.
- Not tried: a real service, a phone, hardware,
  a press during a running restore, a real browser's clipboard,
  the Android WebView.
- The FR, IT, NL and PL texts are machine-translated and unreviewed.
