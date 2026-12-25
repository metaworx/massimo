# Roadmap

What is still to be done, in order.
The frame is docs/design.md: target environments, architecture, drivers,
Loxone ownership, multi-user and the public server, with their phases.
What is done is in CHANGELOG.md, one section per release;
GUIDELINES/wip/HANDOVER.md is the context a session needs to work here.

1. **On the hardware**, by the owner, with a session watching the log:
   3. Pairing (docs/api-v1.md, "Pairing"): the six steps of pull request #10,
      the assumptions marked unverified in docs/cube-protocol.md,
      the copy of the room's settings on a real thermostat,
      `t:` on a device that answers.
   4. Write test step 1 repeated, to watch the follow-up re-reads and the
      budget reconnect in the log and the stream,
      once from the original software through the proxy.
   5. The UI on the boxes: real ages and a stale thermostat,
      a window opening live, a stream reconnect while `serve` restarts,
      the log texts with real changes.
   6. Windows on a real PC: docs/testing-windows.md step 7b (the Update button).
   7. macOS: a reboot with nobody logged in, the firewall rule across an update,
      an Intel Mac, a real Cube or the proxy on a Mac,
      the formula with `brew services`.
   8. netconfig: a broadcast `C` to a Cube on a wrong subnet;
      `discover` on a Cube with a static address.
   9. Discovery on the Pi with the spare Cube on the same network,
      with the DHCP flag in the found row.
2. **Packaging, the owner's steps** (the packaging plan's NOTE,
   "The owner's steps left"):
   the checks "Debian package (debian:trixie-slim)" and "(debian:bookworm-slim)"
   added to the ruleset on `main`;
   the repository `metaworx/homebrew-massimo` created,
   its deploy key in `HOMEBREW_TAP_DEPLOY_KEY` of the `signing` environment,
   then `gh workflow run publish.yml --ref <tag> -f tag=<tag>` once;
   until then the tap job skips itself.
   The first release with the deploy key set proves the Homebrew job.
3. **Packaging, the rest**
   (AP Packaging v1.0, Blocks 4 to 10, each a `PLAN+` revision when wanted,
   else `EXEC retire`): Windows code signing (none for now;
   SignPath Foundation first, Certum as fallback), rpm, the MSI and winget,
   a container image, the LoxBerry plugin, a notarized `.pkg` with a cask.
4. **The store, after stage (e)** (docs/store.md section 9):
   ownership per Cube, `-server` for the commands, secrets in the store,
   the export and import of design.md section 7, the PostgreSQL driver.
   When that export and import is written,
   the tables of AP Apartments join it: device lives, apartments,
   their rooms and stays, labels, and what a scope keeps.
5. **The UI when the server is gone**:
   a prominent notice, edits blocked, polling until it is back; brief ready.
7. **TLS, later**, each a plan of its own: UPnP, a local CA,
   a Pebble job in CI so that a test reaches an ACME server;
   the DNS hooks checking for `curl` and `jq`,
   which the Debian package does not name (HookDeps).
8. **Translations**:
   a native speaker's review of FR, IT, NL and PL;
   the server's error texts in the UI's language.
9. **Release engineering**:
   macOS notarization; log rotation through SIGHUP; the `edge` mode.
10. **Firmware dump** of the spare Cube once the FT232H is in (its procedure,
    `docs/firmware-extraction.md`,
    and the portal code it would revive are on the branch `archive/portal`),
    then the DataFlash and the portal reply format.
11. **Decisions for the owner**:
    the final set of built-in colour schemes (Massimo,
    High contrast and Graphite ship);
    real Cube serials and room names in the documents,
    the test reports and docs/screenshots (a fixture with placeholder names
    would take them out of the set);
    the items of docs/store.md section 10 marked open,
    and docs/server.md's once the server mode starts.
12. **Small ones**:
    the stale threshold once real data shows what fits;
    the UI ignoring the short `connected: false` of the six-hourly refresh and
    the budget reconnects; `serve -log` writing twice under a supervisor that
    keeps stderr; `detailsPanel` and `stepper` in components.js, written and
    without a caller; a UI test for each new panel in tools/ui-test/;
    the update's own command marked dropped at the next start;
    a note in README.md and docs/update-windows.md
    that a Windows service created before v0.7.0 needs `install` again
    before the Update button works;
    `install` warning that the API is open to the LAN
    while the server signs users in (AuthWarning);
    a hardware check of whether a window sensor or an eco button hears a wakeup,
    its room's (`z:1e,G,<room>`) or its own (`z:1e,D,<rf>`), and of a room's
    wakeup in a room whose master is 000000 with a device in it;
    `keepAs` in internal/update ignoring its removal of the temporary file,
    so that a `.tmp` it cannot remove shows as "file exists";
    the server's warning of a tie by serial (`plainServedAlready`) giving
    the plain address alone, not the stored Cube's;
    `install`'s TLS check joining a stray `-root` onto a Windows drive path.
