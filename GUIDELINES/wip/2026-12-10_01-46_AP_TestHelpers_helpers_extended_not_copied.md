# AP TestHelpers v1.1: Helpers extended, not copied

## TL;DR

The owner's rule written down and checked:
a test helper is extended towards the general case, not copied,
unless thorough reasons speak against it.
Then today's copies merged into the kits, the sign-in first.
Decided: D1-C, D2-A, D3-A, D4-A; D5 open.

- rule → flaky-test fixes only → every helper, shared and Massimo's (D2)
- the kits' helpers → partly listed → all listed, checked
- a copy → unseen → guards fail it; today's listed with a reason (D2)
- sign-in → six helpers, 38 inline → one `sign_in` in the kit:
  password or key, any page, the page's start as its wait (D1)
- other copies → 9 UI groups, 108 shared test-file names,
  7 fake-Cube starters, about 10 Go copies → into the kits (D3)
- branch → `maint/0.18`, merged up, merged once green (D4)

### Blocks

1. The rule in the shared guidelines
2. The rule and the kits' list in Massimo
3. The guards
4. One sign-in
5. The UI near-copies
6. The helpers test files share
7. The Go copies

## Discussion

### What the owner asked for

On 2026-12-10, in session "Fix flaky tests" (AP SteadyTests),
after its Block 24 had added the right wait after a sign-in,
the owner asked: "why are there TWO sign-in helpers??",
and then: "any other similar violations? are the helpers listed somewhere
with the instructions to extend or update a helper, always towards
generalization unless thorough reasons speak against it?"

The rule this plan writes down is the owner's:
**a helper is extended or updated, always towards generalization,
unless thorough reasons speak against it.**

That session put three decisions to the owner, SteadyTests.D107 to D109,
and then SteadyTests.D110: a new plan or a revision of AP SteadyTests.
The owner answered "D110-A in a chip session": this plan, in a session of
its own.
D107 to D109 were not answered; they move here as D1 to D3,
their options and letters kept.

### What is decided

The owner, 2026-12-10, at v1.0's gate:
"D3-A, one PR with four commits. push them one-by-one after CI is green",
"also tell CommonPasswords session your change so they can merge it into
their open PR, if required", "also tell other sessions with active edits
once you're done", "merge PRs once green", "EXEC++ rest as recommended".

- **D1-C. The sign-in helpers** (was SteadyTests.D107):
  one `sign_in` in `helpers.py`, a password or a key, any page,
  the page's start as its wait (`stream_tickets`, `started_again`),
  no fixed pause; every copy goes, and the tests that leaned on the pause
  get a wait of their own.
- **D2-A. The rule** (was SteadyTests.D108):
  in the shared guidelines and in Massimo; a new helper states why no
  helper of the kit could be extended; guards fail a pull request that
  adds a copy.
- **D3-A. The copies there are** (was SteadyTests.D109):
  merged into the kits step by step, the sign-in first (Blocks 4 to 7).
- **D4-A. The branch:** `maint/0.18`, merged up into `main` after each
  merge; what only `main` holds follows on `main`.
- **The run:** the session merges each pull request once its CI is green;
  session "CommonPasswords" is told of each change that lands,
  so that it can merge it into its open pull request where it needs to;
  the other sessions with edits open are told once the run is done.

### What is still open

The owner then asked: "or would multiple PRs be better?"

