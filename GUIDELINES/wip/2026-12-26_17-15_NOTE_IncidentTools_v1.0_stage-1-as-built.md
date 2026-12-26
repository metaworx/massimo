# NOTE IncidentTools v1.0: stage 1 as built

Blocks 1 to 6 are built, each on `claude/incidenttools-block-<n>`,
stacked, with the fixes of the reviews of Blocks 1, 2, 4 and 5.
The fixes of a block's review sit on the next block's branch where that
branch existed already.
Nothing is pushed.

## Deviation

Block 1, the mode:

- A session the maintenance key opened makes no credential:
  it is refused (`maintenance_session`) on the handover routes,
  on login by key and by one-time code, on making or re-keying an API key
  and on approving an integration.
  User administration and one-time codes for others stay allowed.
- "From the box itself" refuses every proxy header the server knows,
  `Via` among them, not the three the plan names.
- A setting that does not parse as an object reads as on.
- `on` while the mode is on makes a new key and ends the old key's sessions.
- `status` writes no audit row.
- A server without users gets no maintenance key.
- The key alone switches the mode off; no second factor is asked (D7-D).

Block 2, proxies, discovery, streams:

- The settings file's key gets no stream while the mode is on.
- Web push goes on (D8-A).
- A proxy client's lines sent before the switch do not reach the Cube after it;
  a write the Cube had begun is completed and logged with its true result.
- A setting that cannot be read keeps the proxies shut at start and ends the
  streams; it is logged once.

Block 3, the page:

- The card shows no "since": `/healthz` gives no time without a sign-in.
- "Switch off" is on the banner of a key's session, not on the card.
- The page reloads when the mode ends.

Block 4, invalidating:

- The day of the removal reaches the page in the response header
  `X-Massimo-Passwords-Removed` of `GET login/providers`, as a day.
- The keys' step also closes integrations' open requests.
- The label of the settings file's key is reserved (`token_label_reserved`).
- The audit row and the log event are written in the step's transaction.
- The times of the invalidations only go forward, by a second at least.
- The ways back are counted by role.
- `added -since` also lists changed settings, backup keys and targets,
  restores, updates, handovers, pairings and Cube changes.

Block 5, the restore:

- "Older" is decided without a clock:
  a backup counts as newer only where its own store holds exactly the time
  this store holds.
  Another box's backup counts as older.
- A user who exists on both sides keeps the live password;
  a live OPAQUE record is dropped where the restore changes the user's name
  or the key file.
- All one-time codes expire, live ones too.
- With the keys' step taken,
  a key of the backup is kept only where it is live here;
  this holds for the integrations scope too.
- A store without a time adopts the backup's; a restricted restore does not.
- The command has no scope question: `-plan` and the result say it.

## Findings left open

- **P5:**
  the Android app's prober does not pass `maintenance` on,
  so a real phone's connect page does not say "in maintenance".
- **P6:**
  no warning on the Maintenance page after an invalidation:
  the mechanism of `new_key` holds one occasion and has no place in the page.
- **D17,** open: a maintenance session may change its own user's password,
  second factor and provider link, the current password asked (D17-A, as built),
  or is refused there too (D17-B).
- A pairing start the Cube had begun at the switch is logged as not started.
- A pairing already running at the switch goes on until the Cube's timer ends.
- A reverse proxy on the box that adds no forwarding header makes every request
  look local.
- A new box, and files copied in by hand, bring old passwords back.
- New-box adoption of the times is tested in the store, not through the route.
- Not run: the whole Go suite, the UI suite but for the new maintenance file,
  the connect page's tests, Windows, a real service, hardware.
- Not seen in a browser: the sign-in card's line, the restore's notices,
  the card inside the app, the four machine-translated languages.

The register's next decision is D18.