13. **Housekeeping**:
    the `.env` copies and the release key in the Linux test box's session scratchpad,
    its SSH key on the Pi; the M7 reservations for the house Cube and the Pi;
    `/etc/sudoers.d/massimo-test` on the Mac; on the Pi `~/massimo-alpha12.*`,
    `/usr/local/bin/massimo.alpha9.bak` and, once the M7 setup is settled,
    `/etc/massimo/env.before-m7` (keep `massimo.prev`);
    on the development PC the merged branches `claude/tls*`,
    `backup/claude/tls*`, `claude/ci-update-race`,
    `claude/heuristic-noether-90a440`, `claude/store-c` and `claude/store-d*`,
    and the worktree `xenodochial-pasteur-c0e0c8` once its session is gone.
14. **Later**:
    the server mode with encryption at rest and sync (docs/server.md),
    Loxone (design.md section 4), a radio-stick driver without a Cube.
16. **An Android app**:
    run as a stand-alone service, or connected to an existing Massimo;
    published on F-Droid and on Google Play.
17. **An iOS app**:
    the same as the Android app; published on the App Store.
18. **Rooms in the page, for v0.20**:
    create a room, and move a device into a new room;
    the page offers neither today (the owner, 2026-11-26;
    moved from v0.18 to v0.19 on 2026-12-09,
    to v0.20 on 2026-12-24).
    The move question of the device lives (AP Apartments, Block 3)
    offers the existing rooms only;
    a new room in it comes with this item.
19. **A check of the browser at the page's load**:
    test for what the page needs, not for a list of versions, and warn,
    without blocking, where it lacks some of it;
    a plain script of old JavaScript, since a browser too old cannot load the
    parts (the owner, 2026-12-09).
20. **Long files split, at the end of v0.22** (the owner, 2026-12-10;
    moved with Apartments from v0.20 on 2026-12-25):
    once Apartments and HeatSource have landed, one general cleanup splits
    the source files that have grown long,
    such as `internal/server/repair_api.go` and `internal/server/logalerts.go`.
21. **Signed proof of the server for the app** (optional, no plan yet;
    the owner, 2026-12-11):
    the app remembers a public key of the server at its first sign-in;
    when discovery finds a saved server at a new address,
    the app sends a random number with its probe,
    the server signs it, and the address is taken only where the signature fits.
    That proves a server reached over plain http
    the way a pinned certificate proves one over https,
    and the tap that asks before a found address is taken (pull request 681,
    the whole-code review of 2026-12-11, finding H7)
    would no longer be needed for such a server.
    Open points for its plan:
    which key the server uses and where the app keeps it;
    a relay of the question through the server's remote address
    (the signature would have to cover the server's own addresses);
    traffic over http stays readable on that network either way.
22. **The app's page in TSX** (AP AppPages v2.1, Blocks 23 to 29;
    the owner, 2026-12-13):
    the rest of the app's connect page (`connect.js` of `internal/server/ui/`,
    a plain script of about 2,800 lines until Block 23)
    moves into typed modules (Block 23, done),
    then into parts in TSX, as the server's page is built,
    so that it shares the server page's code instead of keeping its own.
    The trust of a plain-HTTP LAN address (the whole-code review of
    2026-12-11, findings H6 and H10) is settled by AP ServerTrust's Blocks 1
    and 8, and the plan takes it as given;
    the Android tests' selectors are kept.
23. **One-time sign-in by the link** (no plan yet; AP ServerTrust, Block 10):
    the link that adds a server also carries a password good once, `otp`,
    so that a new phone is signed in without a password typed.
    An app without it ignores the key, adds the server and signs in by password.
    Open points for its plan:
    how long the password lives and who may make one;
    it never travels over a scheme that any app can declare (`massimo:`),
    so the app's host has to open the app itself.
24. **A one-time code requested from the sign-in screen** (no plan yet;
    the owner, 2026-12-09):
    a user who cannot sign in asks for a code by writing an audit event,
    which an administrator settles by making a one-time code for that user.
    Later, not built; from the retired AP SecondFactor.
25. **v0.20** (the owner, 2026-12-25):
    the app's pages on shared parts (AP AppPages)
    and the mobile app's core (AP MobileApp, Block 1);
    item 18 is for it too.
26. **v0.21** (the owner, 2026-12-25), built on the branch `feat/0.21`,
    before Apartments:
    all Cubes on one home page (no plan yet), first;
    the week programmes and settings of all rooms (AP HouseSettings),
    built after it;
    the history of a room's setpoint changes (no plan yet).
27. **v0.22** (the owner, 2026-12-25):
    apartments, their scopes and guests (AP Apartments),
    and the pages of v0.21 for a user limited to an apartment;
    then item 20.
28. **After AP Apartments** (no plan yet):
    apartment twins of the routes a scoped user holding `configure` lacks,
    where they are wanted: marking new batteries,
    and a device's settings and week programme
    (a guest role never holds `configure`);
    and, in a plan of its own in `metaworx/massimo-homeassistant`,
    the integration's entities leaving Home Assistant
    where Massimo answers `404` for their room.
