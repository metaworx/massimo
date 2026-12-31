# AP DocLeftovers v1.2: Documents say what's so

## TL;DR

Retired plans left documents, comments and one release text that are wrong,
incomplete or cite a decision without its plan.
This plan corrects them; no behaviour changes.

- released documents: budget field, `proxy_virtual`, protocol findings,
  store copies, known gaps, release notes → on `maint/0.19`, merged up
- roadmap: what is still to do, and new items 28 to 30
- CI rule for upward merges, schema names
- listed toast, repair, clock and store decisions → cited with their plan
- every decision is taken

### Blocks

1. The released documents say what the code does
2. Main's roadmap, CI rule and design notes
3. Retired plans' decisions are cited with their plan

## Discussion

### Decisions

- **D1-A. The roadmap edit is this plan's.**
  The contract leaves `docs/roadmap.md` to the coordinating session and to a
  retiring plan's session;
  the owner gave this plan the edit (the owner, 2026-12-25).
  The edits are those in Block 2, all of them.
- **D2-A. Lines.**
  A fix lands on the lowest of `maint/0.19`, `maint/0.20` and `main`
  that has the fault, and is merged upward
  (the owner, 2026-12-25, PLAN++).
  So Block 1 is on `maint/0.19`, merged up through `maint/0.20` to `main`;
  the known gaps of `docs/ui.md` are in it, since 0.19's document has them.
  Blocks 2 and 3 are on `main`: the roadmap, `GUIDELINES/project/CI.md`,
  a note of future work and the comment sweep mend no fault of a release.
- **D3-A. One sweep on `main`** for the bare decisions and labels,
  at the listed sites, not "at each file's next change"
  (the owner, 2026-12-25): the listed sites only grow otherwise.
  It is no sweep of the whole tree: see "Not in this plan".
  Sites that name the plan already, such as "AP UiCleanup, D85-A", stay.
- **D4-A. The new roadmap items are 28, 29 and 30,** a decision of this plan.
  The owner's "25 upward" (2026-12-25) meant the next free numbers,
  and 25 is not one: `feat/0.21` holds items 25 to 27.
  An item is never renumbered, so the next free ones are 28 to 30.
  They are checked again, against `origin/main` and every `origin/feat/*`
  branch, at the time of the commit.
- **D5-A. The store's copies: say what each holds, set no age, remove nothing.**
  The documents state what deleting a copy gives up, which the code settles.
  A prune, or a rule by age, would be a new behaviour and needs the owner.
- **D6-A. The comment sweep carries one CHANGELOG bullet,** as narrow as
  the change
  (Block 3; the owner, 2026-12-25, PLAN++).
  `GUIDELINES/shared/COMMIT.md` §5.1 asks a bullet of every commit
  that touches a shipped path, and `internal/**` is one;
  its one exemption is a `style:` commit, formatting and layout only (§4.1),
  which a reworded comment is not.
  - Not taken: **B**, no bullet, said in "Key changes";
    it would leave §5.1 unmet, as two earlier comment-only commits did.
- **D7-A. The release notes name "the newest release of the channel"**
  for apt and Homebrew, not this release:
  the tap keeps a newer formula where an older line releases,
  and `apt install massimo` takes the newest of the suite.
  So the sentence is true on every line, and no step moves.
- **D8-A. `docs/proxy.md` describes the check itself,**
  since the plan and block it names are retired.
- **D9-A. One `f:` read from the test Cube** (Block 1, step 6;
  the owner, 2026-12-25, PLAN++, the go for this one read).
  A LAN read: no radio, no duty cycle.
  The builder asks the coordinating session before it sends it.
  - Not taken: **B**, leave the step out;
    the gap would stay until a capture turns up.
  - Read on 2026-12-30 (Block 1, step 6).

### Not in this plan

- A rename of the schema's names, or any migration (they are only noted).
- A prune of the store's copies (D5-A).
- The run of the original software with `proxy_virtual` on:
  it is the owner's hardware check.
- The roadmap removals that #915 has made and #936 makes.
- The stale threshold: #916 corrected it on `maint/0.17`, and it is merged up.
- Roadmap items 18 and 19: AP NewRoom and AP BrowserCheck prune their own.
- Bare decision numbers that are not on the list of sites in Block 3:
  about 1,800 other lines on `main` carry one,
  of open and retired plans alike.
  The block covers the listed sites alone, not the tree.
