# Roadmap

What is still to be done, in order.
The frame is docs/design.md: target environments, architecture, drivers,
Loxone ownership, multi-user and the public server, with their phases.
What is done is in CHANGELOG.md, one section per release;
GUIDELINES/wip/HANDOVER.md is the context a session needs to work here.

1. **On the hardware**, by the owner, with a session watching the log:
   3. Pairing (docs/api-v1.md, "Pairing"): of the six steps of pull request #10,
      three are left: `x:` answered by an empty `N`,
      pairing from the original software through the proxy,
      and several devices joining in one inclusion;
      beside them the assumptions still marked unverified in docs/cube-protocol.md.
   4. Write test step 1 repeated, to watch the follow-up re-reads and the
      budget reconnect in the log and the stream,
      once from the original software through the proxy.
   5. The UI on the boxes: real ages and a stale thermostat,
      a window opening live, a stream reconnect while `serve` restarts,
      the log texts with real changes.
   6. Windows on a real PC: docs/testing-windows.md step 7b (the Update button).
      The step is rewritten first: it goes back to v0.5.0-alpha.1,
      a release from before the store, which has not been tried since;
      it has to name an older release that today's store can be taken back to
      (`store downgrade`), or start from an install of that release.
   7. macOS: a reboot with nobody logged in, the firewall rule across an update,
      an Intel Mac, a real Cube or the proxy on a Mac,
      the formula with `brew services`.
   8. netconfig: a broadcast `C` to a Cube on a wrong subnet;
      `discover` on a Cube with a static address.
   9. Discovery on the Pi with the spare Cube on the same network,
      with the DHCP flag in the found row.
   10. A new room on the test Cube: `PUT …/devices/{rf}` with `room_name`
       moves the test RT into a new room and back
       (docs/api-v1.md, "A new room"),
       the C line and the room list read after each move,
       and the room left empty deleted with `DELETE …/rooms/{id}`.
       The lines are today's move, tested on 2026-12-09;
       a move that makes its room through Massimo is not.
       The finding goes into the notes on moves on the test Cube
       in docs/cube-protocol.md the day it is made.
3. **Packaging, the rest** (AP Packaging is retired:
   each part needs a plan of its own, once its condition holds):
   Windows code signing (none for now;
   SignPath Foundation once the project has a reputation to name,
   under a name a search finds;
   Certum's open-source certificate as the fallback,
   if SignPath declines or has not answered after two months;
   it brings the README's "Code signing policy" section
   and the signature checked in the sign job
   and in the Windows CI job);
   the rpm, once a user of a dnf box asks;
   the MSI and winget, with a beta or stable channel;
   a container image, once a NAS user asks;
   the LoxBerry plugin, once a LoxBerry user asks;
   macOS notarization and a notarized `.pkg` with a cask,
   with an Apple developer account.
4. **The store, after stage (e)** (docs/store.md section 9):
   ownership per Cube, `-server` for the commands, secrets in the store,
   the export and import of design.md section 7, the PostgreSQL driver.
   When that export and import is written,
   the tables of AP Apartments join it: device lives, apartments,
   their rooms and stays, labels, and what a scope keeps.
5. **The UI when the server is gone**:
   built are the server's sign in the header and its text,
   "cannot be reached, tried again every N s", with the stream retrying;
   left are a prominent notice in the page, edits blocked,
   and a setpoint still waiting to be sent dropped.
7. **TLS, later**, each a plan of its own: UPnP,
   a Pebble job in CI so that a test reaches an ACME server.
8. **Translations**:
   a native speaker's review of FR, IT, NL and PL;
   a restore plan's notes said in the page's language
   (they are English strings without codes, `internal/backup/plan.go`).
10. **Firmware dump** of the spare Cube: the adapter came,
    and on 2026-11-10 JTAG did not answer
    and the DataFlash could not be powered in circuit
    (`docs/firmware-extraction.md`, "Attempt of 2026-11-10",
    on the branch `archive/portal` with the portal code it would revive).
    It waits for the DataFlash read with the chip isolated from the board,
    then the portal reply format.
11. **Decisions for the owner**:
    the final set of built-in colour schemes (Massimo,
    High contrast and Graphite ship);
    real room names in the documents,
    the test reports and docs/screenshots (a fixture with placeholder names
    would take them out of the set;
    serials are placeholders already, held by `tools/identifiers`);
    docs/server.md's items, and points 13 and 18 of docs/store.md section 10,
    which name two options each, once the server mode starts.
12. **Small ones**:
    the UI ignoring the short `connected: false` of the six-hourly refresh and
    the budget reconnects;
    `install` warning that the API is open to the LAN
    while the server signs users in (AuthWarning);
    a hardware check of whether a window sensor or an eco button hears a wakeup,
    its room's (`z:1e,G,<room>`) or its own (`z:1e,D,<rf>`), and of a room's
    wakeup in a room whose master is 000000 with a device in it;
    the Debian CI job installing the build job's packages,
    where that job runs, instead of building its own.