- **D5. How Blocks 4 to 7 are sent**
  - **A (recommended).** Three pull requests:
    Block 7 (Go) on its own, beside the others;
    Blocks 4, 5 and 6 one after another, each from `maint/0.18` once the
    one before is merged.
    Each lands as soon as it is green, a failure holds back only its block,
    and the sessions that must merge it into their work get smaller
    changes sooner.
    Costs three upward merges instead of one, made by the session.
  - **B.** One pull request, four commits, each pushed once CI is green on
    the one before (the owner's first word):
    one merge, but the request stays open over four CI rounds and a soak,
    and the conflicts with other sessions' work pile up meanwhile.

## Analysis

The figures are from a text comparison of function bodies
(four lines or more) and from reading the named cases, on `origin/main`
on 2026-12-10, checked by a second reader.
`maint/0.18` has fewer test files (UI 90 of 94, Go 369 of 377):
the tests of 0.19's work.

### The sign-in

| Helper | Where | Does | Used |
|---|---|---|---|
| `sign_in(page, user, password)` | `test_login.py` | password; waits for the room tiles, `state.eventsOpen`, then 1 s | 62 calls, 18 files, imported by 17 |
| `send_key(page, key)` | `test_login.py` | key; no wait (mostly a wrong key) | 8, own file |
| `sign_in_key(page)` | `test_sign_in_resend.py` | owner's key; no wait | 10, own file |
| `signed_in_again(page, user=None, password=None)` | `test_sign_in_resend.py` | either way, any page; card closed, `started_again` | 5, own file |
| `back(page, seen, before)` | `test_sign_in_resend.py` | the wait after a sign-in | own file |
| `sign_in_with_password(page)` | `test_connect.py` | password; room tiles | 2, own file |
| `sign_in_key(page)` | `test_parts_guard.py` | only chooses the key way: a view, not a sign-in | 1 |

Beside them, 34 password sign-ins and 4 key sign-ins fill the card inline,
in 12 files.
Some are inline because they test the card (the keep slider, the focus,
a refused password); some because `sign_in` waits for the tiles,
which a page on another view never shows
(`test_log_updates.py`, `test_pairing_updates.py`, both saying so).

`sign_in`'s waits miss the page's start after `expire`,
a session ended on a running page:
its stream stays open behind the card and its tiles stay drawn,
so both waits can pass before the sign-in is answered,
and the fixed second stands in for the page's start.
After `sign_out` the stream is closed, and `state.eventsOpen` does wait.
`stream_tickets` and `started_again` (`helpers.py`, SteadyTests Block 24)
are the right wait; only `test_sign_in_resend.py` uses them.
Two tests count on the fixed second to see that nothing more comes
(`test_login.py`, the start counted once; `test_personal_updates.py`,
one save); `test_unsaved.py` and `test_integrations.py` may too.
No second factor exists to cover; the sign-in through a provider
(`test_oidc.py`) and the page's `signIn()` called directly
(`test_opaque.py`) are other ways and stay as they are.

Around the sign-in: `expire` (`test_unsaved.py`, imported by 8 files),
`sign_off` and two `across` (98 % alike, end a session and sign in again),
`sessions_of` (word for word in two files).

### The other copies

**UI tests** (`tools/ui-test/`): 94 files, 787 helpers, 153 of them in the
kit (`helpers.py`, `conftest.py`).

- **108 names** are imported by one test file from another, from 29 files;
  some are constants and classes.
  The files that act as kits: `test_login.py` (18 importers),
  `test_first_owner.py` (13 names, 8 files), `test_unsaved.py`
  (`expire`), `test_users.py`, `test_connect.py`,
  `test_server_backups.py` (11 names), and the `test_password_*` files,
  which import from each other in a chain.
  Running one such file imports another test module with it.
- **Near-copies at 90 % or more:** `remove_user`; `sessions_of`;
  `new_page`, `own_page` and three more page starters of the same four
  lines; `across`/`sign_off`; `answer` four times (three word for word)
  and `answer_all`; `stub_creation`; `expert`; `is_read`;
  `revoke`/`revoke_keys`.
  Each has a general form that serves all its callers.
- 44 names are defined in more than one test file;
  most are unrelated (`row`, `kept`, `shown`, 18 route handlers named
  `answer`), so a name alone proves nothing.

**Go tests:** 377 test files; 60 pairs of helpers at 88 % or more,
about two thirds of them real copies.

- **Seven fake-Cube starters** (`internal/cubelan` twice,
  `internal/testkit/cubewatch`, `internal/serve`, `cmd/massimo`,
  `internal/cubelan/fakecube` twice),
  differing in options, the greeting's path, what they return,
  and in one a held listener;
  the same lines inline in 20 more test files.
  No general starter exists.
- **Lines to strings:** six copies (`strs`, `lineStrings`, `lines`)
  and one closure; some return nil, some an empty slice.
- **Others:** `settingsFile` three times, `testPair`, `setTemp`,
  `b64`/`mustDecode`, `fileTree`, `failureOf`/`run`,
  `userToken`/`keyWithPassword`, `decodeReboot`/`decodeRestart`.
- **Only alike:** `roomSetpoint`/`setpointLine2`, `wants`/`lacks`,
  `ids`/`eventIDs`: short helpers share the `t.Helper`/`t.Fatal` frame.

Constraints:
`fakecube`'s own tests are in its package and cannot import a starter
that imports `fakecube`; the starter cannot live in `fakecube`'s own code,
which `massimo fakecube` links into the binary;
`testkit` imports no Massimo package, `cubewatch` imports `fakecube` and
`cube`, so a starter there serves every other package.

### The written rule

- `docs/testing.md`, "The authors' rule" and "The kit by pattern",
  the contract's "Tests" bullet, and the shared `lang/go/TESTING.md` §9:
  a flaky test's fix that is a pattern becomes a documented kit helper.
  "No test file copies a helper of the kit" holds for every test;
  nothing says to extend a helper rather than write one.
- The shared `CODE_STYLE.md` §3: "Search before writing a helper."
  It does not say to extend one, nor that a new one needs a reason.
- The shared `lang/ts/TESTING.md` advises copying a helper into new specs:
  against the rule.
- The lists: `docs/testing.md` "The kit" holds `internal/testkit`'s waits,
  not the whole Go kit; `docs/ui-testing.md` section 1 describes 82 of the
  UI kit's helpers by entry, with no index; `sign_in` is in no document.
- The shared guidelines are the owner's repository, pinned by Massimo and
  15 other projects; a change there reaches each at its next pin move.
  A change is released as a version (`changelog.sh cut`, a tag);
  Massimo moves its pin in a `build(guidelines):` commit.

### The guards there are

- `tools/ui-test/idioms/` (a Go test, regexes over each test file):
  seven idioms, each counted per file in a list that may only fall.
  One refuses a test file defining, at any depth, a name of `helpers.py`
  (`kit_names.txt`, empty today); none sees a copy between test files.
- `testkit.ParallelOrListed` (go/ast over each package's test files,
  a name-to-reason map) and `tools/identifiers` (`allowed.txt`, a reason
  per entry; an entry nothing needs fails) are the models for a list with
  reasons.
- A guard can find a copy; it cannot judge a reason.
  The reason is the rule's, read in review.

## Implementation Plan

The plan's own commits go onto `maint/0.18` (D4-A), with no upward merge
for them alone.
Each block is built by a Sonnet sub-agent in a worktree of its own and
read by an Opus sub-agent before it is committed (owner, 2026-12-10);
the session checks the diff and the proof.
Blocks 1 and 3 run side by side, then Block 2, then Blocks 4 to 7 as D5
says.
Each Massimo pull request goes into `maint/0.18`
and is merged by the session once its CI is green (owner, 2026-12-10);
after each merge the session merges `maint/0.18` up into `main`,
adding in that merge what only `main` holds to the kits' list and to the
guards' lists, and the block's part for `main`'s own test files follows
as a pull request into `main`, merged once green.
A block's branch merges `origin/maint/0.18` before its pull request:
AP SteadyTests' pull requests change the same tests.
Session "CommonPasswords" is told of each change that lands,
so that it can merge it into its open pull request where it needs to.
Once Blocks 2 and 3 are merged, session "Fix flaky tests" is told once:
its new helpers then need a line in the kits' list,
and a copy fails the guards.
Once the run is done, every session with edits open is told what moved.

Verification is what compiles and lints, and the guards themselves
(seconds); the suites are CI's:
`gofmt -l .`; `go vet` for linux, windows and darwin;
`python3 -m py_compile` over the changed UI test files;
`go test ./tools/ui-test/idioms/` and the new guards;
`GUIDELINES/shared/tools/check`.
No CHANGELOG bullet: test code, the kits, documents and the pin only;
a block that would touch shipped code stops and asks.

Each block updates the kits' list (Block 2) and the guards' lists
(Block 3) for what it moves.
A helper moved into `helpers.py` takes a name no test file defines at
any depth, or the local ones are renamed:
the idioms guard refuses a test file's name that the kit defines.

### Block 1: The rule in the shared guidelines

In `/home/mdr/projects/mwx-guidelines`, in a worktree of its own,
by that repository's rules:

- `CODE_STYLE.md` §3, beside "Search before writing a helper":
  a helper is extended or updated towards the general case,
  unless thorough reasons speak against it;
  a new helper says why none could be extended, in its comment or commit.
- `lang/go/TESTING.md` §9: from flaky-test fixes to every test helper;
  the kit listed where the project describes its tests,
  a guard where the project has one.
- `lang/ts/TESTING.md`: the advice to copy a helper replaced by its
  extension; `lang/python/TESTING.md`: the same rule in a line.
- Each document's version raised, a CHANGELOG bullet,
  the next minor release cut and pushed with its tag.

**Verification:** that repository's `tools/check`.

### Block 2: The rule and the kits' list in Massimo

- The pin moved to that release (`build(guidelines):`).
- The contract's "Tests" bullet (`GUIDELINES/project/_CONTRACT.md`,
  `AGENTS.md` regenerated): the rule for every helper, the kits named,
  where they are listed.