- `GUIDELINES/wip/HANDOVER.md`, which the coordinating session keeps.
- Lines `maint/0.17` and `maint/0.18` (the owner, 2026-12-25):
  no fix here is a security fix or loses data.

## Analysis

Read on 2026-12-25, without a fetch:
`origin/maint/0.19`
(tip "test(ui/boxes): Seven tests read the boxes they compare in one look"),
`origin/maint/0.20` and `origin/main`, which builds 0.21 (`packaging/line`).
Line numbers are of `maint/0.19` unless another line is named.
Nothing was run, built or tried.

### Open plans that touch the same files

- Merged since v1.0: #907, #915 and #916, and AP NewRoom's and
  AP BrowserCheck's blocks on `main`.
- #934 (open, `feat/0.21` into `main`) changes `docs/api-v1.md`,
  `docs/store.md`, `docs/roadmap.md`, the OpenAPI file, `api.d.ts`,
  and `confirm.go`, `confirm_config.go`, `queue.go` and `server.go`:
  lines of Block 3 move.
- #936 (open, into `main`) removes three clauses of roadmap item 12.
- AP HeatSource, AP Apartments and AP HouseSettings add roadmap items
  in blocks not yet built; they take numbers of their own when they do.
- AP HouseSettings (its Block 3) changes `repair_api.go`
  for the configuration lock, not the comment at its `slots` field.
- AP OlderLine changes `release.yml`'s comments and notice,
  not the install sentence.
- AP TestLeftovers changes section 2 of `GUIDELINES/project/CI.md`:
  whichever of the two is committed later takes the next version.
- AP TestLeftovers adds `TestLogQueryParametersDocumented` to
  `internal/server/openapi_test.go`, the file of Block 1's test.
  Block 1 adds the spec-reading helper; whichever merges later resolves
  the file and uses the one helper.

### For Block 1

Each fault below stands on `maint/0.19`, `maint/0.20` and `main` alike,
so the lowest of them takes the fix.

- **The budget's schema.**
  `internal/cubelan/budget.go:27` sends `max_memory_slots`.
  `Budget` in `docs/api-v1-openapi.yaml:8343` (8356 on the higher lines)
  names three properties only,
  so `internal/server/ui/src/api.d.ts`, generated from it by `tools/apitypes`
  (`make api-types`), lacks the field;
  `docs/api-v1.md` does not name it either.
  `TestGeneratedFileCurrent` of `tools/apitypes` fails
  while the file is not current.
  No test compares the schema with the Go struct.
- **`proxy_virtual`.**
  `docs/api-v1.md:5216` and the field comment at
  `internal/server/cubes_api.go:47` say it is kept apart from the Cube's row;
  it is a column of that row (`internal/server/proxy_virtual.go`).
- **Two protocol findings.**
  Byte 5's 0x04 stands only in the comment on `Flag04`
  (`internal/protocol/cube/devicelist.go`).
  `docs/api-v1.md:4937` cites `docs/cube-protocol.md` for the
  no-lease fallback, which that file does not state:
  it has only what a `c` reply reports.
  The fallback is one sighting, in the original software's logs of 2026-02-12.
  0x04 was seen with 0x08 alone, in those logs and in seven backups.
- **The window contact's bits.**
  `devicelist.go` reads `f2&0x02`;
  the original software 1.4.6 counts bits 0-1 at 1 or 2 as open.
  They differ at 1 and 3, and "Open questions" says nothing of it.
- **The store's copies.**
  `internal/store/migrate.go` makes `massimo.db.before-<version>`,
  `downgrade.go` `massimo.db.before-downgrade-<version>` (`-2`, `-3`).
  Nothing removes either; `copyBefore` only replaces one left by an attempt
  that did not commit.
  `massimo update`'s rollback takes the file back by `store downgrade`,
  not from a copy, and every migration that raises `min_reader`
  has a down part (`TestRaisingMigrationsHaveDownParts`).
  The file stores its down parts, so a binary put back downgrades by them
  (`docs/store.md`, "down parts";
  `packaging/README.md`, "The store").
  Putting a `before-<version>` copy back runs no down part
  and loses everything written since: it is the way back
  where neither the binary nor the file has a down part;
  a `before-downgrade-<version>` copy holds what the downgrade dropped.
  `docs/store.md` and `packaging/README.md` name both, never when they may go.
