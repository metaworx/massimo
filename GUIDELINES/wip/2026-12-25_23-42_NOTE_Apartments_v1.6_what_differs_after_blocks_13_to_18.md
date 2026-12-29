# NOTE Apartments v1.6: what differs after Blocks 13 to 18

Where Blocks 13 to 18 and items 1 and 2 of Block 19 went differently from the plan's text,
and what they leave open.

## Decisions the text does not have

D69-A, D70-A and D71-A were taken on 2026-12-25 as recommended, D72-A the same day,
D73-A and D74-A on 2026-12-26.

- **D70-A holds for a link with `invite` alone** (Block 16).
  A link with `user=` and no code is a guest's that has a password:
  a server new to the app asks for it on the app's own sheet, as any link does.
- **D72-A replaces item 6 of Block 18, and the address in its item 3.**
  The step's id does not come back in the fragment.
  The tab that started keeps it in `sessionStorage`,
  and the way back is `#invite-back=<confirm code>` or `#invite-back-error=<reason>`:
  who follows a leaked address of the provider has no step.
  A guest that closes the tab on the way starts again with the code, which is not spent.
- **D73-A: items 3 and 4 of Block 19 are not built here.**
  AP HomePage Block 9 builds the apartments' cards and AP HouseSettings Block 10 the settings of all rooms,
  each in its own pull request once Apartments is in main.
  Block 19 ends with item 2.
  Until then who is limited to apartments keeps the apartment view as it is,
  and has no page for the settings of all rooms.
- **D74-A: the lines beside a setpoint change stay in a guest's log,**
  though they can tell a person from a program ("What main brought", below).
  They never say who, and a guest still reads that a command in its own room failed.
  The API document and the manual say so.

## Deviations

- **The migrations are 0400 to 0405,** `min_reader` 405, not 05xx (Block 19 item 1):
  v0.21 has 03xx, and `0300_log_setpoints` brings `log.room_id` and its index.
  A development store that ran our old 0300 to 0305 does not open any more
  ("table devices already exists"), and a downgrade does not help:
  it is made anew, or replaced by a copy from before them. No release had them.
- **A restore can limit a user** (Block 13):
  one whose role was a guest role before the restore, or in the backup, and is none after it,
  comes back with `users.scoped` set, owners excepted (as D56-A).
  Turning it off is one setting of the user.
- **No lookup for a user a provider creates** (Block 14, `email_mx`; items 3 and 4 leave it open):
  the provider has verified the address, and a DNS that fails would refuse the sign-in.
- **In the Android app the provider choice is not offered** (Block 18 item 9):
  Android opens the provider in its own browser, which cannot hand the way back to the WebView.
  The card says to use a browser. An app link for it would be a plan's work of its own.
- **No NOTE on AP HeatSource** (Block 17 item 8): its v1.3 has the rule in its own block.

## What main brought, for a scoped user

- **`set_by` has a value of its own for a scoped reader, `other`** (item 2):
  any user D64-A does not let it name, and a proxy.
  Such a line has no name, no command id, no params and no code, and `command=` does not find it.
  An integration that acts for the reader reads `user`, as the reader does.
- **The lines beside it can still tell a person from a program:**
  a write through the API leaves a `change` line, and `command` lines that name no device,
  a proxy's leaves `command` lines that name one.
  Another user's `command` and `unconfirmed` lines in a shared room carry a command id. No line says who.
- **The short list of changes in a room's ⋯ is not there for a scoped user** (item 2):
  it stands on AP SetpointHistory Block 7, which is not in main yet.
- **A settings run stops where its starter is limited to apartments meanwhile,**
  as where it loses the right to configure.
- The lines of a settings run are not in a scoped log (AP HouseSettings Block 10: a resident sees its rooms' progress).
- `room_name`, a new room made by a device's move, answers `404`:
  a new room is in no apartment, and no plan says which it would join.
- A room the server makes takes over no deleted room's row, and so none of its apartments.
  A number that another program deletes and uses again before the server reads the list
  keeps its row: the list holds the number, the name and the master address alone,
  so that this cannot be told from a rename.

## Open

- **For the owner, on a phone:** the privacy text of the app host's `/add`;
  the page's button in Chrome, Firefox and Samsung Internet, the app running and not;
  no code in the device's log on Android 8 to 12; the camera's scan;
  "Open in the browser" on an iPhone, its certificate warning included.
- **D50-D's hardware test** waits for the owner's word.
- **An invitation's link to the server on the phone itself loses the invitation in the app:**
  the app offers to open its own server instead of adding it (`openOwn`, `connect/core.ts`)
  and does not hand the code on.
- **The error text of a provider is logged uncut** at an ordinary sign-in and link
  (`internal/server/oidc.go`), on every line from v0.17 on:
  a fix belongs on the lowest one. The sign-in of an invitation cuts it.
- **`test_cube_save_after_the_sign_in`** (`tools/ui-test/test_sign_in_resend.py`)
  can fail on a host under heavy load, on main too:
  the page's own refresh, on its way as the session ends, meets a `401`
  that `watch.expected` does not list.
