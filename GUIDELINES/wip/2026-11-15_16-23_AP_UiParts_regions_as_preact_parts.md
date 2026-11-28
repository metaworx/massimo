# AP UiParts v1.1: regions as Preact parts

## TL;DR

The web UI stopped rebuilding what the user holds.
Its regions are Preact parts, built once and updated in place,
and every block of the plan is built and merged.
The scripts that held several regions were cut into one script per region first,
by moves alone.

- scripts with several regions → one script per region, moved by a tool,
  nothing else changed; an open branch follows with one recipe
- no build step → one: esbuild as a Go tool, TSX in, one script out
- a region's drawing → parts; the plain scripts left are the session,
  the texts and theme, the API and the loads, and the connect page
- open, focused, typed → kept by the part;
  the code that saved and put back is gone
- a guard at every data source: no element replaced, no typed text lost;
  its list of regions not moved is empty
- the data → signals; the page loads 15 scripts where it loaded 25
- the security policy, the style sheet, the texts → as they were

Order as run: 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, then 12, 13, the first half of 14,
11, the second half of 14, 15.
Blocks 11 to 14 waited for AP LogCursor's change to `log.js` and AP MobileApp's
sign-in card.
Pull requests the notes name: Block 10 #389, Block 13 #392,
Block 14's first half #393 and its fix #395.
What stayed open is in the blocks' "How it went", under "Seen and left",
and in Block 15's "For the plan's end".
The plan's retirement waits for the owner's word.

### Blocks

1. Regions: the scripts and `index.html` cut along the page's regions,
   by moves alone: built, merged
2. Toolchain: esbuild from Go, Preact vendored, the bundle, the type check,
   the contract's rule: built, merged
3. Guard: the generic checks, with the list of regions not yet moved:
   built, merged
4. ApiTypes: the API's shapes as TypeScript, from the OpenAPI file:
   built, merged
5. Cubes: the Cubes list and a Cube's panel as parts,
   with the shared small parts; the reported fault and two defects: built,
   merged
6. Header: the facts, the Cube choice, the problem list, the notices: built,
   merged; the facts and their fitting stayed plain by the owner's word
7. Rooms: the tiles, the device rows, the House tile,
   the devices without a room: built, merged
8. RoomConfig: a tile's configuration: built, merged,
   with AP UnsavedMarks' Block 4
9. Pairing: the pairing form and its countdown, with the repairs (D192): built,
   merged