- **Known gaps.**
  `docs/ui.md:6196` and after (main 6405) still lists `apiUntil` of `rooms.js`
  beside `time.ts`; there is one `apiUntil`, in `ui/src/model/room.ts`.
  It still says a later modal takes its shell out of `FormsDialog`;
  `shared/dialog.tsx` has `Modal` and `PageModal`.
- **The proxy's option.**
  `docs/proxy.md:219` waits for a block of a retired plan.
- **The release notes' install line.**
  `.github/workflows/release.yml:190` (192 on the higher lines) names
  `massimo update` and the `.deb` file only.
  `packaging/README.md` has `sudo apt install massimo`
  ("The apt repository") and `brew install metaworx/massimo/massimo-alpha`
  ("Homebrew"), the formula `massimo` for `stable`.
  `publish.yml` leaves a formula that holds a newer release as it is.
  The public tap holds `Formula/massimo-alpha.rb` today (read 2026-12-25).
  No test reads the sentence.

### For Block 2

- **The roadmap.**
  #915 has removed items 2 and 9, item 7's local CA and DNS hooks
  and item 8's server error texts, and has written item 3's conditions.
  #936 removes item 12's stale threshold and the two faults #916 fixed.
  Left for this plan: a few words of item 3, the restore plan's notes
  (still English strings, `internal/backup/plan.go`),
  the Debian CI job (item 9, where it would have gone, is removed),
  item 20 and items 28 to 30.
  Item 19's check of the browser is built,
  and `browser-check.js` names what the pages need:
  the list that v1.0 added to item 19 is dropped.
- **A conflict to expect.**
  Items 28 to 30 follow item 24 on `main`, as `feat/0.21`'s 25 to 27 do:
  where #934 is not yet merged, its merge conflicts there,
  as does a later merge of `main` into a feature branch:
  keep all of them, in order of number.
- **The upward-merge rule** for `main`'s tree guards stands in no tracked
  document:
  `GUIDELINES/project/CI.md` section 6 (v1.120.0 on `main`),
  `AGENTS.md` and `docs/testing.md` say nothing of it.
- **Schema names.** `docs/store.md` section 11 names none of those put off.

### For Block 3

- Each listed site was found again on `main` by its number.
  Every `D` number was held against the decisions of the retired plan
  it is written with, read from git; for RadioHealth in `docs/ui.md` and
  `docs/api-v1.md` by the line's content too, since other plans reuse numbers.
- The labels T130, T131, T134 and T135 are tests of 2026-11-15;
  `docs/cube-protocol.md` holds their findings under that date alone.
- In the files the block edits, the other bare numbers of the same five
  retired plans are on its list too, found by the plan that each line's
  commit cites.
