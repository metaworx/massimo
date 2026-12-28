# NOTE ReaderDocs v1.0: blocks 7 to 10 as run

## Decisions

- **D15-A.** The contract's rule "Documents move with the code" names
  the pages under `docs/admin/` for the command line,
  the reach `README.md`'s text had (the owner, 2026-12-26).
- **The start page's "supported" words** are the owner's (2026-12-26),
  all eight questions answered with the first option:
  firmware 1.1.3 is supported, other versions are untested and may work;
  RT, WT and shutter contact are supported, RT+ is expected to work, untested,
  the eco button is shown and kept, not operated;
  pairing is supported, removal and moves with care and a backup;
  the hosts are Linux amd64, Raspberry Pi 32 and 64 bit,
  Windows 10 and 11 64-bit and macOS 12 or later on Apple silicon,
  an Intel Mac is built, not tested;
  the radio commands sent without being asked are named;
  going back is "stop Massimo; your Cube keeps what you changed";
  nothing is required of the portal; several Cubes are served.
- **The fourth automatic send** is on the start page too
  (the owner, 2026-12-26):
  a settings run that a restart cut off is carried on.
  Unlike the first three it can be cancelled, and the page says so.

## Deviations

- **Block 7's link check is wider than planned.**
  It also refuses `tree/main` and `raw/main` addresses,
  and `tools/identifiers` reads more spellings of a radio address in prose.
  The heading check allows a lead-in up to a limit of its own.
  The F-Droid page's `blob/main` links are not covered.
- **Block 8 adds `site.py check --no-docs`.**
  The F-Droid tests build the site without documents,
  where the landing page's links to the install pages lead nowhere;
  the new form checks such a build and refuses a site that has documents.
- **Block 9: text that reached `README.md` during the run was moved, not dropped.**
  Four lines on `restore` came with main and now sit in `docs/admin/cli.md`.
  A comment above "Server" in `README.md` asks the same of later merges.
- **Block 9 corrects settings rows.**
  The new check found 33 settings without a row;
  the rows of the API token, the listen, log and data settings
  and the update channel were corrected after the review.
- **Block 10 corrects three sentences of `README.md`**
  so that it agrees with the start page:
  removing a device, the radio duty cycle and the platforms.

## Findings left open

- **For the owner:** the install overview offers the server add-on
  on an Android phone; the start page's list of hosts does not name it.
- **The landing page** (`packaging/site/index.html`) names eco buttons
  without the owner's limit; Block 14 corrects it.
- **Text on its way into `README.md`** from `feat/apartments`, `feat/heatsource`
  and `feat/mail` belongs in `docs/admin/cli.md` at their merges:
  the rollback sentence, `units` in the scopes of `store restore`
  and the paragraph on `massimo mail off`.
- **`docs/proxy.md`:** the wording on the proxy's serial setting
  does not match its row in the configuration page.
- **`docs/roadmap.md`** names a "Code signing policy" section
  that `README.md` does not have.
- **The home page line of the packages and units** and the 0.20 follow-up
  still wait for the upward merge by the session
  "Organize and plan the LeftOpen analyses".
- **Unverified for want of a platform or hardware:**
  every Windows, macOS, Homebrew, apt and Android command of the new pages,
  the settings run across a restart and its cancellation,
  the portal exceptions, real removals,
  and going back to the original software after changes,
  which is the owner's hardware test.
  The French, Italian, Dutch and Polish settings hint
  was not read by a native speaker.
