# NOTE Apartments v1.6: what differs after Blocks 13 to 18

Where Blocks 13 to 18 went differently from the plan's text, and what they leave open.

## Decisions the text does not have

D69-A, D70-A and D71-A were taken on 2026-12-25 as recommended, D72-A the same day.

- **D70-A holds for a link with `invite` alone** (Block 16).
  A link with `user=` and no code is a guest's that has a password:
  a server new to the app asks for it on the app's own sheet, as any link does.
- **D72-A replaces item 6 of Block 18, and the address in its item 3.**
  The step's id does not come back in the fragment.
  The tab that started keeps it in `sessionStorage`,
  and the way back is `#invite-back=<confirm code>` or `#invite-back-error=<reason>`:
  who follows a leaked address of the provider has no step.
  A guest that closes the tab on the way starts again with the code, which is not spent.

## Deviations

- **The migrations are 0400 to 0405,** `min_reader` 405, not 05xx (Block 19 item 1):
  v0.21 has 03xx.
  They are renumbered before the merge into main.
- **`feat/0.21` is no more** once it is in main: Block 19 merges main alone.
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

## For the merge of main (Block 19)

- SetpointHistory has `log.room_id` and `log_room_time` too:
  they leave our devices migration and its down part, the columns stay in the lists,
  and our own way to a device's room stays.
  Its `set_by` names nobody on a scoped user's stream until the stream has the log's rule for names.
- docs/roadmap.md: main's text, with our additions to items 4 and 18 and item 28;
  item 18's sentence on a new room goes, since main has AP NewRoom;
  item 20 stays at the end of v0.22 (D27-C).

## Open

- **For the owner, on a phone:** the privacy text of the app host's `/add`;
  the page's button in Chrome, Firefox and Samsung Internet, the app running and not;
  no code in the device's log on Android 8 to 12; the camera's scan;
  "Open in the browser" on an iPhone, its certificate warning included.
- **D50-D's hardware test** waits for the owner's word.
- **The error text of a provider is logged uncut** at an ordinary sign-in and link
  (`internal/server/oidc.go`), on every line from v0.17 on:
  a fix belongs on the lowest one. The sign-in of an invitation cuts it.
- **`test_cube_save_after_the_sign_in`** (`tools/ui-test/test_sign_in_resend.py`)
  can fail on a host under heavy load, on main too:
  the page's own refresh, on its way as the session ends, meets a `401`
  that `watch.expected` does not list.