- Left: `cubes/Actions.tsx` 19 (D126 is a number of AP UiParts),
  `style.css` 2560 (D171-A, AP GlobalMenu),
  `server/repair_api.go` 796 (D3-A, of AP SetpointModes' review),
  and `server/config_api_test.go` 442, 445, 735 and 1054,
  a file the block does not otherwise edit.

## Implementation Plan

### How the plan runs

- The coordinating session runs the plan with one building sub-agent,
  one pull request per block from a branch of its own into the block's line
  (never a branch named `maint/*`).
  It merges a pull request once it is green and merges upward
  (the owner, 2026-12-25).
- Block 1 goes into `maint/0.19`, then `maint/0.19` into `maint/0.20`
  and `maint/0.20` into `main`, each with a `merge:` commit.
  Blocks 2 and 3 go into `main`.
  Block 2 starts once #936 is merged or closed;
  Block 3 once Block 1 has reached `main` and #934 is merged or closed.
- Focused tests run locally at `nice -n 10`, the suites on CI.
- This revision's commit rides with Block 1's pull request.
- The coordinating session decides the line of each fix,
  and asks the session "RELEASES" where it is unsure.
- `maint/0.17` and `maint/0.18` were checked and are left (D2-A, and
  "Not in this plan"); each pull request says which lines were checked.
- Every commit cites `AP DocLeftovers v1.1, Block <n>`, is signed, and ends
  with `Assisted-by: claude-code:<model-id>` and no `Co-Authored-By`.
- Nothing is sent to a real Cube but D9-A's one read;
  tests use the fake Cube.
- Prose breaks at clause boundaries within 80 characters;
  a changed paragraph is rewrapped.

### Block 1: The released documents say what the code does

Line `maint/0.19`. Three commits, so that the exempt files stand alone.

**First step: the tap.**
Read that the public tap holds the formula of the channel,
`gh api repos/metaworx/homebrew-massimo/contents/Formula` (no write).
Where it does not, commit 1c's sentence names apt alone,
without the Homebrew command and `formula=`,
its fragment says "name the apt repository",
and the pull request says so.

**Commit 1a, documents only** (`docs/**`, `packaging/README.md`:
no shipped path, no CHANGELOG bullet, said in "Key changes").

1. **Known gaps,** `docs/ui.md`, the paragraph "Known gaps, for the blocks
   that meet them" (line 6196).
   - Remove "the stepped setpoint's end, `apiUntil` of `rooms.js`,
     which stays with its users beside `time.ts`; ".
   - Remove "; the page's modal dialog:
     `FormsDialog` is the list of forms with a title,
     and a later modal takes its shell out of it (its opening by a property,
     the focus, its closing)".
     "the error is in the message line;" then runs on to
     "a sign-in through a provider …".
2. **`proxy_virtual`.** `docs/api-v1.md:5216`. Today:
   "kept apart from the Cube's row and off by default;".
   Becomes: "off by default;".
3. **Protocol findings,** `docs/cube-protocol.md`.
   - Before the paragraph "The byte at offset 4 of an `L` entry" (line 1116),
     a new paragraph:
     "Bit 0x04 of the first flags byte (byte 5) has no known meaning:
     in the original software's logs and in seven of Massimo's backups
     (2026-11) it was seen only with the error flag 0x08,
     as 0x0c, 0x0e and 0x1e,
     and the original software does not read it.
     Massimo gives it as `flag_04`."
   - At the end of the `c` bullet under "Network configuration"
     (after "the stored addresses are then only the fallback.", line 1223):
     "Seen once, on 2026-02-12, in the original software's logs:
     a Cube with DHCP on and no lease answered discovery
     from 192.168.0.222/16
     and refused a TCP connection from another subnet."
     `docs/api-v1.md`'s citation of the file is then true.
   - A bullet at the end of "Open questions" (line 1754):
     "Which bits of byte 6 say that a window contact is open?
     Massimo reads bit 0x02;
     the original software 1.4.6 counts bits 0-1 with the value 1 or 2 as open,
     so the two differ at 1 and 3.
     No contact in the original software's logs or in the backups read with them
     ever reported, so they do not settle it.
     The raw `L` entries of one contact, window open and closed, would settle
     it."
4. **The store's copies.**
   - `docs/store.md`, "Migrations", "Rules": a new bullet after the one that
     ends "The log says so." (line 1569):
     "Massimo never removes a copy,
     and reads none by itself:
     both kinds stay until someone deletes them.
     A `massimo.db.before-<version>` copy is the file as it was before that
     migration;
     putting it back runs no down part, and loses everything written since;
     it is the way back where neither the binary nor the file has a down part.
     Delete it once you will not go back to a release from before that
     migration, or would do so by `massimo store downgrade`, which keeps what
     was written since.
     A `massimo.db.before-downgrade-<version>` copy holds what the downgrade
     dropped;
     delete it once none of that is wanted back.
     A copy holds the password and key hashes of its time,
     and is as sensitive as the file (mode 0600)."
   - `packaging/README.md`, "The store", after "and the file as it was stays as
     `massimo.db.before-downgrade-<version>`." (line 1766):
     "Massimo removes neither copy;
     delete one by hand once you will not need it
     (docs/store.md, "Migrations", says what each gives back)."
5. **The proxy's option.** `docs/proxy.md:219-220`. Today:
   "The option is off until the test with the original software has passed
   (AP RoomApi, Block 8)."
   Becomes:
   "The option is off until a test with the original software has passed:
   through the proxy with the option on, the greeting, a setpoint,
   a week programme, a configuration,
   a move of an RT into a room with a virtual wall thermostat,
   a rename and a metadata write,
   and nothing reaching a device it would not reach without the option."
6. **The bare `f:` read** (D9-A).
   The builder asks the coordinating session, then sends the one line `f:`
   over the LAN to the test Cube
   (the one the test server on this host serves), nothing by radio.
   Add to `docs/cube-protocol.md`,
   "LAN commands verified against the original software":
   what `f:` alone asks (the NTP servers, `cube.CmdGetNTP`)
   and the reply line exactly as captured, with date and firmware,
   placeholders for anything that identifies a Cube.
   Where the Cube cannot be reached or gives no reply,
   the block leaves this step out and says so in the pull request.
   No reply is made up.

   **Done on 2026-12-30,** after the block's pull request, which left it out.
   The coordinating session sent `f:` at the owner's word
   to one of the owner's Cubes, firmware 1.1.3,
   through Massimo's LAN proxy; the reply is in the document. No radio.
   **Deviation:** not the test Cube of the test server on this host:
   the owner named the other box,
   and the read went through that box's proxy.

**Commit 1b, the budget field and the comment** (shipped: `internal/**`).

1. `docs/api-v1-openapi.yaml`, schema `Budget` (line 8343),
   after `free_memory_slots`, not in `required`:
   `max_memory_slots: {type: integer, description: "The most free memory
   slots this Cube has reported, at least 50: its capacity as far as it is
   known; absent until it has reported"}`.
2. `internal/server/ui/src/api.d.ts`: `make api-types`, never by hand.
3. `docs/api-v1.md`, the Cube object's `budget` (after "each unacknowledged
   radiogram occupies one).", line 5151):
   "`max_memory_slots` is the most free slots the Cube has reported,
   at least 50: its capacity as far as it is known."