- `docs/testing.md`: "The authors' rule" for every helper;
  "The kit" from the waits to the whole Go kit
  (`internal/testkit`, `cubewatch`, `storekit`), a line each.
- `docs/ui-testing.md`: an index at the head of section 1,
  every helper and fixture of `helpers.py` and `conftest.py`, a line
  each, with its entry where it has one.
- A test that fails where a list and its kit differ:
  a helper missing, or one listed that is gone.

**Verification:** as above, and the new test.

### Block 3: The guards

- **UI** (`tools/ui-test/idioms/`):
  - an import of a helper, constant or class from another test file,
    counted per file in a list that only falls (108 names today);
  - a copy: two bodies 90 % alike over four lines or more,
    in two test files or a test file and the kit;
    a list of `name file file reason`, an entry nothing needs fails.
  - A name alone is checked against the kit only, as today.
- **Go** (a new guard under `tools/`):
  go/ast over every `_test.go` and the kits;
  a body that is another's word for word (normalised), across packages,
  or a test helper with a kit helper's name;
  the same kind of list with reasons.
- Each list starts with today's copies, its reason naming the block that
  removes it ("before AP TestHelpers, Block 5").
- A failure names the rule and the kits' lists.

**Verification:** as above; each guard fails on a copy planted in a
scratch branch, and passes again without it.