14. **Later**:
    the server mode with encryption at rest and sync (docs/server.md),
    and with it the `edge` mode (design.md);
    Loxone (design.md section 4), a radio-stick driver without a Cube.
16. **An Android app**:
    run as a stand-alone service, or connected to an existing Massimo;
    published on F-Droid and on Google Play.
17. **An iOS app**:
    the same as the Android app; published on the App Store.
20. **Long files split, at the end of v0.22** (the owner, 2026-12-10;
    moved with Apartments from v0.20 on 2026-12-25):
    once Apartments and HeatSource have landed, one general cleanup splits
    the source files that have grown long,
    such as `internal/server/repair_api.go` and `internal/server/logalerts.go`.
    The protocol lines still built outside `internal/protocol/cube`
    move into it: the proxy's virtual Cube rewriting and building `s:`,
    and `massimo legacy` building a radiogram line and the `m:00,` line.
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
    built after it, and a Cube's restore that waits for the radio budget;
    the history of a room's setpoint changes (no plan yet).
27. **v0.22** (the owner, 2026-12-25):
    apartments, their scopes and guests (AP Apartments),
    and the pages of v0.21 for a user limited to an apartment;
    then item 20.
28. **Repairs** (no plan yet):
    re-link one device in place;
    set an RT or a WT to its room's state;
    the automatic re-link of a room whose link error lasts,
    only after a run on the spare Cube
    (the one finding so far says a re-link mends links,
    not a weak radio path, docs/cube-protocol.md);
    the guided re-pair that keeps a device's name, room and configuration.
29. **A value the server refused is outlined on its field**:
    a refusal carries a `code` and its `params`,
    but only two codes name their field
    (`temp_invalid`, `config_valve_pct_invalid`).
30. **One help button and a part for a card's frame**,
    after the home page work has changed the head rows.
31. **AP IncidentTools, Stage 2** (the plan's Blocks 7 to 9;
    the owner, 2026-12-26), after AP Mail:
    the owner's buttons (sessions, passwords);
    notices by mail, the command line's runs included;
    reset by mail as a way back for a user whose password a step removed;
    "Confirm your address again", with its restore rule.
32. **After AP Apartments** (no plan yet):
    apartment twins of the routes a scoped user holding `configure` lacks,
    where they are wanted: marking new batteries,
    and a device's settings and week programme
    (a guest role never holds `configure`);
    and, in a plan of its own in `metaworx/massimo-homeassistant`,
    the integration's entities leaving Home Assistant
    where Massimo answers `404` for their room.
33. **What the LAN proxy does to a client's commands**
    (no plan yet; the owner, 2026-12-28):
    decide between a transparent mode, which only relays and logs,
    rate-limited perhaps, and nothing else,
    and a default mode, which applies every correction
    Massimo applies to its own writes.
    Today a client's command gets some of that handling and not all of it.
    A radio write goes through the one command queue and is logged,
    and a setpoint change it brings reads `proxy`.
    Where the Cube takes it,
    the server follows it up with re-reads and, where it decodes,
    confirms it and reports what is not shown:
    a setpoint, key lock or display mode by the devices' states,
    a configuration by their C lines.
    The mode it sends counts as the mode before a boost
    that begins before the device shows it,
    and its setpoint drops a re-send or a command of the room checks
    still waiting for that room,
    which the room checks leave alone while the write is pending.
    It does not get:
    the queue's wakeup of the room, reset of a communication error,
    wait for the radio budget or retry after a discard;
    the replacing of a write still waiting by a newer one;
    the lock of the configuration writes,
    which the server's configuration writes and key locks take;
    the sending once more of a room setpoint that a member does not show;
    or a place as the room's intended state in the room checks.
    The proxy has handling of its own, which a transparent mode would drop too:
    it answers a radio command as discarded at 80 % duty cycle,
    over an address's rate, or while a settings run or a restore
    has what it writes locked,
    leaves the hidden devices out of what a client reads,
    keeps them through its deletions and the metadata writes it understands,
    and answers or redirects what names a virtual wall thermostat.
34. **Boost** (no plan yet; the owner, 2026-12-28):
    show how long a boost still runs, in the room's head too.
    It is an estimate, "about N min",
    from when the server first saw the boost and the room's boost time;
    a boost already running when the server connected has none.
35. **AP UnitExport**, in `metaworx/massimo-homeassistant`
    (a plan of its own; AP HeatSource), not released:
    Home Assistant's side of the heating units
    ([homeassistant.md](homeassistant.md#heating-units)):
    picking what Massimo shows, sending its description and state,
    carrying out and confirming commands,
    and leaving its own units out of what it imports.
36. **A filter of a unit's controls per apartment** (no plan yet;
    AP HeatSource):
    an apartment's users may set or run only some of a unit's controls.
37. **Hardware note: the room sensor through Loxone**
    (no plan yet; AP HeatSource), only if the rooms steering the heat source
    through Home Assistant does not suffice
    ([homeassistant.md](homeassistant.md#the-rooms-steer-the-heat-source)):
    Loxone routes the room sensor by a resistance emulator
    in place of a passive sensor, failing cold.