4. `internal/server/cubes_api.go:47`. Today:
   `// ProxyVirtual is kept apart from the Cube's row (proxy_virtual.go).`
   Becomes:
   `// ProxyVirtual is the Cube's option proxy_virtual, a column of its row`
   `// (proxy_virtual.go).`
5. Test `TestBudgetSchemaNamesItsFields` in
   `internal/server/openapi_test.go`:
   every JSON name of `cubelan.Budget`'s fields, taken by reflection,
   is a property of the schema `Budget`.
   It fails without step 1.
   Read the spec as `TestOpenAPICoversRoutes` does:
   move that read and parse into a helper of the file
   and use it in both, not a copy.
6. Fragment `CHANGELOG.d/0.19/Fixed/claude-doc-budget-max-slots.md`:
   "- The API description names the budget's `max_memory_slots`."

**Commit 1c, the release notes** (shipped: `.github/**`).

1. `.github/workflows/release.yml`, step "Publish the GitHub release",
   the `sentence=` line (line 190).
   Before it:

       formula=massimo
       if [ "$FLAVOUR" != stable ]; then formula="massimo-${FLAVOUR}"; fi

   In the sentence, replace
   "(see packaging/README.md)" and what stands before it since
   "Install or update with" by:
   "Install or update with \`massimo update\`,
   or install the Debian package with
   \`apt install ./massimo_<version>_<arch>.deb\`.
   From the project's apt repository, \`sudo apt install massimo\`,
   and with Homebrew, \`brew install metaworx/massimo/${formula}\`,
   install the newest release of the channel (see packaging/README.md)".
   It stays one line of the script, the backticks escaped as today;
   the rest of the sentence is unchanged.
2. Fragment `CHANGELOG.d/0.19/Fixed/claude-doc-release-install-line.md`:
   "- A release's notes name the apt repository and the Homebrew formula."

**Tests and documents.** The new test is the one for 1b;
the documents move in 1a and 1b as above.

**Verification,** on the block's branch:

- `MASSIMO_ENV_FILE=/dev/null nice -n 10 go test ./internal/server/
  -run 'TestBudgetSchemaNamesItsFields|TestOpenAPICoversRoutes' -count=1`
- `MASSIMO_ENV_FILE=/dev/null nice -n 10 go test ./tools/apitypes/
  ./tools/helpers/ ./tools/identifiers/ ./packaging/ -count=1`
- `make ui-check`; `make actionlint`; `gofmt -l .`;
  `go vet` for linux, windows and darwin
- `GUIDELINES/shared/tools/check`
- the whole suite is CI's, not a local run

On each merged tree, `maint/0.20`'s and then `main`'s, before its push:
`make api-types` leaves `api.d.ts` unchanged
(a conflict in it is settled by writing it again),
`go test ./tools/apitypes/` passes,
and on `main`
`go test ./tools/ui-test/idioms/ ./tools/helpers/`.

### Block 2: Main's roadmap, CI rule and design notes

Line `main`.
No shipped path (`docs/**`, `GUIDELINES/**`): no CHANGELOG bullet.
No behaviour, no test.

1. **`docs/roadmap.md`** (D1-A, D4-A), on `main` as #936 leaves it
   (where #936 is closed, its three clauses of item 12 are removed here).
   Numbers are never changed; gaps stay.
   - **Item 3:** its Windows code signing clause becomes:

         Windows code signing (none for now;
         SignPath Foundation once the project has a reputation to name,
         under a name a search finds;
         Certum's open-source certificate as the fallback,
         if SignPath declines or has not answered after two months;
         it brings the README's "Code signing policy" section
         and the signature checked in the sign job
         and in the Windows CI job);

     The rest of item 3 stays.
   - **Item 8:** after the review of FR, IT, NL and PL, add:
     "; a restore plan's notes said in the page's language
     (they are English strings without codes, `internal/backup/plan.go`)".
   - **Item 12:** add the clause
     "the Debian CI job installing the build job's packages,
     where that job runs, instead of building its own".
   - **Item 20:** after its last line, add:

            The protocol lines still built outside `internal/protocol/cube`
            move into it: the proxy's virtual Cube rewriting and building
            `s:`, and `massimo legacy` building a radiogram line
            and the `m:00,` line.

     Item 20's first lines differ on `feat/0.21`: leave them as they are.
   - **New items**, after the last one, with the next free numbers
     (checked against `origin/main` and every `origin/feat/*` branch):

         28. **Repairs** (no plan yet):
             re-link one device in place;
             set an RT or a WT to its room's state;
             the automatic re-link of a room whose link error lasts,
             only after a run on the spare Cube
             (the one finding so far says a re-link mends links,
             not a weak radio path, docs/cube-protocol.md);
             the guided re-pair that keeps a device's name, room and
             configuration.
         29. **A value the server refused is outlined on its field**:
             a refusal carries a `code` and its `params`,
             but only two codes name their field
             (`temp_invalid`, `config_valve_pct_invalid`).
         30. **One help button and a part for a card's frame**,
             after the home page work has changed the head rows.

2. **`GUIDELINES/project/CI.md`**, section 6, in the paragraph on the
   upward merge, after "merges it upward into `main` with a `merge:` commit
   straight away (D1-A);":

       before it pushes that commit, `main`'s tree guards run on the merged
       tree, `go test ./tools/ui-test/idioms/ ./tools/helpers/`,
       since the merge can bring tests of a maintenance line under rules only
       `main` has;

   Keep the sentence around it correct ("plan commits alone …" follows).
   It is a versioned document (`GUIDELINES/shared/GOVERNANCE.md` §1.1, §1.2):
   the title takes the next free version at the time of the commit
   (v1.120.0 on `main` today; AP TestLeftovers changes the file too),
   and the commit's last paragraph carries,
   beside `Assisted-by`, with no blank line between:

       File-revision-v1: GUIDELINES/project/CI.md::v<version>::<date>::6::The tree guards run on the merged tree before an upward merge is pushed

   `<version>` is read from the file then, `<date>` with `date`.
3. **`docs/store.md`**, section 11 "Future improvements", at its end:

       **The schema's other names**,
       with the next migration that makes the table again anyway:
       `cubes.first_seen`, `auth_failures.window_start` and `locked_until`
       beside the `*_at` names; `enabled` beside `disabled`;
       `log.device` beside `rf_address`; and the backups' other columns.
       They are names alone, so no migration is made for them.

**Commits:** three, one for the roadmap, one for `CI.md`
(its trailer), one for `docs/store.md`.

**Verification:**

- `GUIDELINES/shared/tools/check`
  (versions, headings, line breaks, the commit messages);
- `git diff --stat origin/main` shows only the three documents;
- no test run: no code or test changes, and the suite is CI's.

### Block 3: Retired plans' decisions are cited with their plan

Line `main`, after Block 1 is merged up.
Comments and documents only: no code, no string, no behaviour.
Line numbers are of `origin/main` on 2026-12-25, before #934:
that merge and Block 1 move some: the number on the line identifies it.
In a list below, `Name.` is written before each number named.
A long line made longer is rewrapped within its comment or paragraph
(a table row stays one line).

**Commit 3a, documents and test tools** (`docs/**`, `tools/**`: exempt,
no CHANGELOG bullet, said in "Key changes").

`RadioHealth.`:

- `docs/ui.md`: 2276 (D185), 2280 (D201), 3898 (D200-A), 3904 (D201),
  6311 (D200-A, D201), 6313 (D185, D200-A)
- `docs/api-v1.md`: 6523 (D200-A), 7343 (D204-A), 7416 (D163-B),
  7443 (D185), 7453 (D201)
- `docs/cube-protocol.md`: 915 (D181), 1445 (D182-A)

`StoreRaise.`, each number on the line:

- `docs/api-v1.md` 5201 (D11-A)
- `docs/store.md`, in SQL comments: 515 (D11-A), 619 (D5-B), 680 (D8-C),
  703 (D6-B)
- `docs/store.md`, in prose: 779 (D20-B), 974 (D7), 993 (D10-A, D11-A),
  1204 (D2-A), 1209 (D3-A, D8-C), 1211 (D6-B), 1212 (D7),
  1214 (D10-A, D11-A), 1215 (D9-A), 1230 (D15-C), 1618 (D14-A),
  3072 (D10-A), 3225 (D3-A, D8-C)

`UiCleanup.`:

- `docs/testing.md` 433 (D107-A)
- `docs/ui.md`: 916 (D90-A), 999 (D105-C, D104-A), 1060 (D81-A),
  1070 (D86-A), 1095 (D94-A, D90-A), 1251 (D107-A).
  Not 2803 (D104-A, AP MobileApp's) and not 2956.
- `tools/ui-test/test_toast_column.py`: 57 (D80-A), 136 (D90-A), 1068 (D81-A)
- `tools/ui-test/test_toast_help.py`: 276 (D90-A), 301 (D115-A)
- `tools/ui-test/test_toast_pile.py`: 213 (D105-C)
- `tools/ui-test/test_toasts.py`: 162 (D115-A)
- `tools/ui-test/test_update.py`: 257 (D128-A)

`ClockWakeup.`: `docs/api-v1.md` 7479 (D3-A);
`tools/ui-test/test_cube_clock.py` 9 (D16-A; write
"(v1.2, ClockWakeup.D16-A)").

The labels:

- `docs/api-v1.md` 7352: "(T134)" → "(docs/cube-protocol.md, 2026-11-15)"

**Commit 3b, shipped files** (`internal/**`, and its test files with them).

`RadioHealth.`:

- `internal/notify/rules.go` 171 (D202-A), 173 (D180-B), 274 (D202-A)
- `internal/cubeio/repair.go` 91, 225 and 312 (D163-A), 127 (D163-B)
- `internal/server/repair_api.go` 706 (D163-B), 901 and 1011 (D185),
  1012 (D200-A), 1018 (D201)
- `internal/engine/queue.go` 708 (D110-A), 711 (D182-A), 719 (D111-A)

`DeviceUnPairingFix.`: `internal/cubeio/repair.go` 99 (D161-B), 169 (D167);
`internal/cubeio/rooms.go` 86 (D167);
`internal/server/repair_api.go` 635 ("in place of D167").

`UiCleanup.`, in `internal/server/ui/`:

- `login.js` 984 (D127-A); `style.css` 3088 (D97-A)
- `src/profile/Profile.tsx` 126 (D67-A)
- `src/shared/toast.ts`: 53 (D85-A), 97 (D81-A)
- `src/shared/toastcard.tsx`: 27 (D97-A), 74 (D96-A)
- `src/shared/toastconst.ts`: 16 (D115-A), 23 (D75-E), 26 (D106-A),
  68 (D94-A), 87 (D81-A), and 9 and 10 (D75-E, D81-A)
- `src/shared/toastgesture.ts`: 136 (D104-A), 247 (D105-C), 273 (D81-A)
- `src/shared/toasthelp.tsx` 15 (D90-A)
- `src/shared/toastinput.ts`: 14 (D115-A), 30 (D105-C)
- `src/shared/toastlayout.ts`: 14 and 21 (D88-A; line 26 names the plan)
- `src/shared/toastscroll.ts` 233 (D95-A)
- `src/shared/toaststore.ts`: 21 (D79-A, D91-A), 23 (D90-A), 145 (D108-A),
  161 (D98-A), 166 (D96-A), 168 (D95-A), 204 (D106-A), 289 (D79-A),
  300, 302, 779 and 791 (D90-A), 477 (D109-A), 1182 (D95-A), 1286 (D86-A)

`ClockWakeup.` (write "v1.2, ClockWakeup.D16-A" where "v1.2, D16-A" stands):

- `internal/server/cube_clock.go`: 20 (D2-A), 25, 60, 116 (D19-D), 265 (D16-A);
  31 and 124 name the plan already
- `internal/server/server.go`: 2215 (D19-D), 2218 (D16-A)
- `internal/server/cube_clock_test.go`: 287 (D19-D), 340 (D16-A, D19-D),
  414 (D2-A)
- `internal/engine/queue.go`: 100, 521 (D16-A)
- `internal/engine/queue_holds_test.go` 142 (D16-A)
- `internal/devclock/devclock.go` 65 (D9-A)
- `internal/server/settings_api.go` 497 (D9-A; 158 names the plan)
- `internal/server/device_clock_test.go`: 189 (D10-A), 289 (D9-A)
- `internal/server/ui/src/cubes/Actions.tsx`: 21 (D16-A), 62 (D19-D),
  66 (D16-A)

The labels:

- `internal/server/confirm.go`: 9 "(K1, docs/cube-protocol.md)" →
  "(docs/cube-protocol.md)"; 10-11 "(T134, T135)" →
  "(docs/cube-protocol.md, 2026-11-15)";
  21 "(T131)" → "(docs/cube-protocol.md, 2026-11-15)"
- `internal/server/confirm_config.go` 8: "in T130 a written day was in it" →
  "in a test of 2026-11-15 (docs/cube-protocol.md) a written day was in it"
- `internal/server/repair_api.go` 117: "(T134);" →
  "(docs/cube-protocol.md, 2026-11-15);"
- `internal/server/structure.go` 9: "(T134, docs/cube-protocol.md)" →
  "(docs/cube-protocol.md, 2026-11-15)"
- `internal/engine/queue.go` 710: "(T135, docs/cube-protocol.md)" →
  "(docs/cube-protocol.md, 2026-11-15)"
- `internal/cubeio/rooms.go` 22-23: "(T135, docs/cube-protocol.md, "Set
  temperature (0x40) addressing")" → "(docs/cube-protocol.md, 2026-11-15,
  "Set temperature (0x40) addressing")"

The fragment (D6-A)
`CHANGELOG.d/0.21/Changed/claude-doc-decisions-named.md`, on two lines:
"- Source comments name the plan of the toast, repair and clock decisions
they cite."

**Tests and documents.** No test is added: a comment has no behaviour,
and the documents are the change.

**Verification:**

- `git diff -U0 origin/main`: every changed line of a `.go`, `.ts`, `.tsx`,
  `.js`, `.css` or `.py` file is a comment or a docstring;
- `gofmt -l .` prints nothing; `go vet ./... && GOOS=windows go vet ./... &&
  GOOS=darwin go vet ./...`
- `make ui-check`;
- `MASSIMO_ENV_FILE=/dev/null nice -n 10 go test ./tools/helpers/
  ./tools/identifiers/ ./tools/apitypes/ ./tools/ui-test/idioms/ -count=1`
- `GUIDELINES/shared/tools/check`, and `changelog.sh check --staged`
  on commit 3b
- the whole suite, the UI suite included, is CI's

## Proposed commit message

This revision, in one commit with the LeftOpen and PrefsSync analyses:

```
chore(aps): +DocLeftovers v1.2, +PageLeftovers v1.8, +ANALYSIS LeftOpen,
+ANALYSIS PrefsSync

Assisted-by: claude-code:<model-id>
```

The blocks' summary lines:

- Block 1:
  - `docs(api): The released documents say what the code does`
  - `fix(api): The API description names the budget's max_memory_slots`
  - `fix(release): A release's notes name the apt repository and Homebrew`
- Block 2:
  - `docs(roadmap): The roadmap lists what is still open`
  - `docs(ci): Main's tree guards run on an upward merge before its push`
  - `docs(store): The schema's other names are noted as future work`
- Block 3:
  - `docs(api): The documents name the plan of the retired decisions listed`
  - `docs(core): Comments on toasts, repairs and clocks name their plans`

## Change History

- v1.2 (2026-12-30): Block 1, step 6 done: the `f:` reply read and recorded,
  from one of the owner's Cubes through its box's proxy,
  not from the test Cube the step named.
- v1.1 (2026-12-25): every open decision taken as recommended
  (D6-A, D9-A; the owner, PLAN++);
  lines set by the lowest of `maint/0.19`, `maint/0.20` and `main` with the
  fault;
  narrowed for #915, #916 and #936 and the built browser check;
  the known gaps moved to Block 1; line numbers of Block 3 read again.
- v1.0 (2026-12-25): first revision,
  from the items that retired plans left open.