### Block 4: One sign-in

- `sign_in(page, user=None, password=None, *, key=None, wait=…)`
  in `helpers.py`:
  password, or key (`key=True` the owner's);
  the card open first; tickets taken before the submit;
  then the card closed and `started_again`, and by default the room tiles;
  `wait="started"` without the tiles (any page),
  `wait=None` submit only (a refusal, the card under test,
  or a caller's own wait, such as `started_again` with `before=1`
  where a refused ticket is asked again).
  No fixed pause.
- Its callers: the 62 of `sign_in`, `send_key`, the resend file's
  `sign_in_key`, `signed_in_again` and `back`, `sign_in_with_password`,
  and every inline sign-in that only signs in;
  those testing the card stay inline.
- The tests that counted on the fixed second wait for what they check,
  with a wait of the kit.
- Into the kit beside it: `expire`; `sign_off` and the two `across` as
  one; `sessions_of`.
- `test_parts_guard.py`'s `sign_in_key` renamed for what it does
  (the key way chosen).
- Docs: the sign-in's entry in `docs/ui-testing.md` section 1,
  its line in the index.

**Verification:** as above; CI's UI jobs in the four cases,
and a soak run on the branch (`ui-soak.yml`), the pause gone from about
60 places.

### Block 5: The UI near-copies

Into the kit, each in the general form that serves all callers:
`remove_user`; the page starters (`new_page`, `own_page`, `fresh_page`,
`leaving_page`, `start_page`) as one with options;
`answer` and `answer_all`, or `released` where it already serves;
`stub_creation`; `expert`; `is_read`; `revoke` and `revoke_keys`.
Their entries in `docs/ui-testing.md`, their lines in the index.

**Verification:** as Block 4, without the soak.

### Block 6: The helpers test files share

Every helper, constant and class one test file imports from another moves
into `helpers.py` or `conftest.py`:
`test_first_owner.py`'s, `test_server_backups.py`'s, the
`test_password_*` chain, `test_users.py`'s, `test_connect.py`'s and the
rest, merged where two serve one purpose.
The import list reaches zero, or each line left carries its reason.

**Verification:** as Block 5.

### Block 7: The Go copies

- One fake-Cube starter in `internal/testkit/cubewatch`
  (options for one client and a held-dead time; the greeting found from
  the kit), used by the starters and by every inline copy that is the
  same; `fakecube`'s own two stay, listed with their reason.
- One lines-to-strings helper in `cubewatch`; each caller checked for nil
  against an empty slice; `fakecube`'s `lines` stays, listed.
- The other real copies into `internal/testkit` or a `_test.go` file of
  the package both callers share; the ones only alike listed with their
  reason.
  No shipped code changes.

**Verification:** as above, and `go vet` over every package changed;
CI's Go jobs.

## Proposed commit messages

- The plan: `chore(aps): +TestHelpers v1.0`
- Block 1 (shared guidelines):
  `[TASK] A helper is extended towards the general case, not copied`,
  then the release commit `changelog.sh cut` writes
- Block 2: `build(guidelines): Adopt v<x.y.z> of the shared guidelines`;
  `docs(testing): The rule covers every helper, and the kits are listed`
- Block 3:
  `test(ui-test): The idioms guard refuses a helper copied or taken from a test file`;
  `test(helpers): A guard refuses a Go test helper copied across packages`
- Block 4: `test(ui-test): One sign-in in the kit waits for the page's start`
- Block 5: `test(ui-test): The near-copies of helpers are one in the kit`
- Block 6: `test(ui-test): The helpers test files share are the kit's`
- Block 7: `test(testkit): One fake-Cube starter and the Go copies in the kit`

## Change History

- v1.0 (2026-12-10): first revision, from AP SteadyTests' D110-A
  (owner, 2026-12-10); D1 to D3 are SteadyTests.D107 to D109,
  D4 new.
- v1.1 (2026-12-10): by `EXEC++` with D1-C, D2-A, D3-A, D4-A;
  the session merges each pull request once green, and tells session
  "CommonPasswords" and the others; D5 open, one pull request for
  Blocks 4 to 7 or three.