10. Admin: users, roles, providers, integrations, backups: built,
    merged (#389), with the first part of AP UnsavedMarks' Block 5
11. Log: the log page and its sign: built after Blocks 12,
    13 and the first half of 14, merged
12. Maintenance: software update, maintenance, system info:
    built before Block 11, merged
13. Personal: my settings, appearance, notifications, my profile:
    built before Block 11, merged (#392),
    with the rest of AP UnsavedMarks' Block 5
14. Shell: the menu and the pages, the page's chrome, the sign-in:
    built in two halves (#393, #395, then the sign-in), merged
15. End: the data in signals, the plain builders nobody calls, the guard's list,
    the split tool: built, merged in twelve steps and four more commits

## Discussion

### What is decided

The owner, on 2026-11-15, after two analyses and a spike
(`wip/2026-11-15_11-44_ANALYSIS_UiParts_ui_redraw_fresh_look.md`,
`wip/2026-11-15_15-30_ANALYSIS_UiParts_room_tile_both_ways.md`):

- **D122-D.
  The library:**
  Preact with signals, written in TSX, bundled by esbuild run from Go.
- **D170-A.
  The guard also types:**
  it types into every field of a part,
  lets data come in and reads the field again.
- **D171-A.
  The unit of the move:**
  a region, from its root inward; plain pieces inside it stay until their turn.
  The Cubes first.

As recommended in the first analysis, the owner naming no other:

- **D123-A.
  The store:**
  one place writes each collection.
  Under D122-D that is a signal per collection, at the end (Block 15);
  until then the data stays the page's plain objects,
  with a counter per item that says "draw this one again".
- **D124-A.
  The guard:**
  generic checks and a test per part.
  The check that build and update agree is not needed:
  a part has one description.
- **D125-A.
  The scope:**
  the whole page.
- **D126-A.
  The two defects in Cube settings:**
  with the Cubes (Block 5).
- **D127-A.
  The rule:**
  in the contract's "The web UI", the detail in `docs/ui.md`.

D170 and D171 were D130 and D131 in the session's messages; those
numbers are AP GlobalMenu's for other decisions.

### The owner's question: can the first block cut the regions out, unchanged?

Yes, and it is Block 1, ahead of the toolchain and apart from it.

- **Why first:**
  it needs nothing of what follows,
  and from then on a region's move replaces that region's own files.
  Two sessions on two regions no longer meet in `app.js` or `tiles.js`.
- **Why apart:**
  a commit that holds nothing but moves can be made again by a tool on any
  branch.
  That is what makes the merge easy:
  an open branch makes the same moves on its own code and then takes main's as
  already done (Block 1, "An open branch").
- **Classic scripts, not modules:**
  the cut pieces stay scripts with globals,
  in the place of the script they came from.
  `import` and `export` would change how every caller and every test reaches a
  function, which is not "unchanged".
  A region gets modules when it becomes a part.
- **What is not a pure move:**
  three `init…` functions wire two regions each.
  They are cut in place first, in commits of their own.

### The gate of 2026-11-15 (NOTE UiParts v1.0: gate decisions)

The two open decisions, both as the plan was written,
taken with the owner's `EXEC`:

- **D172-A.
  Where the bundle lives:**
  built by `make` and never committed.
- **D173-A.
  How far the first cut goes:**
  the six scripts that hold several regions.

**How the blocks are run.**
The owner's word: the blocks are implemented by sub-agents,
or by sessions of their own, running Opus 5.5.
The session that wrote the plan registers it,
briefs them and checks what they hand back.

**Block 1 ends with main merged and the cut made again.**
The owner's word: "be prepared to merge main back into the Block 1 at the end
and re-cut with the then-up-to-date code".
So the tool of Block 1 is made to run again on a tree it has cut:

- the map names every top-level declaration of a script it cuts,
  the ones that stay too;
  a declaration that arrived since stops the tool until the map places it;
- a declaration that is in the script again, as a merge of main brings
  it back where main changed it, takes the place of its copy in the
  script it was moved to;
- Block 1's last step before its pull request is: merge main, run the tool,
  verify again.

**A step of the recipe for an open branch.**
Step 3 merges the move with `-X ours`,
not with `-s ours` as the plan first said.
`-s ours` drops whatever else the move's commit carries,
its CHANGELOG fragment for one,
and the branch's later merge into main would then delete it there.
`-X ours` takes the branch's side only where the two differ,
which is in the moved code the branch had changed.
Block 1 below says it so.

### Decisions taken at the blocks' gates

Each block's gate decisions and the decisions taken in a run under the owner's
`EXEC++` (each the owner's to change) are under the block, in "How it went":
D175-A (Block 2), D176-D (3), D177 and D177-A to D180-A (4, 5),
D181-A to D183-A (6), D184-A,
D185-A and the unsaved-marks decisions D186-A to D189-A (7), D190, D191 (8),
D192 to D194 (9), D195 to D197 (10), D198 to D202 (12), D203 to D205 (13), D206,
D207 (14, first half), D208, D209 (11), D210 to D214 and D224 (14, second half),
D215 to D223, D233 and D234 (15).
The next free number is UiParts D235.

D177-A, which every region's block applied, reads:
each region's block marks as required, in the OpenAPI file,
the fields its part reads and the API always sends,
each checked against the route's Go code,
and writes the types again with `make api-types`.

### The owner's rule on reuse (D180-A, 2026-11-16)

**Block 5 and every later block create reusable components where possible.**
How Block 5 applied it, and how Blocks 6 to 14 did:

1. **What is not about the region is a shared part,** where the region uses it:
   the region's tests then exercise it.
2. **What the region does not use is not written.**
   `docs/ui.md` lists the plain builders that have no part yet.
   The block that first needs one writes it under `ui/src/shared/` and adds its
   row.
3. **A shared part that lacks a variant gets a property,** not a copy in the
   region.
4. **A block's gate says** what it reused, what it added to the shared parts,
   and what it kept to itself and why.
5. **A second reader checks it before the gate,** against the plain code the
   later blocks will move.
   In Block 5 that reading found nine things in the Cubes' files that were
   not about Cubes; they are shared now.
6. Two blocks side by side may need the same missing part: the second to
   merge takes the first's.

### What stays as it is

- The page's security policy; no inline handler, no inline style attribute.
- `style.css`, the classes and the ids: a part's markup is its partial's.
- The texts: `t()`, `tn()` and the six `i18n/<lang>.json`.
- `week-program.js`, which the Home Assistant card loads by itself;
  `connect.js` and `connect.html`; `sw.js`, `notifytext.js`, `i18n.js`.

## Analysis

### What is lost today, and why

The page built a part again when data came in, when the user acted in it,
or never while it was shown.
The first analysis found about thirty places that save and put back what the
user had, in seven families, and 22 of 31 probed cases lost all the same.
The reported one: a Cube's problem list, opened with the panel closed,
closes at each poll, since `cubesPolled` builds the whole list again.

### What the spike measured

The room tile as a Preact part, in the page as it was, the rest plain:

- 20 of 20 probed cases kept (then 4);
- 222 of the suite's 224 tests pass unchanged; the two others assert
  that the tile was built again once the focus left;
- 586 lines of code for the drawing against then 699;
- bundle 40 kB, built in 0.1 s; type check 0.4 s; the security policy holds.

### How a part and the plain code meet

Tried in the spike, and the pattern for every region:

- **The page calls the part** through a few functions on
  `window.MassimoParts.<region>`: the collection was loaded,
  an item changed in place, show a result.
  The plain `render…` names stay, as calls of these.
- **Per-place state becomes live:**
  `state.ui[id]` and its like are objects whose properties are signals
  underneath.
  The plain actions set `ui.pending` as before, and the part follows.
- **The part calls the page's globals**, declared to TypeScript in a
  file per plain script.
- **A plain piece inside a part** is filled by its plain code into an
  element the part leaves alone, as the tile's configuration was.

### Four rules the spike gave

Each was a fault seen in the browser.

1. **A field that shows stored data keeps a draft.**
   `value={stored}` alone is set back at every draw of its part.
2. **A part that reads a signal reads all it depends on as signals.**
   It is not drawn again with its parent while its properties are the same;
   the language and the data's counter are read by the part itself.
3. **No `data-i18n` on a part's elements.**
   `applyI18n(document)` would write over text the part owns;
   a part calls `t()`.
4. **A plain piece that was always given a new element** may leave content
   behind; its place is emptied when it closes.

### Where the regions were

Lines of `main` when the plan was written.
Block 1 cut the first six rows; the table is the plan's starting point.

| Script | Lines | Regions in it |
|---|---|---|
| `app.js` | 1623 | the core (state, API, helpers, loading, polling, events, `init`); the header (584–855, 1084–1305); the home notice; discovery; my settings' wiring |
| `tiles.js` | 1417 | a room's facts and actions; the tile (244–829); the device rows (830–1022); the devices without a room (148–243); the House tile (1241–1384) |
| `cubes.js` | 1116 | the list and the found Cubes; a Cube's head and panel (74–346, 731–939); pairing (347–730) |
| `update.js` | 1132 | software update (17–275); maintenance; system info (513–569, 643–927) |
| `log.js` | 1490 | the log; its sign; the pages and the menu (1263–1442) |
| `theme.js` | 688 | the theme's logic; the appearance card and the scheme editor (385–686) |
| `components.js` | 1302 | the shared builders; the menus; the page's chrome (724–1034) |
| `login.js`, `users.js`, `providers.js`, `backup.js`, `notify.js`, `roles.js` | 221–694 | two regions each |

`config.js`, `integrations.js` and `week-program.js` were one region each.
Of `index.html`'s 533 lines, the header, the home notice,
the first owner's form, my settings' rows, the Cube page, the House tile,
the devices without a room, the log view,
the sign-in dialog and the toast were not partials yet.

### What names a script

- `ui.go`'s `go:embed` line, every script by name;
- `index.html`'s script tags, in an order that matters in three places:
  `config.js` after `week-program.js`, `theme.js` after `app.js`, and
  the `DOMContentLoaded` listeners in their order;
- `ui_test.go`:
  a list of 18 script addresses;
  `TestUIScriptGlobals` (no top-level name in two scripts, by the page's tags),
  which holds a cut by itself;
  `TestLogKinds` and `TestUIDefaultSchemeMatchesCSS`,
  each tied to one file's name;
- comments in `index.html`, `style.css`, the partials and the scripts,
  about a hundred; `docs/ui.md`, "How the page is built".

Files are served by name from `/ui/{file}`; a name with a `/` is refused.
`sw.js` lists no script.

### Where Go is compiled

A bundle that is embedded and not committed must exist wherever the Go code is
compiled:

- the Makefile's `build`, `test`, `vet`, `race`, `cross`, `packages`
  and what rests on them;
- eleven of CI's jobs, about a dozen steps that call `go` directly;
  `build.yml` through `make build-release`;
- `tools/ui-test/run.sh`, `tools/lan-test/run.sh`,
  `tools/store-fixture/make.sh`;
- the Homebrew formula, which builds on the user's Mac from GitHub's
  archive of the tag or the commit.

## Implementation Plan

Each block carries its tests, its documents and its CHANGELOG fragment.

**The order:**
1, then 2; 3 and 4 side by side; then 5,
which brings the shared small parts and is the pattern; 6 to 14 in any order,
each by a session of its own; 15 last.

**How a region moves**
(Blocks 5 to 14):

1. Where its script still holds another region, the script is cut first,
   with Block 1's tool.
   Its parts go under `internal/server/ui/src/<region>/`, with the markup,
   classes and ids of its partial, and `t()` for every text.
2. Its root is mounted in the container `index.html` has for it.
   The plain code hands it its data through `MassimoParts.<region>`;
   the plain `render…` names other scripts call stay, as calls of that.
3. What it kept per place (an `open` set, a `…UI` object,
   a copy of a running request) becomes live state.
   The code that saved and put back, skipped or deferred a redraw goes.
4. A plain piece inside it stays plain, in an element the part leaves alone,
   until its own block.
5. The four rules of the Analysis hold, and the region's fields that
   show stored data keep the "changed meanwhile" notice they have.
6. The region leaves the guard's list (Block 3).
   A test that asserts a rebuild is reworded to what it protects.
7. A partial nothing clones any more is removed; `docs/ui.md` says what
   the region now keeps.

**Verification of a region:**
`make ui-test`, the whole suite at 1100 and 390 px in both languages;
the guard with the region off its list; `make ui-check`;
the first analysis's cases for the region, as tests.

**How every block was run.**
Each block was built by a sub-agent on Opus 5.5,
in the session's own worktree (Block 14's second half in an exported copy of
main, Block 1's and Block 2's likewise without a commit), without a commit,
each step recorded as a tree;
the commits were made from the recorded trees after the commit gate.
From Block 5 on, a second reader,
from Block 10 on two independent readers on Opus read the recorded trees through
git against the plain code and checked each rework.
A block's "How it went" names where it departed from this.

**Lessons that every later block carried** (from the notes):

- A checkout needs `make ui`, or any `make` target that compiles Go,
  before `go build`, `go test` or `go vet`:
  the bundle is embedded and not committed.
- Every top-level name of a plain script that a block removes or moves into a
  part is looked up in every plain script, `index.html`,
  the partials and `connect.html`, page by page:
  a name of the same spelling on another page is no definition.
  A name still called stays, as a plain name that calls the part.
- The whole UI suite runs in one case on a block's last tree,
  besides the touched files in all four.
  A failure a sub-agent names in passing is followed up before the push.
- What the plain code did at once (the focus given, a value read) is
  done in the drawing's own turn, a layout effect, not an effect.
- An element is no sign of fresh data in a part: a test that changes an
  answer waits for the read it caused to be answered and drawn.
- A step without a CHANGELOG fragment is refused;
  shared parts go into the step that first uses them;
  a changelog bullet is at most three lines and one clause.

### Block 1: Regions

- **In place first**, a commit each:
  - `initTiles`, `initUpdate` and `initLog` become one function per region,
    called in the same order;
  - `ui_test.go`'s list of 18 addresses gives way to "every script embedded is
    on the page, or named as not on it", so that a move changes no test.
- **`tools/ui-split/`:**
  `split.py` and `map.txt`,
  which names for each new script the top-level declarations it takes.
  The tool moves a declaration with the comment above it,
  byte for byte and in the order it had;
  it stops on a name it does not find or finds twice;
  it also puts the new scripts into `ui.go`'s embed line and into the page's
  script tags, in the place of the script cut.
  `--check <commit>` makes a move again on the commit's parent and compares.
  Its `README.md` holds the recipe below.
- **The moves**, one commit per script,
  each the tool's output and nothing beside it:

  | From | To |
  |---|---|
  | `app.js` | `app.js` (the core), `header.js`, `home.js` (the notice, discovery), `prefs.js` |
  | `tiles.js` | `rooms.js` (facts, actions, `renderRooms`, `updateDevice`), `tiles.js`, `devices.js`, `unlisted.js`, `house.js` |
  | `cubes.js` | `cubes.js` (the list, the found Cubes, the page), `cube-panel.js`, `pairing.js` |
  | `update.js` | `update.js`, `maintenance.js`, `system-info.js` |
  | `log.js` | `log.js` (with its sign), `pages.js` |
  | `theme.js` | `theme.js` (the logic, `BUILTIN_SCHEMES`), `appearance.js` |

- **`index.html`:**
  the regions that are not partials yet become partials, through `uiPartials`;
  the page served is the same text.
- **After the moves**, one commit: the comments that name a moved
  declaration's script name the new one, by the same map.
- `docs/ui.md`, "How the page is built": the scripts by region.
- **An open branch** follows each move so:
  1. merge main at the commit before the move;
  2. run the tool with main's map, commit;
  3. merge the move itself with `-X ours` (not `-s ours`, which drops
     the move commit's CHANGELOG fragment): the branch has made it;
  4. go on with main.

**Verification:**
`go test ./...`; `split.py --check` on every move commit;
the page served before and after the partials is byte for byte the same except
the comments said below; the whole suite unchanged and green in the four cases.

#### How it went

**What it made.**
Six scripts are nineteen, by moves alone (the table above, as cut).
Ten regions of `index.html` are partials, and `tools/ui-split/` holds the tool,
its map and the recipe for an open branch.

**Different from the plan.**

1. **Who did it.**
   A sub-agent on Opus 5.5 did the block without a commit,
   each step recorded as a tree;
   the commits were made from the trees after the commit gate.
2. **The page served is not byte for byte the same.**
   Each new partial that had no opening comment got one naming its script,
   eight lines in all.
   With the comments left out the page is the same.
3. **A few items sit elsewhere than the plan's table says,** by who uses them:
   `selectCube`, `isConfigured` and `applySettings` stay in `app.js`;
   `toggleDevices`, `deviceIcon` and `deviceProblems` stay in `tiles.js`;
   `hostPort`, `cubeAction` and `addCube` go to `cube-panel.js`;
   the colour arithmetic and the `choose…` functions stay in `theme.js`.
4. **One order changed, in the step that is not a pure move.**
   `initUpdate` became three functions, each with its own listener:
   when Maintenance is shown,
   the software update's load starts before the announcement's,
   the restart's and the reboot's.
   They do not depend on one another.
5. **Thirteen commits, and the changelog bullet once.**
   The bullet is in the first; the others rest on it.
   A thirteenth commit corrects five comments in the test files,
   kept out of the others so that the suite ran on tests nobody had touched.
6. **The tool does more than the plan asked:**
   `--compare` (the cut of one tree is another), `--list`, a self-test,
   and a stop where top-level code would need a script that loads after it.

**Main merged and the cut made again,** as the owner asked.
Main had changed four of the six scripts and `index.html`.

- **The scripts:**
  the merge put main's changed functions back into the scripts cut;
  the tool moved them again.
- **Two functions new on main** stopped the tool until the map placed them:
  `otherNetworkEls` (`home.js`) and `rfLabel` (`log.js`).
- **One function main had deleted** the tool did not see:
  `showSearch` stayed as its copy in `home.js` until `TestUIPage` named the id
  it read.
  It is taken out, and the tool's `README.md` says how to find such a one.
- **`index.html`:**
  main's two changes were to markup that had moved to partials,
  and were made there by hand: the search's status line out of the header,
  and the page's toast.
- **Comments:**
  seven that main's functions brought back named the old scripts,
  and were corrected again.

A branch that is open on the UI has the same three things to look at
when it follows the recipe: an item it adds, an item it deletes, and
markup it changes in a region that is now a partial.

**What verified it.**

- Before the merge: every cut is the tool's output on its parent (`--compare`),
  and by a comparison of every line no code line was lost or added but the new
  scripts' `"use strict";`.
  The whole UI suite passed twice with no test changed, 956 runs each.
- After the merge: every code line of main's six scripts is in the cut,
  but for the init functions and the comments this block changed.
  `go test ./...` (26 packages), `go vet` for Linux, Windows and macOS,
  `make cross`, the tool's `--check` and the guidelines' twelve checks pass.
- Not run after the merge: the whole UI suite, at the owner's word.
  CI runs it on the pull request.

### Block 2: Toolchain

- **`tools/uibundle/`**, a module of its own as `tools/actionlint` is:
  a Go program over esbuild's API, pinned, with its Dependabot entry.
  TSX in from `internal/server/ui/src/`, one classic script out,
  `internal/server/ui/parts.js`, licence comments kept.
- **`third_party/preact/`:**
  `preact`, its hooks and JSX runtime, `@preact/signals` and its core,
  as published, with their types and licences; a `README.md` with versions,
  npm integrity and SHA-256, and `TestVendoredPreact`,
  as `TestVendoredOpaque` holds `opaque.js`.
- **The bundle**
  (D172-A) is ignored by git,
  embedded by name and loaded after the plain scripts.
  `make ui` builds it; the Makefile's targets that compile Go depend on it;
  the three scripts,
  CI's jobs (one shared step) and the Homebrew formula get the same line.
  Without it the Go code does not compile, and the error names the file.
- **`src/index.ts`** registers `window.MassimoParts`, empty.
- **The type check:**
  `make ui-check`, `tsc --noEmit` from `tools/ui-check/` (TypeScript alone,
  locked); a CI job, named in "All tests passed"; its Dependabot entry.
- **The rule**
  (D127-A), in `GUIDELINES/project/_CONTRACT.md` and generated from there:
  - "The web UI": one bundler and one library;
    a part is built once per key and updated in place,
    and data never replaces an element the user can hold; the four rules;
    plain scripts and partials for what has not moved.
  - the facts table: `make ui` before the test gate, `make ui-check`
    for a change under `ui/src/`.
- `docs/ui.md`
  "How the page is built"; `GUIDELINES/project/CI.md`;
  `packaging/README.md` "Homebrew"; `README.md` where it says how to build;
  `tools/ui-test/README.md`.

**Verification:**
from a fresh clone, `go build ./cmd/massimo` fails naming `parts.js`
and `make build` works; the bundle built twice is the same file; `make cross`;
`make actionlint`; `make ui-test`; `make ui-check` names a planted mistake;
the policy header's test as it is;
the formula rendered and built once on the Mac with the owner.

#### How it went

**What it made.**
The page loads one more script, `ui/parts.js`:
a bundle that `make ui` builds from TypeScript under `internal/server/ui/src/`
with esbuild run from Go, with Preact vendored under `third_party/preact/`.
It holds no part yet, and registers an empty `window.MassimoParts`.
`make ui-check` type-checks the sources;
the contract's "The web UI" says how a region is written from now on.

**A decision at the gate.**
**D175-A, the guidelines' TypeScript baseline** (the owner, 2026-11-15).
Declaring TypeScript among the project's languages brings
`GUIDELINES/shared/lang/ts/` in.
The project keeps to it where it costs nothing and says the rest in its
contract:

- a file under `ui/src/` opens with the SPDX and copyright lines, then
  the baseline's `@file` header;
- `make ui-check` is the parts' lint and `make ui-test` their test;
- the baseline's unit-test runner is not taken.

**Different from the plan.**

1. **Who did it:**
   as Block 1.
2. **The bundler is a Go program of its own,** not a pinned tool run with flags:
   it finds the repository above it, takes no arguments,
   resolves the five Preact modules to the vendored files and refuses any other
   package.
   The published files carry no licence comment,
   so it adds one per package to the bundle.
3. **The Homebrew formula builds the bundle only where the archive has
   `tools/uibundle`:**
   a rolling formula can follow a release from before this block.
4. **CI's shared step writes `make ui`'s command out,** since the UI test's
   Playwright image has no `make`.
   The job UI types uses the runner's own Node.js,
   so no action is pinned for it.
5. **Beyond the plan's list:**
   `GUIDELINES/config.ini` declares TypeScript;
   `README.md` and the site's page are rendered again from the build fragment,
   which now says to bundle first;
   `.gitattributes` fixes the vendored files' line endings,
   so that the bundle is the same on every checkout;
   a pull request's UI tests also run for a change to `tools/uibundle/`
   or `third_party/preact/`; `store-bench` depends on `make ui` too,
   as every target that compiles Go does.
6. **Main had cut a release** (v0.16.0-alpha.1) between the two blocks.
   The merge of main was clean, and the merged tree differs from main by
   this block's files alone.

**For every session, once the block was on main:**
a checkout needs `make ui`, or any `make` target that compiles Go,
before `go build`, `go test` or `go vet`:
the bundle is embedded and not committed.

**What verified it.**

- Before the commits, by the sub-agent:
  without the bundle `go build` stops and names `parts.js`;
  the bundle built twice is the same; `go test ./...`, `make race`,
  `go vet` on three platforms, `make cross`, `make actionlint`; `make ui-check`,
  which named a planted mistake; 70 runs of the UI suite;
  in a browser the page has `MassimoParts`,
  no console error and no violation of its security policy.
- After the merge of main: `make ui`, gofmt, `go vet` on three platforms,
  `go test ./...` (26 packages), `make cross`, `make actionlint`,
  `make ui-check`, the cut's `--check` and the guidelines' twelve checks pass.
- Not run here: the whole UI suite, which CI runs on the pull request.
- Not verifiable here: the workflows themselves (the shared step on the Windows
  and macOS runners, the job UI types, `build.yml`),
  Dependabot's reading of its two new entries, and the Homebrew build,
  which CI's macOS job makes.
  The pull request's own run is their first test.

### Block 3: Guard

- **`tools/ui-test/test_parts_guard.py`**
  (D124-A, D170-A).
  For every region not on its list, with the region's panels shown,
  and after each of `poll(false)`, `loadCubes()`,
  `loadRooms()` and a state event with the data as it was:
  1. every element a user can hold (a button, a field, a link, a
     summary) is the element it was;
  2. every open `details` is open;
  3. every field takes a typed value and still holds it;
  4. the focus is where it was.
- **The list** starts with every region, each with what it loses today,
  and loses a line per block.
- `docs/ui-testing.md` and `tools/ui-test/README.md`.

**Verification:**
the guard passes with every region listed;
with the Rooms taken off the list it fails on today's page,
shown once in the pull request.

#### How it went

**What it made.**
`tools/ui-test/test_parts_guard.py`: a table of 27 regions of the page,
each with how to show it and open what it has; eight data sources,
each applied with the data as it was;
and the checks that nothing the user holds is taken away.
A list, `NOT_MOVED`, names the regions that still fail it,
each with what it loses.

**A decision at the gate.
D176-D, where the guard runs** (the owner, 2026-11-15):
in two of the suite's four cases, 1100 px in English and 390 px in German.
Each width and each language is covered once,
and each of CI's two UI jobs runs the guard once,
on a worker of its own beside the other files.

**Different from the plan.**

1. **Who did it:**
   as Block 1, in a worktree of its own.
2. **Nineteen of the 27 regions are checked from the start.**
   The plan had every region on the list at first.
   These nineteen pass today, so they are off it: they are filled in place,
   or drawn again only by the user's own action, which the guard does not apply.
3. **Eight regions are on the list:**
   five fail the guard today (the room tiles, a tile's configuration,
   the House tile, the Cubes list and Cube settings);
   three cannot be shown with the fixture (the header's problems list,
   the devices without a room and the sign-in dialog).
4. **One check more than the plan's four.**
   Identity, open and typed run again once the focus has left the region:
   a redraw put off while the user was in it comes then.
5. **Eight data sources, not four:**
   the plan's poll, the loads of Cubes and rooms and the state event,
   and with them the refresh, the log's alerts, the ages and the log's poll.
6. **`UI_GUARD_CHECK`** checks a region although it is on the list.
   It is how a block sees its region pass before it takes the line off.

**For the blocks that moved a region.**

- Cube settings depended on time:
  its problem pill appears only once the fixture's open window is five minutes
  old.
  Block 5 took the region off the list and needed a problem there from the start
  (it stubbed the GET instead, see Block 5).
- The three regions the fixture could not show needed a way to be shown
  before their block could take them off the list.
- The guard was written before the scripts were cut.
  It reads the page, not the scripts, and passed on the merged tree unchanged.

**What verified it.**

- That it bites: with the room tiles and the Cubes list taken off the
  list it failed in all four cases, the tiles with 39 failures a case,
  the closed Cube panels with 6.
- Before the decision, in all four cases: 80 passed, 32 skipped; beside
  `test_rooms.py` and `test_cubes.py`, 188 passed.
- After the merge of main, in its two cases: 40 passed, 72 skipped,
  of which 56 are the two cases it does not run in, in 382 s on two workers.
  No request other than a GET was sent in any run.
- The guidelines' twelve checks pass.
- Not measured: what the guard adds to a CI job.
  The pull request's run is the first to show it.

### Block 4: ApiTypes

- **`tools/apitypes/`:**
  a Go program that writes `internal/server/ui/src/api.d.ts` from the schemas of
  `docs/api-v1-openapi.yaml`.
  The file is committed, since it changes only with the API,
  and a Go test holds it current, beside `TestOpenAPICoversRoutes` (as built:
  in `tools/apitypes`, below).
- `docs/api-v1.md`, where it names the OpenAPI file's uses.

**Verification:**
`go test ./tools/apitypes`;
`make ui-check` over a sample that reads a Cube and a device.

#### How it went

**What it made.**
`tools/apitypes`: a Go program in the main module that writes
`internal/server/ui/src/api.d.ts`,
one exported declaration per schema of `docs/api-v1-openapi.yaml`,
in the file's order.
`make api-types` runs it,
and `go run ./tools/apitypes -check` says whether the file is current without
writing it.
The file is kept by git: 85 declarations at the merge.
An object is an interface, a property optional unless required;
`allOf` is `extends` or an intersection, `enum` a union of literals,
`nullable` is `| null`, `additionalProperties` a `Record`;
a description and a format are JSDoc.
Any other keyword stops the program, naming the schema and the keyword.

**A defect it found.**
Fifty descriptions in `docs/api-v1-openapi.yaml` stood unquoted inside a flow
mapping and held a comma.
YAML ended each at its first comma and read the rest as keys without a value,
61 of them.
The generator stopped at the first, which is how they came to light.
Each is in double quotes now, in a commit of its own:
`docs(api): The OpenAPI file's descriptions with a comma are quoted, and read whole`.
A second YAML parser read the file before and after: those fifty
descriptions run on from where they were cut, the 61 keys are gone, and
nothing else differs.

**Different from the plan.**

1. **Who did it:**
   as Block 1, in the session's own worktree.
2. **Three commits, not one:**
   the OpenAPI file's correction, the generator with its file,
   and the documents.
3. **The test is in `tools/apitypes`,** not beside `TestOpenAPICoversRoutes`:
   `TestGeneratedFileCurrent` fails while the file is not current and names
   `make api-types`.
   `TestMapping` and `TestUnmapped` hold the mapping on small schemas.
4. **`docs/ui.md` too,** beside `docs/api-v1.md`: "How the page is
   built" names the file and its `import type`.
5. **No sample is kept.**
   The plan's sample that reads a Cube and a device was written for the check
   and removed after it.
6. **Main changed the OpenAPI file meanwhile:**
   a schema, `Mismatch`, and two properties.
   The merge of main wrote the generated file again, from 84 to 85 declarations.

**A decision left open at the gate, answered at Block 5's.**
**D177, fields the API always sends.**
The OpenAPI file marks few properties as required,
so at the gate 543 of the 564 generated properties were optional,
and a part must allow for `undefined` on nearly every field.
A (recommended): each region's block marks as required the fields its part reads
and the API always sends, checked against the route's Go code.
B: one pass over all schemas, as a block of its own before Block 5.
C: leave them optional.
The owner took A (D177-A) at Block 5's gate.

**For the blocks that move a region.**

- A change to a schema writes the file again: `make api-types`,
  in the same commit.
  `go test` fails until then.
  A branch that merges a schema change from main does the same after the merge.
- 63 answers and bodies have no named type.
  The OpenAPI file gives them inline and has no `operationId` to name them by;
  `GET /api/v1/cubes` is one, a list of a Cube or a found Cube.
  A part writes such a type from the named ones,
  or its block names the schema in the OpenAPI file.
- `make ui-check` does not run the `-check`: `go test` holds the file current,
  and the type check needs no Go.

**What verified it.**

- That it bites: a sample with a misspelt field of a `Device` failed
  `make ui-check`, which named the field and the right one; spelt right,
  it passed.
- That a stale file is caught: after the merge of main the `-check`
  failed on main's schema change until `make api-types` had run.
- After the merge of main: `make ui`, gofmt, `go vet` for linux,
  windows and darwin, `MASSIMO_ENV_FILE=/dev/null go test ./...`, `make cross`,
  `make ui-check`, the `-check` and the guidelines' twelve checks pass.
  The merged OpenAPI file has no key without a value beside a description.
- Not run: the UI suite.
  Nothing in the page changes; the pull request's run is CI's.

### Block 5: Cubes

- **`src/shared/`:**
  icon, sign and mark (with their blink), badge, a value's age,
  the problem list with entries under entries, the field row, the question box;
  the live-object helper; the language as a signal, raised by `applyLanguage`;
  `src/plain/<script>.d.ts`.
- **`cubes.js` and `cube-panel.js`:**
  the list, each Cube's head with its signs and problem list,
  the panel with its facts and actions, the found Cubes.
  `cubesUI`, `cubesPolled`'s branches, `fillCubeHead` and `fillCubeFacts` go.
- **The reported fault:**
  a Cube's problem list stays open through a poll, its panel open or closed.
- **D126:**
  Reboot's question names the radiograms pending now;
  a file difference that comes while the panel is shown gets its row.
- Pairing and the Cube's backups stay plain inside.
- `docs/ui.md`
  "Cube settings"; a fragment under Fixed.

**Verification:**
as for a region; tests for the fault and the two defects, which fail on `main`.

#### How it went

**What it made.**

- `ui/src/shared/`, seventeen files: what every region needs to become a part.
  `docs/ui.md`, "How the page is built", lists each with its properties.
- `ui/src/cubes/`:
  System settings → Cubes and Cube settings as parts,
  built once per Cube and place and updated in place.
- Gone: `cube-panel.js`, the partials `cube-panel.html` and `found.html`,
  `cubesUI` and the code that put a redraw off.
  `cubes.js` keeps the region's plain names, which call the part.
- `tools/ui-test/test_cube_updates.py`:
  the reported fault and D126's two defects.
- The guard's list holds six regions, where it held eight.

**Decisions at the gate** (the owner, 2026-11-16):

- **D177-A, fields the API always sends** (see Block 4).
- **D178-A.**
  A test, `TestSharedPartsKnowNoRegion`,
  holds that a file under `ui/src/shared/` imports from that directory,
  from Preact and from the API's types alone.
- **D179-A.**
  A closed Cube panel keeps what is typed in it until the page is left.
  Before, the next poll threw it away.
- **D180-A.**
  The rule on reuse (see Discussion) is in the project contract, "The web UI",
  v1.13.0.

**Different from the plan.**

1. **Who did it:**
   as Block 1, in the session's own worktree,
   reworked after the reading for reuse.
2. **Three commits for the block,** then the test of D178 and the contract's
   line of D180: the required fields; the shared parts, which draw nothing yet;
   the Cubes.
3. **The fault and D126's two defects are one fix.**
   With one drawing for the build and the update,
   both defects go with the same move.
4. **More shared parts than the plan lists:**
   the region's load counter, the icon choice as a signal, the plain island,
   the fold, the dropdown, the action runner, the link, the form's footer,
   the text field and the switch with their draft, the notice,
   the copy elements, a device's identifiers, and `register` with `mounter`.
5. **No change to the fixture for the guard.**
   Block 3 asked for a problem that is there from the start.
   The guard's Cube views stub `GET /api/v1/cubes` with one answer at every load
   instead: a low battery, a file difference, a Cube found elsewhere,
   a failing proxy and found Cubes.
6. **`pairing.js` changed,** although pairing stays plain:
   its state is its own (`pairingUI`),
   and it fills the panel's `.cube-pairing` in place,
   where it replaced the element before.
7. **Behaviour beside the fixes:**
   the hidden-devices list follows the stored list until the user touches it,
   where it was a snapshot;
   a value typed that equals the newly stored one counts as taken,
   without a "changed meanwhile";
   the "changed meanwhile" notice is the shared field's:
   its class is `field-meanwhile`,
   its texts `field.changedMeanwhile` and `field.takeTheirs`.
8. **`pending_radiograms` is a property of the Cube's schema.**
   It stood at the level of a response, where no schema read it.
9. **`tools/ui-split/map.txt` still named `cube-panel.js`.**
   It was Block 1's record; nothing ran the tool on the tree as it was then.
10. **The merge of main** met one conflict, in the OpenAPI file: main's
    `confirmation` of a command's answer is kept.

**For the blocks that move a region.**

- Every part of a region calls its counter's `use()`.
  A part that reads a signal is not drawn again with its parent while its
  properties are the same; `use()` reads the load counter,
  the language and the icon choice.
- A plain piece inside a part is an `Island`.
  The plain code fills the element.
  Where it replaces the element itself, the island breaks:
  Preact keeps the one it made.
- A `details` is a `Fold`.
  It leaves out the toggle event that comes when a `details` is made open.
- A field that shows stored data takes a draft (`useDraft`, `TextField`,
  `Switch`); a free field keeps a state of its own.
- A request under way that must outlast its part is `live` state, not `useBusy`.
- Two files of a region may not differ by case alone: the bundler
  resolved `./actions` to `Actions.tsx`.
- Where the fixture lacks what a guard view needs, the view stubs the GET
  with one constant answer.
- At 390 px an open problem list covers the next click:
  a guard view presses Escape first.
- A section card's badges stay plain until the page's chrome moves (Block 14).
- Block 6: the header still calls the plain `foundWhat`,
  `joinParts` and `hostPort` of `cubes.js`.
  Their TypeScript twins are in `ui/src/cubes/` (`Found.tsx`, `util.ts`):
  the header's move keeps those and deletes the plain ones.
  `cubeEntry` is declared in `ui/src/plain/header.d.ts`.

**Defects found outside the block,** not fixed:

- The `Budget` schema lacks `max_memory_slots`, which the server sends.
- Signing out leaves the Cubes list as the last user saw it,
  until the next load.
  It was so before the move.

**What verified it.**

- The new tests on the page before the change: 20 failures,
  in the sub-agent's run; they pass after it.
- That the guard bites: with a Cube's head built again on purpose,
  at 1100 px in English,
  the Cubes list failed with 22 failures and Cube settings with 14,
  in the sub-agent's run.
- Reuse: no shared file imports from a region,
  and `TestSharedPartsKnowNoRegion` fails on a planted import of a region and of
  a library.
- Before the merge of main: eighteen UI test files in all four cases,
  380 passed and 68 skipped, in the sub-agent's run.
- After the merge of main: `make ui`, gofmt, `go vet` for linux,
  windows and darwin, `MASSIMO_ENV_FILE=/dev/null go test ./...`, `make cross`,
  `make ui-check`, the types' `-check` and the guidelines' twelve checks pass.
- UI tests after the merge of main: ten test files in all four cases,
  235 passed and 68 skipped.
  One failed once: `test_the_choice_in_my_settings` at 1100 px in English,
  a click on the page menu that timed out after 5 s while a cross-compile ran
  beside it, at a load of 26.
  It passed when run again, and its file passed twice more in all four cases.
- Not run: the whole UI suite,
  which is CI's and the first whole run of a region as parts; `make race`;
  `make lan-test`.

### Block 6: Header

- `header.js`:
  the facts and their fitting, the Cube choice with each Cube's icons,
  the problem list, the age, the server's sign, the TLS notice; `home.js`:
  the home notice and the found Cubes' hint.
- The problem list is no longer left as it is while open: it follows.
- `docs/ui.md`
  "Header".

**Verification:**
as for a region.

#### How it went

**What it made.**

- `ui/src/header/`:
  the Cube choice with each Cube's icons, every Cube's problem list,
  the chosen Cube's age, the server's sign,
  the certificate's line and the home notice, as parts.
- Shared parts: `Picker`, the menu that chooses one item, and `MenuItem`;
  properties on `Dropdown`, `Icon` and `Notice`; `joinParts` and `kindsLabel`.
- `ui/src/model/`, a new place: what two regions read of the API's data.
- `tools/ui-test/test_header_updates.py`:
  the open problem list and the open Cube choice follow a poll.
- The guard's list holds five regions, where it held six.

**Decisions at the gate** (the owner, 2026-11-16):

- **D181-A.**
  The plain builders that nothing calls any more (`menuItem`, `pickerMenu`,
  `okPill`, `foundCountEl`) stay, marked, until Block 15.
- **D182-A.**
  `ui/src/model/` stays, held by a test of its own.
- **D183-A.**
  `TestUITranslations` reads the parts' texts too.

Before the block, with the answer to another session's question:
what the owner's coming change to the header removes stays plain and is
not moved.
That is the facts row with its fitting, the version in it,
and the refresh button.

**What `ui/src/model/` is.**

- It knows the API's data and no region.
  It holds no state and no part with hooks of its own.
  It may put shared parts together into a small piece of that data,
  as a Cube's network sign.
- What goes there: the meaning of the API's data that two regions read.
  Then: the chosen Cube, a Cube's host and port, its sign, its problems
  as an entry of the problem list, and what a found Cube is.
- What does not: what one region alone reads; anything with state;
  anything that is not about the API's data, which is a shared part.
- It imports from itself, the shared parts, Preact and the API's types
  alone (`TestModelKnowsNoRegion`).
- No region imports another (`TestRegionsKnowNoOtherRegion`).

**Different from the plan.**

1. **Who did it:**
   as Block 1, reworked in eight points after a second reader had checked it for
   reuse.
2. **Five commits, not one:**
   the API's required fields; the model; the shared menu parts; the header;
   the translations test.
3. **The facts and their fitting stay plain,** by the owner's word,
   where the plan moved them.
   With them stay the version and the refresh button.
   The refresh button's tooltip is still computed by the plain code,
   the age beside it by the part.
4. **The Cube choice had the same fault as the problem list.**
   Open, it was left as it was.
   It follows the data now and keeps the focus.
5. **"The found Cubes' hint"** of `home.js` is the page's toast on main now.
   That is the page's chrome (Block 14) and stays plain.
6. **The server's sign stays a button written by hand.**
   An icon button had no part yet,
   the owner's coming change takes this button away,
   and the rooms need one first.
7. **Markup:**
   two places without a box of their own,
   for a part among plain siblings (the class `part-slot`),
   and an id on the Cube choice's place.
   Before its first draw the server's sign is absent.
8. **Three tests read the part,** where they read plain globals that are gone:
   the age's in `test_header.py`,
   the search's end in `test_discover.py` and `test_cubes.py`.
9. **Two answers of the API got a name,** `Discovery` and `CertStatus`,
   so that the parts can be held to them (D177-A).

**For the blocks that move a region.**

- A part among plain siblings is mounted into a `part-slot`.
- A test that reads a part after a plain call waits:
  Preact draws in a microtask.
  A test that writes into a part's element breaks it.
- The rooms' move takes `deviceProblems` and `deviceIcon` of `tiles.js` into
  `ui/src/model/`: the model calls them, and it may not import a region.
- The rooms meet these first, and add them as properties:
  a `MenuItem` with classes and an id; a `Dropdown` that tells when it opens;
  a `Dropdown` whose summary is named by its text; an icon button;
  an item of the problem list with a "since" (Block 7 did not need the last
  and did not write it).
- A click on any button of a dropdown's list closes it.
  That is the plain `dropdown()` of `components.js`.
  An item that leaves the list open needs a way around it there.

**For the change to the header that comes next** (read by the second reader,
not built): the server's sign as the pill's first icon, an action as an item,
and a list that is there when nothing is wrong are properties to add to
`Problems`.
"Refresh now" with the list staying open meets the point above:
the plain `dropdown()` closes the list.

**Defect found outside the block,** not fixed: likely, not verified:
with ACME before a certificate exists,
the certificate's line may say "expired" where it should say "missing".
It was so before the move.

**What verified it.**

- The new test on the page before the change: 8 of 8 failed,
  in the sub-agent's run; they pass after it.
- That the guard bites: with the header's list built again on purpose it
  failed in both its cases, in the sub-agent's run.
- The import tests: `TestRegionsKnowNoOtherRegion` failed on a planted import,
  in the sub-agent's run.
- The translations test: it failed on a part that asked for two missing texts,
  and passes over the parts' 122.
- Reuse: a second reader against the plain code of the later blocks;
  after the rework no element is written twice.
- After the merge of main: `make ui`, gofmt, `go vet` for linux,
  windows and darwin, `MASSIMO_ENV_FILE=/dev/null go test ./...`, `make cross`,
  `make ui-check`, the types' `-check` and the guidelines' twelve checks pass.
- UI tests after the merge of main: ten test files in all four cases,
  the guard among them: 282 passed and 66 skipped, none failed.
  Before the merge, in the sub-agent's run: fifteen files, 370 passed.
- Not run: the whole UI suite, which is CI's; `make race`;
  `make lan-test`.

### Block 7: Rooms

- `tiles.js`, `devices.js`, `unlisted.js`, `house.js`,
  and the drawing left in `rooms.js`; the spike's tile is the start,
  where its scratch is still at hand.
- `roomUI`'s object live; `markSending`, the saved holiday draft, the
  kept tile of `renderRooms`, the House panel's `wasChecked` go.
- The configuration stays plain inside the tile.
- The two tests that assert a rebuilt tile are reworded.
- `docs/ui.md`
  "Rooms".

**Verification:**
as for a region; the spike's twenty cases as tests.

#### How it went

**What it made.**

- `ui/src/rooms/`:
  a room's tile with its device list,
  the devices without a room and the House tile, as parts.
- `ui/src/model/device.ts`:
  a device's icon, an open window's state,
  a device's problems and the device as an entry of the problem list.
- Shared parts: `IconButton`, `Select`, `DateTime`, `Stepper` and `ResultLine`;
  `actionRunner` with `set` and `fade`, and `fader`; properties on `Dropdown`,
  `MenuItem`, `Switch` and `TextField`.
- `tools/ui-test/test_room_updates.py`:
  the spike's twenty cases of the tile and two of the House panel.
- The guard's list holds two regions, `room-config` and `sign-in`,
  where it held five.

**Decisions at the gate** (the owner, 2026-11-16):

- **D184-A.**
  The virtual thermostat's two settings, typed and not saved,
  go when the device list closes, as before the block.
  While the list is open they now stay through a device's report.
- **D185-A.**
  `tiles.js`, which draws no tile any more, keeps its name,
  and the room facts of `rooms.js` that only the parts call stay there,
  until Block 15: other sessions change both on main.
  The facts are `staleText`, `roomActual`, `roomActualDevice`, `apiUntil`,
  `confirmItem`, `confirmFieldsText`, `confirmShown` and `confirmFieldName`.
- By D181-A, the plain builders this block left without a caller stay,
  marked, until Block 15: `stepper`, `problemsEl`, `kindIcons`,
  `entryItems` and `problemEntry`.

**Decided at the gate, for a plan of its own.**
At D184 the owner proposed marks for unsaved settings, for every settings form.
It is not part of this plan (it became AP UnsavedMarks,
whose blocks ran beside Blocks 8, 10 and 13).
What the owner decided:

- What is typed survives its form's closing, for every form, until it is saved,
  reset or the page is left.
- **D186-A.**
  The Save button gets an amber sign when the form is left with unsaved changes,
  and 60 s after the last change.
  The nearest pill then shows a disk and names the part with the unsaved
  settings.
- **D187-A.**
  The parts only, each region as it becomes one:
  Cube settings and the virtual thermostat first,
  a room's configuration with Block 8.
- **D188.**
  Settings without a pill near them, as System settings and My settings,
  get a pill in their section, and a sign in the header's menu as well.
- **D189-A.**
  Any failed save turns the sign red, also a value the server refused.
  A save that went through, or a Cancel, clears it.
- After a save the sign is the OK check.
- Save is paired with a Reset, back to the stored values, or a Cancel,
  back to the stored values and the settings closed where that applies,
  or both; the form decides.
- The signs stand before the button's text.

**Different from the plan.**

1. **Who did it:**
   as Block 1, reworked in thirteen points after a second reader had checked it
   for reuse.
2. **Six commits, not one:**
   the API's required fields; the model; the shared parts; the tile;
   the devices without a room; the House tile.
3. **One directory for all three.**
   They share the device row, the rooms' load and one plain entry,
   `renderRooms`, and no region may import another.
   The second reader agreed.
4. **`room-config` stays on the guard's list.**
   Checked on purpose, it fails once the focus has left:
   the fill that was put off replaces every element.
   `configFocused` and `deferred` stay for the configuration alone,
   until Block 8.
5. **The devices without a room are checked by the guard,** where the plan left
   them out for want of one in the fixture: their view is given one by a stub.
6. **A Go test was corrected.**
   The import check of the parts took the text key `vwt.from` for an import.
7. **Tests select by place,** not by a class made for them: Cancel as
   `.form-cancel` inside its form, Hold as the input of `.more-hold`.
   `test_icon_choice.py` sets the choice as the page does.
8. **The message line of the devices without a room** is said by the part's
   action runner; `showUnlistedResult` is gone.
9. **What a user may notice:**
   Keep in a room's delete question puts the focus back on ⋯;
   Cancel and Keep under a device without a room put it back on their button;
   the virtual thermostat's two settings show the "changed meanwhile" notice;
   a tile's own actions no longer fill its configuration again.
10. **Markup:**
    a span around a ⋯ item's label and around the Hold switch's;
    the shared footer's spans in the holiday form,
    the House panel and the virtual thermostat's form;
    ids that nothing read are gone,
    in the House panel and on the steppers' buttons.
11. **D177-A:**
    required now are a room's `id`, `name`, `ready` and `devices`,
    a device's `type`, `room_id` and `reported`,
    and an open window's three times.
    A state's fields are not:
    a virtual thermostat's state may hold `window_open` alone.
12. **Main got the lint of the parts' hooks during the block.**
    The branch was cut before it.
    The builder was held to it by a pre-check that ran main's lint over a copy
    of the parts with main's changes merged in.
    At the merge the rooms' counter is read with `useLoad()`,
    and `shared/menu.tsx` conflicted at one place.

**For the blocks that move a region.**

- A part looks up no id it draws itself with `$()`:
  `TestUIPage` reads the bundle for those.
  It uses a ref.
- A tile's configuration is an Island filled by a counter of `store.ts` and by
  `ui.config`.
  Block 8 replaces the Island and drops `configFocused` and `deferred` without
  touching the tile.
- `pairDeviceForm`, Block 9's, sits in an Island keyed by the Cube's rooms.
- A shared part carries no property that exists for one caller's test,
  and none without a user.
- Named as gaps in `docs/ui.md`, for the block that meets each:
  a `Select` beside another control in one row;
  a `ResultLine` with something after its text;
  the conversion of a `DateTime`'s value to the API's time; a device row's head,
  which the pairing draws a twin of; choosing rooms, drawn two ways;
  a room write's outcome in words, built in three places.
- A branch cut before a lint can be held to it without a merge, as in point 12.

**Defects found outside the block,** not fixed:

- The virtual thermostat's address field sits indented under its label,
  and its box reaches a few pixels past the row's right edge.
  It was so before the move.
- A device row's Repair…, focused,
  is built again when the device's name changes.
  Before the move the whole tile was.

**What verified it.**

- The new test on the page before the change: 17 of its 22 tests failed,
  in the builder's run; they pass after it.
- That the guard bites: with a tile built again at every event on purpose,
  it failed in both its cases, in the builder's run.
- Reuse: a second reader against the plain code of the later blocks;
  thirteen points reworked.
- Main was merged twice, since it moved again before the push.
  After each merge: `make ui`, gofmt, `go vet` for linux, windows and darwin,
  `MASSIMO_ENV_FILE=/dev/null go test ./...`, `make cross`,
  `make ui-check` with the hooks lint,
  the types' `-check` and the guidelines' twelve checks pass.
- UI tests after the first merge: seventeen test files in all four cases,
  the guard among them: 508 passed and 60 skipped, none failed.
  Before the merge the same files passed in the builder's run,
  and twelve of them here.
- UI tests after the second merge: six test files in all four cases, the rooms',
  the guard and the three main had changed: 372 passed and 60 skipped,
  none failed.
- Not run: the whole UI suite, which is CI's; `make race`;
  `make lan-test`.

### Block 8: RoomConfig

- `config.js`:
  the tabs, the room, the temperatures, the devices, the week programme's frame,
  the copy.
  `MassimoWeekProgram` stays the element it is, inside.
- `configFocused`, `deferred` and the focus-out timer go; the "changed
  meanwhile" notice stays.
- `docs/ui.md`
  "Rooms", the configuration.

**Verification:**
as for a region.

#### How it went

Built together with AP UnsavedMarks' Block 4,
whose NOTE says how that block went.

**What it made.**

- `ui/src/rooms/`:
  a room's configuration as parts of its tile, `Config.tsx` with its tabs,
  `ConfigDevices.tsx` with the Devices tab, and `configuration.ts`,
  what the configuration keeps per room of its Cube and what each tab sends,
  line for line as `config.js` sent it.
- The week programme editor stays the element it is, made once in an `Island`,
  its two resets in another.
- Gone: `configFocused`, `deferred`, the focus-out timer,
  the configuration's counter, the plain island in the tile,
  `rerenderRoom` and `MassimoParts.rooms.room`,
  and the partial `config.html` with its template of the tab bar.
- Shared parts: `HelpButton` and `HelpText`, `Tabs` and `Choices`;
  `NumberField` and `numberNorm`; `help` and `cls` on `Field`,
  `required` on `TextField`, `row` and `inputRef` on `Select`,
  `help` on `Switch`, `iconCls` on `IconButton`.
- The House panel's rooms are a `Choices` of checkboxes with All.
- The guard's list holds one region, `sign-in`, where it held two.

**Different from the plan.**

1. **Who did it:**
   as Block 1, reworked in eleven points after a second reader had checked it.
2. **Three commits with UnsavedMarks' Block 4:**
   the shared parts; the configuration as parts; its forms and their marks.
3. **The actions moved into the part** (`configuration.ts`), as Block 5
   moved the Cubes' into `send.ts`: only the parts call them.
4. **What stayed in `config.js`:**
   `NAME_BYTES`, `byteLength`,
   the name a device is offered (`defaultDeviceName`, `freeNameNumber`),
   `markNameBytes` and `roomDeviceNames`,
   which `pairing.js` and `repair.js` call, and `weekKit`,
   the plain builders the plain editor is made with (Block 9 then moved the
   first group into `shared/`).
5. **The Copy tab's lists** use the classes of the shared `Choices`, `.choices`,
   `.choices-head` and `.choices-list`, where they were `copy-*`.
6. **A write the Cube discarded,** or that a device did not take, leaves
   the stored values as they were (UnsavedMarks.D23); the plain code took
   the values sent as stored either way.
7. **Behaviour beside the fix:**
   a device's send no longer resets what is typed for the room's other devices;
   Keep on a removal puts the focus back on Remove,
   and Keep on a move on the room's select;
   every field that shows stored data says when it changed meanwhile;
   `docs/ui.md` puts the radiator settings on the Devices tab,
   where the code had them.
8. **Tests that reached plain globals** draw a room by
   `MassimoParts.rooms.data`, since `rerenderRoom` is gone,
   and close the configuration by its button.

**What the second reading found,** eleven points, all reworked:

1. A defect: after the configuration was opened again,
   the Copy tab copied the week programme as it was at the opening,
   not the days just sent, to other rooms.
   The programme sent is now the stored one.
2. A write the Cube discarded counted as stored, and the failure did not show.
3. The programme's form was not told of an edit in the editor.
4. The House panel drew its rooms by hand beside the shared `Choices`.
5. A move's Yes did not wait for another write of the configuration.
6. Keep on a move dropped the focus.
7. The Copy tab was a settings form, with marks;
   it is a command (UnsavedMarks.D21).
8. Two fixed waits in a test.
9. Code without a user, and a type the API already has.
10. Help's shown state was kept twice, by the plain code and by the parts.
11. An example in `docs/ui.md` did not read as the page does.

**Decisions** (taken in the run under the owner's `EXEC++`,
each the owner's to change):

- **D190.**
  The House panel's rooms are drawn by the shared `Choices` in this block,
  not a later one: the configuration's move was where the two lists met.
- **D191.**
  A wall thermostat's `display_actual` is sent only where it differs from what
  was loaded; the plain code sent `false` after a switch turned on and off.

**For the blocks that move a region.**

- `shared/` gained help, tabs, a choice of several and a number field;
  `docs/ui.md`, "How the page is built", has their rows.
- `Choices` lacks what the capabilities of a role (`roles.js`,
  `capGrid`) and of an integration (`integrations.js`, `capsBox`) need:
  a group with a legend, an option fixed on, a badge or a title per option.
  The block that moves them adds those properties (Block 10 did: `ChoiceGroup`).
- Help's shown state is one, `helpOpen` of `app.js`:
  a part reads and writes it and draws again by a signal of its own,
  so a key is drawn by one side only, as every key is today.
  The plain half goes with its last user.
- `config.js` keeps what pairing and the repairs call, until their blocks
  (9 and the repairs') move them.

**The interruption.**
The session ended on 2026-11-18 in the middle of the rework and went on on
2026-11-20, with main far ahead.
Nothing on disk was lost; the run of the UI tests then under way was,
and it was made again.
Main, 92 commits ahead, was merged after the three commits.

**What verified it.**

- The new tests on the page before the change: the 36 cases of the
  block's first tests failed, and after the rework the 16 cases of the
  four new ones failed on the tree before it; they pass after it.
- One `go test` failure on 2026-11-18, `TestLogOfEveryCubeWithoutStore`,
  while a UI run loaded the machine: a test this block cannot reach,
  which passed alone and in the whole package on 2026-11-20.
- Before the merge of main: `make ui`, gofmt, `go vet` for linux,
  windows and darwin, `MASSIMO_ENV_FILE=/dev/null go test ./...`,
  `make ui-check`, the types' `-check` and the guidelines' twelve checks pass;
  twelve UI test files in all four cases: 506 passed and 58 skipped,
  none failed.
- After the merge of main: the same checks pass;
  nineteen UI test files in all four cases,
  the twelve and the seven of the header,
  the menus and the scroll that main changed: 662 passed and 2 skipped,
  none failed.
- Not run: the whole UI suite, which is CI's; `make race`; `make cross`;
  `make lan-test`.

### Block 9: Pairing

- `pairing.js`:
  the pairing form, the countdown, the joined devices,
  `pairDeviceForm` as the Cube panel and the devices without a room use it.
- `docs/ui.md`
  "Cube settings", pairing.

**Verification:**
as for a region; `test_pairing.py` whole.

#### How it went

The repairs moved with it (D192).

**What it made.**

- `ui/src/cubes/`:
  a Cube's pairing as a part of its panel, `flow.ts`,
  the flow live by the Cube's serial and what it sends, as `pairing.js` sent it,
  and `Pairing.tsx`, which draws it.
  The countdown changes its text in place;
  a joined device's form state is made where the device is listed.
- `ui/src/shared/`:
  `put.tsx`, `PutForm`, the form that puts a device into a room,
  which the pairing and the devices without a room both draw; `repair.tsx`,
  Repair… and the box of repairs, live by scope, which a tile,
  a device's row and a Cube's panel draw; `name.ts`,
  how long a name may be and the name a device is offered,
  moved from `config.js`; `path.ts`, `cubePath`, and `cls.ts`, `hid`, one each;
  a field's `limit`, the part of `markRange`;
  a free text and number field by `value` and `set`; `inputRef` on both;
  `rowCls` on `Switch`; `role` on `ResultLine`.
- Gone: `pairing.js`, `repair.js`, the partial `pairing.html`,
  their declarations in `ui/src/plain/`, `pairingUI`, `redrawPairing`,
  `redrawRepair`, the islands of the pairing, the repairs and the put form,
  and `roomRepairScope` of `tiles.js`.
- `MassimoParts.signedOut()` forgets the boxes of repairs, every Cube's
  pairing with its countdown and the Cubes' rooms, beside the forms.
- Tests: `test_pairing_updates.py` and `test_repair_updates.py`, new; the
  guard's new views of the pairing and the repairs; `test_repair.py`
  reworded where it read the page's globals.

**Different from the plan.**

1. **Who did it:**
   as Block 1, reworked in eleven points after a second reader had checked it.
2. **The repairs in it, D192:**
   the plan names `pairing.js` alone.
3. **Two commits,** each with its CHANGELOG fragment:
   the pairing with the shared parts it needs, then the repairs with theirs.
   The first hand-back had a third step, the shared parts alone,
   without a fragment; it was folded in.
4. **What moved and what stayed plain:**
   `pairingEvent` and `pairingJoined`, which `app.js` calls,
   moved into `cubes.js` and call the part.
   `config.js` stays with the week programme editor's kit alone:
   its only caller is `Config.tsx`,
   but moving it there would declare the plain element builders to the parts.
5. **Markup:**
   the pairing's and the put form's Cancel are `form-cancel`,
   where they were `pair-cancel` and `pair-device-cancel`;
   a closed box of repairs draws nothing,
   where a hidden `.repair-box` held its place; Repair… lost its `data-scope`;
   the islands' wrappers are gone.
6. **The form's texts are its own:**
   `put.…` and `help.putCopy` where they were `pairing.…`;
   `put.name` and `put.room` beside the configuration's; `repair.nameRequired`;
   `name.long` for the name's limit, where `cfg.nameLong` was.
7. **Required in the OpenAPI file, D177-A:**
   `PairingState`'s `active`, `until` and `paired`, `NewDevice`'s `type`,
   `rf_address` and `serial`, and `RepairPlan`'s `plan`, `steps`, `radiograms`,
   `duty_cost_pct`, `slots`, `held_slots`, `resets`, `wakeups`,
   `metadata` and `notes`, each checked against the route's Go code.
8. **`test_repair.py`** reads none of the page's globals, since `repairCost`,
   `freeNameNumber`, `defaultDeviceName` and `roomDeviceNames` are gone:
   a preview's cost is said as the page says it, by `t()`;
   the lowest free number, whatever the case,
   is shown by the name a listing offers among room 1's devices renamed by the
   test's reads; a name offered without a room's name is shown through the UI;
   the stub is `RepairStub` of `helpers.py`; what is sent is checked as before.
9. **The gap of a device's head drawn twice** stays in `docs/ui.md`,
   with what is left of it: both lines already share `typeName` and `DeviceIds`,
   and their spans differ in their classes and what follows.

**What the second reading found,** eleven points, all reworked:

1. A defect: a repair's question came back after its preview was read again,
   after a run in the same box or a name given,
   and its Yes then sent the new plan, which nobody had been asked about.
   A question now goes wherever its preview is read again.
2. A defect: the boxes of repairs, with a question and its plan behind Yes,
   the pairing's flows and the shown Cube's rooms survived a sign-out
   and reached the next user, also after an expired session.
   `MassimoParts.signedOut()` now forgets them.
3. After a run, a box closed meanwhile still read its previews.
4. The put form used the pairing region's texts (D193).
5. Copies: a Cube's API path in three places, `hid` in two, the gap of
   the device's head dropped, the Cubes' rooms read in three places
   without a line in the gaps.
6. Two exports without a user, `limitAria` and `freeNameNumber`.
7. A signal written while drawing, a joined device's form state.
8. The put form's room followed the first room after a reload, where
   `pairDeviceForm` pinned it at its first drawing.
9. The tests copied the suite's helpers, shadowed a fixture, and had
   dropped the case of a name without a room's name.
10. The guard's new views were not shown to bite.
11. A step without a CHANGELOG fragment.

**Decisions** (taken in the run under the owner's `EXEC++`,
each the owner's to change):

- **D192.**
  The repairs (`repair.js`,
  written after the plan and named in no block) move with this block:
  they meet the same two regions as the pairing, the rooms and the Cubes,
  and Block 15 needs every region moved.
- **D193.**
  A part with state and requests of its own that two regions draw lives in
  `shared/`: it knows the API's data and no region, no import, no text,
  no id or class of one, since `model/` holds no state.
  The other way would be a place of its own, with a Go test to hold it.
- **D194.**
  The pairing reads a Cube's rooms by its own GET, the shown Cube too,
  until Block 15 has the rooms as a signal.

**For the blocks still to come.**

- `shared/` gained, with its next users: `Limit`, a field's limit,
  for `markRange` of `notify.js`; `cubePath`,
  for `base()` of `app.js` and `backup.js`'s own; `Question`, already there,
  for the `confirmInPlace` of `users.js`, `roles.js` and `providers.js`.
- Whatever state holds a user's data, a question or a typed value is
  cleared in `MassimoParts.signedOut()`, which a sign-out and another
  user's sign-in after a 401 call alike.
- No step without a CHANGELOG fragment: shared parts go into the step
  that first uses them.
- Three readers of a Cube's rooms: the pairing's `cubeRooms` (`cubes/flow.ts`),
  the log's `logState.cubeRooms` and `fetchRooms` of `app.js`;
  `docs/ui.md` names them among the gaps for the log's block and Block 15.
- The guard's new views cannot fail on the old page:
  the plain pairing and repairs were drawn again by their own reads,
  events and renames, none of the guard's data sources.
  A comment beside each says so and what it guards from now on;
  `test_pairing_updates.py`,
  `test_repair_updates.py` and `test_repair.py` cover those paths.

**What verified it.**

- First round: `make ui`, gofmt, `go vet` for linux, windows and darwin,
  `MASSIMO_ENV_FILE=/dev/null go test ./...`, `make ui-check`,
  the types' `-check` pass;
  the guidelines' check found only the document versions,
  which clear with the commits.
  Fourteen UI test files in all four cases: 610 passed, 2 skipped, none failed.
  On the page before the change, the four new tests failed in all 16 cases,
  each where the marked elements were replaced.
- After the rework: the same checks pass;
  the same fourteen files in all four cases: 626 passed, 2 skipped, none failed.
  The question's test and the two repairs' sign-out tests failed on the first
  hand-back's tree; the guard's new views passed on the page before the change,
  in all eight runs, as said above.
- Last round: the pairing's two sign-out tests failed, both, with the
  Cubes' call taken out of `MassimoParts.signedOut()`, and pass with it;
  `make ui`, `make ui-check` and the server package's Go tests pass; the
  two test files touched in all four cases: 32 passed.
- After the commits and after the merge of main, which changed nothing
  under the web UI or its tests, the guidelines' twelve checks pass; no
  UI run after the merge.
- Not run: the whole UI suite, which is CI's; `make race`; `make cross`;
  `make lan-test`.

### Block 10: Admin

- `users.js`, `roles.js`, `providers.js`, `integrations.js`,
  `backup.js`: each list with its panels; a draft in one panel survives
  an action in another.
- `docs/ui.md`
  "System settings".

**Verification:**
as for a region.

#### How it went

Built with the first part of AP UnsavedMarks' Block 5,
the sections' pills and the menu's sign, whose NOTE says how that part went.
Pull request #389.

**What it made.**

- `ui/src/admin/`:
  System settings → Users, Roles,
  Capabilities for every role and Sign-in providers as parts, a panel per user,
  role and provider built once and updated in place: `Users.tsx`, `Tokens.tsx`,
  `Identities.tsx`, `Roles.tsx` and `Providers.tsx`, their one store,
  `store.ts`, and what each list sends, `sendUsers.ts`,
  `sendRoles.ts` and `sendProviders.ts`,
  line for line as the plain scripts sent it.
- `ui/src/integrations/`:
  System settings → Integrations, each request and integration built once;
  the approval's watch stops while the list is not visible.
- `ui/src/backups/`:
  Backup and restore, a box per Cube and place,
  on Cube settings the chosen Cube's and in System settings a fold per Cube;
  what a Cube has is kept by its serial,
  so that both places show the same restore.
- `ui/src/chrome/`:
  a section's pill, ☰'s mark and a menu item's disk,
  in places of their own that the plain chrome leaves alone (UnsavedMarks'
  NOTE).
- `ui/src/shared/` gained: `session.ts`, the session's number,
  and `actionRunner`'s `bound`; `BusyButton`, a button that sends a request,
  and `useSetAtOnce`, a switch saved at once, in `question.tsx`; `Adder`,
  a new item's form; `FileButton`, the choice of a file; `KvList`,
  a list of facts; `ChoiceGroup`, the frame `Choices` is drawn in,
  with `Choices` under a legend, and an option locked,
  with a tooltip and a badge; `TextField`'s password by `value` and `set`,
  with its `autocomplete`; `localOf` and `isoOf` in `time.ts`;
  `unsavedTone` in `forms.ts`; `FoldHead`'s `after`;
  `cubePath` for Backup and restore too.
- `ui/src/model/cap.ts`:
  `capLabel`, what a capability allows,
  which the roles and the integrations both read.
- The cut: `users.js` into `users.js` and `profile.js`, `providers.js`
  into `providers.js` and `linked.js`; My profile stays plain in the two
  new scripts until Block 13.
- Gone: `integrations.js`, the partials `roles-panel.html`,
  `providers-panel.html` and `backups-panel.html`; `users.js`, `roles.js`,
  `providers.js` and `backup.js` keep the plain names other scripts call,
  as calls of the parts.
- `MassimoParts.signedOut()` raises the session's number first,
  then forgets the lists, the integrations and every Cube's backups.
- Tests: `test_admin_updates.py`, new; the guard's new views of the users,
  the providers, the integrations and the backups; `test_users.py`,
  `test_oidc.py`, `test_log_alerts.py`, `test_integrations.py`,
  `test_backup.py` and `test_sign_in_resend.py` brought to the parts' markup.

**Different from the plan.**

1. **Who did it.**
   A sub-agent on Opus 5.5 wrote it in the session's own worktree,
   without a commit.
   Two independent readers on Opus read it, one the users, roles, capabilities,
   providers, the pills and the menu's sign,
   the other the integrations and the backups, and then checked the rework.
   Three rounds of rework followed, of 29, 14 and 3 points;
   the commits were made from recorded trees.
   The builder also resolved the merge of main.
2. **Three steps, not one per list:**
   users, roles with the capabilities, and providers are one step,
   since they share one store and one directory: they read each other's data,
   the roles and the enabled providers; it carries the sections' pills,
   the menu's sign and the cut.
   Then integrations; then backups.
   The trees of the first two were made from the last by taking the later lists
   out, each building alone.
3. **The cut is in the first step,** made by `tools/ui-split` with new groups in
   its map: a step of moves alone carries no CHANGELOG fragment,
   which the strict check refuses.
   `backup.js` was not cut: both its places became parts.
4. **No one list part for the five.**
   Common are `Fold` and `FoldHead`, `useForm` with `FormFooter`,
   `useAsk` with `Question`, `Adder`, and an `actionRunner` per list;
   the integrations' two lists and the backups' folds do not fit one list part.
5. **A region `chrome/`** for the sections' pills,
   ☰'s mark and the menu items' disks,
   in places of their own (`part-slot`) that the plain chrome leaves alone;
   `log.js` hands the log's count and tone to it.
6. **Markup:**
   Cancel buttons are `form-cancel`; an identity's Change is a form with marks,
   and closes after a change that went through;
   the integration's name and its maximum have footers with Reset;
   the capabilities' names are gone from the inputs.
7. **Taken beyond the plain page's behaviour,** each from the second reading:
   no new plan while a restore runs, and the Restore buttons off meanwhile;
   a plan closes when its stored backup is gone;
   a restore whose end a stream resync lost is shown as unseen
   (`restore.unseen`) and gives the buttons back;
   an answer in flight at a sign-out is dropped (`shared/session.ts`).
8. **Required in the OpenAPI file, D177-A:**
   the fields the server always sends of User, Token, Identity, LoginProvider,
   Role, Capability, the roles' answer, Provider, Integration, IntegrationUser,
   the found installations, StoredBackup, BackupList,
   RestorePlan and RestoreStep, each checked against the Go code;
   `may` and `secret_lost` added to the file.
9. **The merge of main carried a change of main's into the part:**
   #384 made a user's session row say "this device" and "its key",
   and Revoke on "this device" sign out, in `tokenRow` of `users.js`,
   which this block had cut.
   The change is in `profile.js` as main wrote it and in `admin/Tokens.tsx`:
   `applyCaps` of `login.js` hands the page's own token to the part
   (`MassimoParts.users.me`), which keeps it as a signal;
   `revokeOwn` of `sendUsers.ts` signs out; the part has a test of its own.
10. **A part of one point of the second reading not done:**
    no test shows that a typed password or secret is never a draft.
    While a form is drawn,
    nothing on the page tells a draft from a part's own state;
    the sign-out tests cover what a user could lose.

**What the second reading found.**
Three rounds, 46 points, reworked but for the part of one said above.
The six defects:

1. An item of a section's pill opened nothing while its card was folded.
2. An identity's Change form with a draft left a disk that opened nothing
   once the identity was removed or a sign-in made it unchangeable, and
   in the second round still after its provider was removed.
3. The integrations' approval watch did not start again after another page was
   shown, and it read while the card was folded, where the plain one did not.
4. No test of the integrations forgotten at a sign-out,
   nor of the integrations or the backups for another user after an expired
   session.
5. An answer that arrived after a sign-out wrote into the store just forgotten:
   a restore's plan with its Send, the integrations' list,
   the watch's next timer.
6. A switch saved at once was disabled while its request ran and dropped
   the keyboard's focus.

The 40 smaller points: reuse (`BusyButton`, `FileButton`,
`capLabel` to `model/`, `ChoiceGroup`, the password fields through `TextField`,
`KvList`'s filter to the caller), tests (sleeps, checks that could not fail,
the registration limit), and words.

**Decisions** (taken in the run under the owner's `EXEC++`,
each the owner's to change;
UnsavedMarks.D24 to UnsavedMarks.D26 were taken in the same run and are that
plan's):

- **D195.**
  Tokens and identities (`admin/Tokens.tsx`,
  `admin/Identities.tsx`) and the users' API path stay in the region until Block
  13 makes My profile a part, which moves them to `shared/` (D193);
  the gap in `docs/ui.md` says what the move needs.
- **D196.**
  The guard's new views for the users, the providers,
  the integrations and the backups are forward guards:
  none of the guard's sources drew these lists again,
  so they pass on the page before the change;
  the lists' own reads are covered by `test_admin_updates.py`.
- **D197.**
  The hole of an answer in flight at a sign-out is closed in this block's three
  stores only; the regions moved before have it too and are left for Block 14,
  where the session's end and `api()` are (closed there, D212).

**For the blocks still to come.**

- After a sign-out: whatever state holds a user's data,
  a question or a typed value is cleared in `MassimoParts.signedOut()`,
  and every store write,
  message and timer that follows an `await` takes the session's number first
  (`session`, `stillSession`, `bound`).
  Tests for both, a sign-out and another user after an expired session,
  and a held route across each.
- A question never outlives what it asked about: it goes when its
  preview or plan is read again, when its item is gone from a load, at a
  change of Cube and at a sign-out.
- A form's draft is forgotten when what it belongs to is gone from a load
  that went through, also while its panel is closed: no unsaved mark
  names a form that cannot be opened.
- An item of a pill opens its form in sight: the card unfolded (`showCard`),
  the panel open, the focus in it, from any page.
- A switch saved at once uses `useSetAtOnce`, one per switch, is never disabled,
  and shows the user's position while its request runs and the stored one after.
- No request the plain page did not send: a closed panel, a folded card
  and a page not shown read nothing; a watch stops where the plain one
  stopped and starts again where it did.
- No copy of a shared part's markup in a region: the skeleton becomes an
  exported part of its file, as `ChoiceGroup`.
- Tests: no assertion that cannot fail (a typed value is never in
  `page.content()` or `innerHTML`);
  no fixed wait to show that nothing more is sent:
  wait for what follows and count;
  a test does not end while the page still reads for what its cleanup deletes
  (`reads` of `helpers.py`).
- The regions moved before have the late-answer hole,
  a store written after an `await` without the session's number:
  the pairing's flow and a Cube's rooms (`cubes/flow.ts`);
  a Cube's devices and the Cube's actions' runner,
  `cubes/store.ts` and `cubes/send.ts`;
  a room's configuration (`rooms/configuration.ts`: the load,
  the programme's read, the writes);
  the runners of `rooms/Devices.tsx` and `rooms/Unlisted.tsx`,
  and `rooms/House.tsx`; the repairs' preview and run (`shared/repair.tsx`),
  the put form (`shared/put.tsx`) and the header's search (`header/send.ts`).
  The plain page had the same window.
- Block 13 moves `Tokens.tsx`, `Identities.tsx`,
  `userPath` and their request functions, `revokeOwn` among them, to `shared/`;
  it also gives `FileButton` what `appearance.js` needs of it: an id,
  and a name for its input that follows the language (done).
- My profile's tokens and identities are drawn twice, plain (`profile.js`,
  `linked.js`) and as parts, until Block 13.
- The server takes ten registration requests per address in ten minutes:
  a test file with real integration requests is bound by it where the
  four cases share one server.

**Beside the block: the scroll test.**
AP LogCursor's NOTE on how its run went says of its pull request #383 that
`test_scroll.py::test_a_jump_down_stays_where_it_went[1100-en]` failed twice "on
the room configuration's week programme left by earlier tests".
A sub-agent looked: it is not the room configuration.

- The cause: the test read where the page ends once.
  The header's notice of a radiogram pending,
  after an earlier test's radio write (the fake Cube answers 49 of 50 slots
  free), goes two minutes after the last write,
  when the server reconnects for the budget and the greeting says all 50 free.
  The page is then 63 px shorter at 1100 px;
  the jumps past its end are cut to it and read as going back.
- Reproduced with a write 116 s before the test, with the CI's message,
  "500 → 488, back, 525 → 488, back, 550 → 488, back", and gone with the
  end read at each jump.
- The fix is a commit of its own on this block's branch, the test alone:
  "test(ui-test): The jump test reads the page's end at each jump".
  The product is right: the notice goes once the Cube says its slots free.
- Open to the same, at lower risk, and not changed:
  `test_system_layout.py`, with two reads of the page's height;
  `test_scroll.py::test_slow_scroll_goes_down` (corrected in Block 15);
  and the click aimed before the header compacts in `test_send.py`.

**After its CI**
(NOTE UiParts v1.0: block 10 after its ci).
What the pull request of Block 10 (#389) met in CI after the first note was
written: all four UI jobs of its first run failed.

1. **The notifications card,** in every case:
   `test_notifications.py::test_this_browser_on_and_off` and
   `::test_another_device_removed`, with "fmtWhen is not defined".
   `notify.js`, plain until Block 13,
   shows when a device was added and last reached with `fmtWhen`,
   a plain global of `backup.js`.
   The block had moved it into `src/backups/` and removed the plain one.
2. **The focus after Keep,** once, in one case, and passed when run again:
   `test_users.py::test_a_double_click_on_yes_removes_once`.
   `useAsk` gave the focus back to the button that asked in an effect,
   which runs after the next frame; the plain question gave it at once,
   and the test reads it at once.

Why no local run saw it:
the local runs took the test files the block touched and those its brief named,
in all four cases; the whole suite was left to CI.
`test_notifications.py` was in neither list:
nothing said that the notifications card called into `backup.js`.
A sub-agent that ran the suite from a copy for another question had seen both
notification tests fail and took it for an effect of the copy;
the coordinating session did not follow it up.

The fix, one commit on the pull request's branch, "fix(ui):
The notifications card finds its time format again",
made in a copy of the branch, the session's worktree being Block 12's by then:

- `fmtWhen` is the parts' own in `shared/time.ts`; `backup.js` keeps a
  plain `fmtWhen` that calls it through `MassimoParts.fmtWhen`, until
  Block 13 takes the card's last plain caller away (done there).
- `useAsk` and `Question` give the focus in a layout effect,
  in the turn of the drawing that takes the question away or shows it,
  for every question drawn with them, those of the blocks before too.
  The test is unchanged.
- Every plain name the block removed was looked up:
  99 top-level names of `users.js`, `roles.js`, `providers.js`,
  `integrations.js` and `backup.js`; `fmtWhen` alone had a caller left.
  The first look had missed it, since `connect.js` has a `fmtWhen` of its own,
  for another page.
  The other way round, no plain script of the page calls a name that neither a
  plain script nor `src/plain/` declares.

Verified in the copy: the whole UI suite in two cases, 1100-en and 390-de:
442 passed, 1 skipped, each; `test_notifications.py`, `test_users.py`,
`test_admin_updates.py` and `test_backup.py` in all four cases: 244 passed;
the focus test ten times in all four cases: 40 passed.
The pull request's second run was green, and it was merged.
The lessons are in "Lessons that every later block carried" above.

**What verified it.**

- First hand-back: the static checks;
  the brief's sixteen UI files with `test_admin_updates.py` and the guard,
  in all four cases: 535 passed, 2 skipped,
  11 failed (a switch that went back while its request ran;
  three guard views that could not be repeated), fixed; then five files:
  188 passed, 2 skipped, 2 failed (the guard's users view), fixed;
  the guard alone: 54 passed, 2 skipped.
  On the page before the change, all ten new tests failed.
- After the first rework: eleven files in all four cases: 504 passed, 2 skipped,
  18 failed, all 18 the server's 429, the registration limit,
  since the four cases share one server;
  the integrations' tests then read through a stub, but the approval's;
  `test_admin_updates.py` and `test_integrations.py`: 140 passed.
  The new tests on the tree before the rework, one case: 15 failed,
  4 passed (the three Remove questions and a key gone at the next read,
  which tested what already worked).
- After the second rework: six files in all four cases: 292 passed, 2 skipped,
  2 failed and passed when run again.
  The two were `test_users.py::test_an_unchanged_end_date_is_not_sent`,
  a console 404: the test ended, and its cleanup deleted the user,
  before the open panel had read its sessions and keys again after the save.
  The test, and one more with the same end, now wait for that read.
- After the third: that test alone, ten runs in all four cases: 40 passed;
  four files in all four cases: 266 passed, 2 skipped.
- On the committed tree: `make ui`, gofmt, `go vet` for linux,
  windows and darwin, `make ui-check`, the types' `-check`,
  the server package's and the tools' Go tests, each exit 0;
  the guidelines' check found only the version of `docs/ui-testing.md`,
  which the commits' trailers record.
- After the merge of main,
  which brought the sign-in card of AP MobileApp's phone check (#384) and the
  log's pages forward (#383):
  the same static checks and `MASSIMO_ENV_FILE=/dev/null go test ./...`,
  each exit 0; the guidelines' twelve checks pass;
  the brief's sixteen UI files in all four cases: 456 passed;
  `test_admin_updates.py`, the guard,
  `test_scroll.py` and the four test files main changed: 414 passed, 2 skipped.
- Not run: the whole UI suite, which is CI's; `make race`; `make cross`;
  `make lan-test`.

### Block 11: Log

- `log.js`:
  the lines, the filters and their choices, a command's fold, the sign on ☰.
- `docs/ui.md`
  "Log".

**Verification:**
as for a region; `TestLogKinds` still reads `log.js` or follows the constant.

#### How it went

The block makes the log's page a part: its head with the search,
the six choices, Clear and Mark all as seen, its lines,
a command's detail and Older, its store and requests, every wording of a line,
the problems not yet seen and the log's address.
**It was built after Blocks 12,
13 and the first half of 14:** it waited for AP LogCursor's change to `log.js`,
its pull request #388 ("feat(ui/log):
The log of every Cube polls forward from its newest line"),
which reached main on 2026-11-21.

**What it made.**

- `ui/src/log/`, the region: `index.tsx` (`MassimoParts.log`, the mount,
  the log's address handed to the pages' store (`ownAddress("log", …)`),
  `signedOut` and `serverEvent`); `state.ts` (`logState`);
  `lines.ts` (a line and its local type, `LogEvent`);
  `text.ts` (every wording of a line, line for line from `log.js`);
  `kinds.ts` (`LOG_KINDS`); `store.ts` (the reads,
  the poll as a read on from the newest line, the live lines in one batch,
  the view followed in place, the line read first kept in its place,
  the session's number after every await, the focus after Mark seen);
  `choices.ts`; `alerts.ts` (the problems not yet seen,
  with ☰'s sign handed over by `MassimoParts.chrome.log` as before);
  `address.ts` (`logHash` and `readLogHash` from `pages.js`); `blocks.ts`,
  `Log.tsx`, `Line.tsx`, Mark seen a part of its own,
  drawn for a problem's line alone.
- The lines are drawn in blocks of 200 by their keys,
  the blocks cut over the lines' own order, a kept element per line.
  A line's key is its Cube's serial with the event's id;
  a line that came by the stream has its sequence,
  and keeps that key when a later load brings the same event: the same time,
  kind and device.
- `log.js` went from 1544 lines to 114: the plain names `app.js`,
  `tiles.js` and the UI tests call, each a call of `MassimoParts.log`,
  and the page globals `logState`, `logAlerts` and `LOG_KINDS`, getters
  onto the part's state. 72 names left it, none with a caller left.
  `partials/log.html`, the template, is gone; `partials/log-view.html` is
  the section alone.
- `pages.js` lost `logHash`, `readLogHash` and `setAddress`; `initPages`
  wires back and forward alone.
- Shared: `shared/field.tsx`'s `Select` gains `aria` and `selectCls`, its
  `TextField` `row` and `aria`; `model/device.ts` gains `rfLabel`, which
  the tiles call too.
- `TestLogKinds` reads `ui/src/log/kinds.ts` and also fails where a kind has no
  text.
- The line's type is local: the API file has no schema of a log line, and
  `docs/ui.md` says so.
- Unchanged: `app.js`, `tiles.js` and `login.js`.
- Tests: `test_log_updates.py`, new, 33 tests per case on the last tree;
  the log's test lines and a stub of the server's log, `StubLog`,
  in `helpers.py`; the guard's region `log` keeps its head's views,
  and a second region, `log-lines`,
  holds a problem's Mark seen in focus and a command's detail open.
  `test_log.py` and `test_log_alerts.py` are unchanged, not a line:
  a part draws in the microtask after a call,
  before the next command of the test.

**Different from the plan.**

1. **The order:**
   after Blocks 12, 13 and the first half of 14,
   having waited for AP LogCursor's #388.
2. **A design turn before any code,** as Block 14's halves had.
   The builder handed back a design with seven questions,
   changing no project file; the coordinating session answered, then it built.
   The answers: the whole region moves, not the drawing alone;
   ☰'s sign stays a call of `MassimoParts.chrome.log`;
   a Cube's log follows the stream's `resync` (D208);
   `logState` and `logAlerts` stay page globals onto the store;
   a line's key is its event's id with its Cube's serial,
   and a line once shown keeps its key while it is the same event;
   a sign-out forgets all but the choices (D209);
   `setAddress` goes from `pages.js`.
   The answer added eight points: a scratch check of the texts beyond the tests;
   one home in `src/model/` for what is no region's;
   the local line type said in `docs/ui.md`; two more measurements,
   and a stop to hand back where they missed the builder's own limits;
   the sign-out's forgetting tested with held answers;
   a test of a timer under Playwright's paused clock;
   the whole suite in two cases on the last tree,
   `test_shell_updates.py`'s table of reads unchanged; `app.js`,
   `tiles.js` and `login.js` unchanged.
3. **Who built it and who read it.**
   A sub-agent on Opus 5.5 built it in the session's own worktree,
   without a commit, a recorded tree per step.
   Two independent readers on Opus read the recorded trees through git while the
   builder ran its last tests: one the store and its requests, the keys,
   the scroll's steps, the address, the unseen problems' state, the sign-out,
   the stream and what is left of `log.js`; the other the drawing, the blocks,
   the texts, the shared parts and `model/`, the guard,
   the tests and the documents; then both checked the rework, in two rounds.
4. **Three steps, not one commit:**
   "fix(ui): The log keeps the focus and a command's fold", "fix(ui):
   The log forgets its lines at a sign-out" and "fix(ui):
   A Cube's log reads on when the stream starts over",
   with four fragments under Fixed.
5. **Beyond the plain page:**
   a view scrolled down keeps the line read first where it stood when every line
   is drawn again, which put it back at the top before;
   where lines come in and go at the bottom it stays as the plain page kept it,
   now by an anchor;
   after Mark seen the focus goes to the next problem's Mark seen, below,
   else above, else the search; before, it fell to the page; a sign-out,
   and another user after an expired session,
   forget the log of the user who was in (D209); before,
   the plain page forgot nothing of it;
   at the stream's `resync` a Cube's own log reads on from its newest line,
   keeping the place and the older pages (D208); before,
   the lines the stream missed showed only after a reload;
   the who choice follows another user who comes in without a sign-out,
   after the first owner is made on an open server or a key is pasted;
   main's page kept the first user's list until a reload.
6. **The measurements were accepted as they are.**
   The builder stopped once before its last runs, as it had been told to,
   to hand in its measurements.
   One line added with 5000 shown misses the builder's own limit of 8 ms,
   even with the blocks the design named as its fallback,
   and is half of what the plain page takes; there is no virtualising.

**What the second reading found.**
The first reading: both readers confirmed the move where they compared line for
line; two musts were found.

1. A view scrolled down jumped by a line whenever a line was cut at the bottom.
   The height was read before the cut lines were gone,
   where the plain code removed them first:
   at every new line in the default range, the last 20, and at the cap of 2000,
   what a user read moved down a line.
   Now the first line in the box's view is put back where it stood.
2. The resync's load, D208 as first built,
   cut off a load or an Older of the page's own,
   and threw away the older pages and the user's place.
   It reads forward now, as the poll does under All Cubes, and not while
   the page's own flow is under way, but once after it.

Done of the first round's shoulds:
the blocks cut over the stable order of the lines,
so that a line that stays shown is never built anew at a filter's change;
held answers waited for with the response finished and the page's own promise,
no timed loop; the keys handed out with the kept lines' keys known,
one rule for the same event; the problems' levels dropped with their lines;
`upperFirst` in the log's texts; `TextField` named by `aria` as its siblings;
the test kit in `helpers.py`; stale comments; the first fragment's words;
a batch of lines built into the view once; Mark seen's focus.

The second round: both readers verified the rework.
One reader found no must left; the other one, in what the rework had added:

3. A resync with no stored line held asked for the newest page itself and put it
   above the live lines, out of order, the error's line staying under it.
   That is the "cannot load" line after a load made while the server was down,
   or a log that loaded empty with live lines since:
   a user who opened the log while the server restarted would have seen older
   lines above newer ones.
   There the log is loaded again now.

Done with it: the focus's mark cleared whenever it was wanted and at a sign-out,
and read by a problem's line alone; the anchor never a line that is cut;
the guard taking its routes away in a `finally` and reading the problems again;
the users' list read again where another user is in than the one it was read
for, after the first owner is created on an open server or a key pasted,
which main's page had too, with a fragment of its own.

**The texts' check and the measurements.**

- Texts: 228 events, from the server's log, the UI tests' fixtures,
  and made up for every kind with its optional fields present and absent,
  in six languages under both This Cube and All Cubes:
  2736 lines compared with the plain page's `renderLogLine`,
  run from its source in the same page; none different.
  A first run of the harness that forgot to apply the language showed 2157
  differences: the check can fail.
- With 5000 lines shown, median, and p95 in brackets, in ms, the plain
  page against the part, after the first rework and under the load of
  another run on the machine:

  | | plain | part |
  |---|---|---|
  | the first draw of 20 lines | 4.15 | 5.1 |
  | the first draw of 5000 lines | 766 | 958 |
  | one line added | 28.5 (39.2) | 14.05 (20.6) |
  | one line added, the script and drawing alone | 0.3 | 2.6 |
  | a keystroke in the search | 1617 | 767 |
  | `renderLog()` | 1093 | 870 |
  | a reload of the same 5000 | 1049, 5000 elements replaced | 801, none replaced |
  | one problem's level changed | 881 | 14.7 |

  Before the rework, on a quieter machine:
  one line added 8.45 (11.2) against 25.6 (34.6).
  What is left of it is the box's layout, which the plain page pays too.
  The first draw of 5000 lines was a quarter slower than the plain page's,
  the blocks being cut over every line.
- Once more after the second rework, under the same load for both:
  the first draw of 5000 lines 852 ms against the plain page's 1076,
  958 before Mark seen became its own part;
  one line added 13.15 (17.2) against 44.1 (55.7),
  the script and drawing alone 2.9 against 0.5;
  scrolled down 15.45 against 44.1.

**Seen and left.**

- Older clicked while a read on or a poll runs is not held back,
  so its put-back of the scroll can be off by the lines the read added;
  under All Cubes the poll and Older have overlapped so since before this block.
- The test that a line that stays shown is never built anew at a filter's change
  is a forward guard: its stub ignores the kind,
  so it does not reach the old fault;
  the new cut cannot split a block by its construction.
- `tiles.js` repeats the fallback for a room's name (`log.room`).
- The who choice's paths without a sign-out before (the first owner made on an
  open server,
  a key into a dialog no start waited for) cannot be made in the suite,
  whose server has users: the fix covers them by reading who is in,
  and no test reaches them.

**Decisions** (taken in the run under the owner's `EXEC++`,
each the owner's to change):

- **D208.**
  A Cube's log shown reads on at the stream's `resync`,
  a gap AP LogCursor's run had found and left.
  As first built it loaded the log again;
  the first reading showed that this cut off a load or an Older of the page's
  own and lost the user's place,
  so it reads forward as the poll does under All Cubes,
  not while the page's own flow is under way;
  where it holds no stored line it loads, there being no place to read on from;
  where the server's log ends before the newest line, or past ten pages,
  it loads again.
  The other way: left as the plain page has it.
- **D209.**
  A sign-out forgets everything of the log but the choices,
  which are the address: the lines and the paging, the search, the users,
  the commands' details and which are open, every Cube's rooms,
  the lines' blocks, the unseen problems and whose marks they were;
  an answer still on its way lands nowhere.
  The other way: the choices back to their defaults too,
  the who choice naming a user.

Taken with the design, not numbered: the whole region moved,
not the drawing alone;
`logState` and `logAlerts` stay page globals onto the store,
so the tests are unchanged, until Block 15 gives the tests one handle;
☰ is handed its sign by `MassimoParts.chrome.log` as before;
a line once shown keeps its key while it is the same event;
`setAddress` gone from `pages.js`.

**For the blocks that came after.**

- The log's plain names left in `log.js` are what `app.js`,
  `tiles.js` and the UI tests call, each a call of `MassimoParts.log`;
  `logState`, `logAlerts` and `LOG_KINDS` are getters onto the part's state,
  so that the tests read them as before.
  Block 15 gave the tests one handle, and then they went.
- `rfLabel` is `model/device.ts`', and `tiles.js` reaches it through the
  log's handle until Block 15 gave it a home of its own.
- A region hands the pages' store its own address: `pages.js` holds none now;
  the log's region calls `ownAddress("log", {read, write, shown, opened})` of
  `shared/pages.ts` as its module loads, before the page's first `showAddress`.
- An event's read waits for the page's own flow:
  a stream's event that comes while the page's own load or Older is under way is
  noted, and run once afterwards, in the same generation and session,
  the page still shown.
  It reads on where there is something to read on from,
  and loads where there is not.
- A list of many items is drawn in blocks cut over the items' own order,
  with a kept element per item, so that a filter or a load never moves an
  item that stays into another block.
- The scroll is kept by an anchor: the line read first is put back where
  it stood after the drawing, taken among the lines that stay.
- A focus handed to the next item is given in a layout effect,
  by a mark only that kind of item reads, cleared whenever it was wanted,
  the item there or not, and at a sign-out.
- Test lessons: a stub of the server's log and its lines are in `helpers.py`
  (`StubLog`, `log_lines`, `isolate_log`), for every test file and the guard;
  a held answer is waited for with the response finished and the page's own
  promise, never a timed loop;
  a guard region's routes are taken away in a `finally`; where texts move,
  every wording is compared against the plain page over a corpus,
  in every language, with a run shown failing;
  a measurement is taken against the plain page under the same load.

**What verified it.**

- After the first rework, the builder's runs:
  the first two trees in a browser in 1100-en and 390-de (`test_log.py`,
  `test_log_alerts.py`, `test_log_updates.py`, the guard's log):
  100 and 134 passed; the last tree, the brief's files,
  the changed ones and three more in all four cases, 910 passed, 2 skipped;
  the whole suite in 1100-en and 390-de, 1111 passed, 2 skipped, none failed,
  none run again.
  `test_shell_updates.py`'s table of reads unchanged.
- Each new test against main's page, after the first rework:
  28 of the 32 new tests fail there, each for its own reason; four pass:
  two forward guards, the search and the choices,
  and the same user after an expired session; the scroll test,
  the plain page measured after the cut; and the guard's head.
- After the second rework:
  the resync test without a stored line fails on the tree before it,
  on the order of the lines; the who choice's test,
  the operator signed in and then the owner's key pasted, fails on main's page,
  where no users are read, and passes on the tree before this round too,
  where that path goes through the sign-out's forgetting.
- The builder's last runs: the first two trees in a browser in two cases,
  the log's files and the guard, 100 and 136 passed; the last tree,
  `test_log.py`, `test_log_alerts.py`, `test_log_updates.py`, `test_stream.py`,
  the guard, `test_shell_updates.py` and `test_main_menu.py` in all four cases,
  386 passed, 2 skipped; the whole suite in 1100-en and 390-de, 1117 passed,
  2 skipped, none failed, none run again.
- Each exit 0, the coordinating session's checks on each last tree of the three
  rounds: `make ui`, `gofmt -l .` empty, `make ui-check`,
  `go run ./tools/apitypes -check`, `go vet ./...` for linux,
  windows and darwin, the Go tests of `internal/server` and `tools`.
  It read the second rework's change to the store itself.
  `make cross` passed in the builder's first round.
- The merge of main met AP MobileApp's pull request #390 in two places,
  both words:
  the head comment of `src/shared/pages.ts` and the row of `pages.ts` in
  `docs/ui.md`, its `readCardAddress` kept whole,
  the log's address named as the log's region's in it.
  While this block was built main got "fix(ui):
  A new item's form takes the focus as it is drawn" and "fix(ui):
  A card's head shows its badges in the same turn as its body",
  pull request #394:
  the causes of three tests that failed once in a while in CI,
  both a thing given a frame late in an effect.
- The merged tree, main merged in with AP MobileApp's #390 and #394's fixes,
  run by the coordinating session: `test_log.py`, `test_log_alerts.py`,
  `test_log_updates.py`, `test_login.py`, `test_connect.py`,
  `test_shell_updates.py`, `test_admin_updates.py`, `test_restart.py`,
  the guard and `test_personal_updates.py` in all four cases: 750 passed,
  2 skipped; the whole suite in 1100-en and 390-de: 1129 passed, 2 skipped,
  none failed.
- Not run locally: `make race`; `make lan-test`;
  the whole UI suite in 1100-de and 390-en, which is CI's.

### Block 12: Maintenance

- `update.js`, `maintenance.js`, `system-info.js`.
- `docs/ui.md`
  "Maintenance" and "System info".

**Verification:**
as for a region.

#### How it went

**Block 12 was built before Block 11.**
The log's block waits for AP LogCursor's change to `log.js`,
its pull request #388, which was open; so the log,
`log.js` and the log's sign were still plain.

**What it made.**

- `ui/src/software/`:
  Maintenance → Software update as a part: the channel, Check,
  Update with its question, the helper's reading.
- `ui/src/maintenance/`:
  Maintenance → Maintenance as a part:
  the restart and the reboot with their questions, the delay, the cancel,
  the following while the server is away; the announcement and the intervals,
  saved at once.
- `ui/src/sysinfo/`:
  System info as a part: its facts, the store's and the settings' folds,
  the certificate's readings, the clock, the copies.
- Plain: `maintenance.js` and `system-info.js` are gone;
  `update.js` keeps `loadUpdate`, `updateOut` and `updateLatest`,
  which the header and the server's sign call, and the new `serverEvent`,
  each a call of the parts;
  `app.js` hands the stream's remaining kinds and its `resync` to `serverEvent`.
- `ui/src/shared/` gained: `burst.ts`, `burstReader`:
  one read in flight and at most one after it,
  the page looked at as each starts; `useAsk(held?)`,
  whether a question is open may live in a store,
  with its `box` and `Question`'s `boxRef`:
  the focus goes back to the button that asked only where it was inside the
  question as it went; `NumberField`'s `inputMode`;
  Field's and Select's `labelCls` and `hintId`; `Fold`'s `id`;
  `Copy`'s `name` and `CopyPair`; `CountList`.
- `ui/src/model/event.ts`:
  `ServerEvent` and `settingsChanged`.
- `MassimoParts.signedOut()` ends the helper's reading,
  the following of a restart or a reboot,
  the certificate's readings and the clock, takes the three questions back,
  sets the delay typed back to 60, and forgets the settings,
  the rows and System info's facts; the update's versions stay (D200).
- No marks: no section has a form with a Save,
  so none gets a pill (UnsavedMarks D6-A), and there is no `Added` fragment.
- Without a caller now: `noticeEl`, `linkEl`,
  `kvList` and `countList` of `components.js`, marked for Block 15 (D181-A).
- Tests: `test_maint_updates.py`, new;
  the guard's data sources per region and its three views; `test_update.py`,
  `test_server_sign.py`, `test_restart.py`, `test_reboot.py`,
  `test_settings_copy.py`, `test_cube_intervals.py`,
  `test_system_info.py` and `test_copy.py` brought to the parts.

**Events and reads,** as built, and in `docs/ui.md`.
A page not shown reads nothing; showing it reads everything, as before.

| Section | Event | What it reads |
|---|---|---|
| Software update | `resync` | GET update, then GET settings |
| Software update | `change` of the setting `update.channel` | GET update, then GET settings |
| Software update | `update` from another browser, less than a minute old | takes Update's question back and starts the helper's reading with 30 s of grace; an older one reads the versions once |
| Maintenance | `resync` | settings, restart, reboot |
| Maintenance | `change` of `announce` or an interval | GET settings |
| Maintenance | `reboot`, `reboot_cancelled` | GET reboot |
| Maintenance | `settings_read` | nothing: the event names what waits |
| Maintenance | `restart` | nothing |
| System info | `resync` | facts, store and config |
| System info | `settings_read` | store and config |
| System info | `change` of `cube.add`, `cube.update`, `cube.remove` | facts |

How the flows and the events' reads are kept apart:

- The update: while this page's own update runs, its POST or its reading,
  an event reads no versions.
- The restart and the reboot:
  their rows are not read while the page follows them;
  a waiting reboot keeps its timer through a read that finds the same time.
- The certificate: an event's read of System info leaves the certificate's
  readings alone.
  After a restart they start again from 0 where the `resync`'s read finds the
  certificate pending and nothing reading.
- The page's own request: an event's read of the channel,
  the settings or the reboot is not made while the page's own request for it is
  under way, but once, when that request has ended,
  and its answer shows nothing where a choice was made since.
- Two regions do not share their reads: one `resync` reads the settings twice,
  once for the channel and once for Maintenance's card,
  as showing Maintenance does.

**Different from the plan.**

1. **Who did it.**
   A sub-agent on Opus 5.5 wrote it in the session's own worktree,
   without a commit.
   Two independent readers on Opus read its recorded tree through git while the
   builder went on, one the software update and Maintenance,
   line for line against the plain code, the other System info,
   the shared parts, the OpenAPI file, the guard and the trees,
   and then checked each rework.
   Four rounds: the first hand-back kept the plain page's reads;
   the task to follow the stream came with the readers' 17 points;
   a second rework of 12 points followed, a third of 7, and a last,
   narrow check found no must left.
2. **Three steps, not one commit:**
   the plan names one, "fix(ui):
   Maintenance and System info follow the server while shown";
   the block is a commit per section, Software update,
   Maintenance and System info, each with its CHANGELOG fragment.
3. **The following of the server came in the rework,** not the first hand-back,
   which kept the plain page's reads and proposed a later block (D198).
4. **`server_started` and `update_result` never reach a page:**
   both are written at the server's start, before any stream is open,
   and a stream opened again across a restart gets `resync`, no replay.
   The first rework read on them; the readers found it;
   the sections read at the `resync` instead.
5. **An `update` event from another browser starts the reading** with the 30 s
   of grace `runUpdate` keeps after its own POST:
   a page that did not ask shows the buttons off and the helper's line,
   without the "requested" line,
   rides out the restart and ends when the helper says done or after 5 minutes.
6. **The helper's reading is a chain:**
   3 s after each answer, one at a time, the 5 minutes looked at before each.
   It was a fixed 3 s interval,
   which piled reads up while a sign-in was open after a 401;
   the plain page had that.
7. **The channel's busy part is the PUT alone:**
   the release check and the setting's read follow outside it,
   a later choice's reads replacing an earlier one's.
   The select is no longer off while it saves,
   and a second choice during the first one's check is taken.
8. **The line after Update names the version the server's answer gives**
   (`requested`): the POST carries no version,
   and the server installs its own latest.
9. **Selects and switches saved at once are not off while they save**
   (`useSetAtOnce`), so the focus stays; the plain page turned them off.
10. **Markup:**
    the reboot's delay row is not drawn while a reboot is not offered;
    it was hidden in place, and its id is gone.
11. **Required in the OpenAPI file, D177-A:**
    the fields the server always sends of UpdateInfo, UpdateStatus, Setting,
    StoreInfo, ConfigView and its variables;
    `GET /api/v1/system`'s answer is the named schema `SystemInfo`.
12. **The guard** got data sources per region: the header's update check;
    the page shown again, which waits until the page's requests have
    answered and fails a round that did not settle; the stream's events.
    It got two views, Update asking and the restart asking with a delay typed.
    System info's view fails on the page before the change;
    the other two and the events' source are forward guards.

**What the second reading found.**
Three rounds of rework, of 17, 12 and 7 points,
and a last check that found no must left.
The must points, and what a user would have met:

1. A session-end test of System info could pass before the late answer came;
   the first reading's only must.
2. `server_started` and `update_result` never reached a page (4 above).
3. `useAsk` took the focus whenever it was on the body, also from a user
   who had clicked on plain text, and changed what `done(false)` did for
   the questions of the blocks before (`rooms/Unlisted.tsx`,
   `rooms/ConfigDevices.tsx`): now only where the focus was inside the
   question as it went.
4. The page's own PUT of a setting came back as a `change` event whose
   reads ran outside the guard of the newer choice.
5. A second choice of the channel was dropped without a word during the
   first one's release check.
6. The focus fell to the body when a question was taken back.
7. Tests that could not fail for the fault they named, six of them, and
   tests of the plain code that had waited for a control to be on again
   and raced once nothing was off any more.
8. In the third reading: a question of Update was left open when another
   browser's `update` event started the reading: Yes in the first 3 s was
   refused with 409 and turned the buttons on for the whole install; after
   a restart System info's certificate line stuck on "being read…" with
   nothing reading it.

The reader of the software update and Maintenance compared every request, order,
condition and timer of the update,
the restart and the reboot with the plain code at each reading,
and found them the same, but for the chain of 6 above.

**Seen and left** (the readers' notes of the last check, none a must):

- A Yes in the same turn as another browser's `update` event:
  the event counts as this page's own; the POST gets 409, "not started" shows,
  the buttons are on,
  and the other browser's update is followed only from the next read,
  the header's check or Maintenance shown again.
  The server refuses a second update, so nothing harmful follows.
- The channel's remembered read, an event skipped during its own change,
  has no test of its own; Maintenance's settings case has.
- `channelMissed` and `owns.*.missed` are not reset at a sign-out: at
  most one read of the next user's own data, while the page is shown.
- `serverSkew` is declared in `src/plain/app.d.ts`; `header.js` defines it.
- The guard's `change.cube` entry is already in the first two steps' trees,
  though only System info, the third, uses it.
- A timer's certificate reading from before a sign-out can clear the flag
  of the next user's reading in flight: at most one overlapping request.
- A change this page makes comes back as its own event and is read once
  more after the change has ended.

**Decisions** (taken in the run under the owner's `EXEC++`,
each the owner's to change):

- **D198.**
  Software update, Maintenance and System info read again on the stream's events
  while their page is shown, in this block:
  the plan's summary of Block 12 is "follow the server while shown".
  The other way: the plain page's reads alone, on showing the page,
  the user's actions and the header's check, as first built.
- **D199.**
  A question of Update, Restart or Reboot goes when what it asked about changed:
  a check finds another release; the restart or the reboot is no longer offered;
  a reboot already waits.
  The plain page kept it.
- **D200.**
  The update's versions stay across a sign-out: they are no user's data,
  every user may read them, and the server's sign needs them.
  The other way: forget them too; the sign then waits up to half an hour.
- **D201.**
  A page that did not ask follows another browser's update (5 above),
  only for an `update` event less than a minute old,
  the event's time against the browser's clock corrected by the server's;
  Update's question is taken back; busy follows what the reading finds;
  a POST of this page refused meanwhile leaves the buttons off.
  The other way: one read,
  which mostly finds the helper's last state and shows nothing of the progress.
- **D202.**
  The plain `serverEvent` lives in `update.js`,
  calling `MassimoParts.serverEvent`,
  since Maintenance and System info have no plain script left;
  Block 14 may move it with `app.js`.

**For the blocks that came after.**

- An event that is written before a stream can be open never reaches a page:
  read the server's code for when a kind is sent before a part is made to react
  to it; what a restart changed is read at the stream's `resync`.
- A page's own request comes back as an event: an event's read of a thing
  is dropped while the page's own request for it is under way.
- `burstReader` for a region that reads again on events.
- `useAsk`:
  a store may hold whether a question is open (`held`);
  the caller hands the question's box (`box`, `boxRef`).
- A builder's own wait loop (`until ! pgrep …`) matched its own command line,
  never ended, and had its hand-backs refused:
  a run is waited for through its notification.
- Readers can read a recorded tree through git while the builder goes on
  in the working tree.
- Block 14 (`pages.js`, `app.js`' shell): `serverEvent` and the
  `resync`'s hand-over live in plain scripts until then.

**What verified it.**

- First hand-back: the touched files,
  the guard and the brief's files in all four cases: 686 passed, 2 skipped;
  the whole suite in 1100-en: 458 passed, 1 skipped, 2 failed,
  the two notification tests of Block 10's break,
  fixed on main and not yet merged in.
  On the page before the change 18 of the 21 new tests and the guard's System
  info view failed.
  A first run had 62 failures at 390 px, a select that had lost its class,
  fixed before the hand-back.
- After the first rework: four cases: 734 passed, 2 skipped;
  the whole suite in 1100-en: 470 passed, 1 skipped, the same 2 failed.
- After the second rework: four cases, 24 files: 1046 passed, 2 skipped;
  the whole suite in 1100-en: 481 passed, 1 skipped,
  the same 2 failed and no other.
  Ten of the new tests fail on the tree before it;
  two more fail with their fix taken out.
- After the third rework: nine files in all four cases: 394 passed, 2 skipped;
  the whole suite in 1100-en: 487 passed, 1 skipped,
  the same 2 failed and no other.
  Six new tests fail on the tree before it;
  two more fail with their fix taken out.
- On the last tree: `make ui`, gofmt, `go vet` for linux, windows and darwin,
  `make ui-check`, the types' check,
  the server package's and the tools' Go tests, each exit 0;
  the guidelines' check found only the version of `docs/ui-testing.md`,
  which the commits' trailers record.
  The builder ran `go test ./...`: exit 0.
- After the merge of main, which brought the fix of Block 10's pull request:
  `fmtWhen` for the notifications card,
  and `useAsk` and `Question` giving the focus in a layout effect,
  which met this block's new `useAsk`; both rules are kept.
  The same static checks and `MASSIMO_ENV_FILE=/dev/null go test ./...`,
  each exit 0; the guidelines' twelve checks pass.
  The whole UI suite in 1100-en and in 390-de: 489 passed, 1 skipped, each,
  the two notification tests among them; sixteen files in all four cases:
  898 passed, 2 skipped;
  three tests of a question's focus ten times in all four cases: 120 passed.
- Not run: `make race`; `make cross`; `make lan-test`; the whole UI suite
  in the other two cases, which is CI's.

### Block 13: Personal

- `prefs.js`, `appearance.js` with the scheme editor, the notifications
  card of `notify.js`, my profile in `users.js` and `providers.js`.
- `docs/ui.md`
  "Personal settings".

**Verification:**
as for a region.

#### How it went

Built with the rest of AP UnsavedMarks' Block 5,
whose NOTE says how that block ended.
Pull request #392.
**Built before Block 11,** as Block 12 was:
the log's block waited for AP LogCursor's change to `log.js`,
its pull request #388, then still open.

**What it made.**

- `ui/src/profile/`:
  My profile as a part: the display name, the own password,
  the sessions and keys, the linked accounts with the link's confirmation.
  The own password's form left `login.js`:
  `changeOwnPassword` and the password's lines of `renderMe`.
- `ui/src/prefs/`:
  My settings' rows, the Appearance card and the scheme editor,
  one region directory with two mount points, as `admin/` has.
- `ui/src/notify/`:
  the Notifications card as a part: this browser's switch, the devices,
  the rules.
- Plain, gone: `profile.js`, `linked.js`; the partials `profile.html`,
  `users-panel.html`, `scheme.html` and `notify.html`; `fmtWhen` of
  `backup.js` and `MassimoParts.fmtWhen`, Block 10's stop-gap.
- Plain, left, each a call of its part: `prefs.js` (`initSettings`,
  `renderDeviceSwitches`, and `renderLangSelect`,
  which still fills the sign-in's language); `appearance.js` (`applyAppearance`,
  which still sets the sign-in's mode, and `initAppearance`);
  `notify.js` (`renderNotify`, `saveNotifyRules`, `takeNotifySave`,
  `sendNotifySave`, the toast,
  the service worker's registration and its language).
  `sw.js` and `notifytext.js` are not touched.
  `app.js`' `applySettings` no longer writes into My settings' fields.
- `theme.js` no longer writes into the Appearance card:
  the blink select's value, the icon selects' values, the previews.
  The part draws them, the previews with the shared `Icon` and `Sign`.
  What `theme.js` applies to the page is unchanged.
- `ui/src/shared/` gained: `me.ts` (`me`, `own` and `meChanged`,
  `own` from `admin/store.ts`;
  `MassimoParts.users.me` became `MassimoParts.me(me)`);
  `account.ts` (`userPath` and the requests for tokens and identities,
  from `admin/sendUsers.ts`); `tokens.tsx` and `identities.tsx`,
  from `admin/` (D193 and D195 of Block 10 done); `help.tsx`'s `useHelp`:
  one help's button and explanation as a pair, for `Field`, `Switch`,
  `Tokens` and My profile.
- `ui/src/shared/` extended: `field.tsx` (`SaveButton` exported,
  `FormFooter`'s `after`, `Switch`'s `aria` and `data`,
  `NumberField`'s `onChange`, `Select`'s `before` and `after`);
  `file.tsx` (`FileButton`'s `id`, `inputId` and `inputLabel`);
  `question.tsx` (`BusyButton`'s `data`).
- `login.js`:
  the own password's form gone; one line added to `logout` (D205).
  Its pushes, their timers,
  `holdPushes` and `forgetSession` are otherwise unchanged.
- Without a caller now: `markRange`, `fragmentFromTemplate` and
  `filePicker` of `components.js`, marked for Block 15 (D181-A).
- The Go guard: the parts' import check in `internal/server/ui_test.go`
  reads `import` as a statement's or a call's word; it had misread the
  text key `"appearance.import"` and the id `scheme-import`.
  `TestPartsImportSpec` holds a table of what the pattern takes and leaves.
- The OpenAPI file: `PendingLink` and `PushSubscription` name their required
  fields, which the server always sends (D177-A); `src/api.d.ts` follows.
- Tests: `test_personal_updates.py`, new;
  the guard's data sources for the four Personal regions,
  My profile and Notifications around the page shown again,
  My settings and Appearance around the settings applied again;
  `test_sign_in_resend.py` types the password with input events,
  as a controlled field needs.

**Different from the plan.**

1. **Who did it.**
   A sub-agent on Opus 5.5 wrote it in the session's own worktree,
   without a commit, card by card, a recorded tree after each.
   Two independent readers on Opus read the recorded trees, one My profile,
   the shared tokens, identities and `me`, My settings,
   `login.js` and the Go guard,
   the other the Appearance card with the scheme editor, Notifications,
   the marks, the tests and the OpenAPI file, and then checked each rework.
   Two rounds of rework followed; the commits were made from recorded trees.
2. **Four steps, not one commit:**
   the plan names one, "fix(ui): Personal settings keep what is typed";
   the block is a commit per card, "fix(ui): My profile keeps what is typed",
   "fix(ui): My settings keep what is chosen", "fix(ui):
   The appearance and the scheme editor keep an edit" and "fix(ui):
   Notifications keep a rule being written", each with its CHANGELOG fragment.
3. **The own password's form moved from `login.js` into My profile's part:**
   its fields are My profile's; the plan names `login.js` in Block 14.
4. **`theme.js` was touched,** though the brief said it stays plain:
   the builder had first loosened `TestUIPage` to let a plain script look up an
   id a part draws.
   The first reading refused that; the guard is as it was,
   and `theme.js` lost its writes into the card alone.
5. **Beyond the plain page, in Notifications:**
   a read that finds a rule's save waiting keeps the rules shown;
   the plain card took the server's older rules and then sent those;
   the rules are off until this session's first read has answered:
   in the block's first tree a change before it sent the defaults over the
   stored rules, and the plain card sent no rules at all.
6. **Beyond the plain page, at a sign-out:**
   a scheme's import read across a sign-out is dropped,
   and a late answer for the previous user draws nothing.
   Before, the static fields kept their text,
   and the scheme editor stayed open for the next user.
7. **No "changed meanwhile" notice** on the poll and the notification values:
   the plain fields had none,
   and leaving the field for Take theirs would save what is typed.
8. **My profile's requests** are those of the plain scripts, in this order:
   the user, the enabled providers where none are known yet,
   then the sessions and keys and the identities together.

**What the second reading found.**
The first reading's 9 and 14 points, and in the second round one must left,
in the tests.
The must points, and what a user would have met:

1. The guard loosened for `theme.js` (4 above).
2. The import check's pattern missed real dynamic imports after an operator,
   such as `=import(`.
3. In the app, My profile's linked accounts were named by the provider's key:
   the list filtered for the Link buttons was also the names' source.
4. The current password alone counted as a change: a password manager
   filling it would have marked the form, and Sign out would have asked.
5. A rule's save waiting at a sign-out had no test, and was dropped where
   it could be sent (D205).
6. "A read that finds a save waiting" had no test.
7. A held-answer test could pass before the late answer was handled, the
   fault Block 12's readers found.
8. A change before the first read sent the defaults over the user's stored
   rules, in the block's first tree (5 above).
9. In the second round: the test of "a read that finds a change waiting" needed
   the held answer within the save's one second,
   and could pass emptily or fail falsely on a loaded runner.
   It and the two other tests of the rule's save now run under Playwright's
   paused clock.
   `TestPartsImportSpec`'s table got the two forms without a space.

Done of the shoulds: `useHelp`, `BusyButton`'s `data`,
`Notice` and `ResultLine` in place of copies,
the three builders of `components.js` marked (D181-A),
tests of Save as and of the drafts dropped, a message's and a fragment's words.

**Seen and left.**

- A scheme deleted elsewhere while it is edited counts as changed, and
  Reset goes to the default, as on the plain page.
- A notification read that fails leaves the rules off until a later read
  succeeds.
- A click on Close right after a refused hex value can miss: the
  refusal's line moves the button, as the plain editor did.
- `FileButton`'s `id`, `inputId` and `inputLabel` have one caller: they
  are the plain page's ids and label.
- The previews' ids, `icon-window-preview` and `icon-radio-preview`,
  have no user since `theme.js` stopped filling them;
  kept as the plain page's ids.
- The two held-answer tests wait for the response's body and two frames:
  the page shows nothing when it drops an answer,
  so there is no signal to wait on;
  only a clock-driven run would make them exact.
- `logout` awaits its sends without a timeout,
  the waiting settings since before and the waiting rule now:
  a server that accepts the connection and never answers holds the sign-out.
  A refusal, a 401 or a server gone do not.
- The same user's sign-in after an expired session sends the waiting rule once;
  its path is the plain page's, and it has no test of its own.
- The guard's list still holds `sign-in` alone;
  the Personal regions were never on it.

**Decisions** (taken in the run under the owner's `EXEC++`,
each the owner's to change):

- **D203.**
  My profile reads when its page is shown and after its own changes,
  not at a stream event naming `user.update`, `token.*` or `identity.*`:
  those come for the page's own changes too,
  and following them would read twice.
  The other way: read at them while shown, for a change made in another browser.
- **D204.**
  The scheme editor's Save as is off while the editor holds no change,
  and Enter in the name follows it.
  The plain button was always on,
  so a built-in scheme could be kept as one's own unchanged.
  The other way: the plain button, always on.
- **D205.**
  A notification rule changed in the second before Sign out is sent first,
  under the user's own token,
  by one line of `logout` beside the waiting settings;
  it is dropped only where another user signs in after an expired session,
  and sent once for the same user.
  On main's page it was sent under whoever signed in next (`forgetSession`,
  the 401, `holdPushes` with no user, `resumePushes`).
  The other way: drop it at Sign out, as the first hand-back did.

Not a decision: the editor's Reset puts the name back too, as the plain one did.

**For the blocks that came after.**

- New or extended in `shared/`, and when to use it: `me`, `own`,
  `meChanged` (`me.ts`): who is in and the token in use, as a signal,
  for any part that draws by the user;
  `userPath` and the requests of `account.ts`: a user's tokens and identities,
  by the caller's runner; `Tokens` and `Identities`:
  a user's sessions and keys and its identities, with the caller's runner,
  counter and forms; `useHelp`: a help's button and explanation as a pair,
  where a group or a form has one help; `SaveButton`:
  a form's Save by its state, outside `FormFooter`; `FormFooter`'s `after`:
  a control after the form's buttons; `Select`'s `before` and `after`:
  a drawing between the label and the choice, or a line after it;
  `Switch`'s `aria` and `data`, `BusyButton`'s `data`:
  a name for a screen reader, and the attributes the page or a test reads;
  `NumberField`'s `onChange`: told as the field is left; `FileButton`'s `id`,
  `inputId` and `inputLabel`: where the page names the button and its input.
- Plain names left, and why:
  `renderLangSelect` of `prefs.js` fills the sign-in's language,
  and `applyAppearance` of `appearance.js` sets the sign-in's mode:
  both stay plain with the sign-in until Block 14;
  `notify.js`' `takeNotifySave`,
  `saveNotifyRules` and `sendNotifySave` are what `login.js` calls,
  `holdPushes`, `resumePushes` and `logout`;
  `renderNotify` is what `app.js` calls at a change of language.
- What Block 14's sign-in half inherits: the new password's pair and the
  language's options have a second user in the sign-in; the sign-in's mode
  menu has the Appearance card's three options; `logout` sends a waiting
  rule with the waiting settings (D205).
- `theme.js` no longer draws in the card:
  a plain script must never look up an id a part draws; the guard refuses it,
  and a region is plain or a part, not both.
- Test lessons: a test that depends on a timer of the page,
  as a rule's one-second save, runs under Playwright's paused clock,
  and every helper after the pause that waits on a timer or a frame needs the
  clock run or resumed first;
  a held answer is waited for until the page has taken it,
  not only until it was fulfilled;
  a changelog bullet is at most three lines and one clause:
  the fourth step's first bullet, of four lines and two clauses,
  was refused at the commit and became two fragments.

**After its CI**
(NOTE UiParts v1.0: block 13 after its ci).
One UI job of the pull request's (#392) first run, 1100-en, in one test,
which passed when CI ran it again alone;
CI counts that as flaky and fails the run.
`test_integrations.py::test_why_not_where_the_variable_decides` read "This
server does not look for Home Assistant on the LAN." where the found answer it
had changed says that `MASSIMO_ANNOUNCE` decides.
The test and its region, System settings → Integrations, are Block 10's;
Block 13 changed neither.

Why: the test's helper `found_box()` took the first paragraph in Seen on the LAN
as the sign that the found answer was drawn.
Since Block 10 the box is a part:
it draws why the server does not look as soon as the list of integrations is in,
before the found answer, which the region's refresh reads last;
so on a fresh page the paragraph is there with the general text;
and it keeps the box through a new read;
so at a second showing the paragraph is there with the earlier answer's text.
While the box was plain it was built anew at each read,
and a paragraph meant the answer.
No local run had met it: it needs the found read to answer late.

The fix, one commit on the pull request's branch, "test(ui):
The Seen on the LAN tests wait for the answer they read",
made in a copy of the branch, the session's worktree being Block 14's by then.
`found_box()` catches the found read that its showing of System settings starts,
waits for its answer and for the part to have drawn it,
and only then hands the box over; its three callers follow.
Nothing of the page changed.
Verified in the copy: `test_integrations.py` in all four cases: 20 passed;
the three tests that use `found_box()` twenty times in all four cases:
240 passed, none failed.
With the found read held for a second and a half,
the helper as it was failed with the text CI showed, and the new one passed.
The pull request's second run was green, and it was merged.

Seen in the page and left:
the card shows the general text for a moment before the found answer is in,
on a fresh page ("does not look" without its reason);
the region's reads have no rule that the latest wins:
where two showings of System settings overlap and the read that started first
answers last, the older answer stays (the tests cannot meet it,
since each waits for its own read).

For the blocks still to come: an element is no sign of fresh data in a part:
a test that changes an answer waits for the read it caused to be answered
and drawn, not for an element the part keeps;
every such wait in the suite was looked at,
and this helper was the only one that could read stale;
where a region becomes a part, its tests' waits are read again for this,
in the same block.

**What verified it.**

- After the first rework: the changed files,
  the guard and the neighbouring files in all four cases: 794 passed, 2 skipped,
  the guard's sign-in gap; the whole suite in 1100-en and 390-de, in one run:
  1028 passed, 2 skipped.
- Each new test shown failing before its change:
  ten on the page before the block, each for the reason it names;
  the app's and four more on the builder's own first trees;
  `test_a_rule_changed_before_another_users_sign_in_is_dropped` passes on the
  page before the block too: it guards what was never broken.
  `TestPartsImportSpec`'s table fails with the first pattern.
- After the second rework, which changed tests alone:
  `test_personal_updates.py` in all four cases: 100 passed;
  the three tests of the rule's save ten times in all four cases: 120 passed,
  none failed.
  On an export of main's page with the new test file,
  five times each in 1100-en:
  "a read that finds a change waiting" failed five of five,
  "sent first before Sign out" failed five of five,
  with no PUT under the owner's token,
  and "dropped for another user" passed five of five.
- On the last tree, each exit 0: `make ui`, `gofmt -l .` empty, `make ui-check`,
  `go run ./tools/apitypes -check`, `go vet ./...` for linux,
  windows and darwin, the Go tests of `internal/server` and `tools`.
  The coordinating session read the `theme.js` diff and the three clock tests'
  diff itself.
  Each of the four trees builds alone.
- Main brought nothing but Block 12's own merge commit: the merge of main
  before the pull request changes no file.
- Not run: `make race`; `make cross`; `make lan-test`; the whole UI suite
  in 1100-de and 390-en, which is CI's.

### Block 14: Shell

- `pages.js`:
  ☰, the pages and their addresses;
  the page's chrome in `components.js` (section cards, title rows,
  the compacting header, back to top); `login.js`: the dialog,
  the first owner's form, the open banner.
- `docs/ui.md`
  "Header" and "How the page is built".

**Verification:**
as for a region; `test_scroll.py` and the header's tests whole.

#### How it went

The block was built in two halves and three pull requests:
the first half's (#393), "fix(ui):
The header's buttons are named in the page's language from the first draw"
(#395), a fault of the first half that the first reading of the second found,
and the second half.
The plan names one commit.

##### The first half: ☰, the pages and the page's chrome

This half makes ☰, the pages and their addresses, and the page's chrome parts;
the second half makes the sign-in parts.
**It was built before Block 11,** as Blocks 12 and 13 were:
the log's block waited for AP LogCursor's change to `log.js`,
its pull request #388, which reached main while this half was in its rework;
so in this half `log.js`, the log's page and its address were still plain.

**What it made.**

- `ui/src/chrome/`, grown from Block 10's marks into the page's chrome:
  `Menu.tsx` (the header's page buttons, ↑, Rooms and ☰ with its entries,
  its own unsaved disks and mark); `Bar.tsx` (the settings pages' rows,
  the title, the pages' switch with its fit,
  the sections menu with the card in view, System info's badges,
  the personal page's who-is-in and Sign out);
  `Cards.tsx` (the cards' badges and the pills);
  `scroll.ts` (the compacting header and back to top's settle,
  line for line from `components.js`); `ToTop.tsx` (the floating ↑);
  `pages.ts` (the pages' data); `store.ts` (the log's count and the version).
- `ui/src/shared/` gained: `pages.ts` (the page shown as a signal, the address,
  back and forward, the scroll kept per page, `mayShow`, `onView`;
  `isShown` asks without subscribing);
  `card.ts` (the fold kept per browser under the same keys, `showCard(id)`,
  `cardBadges(id, …)`); `brand.tsx` (Massimo's mark as a part); in `me.ts`:
  `whoOf`, the one wording of who is in, and `profileOf`,
  the one home of My profile's rule.
- `ui/src/shared/` extended: `MenuItem`'s `id`, `data`, `title`, `aria`,
  `labelId`, `after` and `current`; `Icon`'s `useId`; `Copy`'s `id`.
- The section cards' frames stay skeleton markup (D207): their fold and
  `showCard` are functions on it; only the badges and the pills are parts.
- One way for a region to tell its card's head something:
  `cardBadges(cardId, [{text, kind}])` and `showCard(cardId)`.
  Eleven part files changed for it;
  the plain `cubes.js` hands its badges over as data
  (`MassimoParts.chrome.badges`).
- Plain, gone from `components.js`: `foldCard`, `sectionCards`, `sectionBadges`,
  `keepCardInView`, `PAGE_SECTIONS`, `sectionButtons`, `pageSwitch`,
  `fitPageTabs`, `pageBar`, `stickyHeader`, `backToTop`, `settleAtTop`.
  `showCard(card, instant)` stays for `home.js`, as a call of the part.
  What `connect.html` uses stays: `dropdown`, `menuArrows`, `placeMenu`,
  `brandMarks`, the builders.
- `pages.js` keeps `logHash`, `readLogHash` and thin plain names: `setAddress`,
  `showAddress`, `mayShow`, `isShown`, `showView`,
  and the read-only getter `currentView`.
  It hands the store the log's address; the rest is the store's.
- `login.js`
  (D206): `renderMe` gone whole, with the plain `hasProfile`;
  `applyCaps` loses its calls of `renderMe` and `markSettingsPages`;
  `logout` asks `MassimoParts.leaving.signOut()` and reads no label from the
  page; `initLogin` loses three listeners and Select server's hiding.
  `setToken`, `loadMe`, `askLogin`, `settleSignIn`, `forgetSession`,
  `afterLogin` and the pushes are untouched,
  as a reader confirmed line for line.
- The other plain scripts:
  `log.js`' `renderLogSign` loses its four lines into ☰'s entry,
  which the menu draws from `MassimoParts.chrome.log`;
  `header.js` hands over the version through `MassimoParts.chrome.version`;
  `prefs.js`' copy of the version is gone;
  `app.js`' `init` and `applyLanguage` no longer call the chrome's plain
  functions.
- Tests: `test_shell_updates.py`, new; the guard's new views,
  a card folded and opened again, ☰ open with the focus on an entry,
  the personal page's sections menu with an item in focus,
  and the source `loadMe()`; `test_log_alerts.py` waits for the entry's tone;
  `test_header.py` no longer writes the version itself.

**Different from the plan.**

1. **Two halves and two pull requests for one block:**
   this one, then the sign-in.
2. **A design turn before any code.**
   The builder read and handed back a design with seven questions,
   changing no project file; the coordinating session answered, then it built.
   The questions: who draws Sign out,
   Select server and the personal row (the chrome, from `me`, D206);
   ☰'s log entry while `log.js` is plain (drawn from what `log.js` hands it);
   how the regions ask about the page (they import the store,
   with a read that does not subscribe,
   and a table of every call site and its form);
   the cards (their frames skeleton, D207); `currentView` (a read-only getter);
   My profile's hidden card (the rule once, in the parts);
   the changelog of the steps a user does not see (one fragment,
   amended step by step).
3. **Who built it and who read it.**
   A sub-agent on Opus 5.5 wrote it in the session's own worktree,
   without a commit, a recorded tree per step.
   Two independent readers on Opus read the recorded trees,
   one the pages' store, `pages.js`, the call sites that ask about the page, ☰,
   who is in and Sign out with `login.js`, and the shared parts extended,
   the other the cards and badges, the rows, the header's scroll code,
   `components.js` with the connect page, the guard and the tests, the trees,
   the changelog and the documents; then both checked the rework.
   Two rounds of rework followed; the commits were made from recorded trees.
4. **Five steps, not one commit:**
   "refactor(ui): The section cards' badges and folds are the parts'",
   "refactor(ui): The header compacts and goes back to top from the parts",
   "refactor(ui): The pages and their addresses are a store", "refactor(ui):
   The main menu and the page buttons are parts" and "fix(ui):
   The settings pages' rows keep their sections menu open".
   The four refactor steps share one fragment under Changed,
   amended step by step; the fifth adds two under Fixed.
5. **`login.js` was touched by this half**
   (D206), though the builder's brief kept it for the sign-in's half:
   ☰ cannot be a part while a plain script writes into it.
6. **The cards' frames stay skeleton**
   (D207): the plan names the section cards among the page's chrome;
   only their badges, pills and fold's functions moved.
7. **Beyond the plain page:**
   a settings page's sections menu stays open, with the focus where it was,
   when who is in is read again or the language changes (before,
   the row's plain builder emptied the menu and filled it again,
   `renderMe` at every `loadMe`, every row at a change of language);
   a section opened from a settings page's menu, or from a pill,
   no longer slips under the page's row after a change of page,
   which main's page had for some pairs of pages;
   the personal row's Sign out is hidden until `me` is known (the plain one
   showed while still signed out, behind the sign-in).

**What the second reading found.**
The first reading: one must, from one reader, none from the other;
both confirmed the move line for line where they compared.
The must:

1. `--bar-h`, the sticky row's height the cards' scroll margin uses,
   was written by all five rows, a hidden row's 0 last.
   After common changes of page a card's head came to rest under the row:
   a user opening a section from the menu, or from a pill,
   saw its head hidden behind the row.
   Main's page had it for some pairs of pages, the first trees for others.
   The row of the page shown alone writes it now, never 0,
   as the page is shown and as the row changes size,
   with a test and a fragment under Fixed of its own.

The second round: both readers verified the rework; one must came out of
the rework itself:

2. A read of the profile during a sign-out.
   The profile region asks the signal `me` since the rework,
   no longer the plain `state.me`.
   `forgetSession` sets `state.me` null, waits for the signed-out language,
   and only then clears `me`;
   Personal settings shown in that window sent `GET api/v1/users/` without a
   token, which the plain page never sent.
   A user would have seen nothing,
   but a 401 on it would have brought the page's sign-in handling beside the
   sign-out's own.
   `loadProfile` returns where no user name is left, and a test holds the
   window open by holding the language's file.

Done of the shoulds: My profile's rule once, `profileOf`;
`shared/pages.ts` naming no element,
the pages and cards handed over by the chrome (`definePages`);
the reads' guard widened to every request of every page with a row and Rooms;
the version row without a name until the version is known;
the brand's two copies naming each other;
parameters and an export without a user gone;
a test that asserted without a frame;
the Changed fragment one readable clause at each step's tree;
stale comments and document lines, a file missing from a message;
in the second round,
the rest check of the scroll-margin test made able to fail by itself,
the fragment's words on the cards at the steps between, two lines of messages,
and the trees of the first four steps run in a browser.

**Seen and left.**

- `cubes/send.ts` still looks up `$()` in a part, an earlier block's, as
  does `rooms/Unlisted` for a message line.
- In the fourth step's tree Sign out is worded in two places until the fifth,
  `renderMe` for the row and `whoOf` for ☰, from the same data.
- The ids and attributes only tests read now: `logout-icon`, `menu-logout-icon`,
  `menu-logout-label`, `logout-label`, the items' `data-target`;
  the plain page's, kept as every block kept them.
- During a sign-out's wait for the language the store's rule still lets
  `#profile` be the address:
  the card is still drawn there for the user who is leaving,
  so nothing a user sees differs.

**Decisions** (taken in the run under the owner's `EXEC++`,
each the owner's to change):

- **D206.**
  Who is in, Sign out, Forget key and Select server are drawn by the chrome from
  the signal `me` in this half,
  so `login.js` loses that drawing before its own half:
  ☰ cannot be a part while a plain script writes into it,
  and the tests hold ☰'s Sign out equal to the row's.
  The other way: `login.js` keeps drawing the personal row and hands ☰ its
  label.
- **D207.**
  The section cards' frames stay skeleton markup; only the badges,
  the pills and the fold's functions are the parts'.
  The other way: a shared `Card` part each region draws,
  its body moved into TSX, which is a rewrite of every region.

Taken with the design, not numbered: the block in two halves, two pull requests,
a design turn first; ☰ draws the log's entry from what `log.js` hands it,
while `log.js` is plain; the regions import the pages' store,
and `isShown` does not subscribe, so that a change of page adds no request;
`currentView` is a read-only getter, for `login.js` and two tests;
the changelog of the four steps that change nothing a user sees is one fragment
under Changed, amended step by step.

**For the blocks that came after.**

- How a region tells its card's head something: one way,
  `cardBadges(cardId, [{text, kind}])` of `shared/card.ts`,
  a store write with no DOM, `[]` to clear;
  `showCard(cardId)` to bring a card into view.
  No element is looked up, and `shared/card.ts` knows no region:
  its caller hands it the card's id.
  A plain script hands its badges over as data, `MassimoParts.chrome.badges`,
  as `cubes.js` does.
- How a part asks about the page (`shared/pages.ts`):
  `isShown(view)` asks at that moment and subscribes to nothing, for a handler,
  a reader, a timer, an event,
  so that a change of page sends no request the page did not send;
  `page` is the signal, for a drawing that follows the page,
  only the chrome's drawings read it; `onView(view, fn)` runs once per showing,
  on the `viewshown` event, as before; `showView`,
  `mayShow` and `setAddress` as they were.
  The store names no element:
  the chrome hands it the pages and the cards with addresses (`definePages`).
- A plain script hands the store an address of its own by
  `MassimoParts.pages.ownAddress(view, {read, write, shown, opened})`,
  as `pages.js`' `initPages` does for the log;
  Block 11 moved that into the log's part.
- Plain names left, and why: `showView`, `isShown`, `mayShow`, `showAddress`,
  `setAddress` and the getter `currentView` in `pages.js`:
  the calls of other plain scripts and of the tests, each a call of the store;
  `logHash` and `readLogHash`: they read the log's plain state, until Block 11;
  `showCard(card, instant)` of `components.js`, for `home.js`;
  `brandMarks` and the menus' plumbing (`dropdown`, `menuArrows`,
  `placeMenu`) and the builders:
  `connect.html` loads `components.js` and no `parts.js`;
  `shared/brand.tsx` is a second copy of the mark, and each names the other.
- Who is in, as a signal: `me` of `shared/me.ts`;
  `whoOf(me)` words it for the row, ☰ and the dialog before a sign-out;
  `profileOf(me)` is My profile's rule,
  with `me.peek()` where a part must not follow it.
- At a sign-out the plain `state.me` and the signal `me` differ between
  `forgetSession`'s first line and `signedOut()`,
  while the signed-out language loads.
  A part that sends a request by `me` in that window sends what the plain page
  did not; the sign-in half decides where `me` is cleared (D211, below).
- Shared parts extended, and when to use them: `MenuItem`'s `id`, `labelId`,
  `data`, `title`, `aria`, `after`, `current`,
  where the page or a test names an entry; `Icon`'s `useId`, an icon with an id;
  `Copy`'s `id`.
- Test lessons: a value all of several parts write, as the sticky row's height,
  is written by the one shown alone, never by a hidden one;
  a guard that counts reads counts every request under `/api/v1/` per showing,
  against a table recorded on the page before,
  with a line saying how it was taken,
  so that a read added by any region fails it;
  the intermediate trees are run in a browser too:
  a commit of the plan is a working page;
  a rest position is tested with a card that can reach it,
  one with page enough below it, and the check shown failing by itself.
- **AP MobileApp's pull request #390** met this half and the next.
  It was open and in conflict with main since Block 13 removed `profile.js`.
  It changes `pages.js`' `showAddress` (`#profile?key=<id>` marks a key in My
  profile), `profile.js`, Select server's text in `partials/header.html`,
  `components.js` near `showCard`, and the sign-in card: `login.js`,
  its partials, `connect.js` and their tests.
  By the rule used with AP LogCursor,
  whoever lands second carries the other's change.
  With this half on main, an address that carries more than the card,
  a key to mark, is handed to the store by the chrome's data,
  as `pages.js` hands it the log's address,
  and the marked key is drawn by `shared/tokens.tsx`.
  The second half was held until #390's sign-in card was on main,
  so that the dialog becomes a part once, from its final markup.
  That plan's session, asked on the owner's word, agreed to both,
  and named two more things:
  #390 renames `keepCardInView` to `keepInView(el, ms, block)` and adds
  `stopKeeping` in `components.js`, for the marked key;
  this half moved `keepCardInView` into `shared/card.ts`,
  so the two functions meet there under #390's names;
  what the app needs of the sign-in page binds the second half:
  the app reads nothing of the page outside its bridge;
  the order of the bridge's calls;
  the fingerprint's button and its busy state kept while the system's prompt is
  open; the dialog not modal and a real form, for a password manager;
  the layout the owner measured on the phone; the ids kept; `fake_bridge.js`,
  `test_login.py` and `test_connect.py` unchanged as the acceptance test.
  Which of #390 and this half lands first was the owner's word (the order he
  set: the first half, then #390, then the second half).

**What verified it.**

- Before the rework, the first trees: per step, in all four cases, 822, 196,
  1178, 814 and 1398 passed; the whole suite in two cases, 1031 passed,
  2 skipped, 1 failed:
  the Seen on the LAN test that Block 13's pull request fixed on main,
  passed on its retry.
  Screenshots of the header and each settings page's row at 390 and 1100 px,
  before and after: 13 of 14 identical byte for byte;
  the 1100 px header differs in 16 pixels of anti-aliasing on the Cube choice's
  border.
- After the first rework: the listed files in all four cases, 1114 passed,
  2 skipped, the guard's sign-in gap; the whole suite in 1100-en and 390-de,
  in one run, 1034 passed, 2 skipped.
- Each new test against main's page:
  the sections-menu test and the scroll-margin test fail in all four cases,
  again on their retry; the reads' guard and the sign-out test pass there,
  forward guards.
  The scroll-margin test fails on the first trees too, and its rest check,
  alone in a scratch copy, failed by itself.
  The sign-out test fails on the tree before the second rework in both its
  cases.
- The trees of the first four steps in a browser in 1100-en and 390-de:
  178, 178, 181 and 181 passed.
- On the last tree: `test_shell_updates.py`, `test_personal_updates.py`,
  `test_login.py`, `test_sign_in_resend.py`,
  `test_main_menu.py` and the guard in all four cases, 260 passed, 2 skipped;
  the whole suite in 1100-en and 390-de, 1033 passed, 2 skipped,
  and 2 failed once and passed on their retry:
  two Seen on the LAN tests of `test_integrations.py`,
  through the helper that Block 13's pull request fixed on main,
  which the branch gets with the merge of main.
- Each exit 0, on the first and on the last tree: `make ui`, `gofmt -l .` empty,
  `make ui-check`, `go run ./tools/apitypes -check`, `go vet ./...` for linux,
  windows and darwin, the Go tests of `internal/server` and `tools`.
  The coordinating session read the stylesheet's diff, comments alone,
  the fragment at each step's tree,
  and the second rework's diff of the page's code.
- Not run locally: `make race`; `make cross`; `make lan-test`; the whole
  UI suite in 1100-de and 390-en, which is CI's.

##### The second half: the sign-in

This half makes the page's door parts: `login.js`' dialog,
the first owner's form and the open server's warning.
It ends the block.
**It was built after AP MobileApp's pull request #390,** whose Block 14 touches
the same card, in the order the owner set.

**What it made.**

- `ui/src/signin/`, the region: `Setup.tsx` (the first owner's form,
  drawn only while it is shown); `Banner.tsx` (the open server's warning);
  `Card.tsx` (the sign-in card, drawn into the skeleton's dialog,
  which `askLogin` still shows, not modal, and closes); `store.ts`,
  `app.ts` (the app's status, its offers and `keepLogin`),
  `index.tsx` (the mount and `MassimoParts.signIn`).
- `ui/src/shared/` gained: `username.tsx` (`UserNameField`, from `users.js`,
  which Add a user uses too); `password.tsx` (`NewPassword`,
  which My profile's Change password uses too); `mode.tsx` (`ModeSelect`);
  `settings.ts`; `app.ts`; `server.tsx` (the version and `VersionRow`,
  the first row of both ☰).
  `brand.tsx` gained `BrandName`, `lang.ts` `languageOptions`,
  `badge.tsx`'s `ResultLine` the role alert.
- `login.js` went from 873 lines to 624.
  `askLogin` keeps its order and its promise and hands the card its opening;
  each way ends in the new plain `finishSignIn`,
  the three handlers' old end line for line.
  The session, OPAQUE, OIDC, the pushes and the bridge's getters stay plain.
  `partials/login.html` and `partials/setup.html` are gone.
- `forgetSession`'s order (D211) is the one change to the session's code.
- The late answers (D212) are guarded in ten files of five regions moved before
  Block 10, each line the pattern Blocks 10 to 13 used.
- The guard's list of regions not moved is empty.
- Tests: `test_sign_in_updates.py`, new; `test_sign_out_late.py`, new,
  ten scenarios, each in both ways;
  a sign-out's order in `test_shell_updates.py`;
  the guard's region first-owner and the card's three views.
  `test_login.py`, `test_connect.py` and `fake_bridge.js` are unchanged,
  the app's acceptance test.

**Different from the plan.**

1. **Two halves and three pull requests for one block:**
   the first half (#393); "fix(ui):
   The header's buttons are named in the page's language from the first draw"
   (#395), a fault of the first half that the first reading of this one found;
   and this half.
2. **Six steps:**
   "refactor(ui): The first owner's form and the open banner are parts",
   "fix(ui): Create the owner stays busy while the app keeps the login",
   "refactor(ui): The sign-in card is a part", "fix(ui):
   A sign-out forgets the user before the page's language loads",
   "fix(security:ui):
   An answer that comes after a sign-out changes nothing on the page"
   and "fix(ui):
   The sign-in card stays where it is on a phone when the way is switched".
   The two refactor steps share one fragment under Changed;
   the four fixes and the fingerprint's name have a fragment each under Fixed.
3. **A design turn before any code,** as in the first half.
   The builder handed back a design with its questions,
   changing no project file; the coordinating session answered, then it built.
   AP MobileApp's session read the design's section on the app's side
   and answered three questions before the build: the fields not controlled,
   emptied at an opening only, and the busy states.
4. **Built in an exported copy of main,** not in the session's worktree,
   which Block 11 held at the time: on ports of its own,
   each step a recorded tree, the commits made afterwards from those trees.
   The trees were cut on main before Block 11 landed,
   so the merge of main brought the log's parts (below).
5. **Who read it.**
   A sub-agent on Opus 5.5 built it.
   Two independent readers on Opus read the recorded trees through git, twice:
   one `login.js`, the sign-out's order, the card and the app's bridge,
   the secrets rule and the card's tests;
   the other the first owner's form and the banner, the shared parts,
   the other plain scripts, the late answers, the guard,
   the trees and the documents.
6. **Beyond the plan's door, into the regions moved before:**
   the late answers (D212) close D197 in their code,
   and the sixth step came from the owner's phone check of main (D224),
   while this half was in its rework.
7. **Who is in for the parts is not moved here**
   (D214): the sign-in's own parts read it from `shared/me.ts`,
   the regions moved before keep their plain calls.

**What the readings found.**
The first reading: both readers confirmed that the session's logic,
OPAQUE and the pushes changed only where the design named,
that the card matches the plain markup element for element,
and that no password is kept in a store.
Four musts and thirteen shoulds; the musts:

1. The late answers left second requests unguarded.
   A device's name after its settings,
   a copy's programme after its configuration,
   the virtual thermostat's detail after its write; and the worst:
   the House panel in Eco or Comfort,
   whose read of a preset is sent again after a sign-in and was followed by the
   setpoint's write.
   After an expired session and another user's sign-in that write went out under
   the new user's key, a write the new user never made.
   Each second request checks the session now;
   on its second walk the builder found one more,
   `shared/put.tsx` after its reload.
2. The late answers had tests for two of ten rows, for a sign-out alone:
   now ten scenarios, each in both ways (a sign-out; an expired session
   and another user's sign-in), each shown failing on the tree before the
   step for its own reason.
3. A test showed that nothing more is sent by sleeping: it counts the
   posts once the first creation has ended now.
4. The first half's parts drew their first texts in English on a page in another
   language until something drew them again: fixed before this half, as #395.
   Its first try did nothing on an English page,
   a signal set to the value it had telling nobody;
   hence the signal's empty start.

Done of the shoulds: the tiles shown before the wait for the language;
two checks that could not fail dropped, a test's words fitted to the new order;
the card's test changing the language for real;
the card's ☰ and `ModeSelect` reading the language; one version row for both ☰;
the late answers' tests waiting until the page has taken the answer;
a guard on Unlisted's line that did nothing taken out; exports nobody used;
the first owner's fields with the plain form's attributes;
the form's going at a failed read of who is in said; the README's list of tests.

The second reading: one reader found everything settled; the other one must,
a guarded write without a test, a device's name after its settings,
whose docstring said it needed none, and four small shoulds,
in tests and one sentence of `docs/ui.md`.
Fixed; the coordinating session read that change itself and rewrapped one
docstring in the recorded trees.

**Decisions** (taken in the run, each the owner's to change):

- **D210.**
  The card's fields are not controlled: no draw sets what they hold,
  so a password manager's fill stays;
  they are read at the submit and emptied at each opening alone,
  never at the closing,
  since the app's autofill takes the values when the form goes.
- **D211.**
  A sign-out forgets who is in for the plain code and the parts in one turn,
  and everything else, before it waits for the signed-out language;
  `setToken(null)` stays where it was.
- **D212.**
  D197 closed for the regions moved before Block 10:
  each takes the session's number before its request and drops what follows
  where a sign-out raised it, a second request of its own included.
- **D213.**
  Create the owner stays busy while the app keeps the login:
  in the app a second tap created the owner again and said the name was taken.
- **D214.**
  The forty `hasCap` sites of the regions moved before are not moved here,
  but in Block 15, with the page's data as signals.
- **D224,** the owner's, through AP MobileApp's D60-A: on a touch screen
  no field takes the focus when the card opens or the way is switched;
  both ways' forms share one place of one height.

Taken with the design, not numbered: the dialog element stays the skeleton's,
the part draws into it;
AP SignInResend's behaviour after another user's sign-in unchanged;
one check of a new password typed twice, the mismatch first:
the first owner's form, with the first password empty and the second typed,
now says that the two differ.

**The card's measures,** at 390 and 1100 px, in English and German,
the builder's:

| View | Main: top, height | Now: top, height |
|---|---|---|
| Password | 214.0, 471.97 | 215.0, 469.97 |
| API key | 272.8, 354.41 | 215.0, 469.97 |

The password's view is 2 px shorter and 1 px lower: a top margin that
collapsed with the row above it before is none inside the forms' one cell.
`assert_login_row` and `assert_login_card_centred` pass in all four cases
and in the four other languages at 390 px.

**What a user notices.**

- The first owner's form, the open server's warning and the sign-in card
  look and behave as before, but:
- an answer that comes after a sign-out,
  or after an expired session and another user's sign-in,
  changes nothing on the page and sends nothing more:
  the House in Eco or Comfort no longer sets a room under the next user's key;
  no toast, no countdown, no line of the user before;
- at a sign-out the rooms' tiles show at once, with nobody in, where the
  page that was left stayed shown while the language loaded;
- in the app, Create the owner stays busy while the fingerprint's prompt is
  open;
- on a phone the card stays where it is when the way is switched and brings up
  no keyboard by itself; the API key's form is as tall as the password's,
  with empty space under its Sign in;
- the fingerprint's button keeps the user's name for a screen reader after
  a change of language;
- a change of language with the card open reads the providers no more.

**For the phone,** for AP MobileApp's session, at the owner's next check:

- With the API key's way shown,
  the password's form is kept in its place unseen (`visibility: hidden`),
  where it was not laid out before (`display: none`).
  Chrome's own filling skips a field that cannot take the focus;
  whether Android's autofill, through the WebView,
  still offers the unseen name and password there is not settled by reading:
  on a server seen open, tap the key's field and see what the manager offers.
- After a refusal the password still takes the focus on a phone, so the
  keyboard opens once then, as agreed with that session; Try again is a
  button and brings none.
- The server's line under the card's title in the app, its F31 and D62-A,
  is that plan's; this half leaves the place.

**Seen and left.**

- `TextField` sets `spellcheck="false"` on a password field too, which a
  browser never spell-checks.
- The plain `removeFromCube` (`unlisted.js`) still reads the rooms after a
  removal's late answer, a read under the next user's own key; Block 15
  moves that code (D233 did).
- The keep switch of the first owner's form is not unchecked when the app's
  offer goes; its row is hidden then.
- The first owner's form on an open server sits among the rooms and asks nobody,
  the phone check's F30: not this block's; with the owner,
  as a matter of its own.

**For Block 15.**
D214's sites: forty `hasCap` sites in twenty-one part files, and `isSelf`,
`canManageUsers`, `hasSystem`, `hasSettingsPage`.
`login.js` stays plain where it is the session, OPAQUE, OIDC and the pushes;
the card, the first owner's form and the banner are parts.
A part that calls `t()` reads the language (`useLang()`),
the rule #395's fix states.

**What verified it.**

- The builder's runs on the last recorded tree, before the merge, each exit 0:
  `make ui`, `gofmt -l .` empty, `go vet` for linux, windows and darwin,
  `go run ./tools/apitypes -check`, `make ui-check`, `go test -count=1 ./...`,
  `changelog.sh check`.
- UI, there: the whole suite in 1100-en and 390-de, 1117 passed, twice;
  the sign-in's files, the brand and the guard in all four cases, 262 passed;
  after the second reading,
  `test_sign_out_late.py` and `test_sign_in_updates.py` in all four cases,
  112 passed.
- Shown failing where they should: every scenario of
  `test_sign_out_late.py` on the tree before its step; the touch tests on
  the tree before theirs, 16 of 16.
- The merge of main, "merge: main into the sign-in's parts,
  before their pull request", brought the log's parts, Block 11.
  The builder resolved it in the worktree;
  the coordinating session ran the checks on the merged tree and committed.
  Four files met, each side kept: `src/index.ts` (both regions' words,
  and both calls at a sign-out, the log's first, the sign-in card's last,
  since the next opening shows the card's lines),
  `src/chrome/store.ts` (a comment), `src/shared/field.tsx` (main's `TextField`,
  which has the optional `name` already), `docs/ui.md` (both sides' rows).
  Beyond them, nine lines of `docs/ui.md` the half had written are wrapped
  again, their words unchanged:
  in the exported copy without git the guidelines' check could not run,
  and on the merged tree main's line-break check refused them.
- The log's parts read for late answers (D212),
  built on main without this half's rule, site by site:
  every `await` takes the session's number before its request and checks it
  after; the sign-out also raises the log's own generation;
  the stream is closed before the wait (D211).
  Nothing open, no further step.
- On the merged tree, each exit 0: `make ui`, `gofmt -l .`, `make ui-check`,
  `go run ./tools/apitypes -check`, `go vet` for three platforms,
  the Go tests of `internal/server` and `tools`;
  `GUIDELINES/shared/tools/check`, 12 checks, all well.
  UI: the sign-in's files, the log's files and the guard in all four cases,
  706 passed; the whole suite in 1100-en and 390-de, 1193 passed.
- Not run locally: the whole UI suite in 1100-de and 390-en, which is CI's,
  and Block 15's, whose verification asks for it.

### Block 15: End

- **The data in signals**
  (D123-A): the loaders write `state.cubes`,
  `state.rooms` and their like as signals; the counters go.
- The builders of `components.js` nobody calls go; `data-i18n` is left
  in `index.html`'s skeleton alone.
- The guard's list is empty and removed; `tools/ui-split/` is removed.
- The tests that still reach a page global get it from one handle the
  bundle keeps for the suite.
- The contract's "The web UI" loses its words on the plain half;
  `docs/ui.md` "How the page is built", whole.

**Verification:**
the whole suite; the guard over every region; `go test ./...`; `make cross`.

#### How it went

It is the plan's last block: the page's data are signals, the counters
and the forwarding scripts are gone, the builders nobody calls are gone,
and the project contract's bullet "The web UI" says what the page now is.

**What it made.**
Sixteen commits on the branch, where the plan names two:

1. "test(ui-test): The reads each data source causes, per page":
   `test_data_updates.py`, recorded before any change and unchanged after it,
   but for the rows a decision changes.
2. "refactor(ui): The settings are signals".
3. "refactor(ui): The parts read who is in from one signal":
   53 calls in 27 part files; five rules in `shared/me.ts`,
   line for line with `login.js`.
4. "refactor(ui): The Cubes' list is a signal".
5. "fix(security:ui): A plain load answered after a sign-out changes nothing",
   from the second reading (below).
6. "refactor(ui): The rooms are signals", each room a live item.
7. "refactor(ui): The regions' stores draw without counters": 38 counter bumps,
   every region's counter and `shared/counter.ts` gone.
8. "refactor(ui): The plain names that only called a part are gone":
   ten forwarding scripts gone, so the page loads 15 scripts where it loaded 25;
   the UI tests reach the page through one handle, `window.MassimoParts`,
   their calls renamed by a script that can run again.
9. "refactor(ui): The plain builders nobody calls are gone": 22 builders
   of `components.js`; the room's and the device's facts to `src/model/`;
   five one-element partials inlined; `tools/ui-split/` gone; the ages
   follow a minute signal, where a plain script wrote into the parts.
10. "fix(ui): The focus is given in the drawing that shows its place":
    eight focuses moved from an effect to a layout effect or the handler;
    the leaving dialog settles in a layout effect too.
11. "docs(contract): The web UI after the move to parts":
    the contract's bullet rewritten, v1.17.0, with its two generated copies;
    `docs/ui.md` "How the page is built" written anew;
    `docs/ui-testing.md` v1.22.0.
12. "test(ui-test): The late Older test counts the first user's lines alone",
    a test of Block 11 that failed once in a while under the whole suite
    (below).
13. "merge: main into the web UI's last block, before its pull request" (below).
14. "test(ui-test): The slow scroll test reads the content's movement" (below).
15. "docs(ui): How the page is built names Keep it open and its late answers"
    and
16. "test(ui-test): The guard holds Users on a server without users", both
    from the reading of the merge (below).

New guards: `TestStateWrittenWhole` and `TestWrittenInPlace`, a field of
the data written whole, never in place; `TestUIPage` refusing a
`document.querySelector` in a plain script, two exceptions;
`TestUINoHTMLInjection` refusing a `data-i18n` written by a script;
`test_sign_out_late.py`'s scenarios for the plain loads, each asserting
that nothing of the next user's page is busy, off or turning.

**Different from the plan.**

1. **Twelve steps and two tests' corrections, not two commits:**
   the plan names "refactor(ui): The page's data are signals" and "refactor(ui):
   The plain builders nobody calls are gone".
2. **A design turn first,** a design note of ten steps with its questions,
   changing no project file; the coordinating session answered, D215 to D223.
   The build waited for the sign-in half of Block 14 to reach main;
   then a short delta turn read the design again against the merged tree
   and asked two more questions, D233 and D234.
3. **Built in two parts** by a sub-agent on Opus 5.5 in the session's worktree,
   a recorded tree per step: the data's steps and who is in first,
   handed back for two readers while the builder went on, then the rest.
4. **The order of the data's steps** changed in the build: the settings and
   who is in before the Cubes and the rooms, since a counter can only go
   once everything it stood for is a signal.
5. **Beyond the plan:**
   the security fix of the plain loads,
   a step of its own from the second reading;
   two tests that failed once in a while, each the test's fault,
   corrected (step 12 and the last commit).
6. **The merge of another plan:**
   AP FirstOwner, four blocks on the sign-in card and its neighbours,
   was built beside this block by this session and reached main first;
   this block merged main once, at the end.

**Decisions** (taken in the run, each the owner's to change):

- **D215.**
  A room is a live item;
  the readers across all rooms read the devices untracked and follow the array.
  The other way: the per-room counter kept, against the plan's text.
- **D216.**
  The pairing takes the shown Cube's rooms from the page's: one read fewer.
  The other way: its own read, as before.
- **D217.**
  A script that only forwards goes.
  The other way: a forwarding name stays where a plain script calls it.
- **D218.**
  Facts and texts only parts call move to `src/model/`;
  the rooms' actions stay plain.
  The other ways: all stay; all into `src/rooms/`.
- **D219.**
  The signals of the data and the update's state live in `src/shared/`,
  the coordinating session's correction of the builder's `src/model/`,
  which holds no state.
  The other way: the update's state stays plain.
- **D220.**
  `window.MassimoParts` is the tests' one handle,
  an entry only the suite calls marked so.
  The other way: a separate handle for the tests.
- **D221.**
  Who is in read again and the settings applied are sources for every region of
  the guard.
  The other way: only where a region reads them.
- **D222.**
  The partials that were only a slot are in `index.html`.
  The other way: they stay partials.
- **D223.**
  The parts' lookups of the skeleton's message lines are left and named.
  The other way: the parts draw their message lines.
- **D233.**
  The plain removal of a device without a room moves into the rooms' part with
  the session's check, and `unlisted.js` goes.
  The other ways: it stays plain and checks the token before its reload;
  left as named.
- **D234.**
  A Go test against writes in place, by regular expressions;
  what it cannot see is said in its comment.
  The other ways: frozen arrays in the setters; review alone.

The builder's departures from its design, each named in its step's message:
the order of the data's steps; `state.version` stays plain;
the function is `isMe`, not `self`; `canSync` stays `login.js`';
a live map's forgetting and clearing tell the parts through a signal.

From the readings: a late answer of a plain load settles and changes nothing,
neither hanging nor rejecting;
"a plain script draws nothing a part draws" made true for the ages and a tile's
focus, and what the plain code still finds in the whole page named: the menus,
the help slots, the static texts and the brand's marks.
The next free number is UiParts D235.

**What the readings found.**
Two independent readers on Opus, one the data, the other the settings,
who is in, the trees, the tests, the messages and the documents,
read the recorded trees through git four times and ran tests of their own in
exports.
Three reworks followed,
each fix put into the step that introduced what it fixes,
the later trees recorded anew.

The first reading, of the first five steps: four musts, fourteen shoulds.

1. The House tile no longer followed the rooms' list:
   it read the list untracked,
   so after a reload of the rooms without one of the Cubes its list stayed until
   the next poll.
   A reader's test failed 4 times on the step and passed two steps before.
2. Put into a room could go to the wrong Cube: after a change of Cube the
   form had the new serial over the old Cube's device and rooms until the
   rooms' read answered.
3. `test_icon_choice.py` had stopped testing its fallback: a setting can no
   longer be deleted the old way.
4. The new user's role did not follow who is in, older than the block,
   though the step claimed it followed.

The second reading, of the rest and the rework: four musts, seven shoulds.

1. The contract's new bullet was not true of the tree:
   two scripts missing from its list;
   "a plain script draws nothing a part draws" false in two places;
   the test it cited seeing less than claimed;
   "one place writes each list" not so; two rules of the old bullet lost.
   The coordinating session had read the bullet for sense and called it sound;
   the reader read it against the tree.
2. `docs/ui.md`
   "How the page is built", written anew,
   named about twenty plain functions that the block had removed.
3. A load answered after a sign-out wrote the rooms of the user before:
   the plain loads took no session.
   It became a step of its own, the security fix.
4. Three more focuses were still given in an effect.

The third reading: two musts, seven shoulds.

1. The new step's late answer never settled: both readers found,
   each with a test,
   that the next user's search for Cubes stayed on "Searching…",
   Refresh now kept turning, and the House panel's Send stayed busy.
   Now a late answer writes, draws and says nothing, and still settles,
   so that every awaiter's `finally` runs;
   the builder listed every awaiter of a plain load,
   and the plain chains that would go on from a load test its value.
2. Two sentences of the bullet were still not so: a focus given from a
   timer inside a click's handler, and the plain code finding the brand's
   marks and the texts in the whole page.

With it, a test of Block 11 that failed once in each of three whole-suite runs,
this block's and AP FirstOwner's, was shown to be the test's fault:
it counted every line of the log, also the next user's own live ones.
A reader showed the page right,
a late answer waited for six seconds and none landing,
and the corrected test still failing on a planted line of the first user.
The fourth reading: settled, nothing open.

**The measurements,** the builder's, by a scratch hook not in the tree:

- Drawings per data source on each page, before and after each data step:
  the poll and the stream's state events as before, but for the Backups
  fold and a few ages at the Cubes' step, 414 to 444 at a poll; a read of
  who is in draws the user and admin forms that now follow it, 318 to 675
  on the system pages: a rare event, and no read is added.
- With several Cubes shown,
  the first build drew the log's lines again at every poll,
  33 drawings over three polls; after the fix, none.
- The reads table unchanged at every tree; a planted read makes it fail.
  The plain scripts: 25 loaded to 15, 5213 lines to 4183.

**What a user notices.**

- A load still on its way at a sign-out no longer writes the rooms,
  the Cubes or a setpoint's outcome of the user before into the next user's
  page.
  The tiles had this since before the run;
  the pairing would have offered those rooms too.
- A sign-out now forgets the Cube's devices, which could show for the next user.
- Typing straight after a click lands where it should in eight more places:
  the pairing's seconds, the form that puts a device into a room,
  Stay in the leaving dialog, a new integration's address,
  an identity's Change after Cancel,
  Run… after a repair's question is taken back,
  the warning's Cancel before unlink and re-link, a tile's More.
- The page loads ten scripts fewer, and the others are smaller.
- Nothing else: every other change is behind the page.

**Seen and left.**

- The Integrations card: the latest answer wins without a rule, and its
  general text shows before the found answer.
- The parts' lookups of the skeleton's message lines (D223).
- A rooms load started for one Cube and answered after a change of Cube
  still writes that Cube's rooms, as before the block.
- `state.device` has two writers, named in `docs/ui.md`.
- A Cube's rooms are read in three places: the pairing for another Cube,
  the log, the page.
- The certificate's line has no region of its own in the guard; the
  leaving dialog belongs to no page.
- `docs/store.md`, a design document of its time,
  still names three scripts that are gone.
- Older comments name earlier blocks' names as history.
- A late answer still costs the cancelled user's request its round trip;
  nothing waits on it.

**For the plan's end.**

- With this block every block of the plan is built.
  The plan's retirement is not part of the run; it waits for the owner's word.
- AP LogCursor: the session "AP TestInfrastructure" relayed the owner's
  decision that AP LogCursor retires in the same commit as this plan, since
  this plan's note on how Block 10 went named LogCursor's NOTE by its path.
  It is to be confirmed with the owner at the retirement.
- The lesson owed from the pull request "UiParts:
  A new item's form keeps the focus, and a card's head agrees with its body":
  three tests that failed once in a while,
  all from something given a frame late in an effect.
  It is now a rule of the contract's bullet,
  and this block's step on the focus holds it.

**What verified it.**

- The builder, on the last tree before the merge of main:
  the whole UI suite in all four cases, 2402 passed, none failed;
  `MASSIMO_ENV_FILE=/dev/null go test -count=1 ./...`, `make cross`,
  `make ui-check`, `go vet` for linux, windows and darwin, each exit 0;
  `gofmt -l .` empty.
  Each recorded tree built and passed `make ui-check` and the server's Go tests
  alone; each new test shown failing on the tree before its step.
  Two scratch checks, not in the tree,
  held the documents' names and tables to the code.
- The readers' own runs in exports, two cases each:
  the first reading 195 and 322 passed; the second 248 and 346;
  the third 384 and 436; the fourth 224 and 68;
  their own tests of each must failing before the fix and passing after.
- The coordinating session: every recorded tree, what it changes,
  the submodule's link kept and the working tree equal to the last;
  the twelve messages; the changelog's check, strict, at each commit.
- The merge of main, "merge: main into the web UI's last block,
  before its pull request".
  Main had got AP FirstOwner v1.0 whole, four blocks on the first owner's card,
  built by this same session beside this block,
  under the owner's `EXEC++` for it.
  The order was chosen so that this block merges main once, last:
  its builder has the renaming script,
  the documents' checks and the contract's new tests.
  The builder resolved it in the worktree by the coordinating session's brief,
  both plans whole: AP FirstOwner's features as on main,
  this block's rules over its code;
  the coordinating session read the resolution of `login.js`,
  ran the static checks and the server's Go tests on the merged tree,
  and committed.
- What met: eight files, `login.js`, `docs/ui.md`, three of `src/admin/`,
  `src/shared/me.ts`, `src/signin/index.tsx` and the guard;
  five more were changed by hand: the contract and its two generated copies,
  `docs/ui-testing.md` v1.23.0, and `test_ways.py` through the tests' handle.
  `loadMe` carries both: the session's number, a late answer opening no card,
  and the word by which one read asks for no owner;
  `shared/me.ts` has this block's five rules and `firstOwnerOf` side by side;
  AP FirstOwner's Users section uses `canManageUsersOf` and no counter.
- The contract's bullet changed in one sentence at the merge, v1.18.0:
  the plain scripts' line of `login.js` now also names "the first owner asked
  for, a running page held still behind the card the user opened".
  The page standing still behind that card and this block's loads that settle
  agree: the card raises no session's number, so no load is cut by it.
  No fault of either plan's code showed in the merge.
- The slow scroll test, corrected as the block's last commit,
  failed once in CI on AP FirstOwner's last pull request and passed on its
  retry.
  Made to happen on purpose,
  the pending notice under the header going at the tenth step,
  it fails in all four cases; the page is right,
  the browser's scroll anchoring keeping the content where it was:
  the test read the scroll's position where it should read the content's place.
  It is the cousin of the jump test corrected in Block 10.
- On the merged tree, by the builder: `make ui`, `gofmt -l .`, `make ui-check`,
  `go run ./tools/apitypes -check`, `go vet` for three platforms,
  `MASSIMO_ENV_FILE=/dev/null go test -count=1 ./...` and `make cross`,
  each exit 0; AP FirstOwner's nine files,
  the guard and three files of the data and the late answers in four cases
  first, 636 passed; the whole UI suite in all four cases, 2612 passed,
  none failed.
  By the coordinating session on the committed merge: the static checks
  and the server's and tools' Go tests again, exit 0;
  `GUIDELINES/shared/tools/check`, 12 checks, all well.
- The merge read by the two readers, each in an export of the branch's head:
  nothing to fix before the pull request; `loadMe` carrying both plans,
  the page restarting once however the card is left,
  the contract's bullet true of the merged tree sentence by sentence.
  Three shoulds became the last two commits:
  `docs/ui.md` says why the card's Create the owner and Keep it open take no
  session's number, being bound to the card's ask,
  and names Keep it open in "How the page is built";
  the guard holds Users on a server without users (`docs/ui-testing.md`
  v1.24.0).
  Their runs in two cases: 206 and 192 passed; the guard after it, 66 passed;
  the coordinating session's own run of five files in two cases, 170 passed.

## Proposed commit messages

The plan's own, when a signal first ran it (as proposed at v1.0; the
blocks' commits are named, as built, in each block's "How it went"):

    chore(aps): +UiParts v1.0, +ANALYSIS UiParts

    AP UiParts v1.0: the web UI's regions become Preact parts, built once and updated in place, one region at a time; the scripts are cut along the regions first

    Key changes:
    - GUIDELINES/wip/2026-11-15_16-23_AP_UiParts_regions_as_preact_parts.md: the plan, fifteen blocks
    - GUIDELINES/wip/2026-11-15_11-44_ANALYSIS_UiParts_ui_redraw_fresh_look.md: what is lost today and how it is kept, with the guard
    - GUIDELINES/wip/2026-11-15_15-30_ANALYSIS_UiParts_room_tile_both_ways.md: the room tile as a Preact part and as a Svelte part, measured

    File-revision-v1: GUIDELINES/wip/2026-11-15_16-23_AP_UiParts_regions_as_preact_parts.md::v1.0::2026-11-15::All::first revision, by PLAN+
    File-revision-v1: GUIDELINES/wip/2026-11-15_11-44_ANALYSIS_UiParts_ui_redraw_fresh_look.md::v1::2026-11-15::All::what is lost today and how it is kept
    File-revision-v1: GUIDELINES/wip/2026-11-15_15-30_ANALYSIS_UiParts_room_tile_both_ways.md::v1::2026-11-15::All::the room tile both ways, measured
    Assisted-by: claude-code:claude-fable-5-2

The blocks', by summary line as proposed:

- Block 1: `refactor(ui): The init functions wire one region each`,
  `build(ui-split): A tool moves a script's regions into scripts of their own`,
  `refactor(ui): <script> is cut along its regions` for each of the six,
  `refactor(ui): The page's regions are partials`,
  `docs(ui): The comments name the scripts as they are now`
- Block 2: `build(third_party): Preact and signals, vendored`,
  `build(ui): The page's parts are bundled by esbuild, from Go`,
  `ci(ui): The bundle is built before Go is compiled, and its types are checked`,
  `docs(contract): The web UI has one bundler and one library`
- Block 3:
  `test(ui-test): A guard: data replaces no element a user holds, and no typed text`
- Block 4: `build(ui): The API's shapes as TypeScript, from the OpenAPI file`
- Block 5: `feat(ui): The shared small elements as parts`,
  `fix(ui): A Cube's problem list stays open when data comes in`,
  `fix(ui): Reboot's question and a late file difference follow the Cube`
- Block 6: `fix(ui): The header keeps what is open in it when data comes in`
- Block 7: `fix(ui): A room tile keeps what is open, focused and typed`
- Block 8: `fix(ui): A tile's configuration is no longer built again around the user`
- Block 9: `fix(ui): The pairing form keeps what is typed`
- Block 10: `fix(ui): The settings lists keep a panel's draft`
- Block 11: `fix(ui): The log keeps the focus and a command's fold`
- Block 12: `fix(ui): Maintenance and System info follow the server while shown`
- Block 13: `fix(ui): Personal settings keep what is typed`
- Block 14: `refactor(ui): The menu, the pages and the sign-in are parts`
- Block 15: `refactor(ui): The page's data are signals`,
  `refactor(ui): The plain builders nobody calls are gone`

## Change History

- v1.0 (2026-11-15): first revision, by `PLAN+`, with D122-D,
  D170-A and D171-A as the owner chose (D130 and D131 in the session's
  messages), D123-A to D127-A as recommended; written with D172-A and D173-A,
  which are open;
  Block 1 from the owner's question on cutting the regions out first.
- v1.1 (2026-11-28): every NOTE folded in at the owner's word before the
  retirement: NOTE UiParts v1.0: gate decisions; NOTE UiParts v1.0:
  how Block 1 went; NOTE UiParts v1.0: how Block 2 went; NOTE UiParts v1.0:
  how Block 3 went; NOTE UiParts v1.0: how Block 4 went; NOTE UiParts v1.0:
  how Block 5 went; NOTE UiParts v1.0: how Block 6 went; NOTE UiParts v1.0:
  how Block 7 went; NOTE UiParts v1.0: how block 8 went; NOTE UiParts v1.0:
  how block 9 went; NOTE UiParts v1.0: how block 10 went; NOTE UiParts v1.0:
  block 10 after its ci; NOTE UiParts v1.0: how block 12 went;
  NOTE UiParts v1.0: how block 13 went; NOTE UiParts v1.0:
  block 13 after its ci; NOTE UiParts v1.0: how block 14 began;
  NOTE UiParts v1.0: how block 11 went; NOTE UiParts v1.0: how block 14 ended;
  NOTE UiParts v1.0: how block 15 went.
