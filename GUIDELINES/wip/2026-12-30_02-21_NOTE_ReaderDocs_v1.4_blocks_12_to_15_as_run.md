# NOTE ReaderDocs v1.4: blocks 12 to 15 as run

## Decisions

- **D30-A:** the NOTE on Blocks 11, 16, 17 and 18
  rode with Block 12's pull request.
- **D31-B:** the Linux install test is run by hand after a release;
  `docs/releasing.md` has the step, and no workflow runs it.
- **D32-B:** the site's home page says what Massimo is,
  and its top is built from the README's opening through a fragment.
  The install text is in the install pages only;
  the home page has one line per platform that links there,
  and its old anchors keep answering.
  This is a new block, not yet in the plan.

## Deviations

- **Block 12 moved three sections its table does not name**
  ("Maintenance mode", "When all passwords were removed",
  "Restoring a Cube") into `docs/use/app-servers.md`;
  Block 13 moved them on to the web UI's pages.
- **Block 13 went by headings,** since the table's line numbers
  were older than the file.
  The sign-in page has new headings over what it holds.
  The maintenance card stands in `docs/use/web-start.md`,
  the owner's switch in `docs/use/web-maintenance.md`.
- **Block 13 changed `docs/app.md`:** removing a server
  names the sessions left beside the keys.
  The passage dropped from "In the apps" as a repeat had said so,
  and `docs/app.md` had not.
- **Block 13 changed source files in comments** and one error text
  of the build tool, to cite the pages that hold the text.
- **Block 14's choices, each the owner's to change:**
  the sidebar is hidden on the landing page below 60rem;
  lists show titles without descriptions;
  the two old-address stubs are built and not listed
  (a comment line in `_documents.md`);
  two "(since 0.21)" marks, on the settings run
  and on `massimo maintenance`.
- **Block 14 refuses every link out of a channel,**
  the site's own addresses of another channel included.
- **Block 14's "(since x.y)" check** is part of `links.py`.
- **Block 15, K4** reads shell blocks only,
  by an allow-list of the block's language,
  and counts release binaries at the start of a line as the program.
- **Block 15, K5:** seven pictures were retaken;
  the picture check is part of `links.py`.
  A release cut retakes the pictures by a written step,
  not by `make release`.
- **Block 15, K7** is not in CI.
  The test runs only known download and preparation lines
  with the network on, and stops if the program runs before the cut.
  A block no scenario names fails `links.py`.
- **Block 19 has not run:** `main` is still 0.21.

## Findings left open

- **Long stretches under one heading:**
  Maintenance, Rooms, System settings, the log, the header,
  "The open pile", "My profile",
  and in `docs/ui-internals.md` "The shared parts" and "The parts".
- **Said twice:** maintenance mode in `docs/use/web-maintenance.md`
  and the card in `docs/use/web-start.md`,
  each in the manual's words and in the old page's.
- **The landing page** has a long paragraph on trust
  before the first install command, which is the plan's order.
- **The API page's "on this page"** lists second-level headings only.
- **CI builds only `main`'s tree with the real converter;**
  the old trees were built by hand.
- **The install test fails between releases**
  where a page runs ahead of the last release;
  the Linux page's `massimo cube status` is such a line.
  arm64 and armv6 blocks ran with the amd64 files.
- **K4 does not read** indented blocks, code spans,
  and a fence on a list item's own line.
- **Text other lines must move by hand** at their next merge of `main`:
  `feat/mail`, `feat/heatsource` and `feat/apartments`
  in `docs/ui.md`, `docs/user-manual.md` and `docs/app.md`;
  `maint/0.20` has six lines under "Rooms".
  The sessions "CI queue", "HeatSource" and "E-mail" were told.
- **Unverified:** a screen reader, other browsers and a real phone;
  the apt line of the landing page with a real repository;
  the failure marks of K4 on a runner;
  the macOS and Windows install blocks;
  the pictures on another machine's fonts.
