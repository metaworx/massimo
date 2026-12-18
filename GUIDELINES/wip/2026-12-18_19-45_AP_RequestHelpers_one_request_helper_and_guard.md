# AP RequestHelpers v1.0: One request helper, one guard

## TL;DR

A Go test sends its HTTP requests through one helper of the kit,
and a guard fails a request built by hand that has no reason beside it.

- helper: `callWith` of `internal/server` and its twins
  → one core in `internal/testkit` with five extensions;
  the twins stay as thin wrappers, their call sites unchanged
- sites: 61 in `internal/server`, 20 in other packages → on the core,
  or a `// Built by hand: <reason>` line above
- guard: none → `tools/helpers/requests_test.go`: five forms, all packages,
  no list file
- line: `maint/0.18`, merged upward (D1-A);
  what only `main` has, by a commit on the upward merge's branch
- not here: the other guard candidates (D4-A)
- open: O1 to O3, each with a recommendation
- first act of the build session: commit this plan and its analysis, alone

### Blocks

1. The core request helper in `internal/testkit`, with its five extensions
2. `internal/server`:
   `callWith` and its twins become wrappers on the core
3. `internal/server`:
   the calls in the tests move onto the wrappers or the core, or say why not
4. The other packages: their requests move onto the core, or say why not
5. The guard in `tools/helpers`, with the rule in the contract and the docs
6. On `main`, with the upward merge: what only `main` has

## Discussion

Words used here.
The **core** is the request helper this plan adds to `internal/testkit`.
A **twin** is a helper of a test file that does the job of `callWith` under another name.
A **site** is a place where a test builds a request by hand.
A **form** is one of the five texts that make a site (Analysis,
"What the guard can find").

### What the owner asked for

On 2026-12-18 a new test, `TestProxiedURLNotSetByAViewer`, was first written
without the kit's helper,
although `callWith` of `internal/server` does the job (the merged test uses it).
Its author had copied the sibling tests, and the siblings do both:
`callWith` is on 79 call lines and `http.NewRequest(` on 42 lines (Analysis,
"What was measured").
The owner then asked for:

- a guard that finds a request a test builds by hand where a helper exists;
- the migration of the calls the analysis found, 45 on `main` at the time;
- the classification of every call:
  one that `callWith` fits as it is,
  one that fits after a named extension,
  one that stays by hand;
- a reason, in a comment in the code,
  for every call that cannot or must not be ported;
- the other candidates for a guard, searched by an agent;
- the fix-flow rule of the same day:
  a fix is evaluated against every line that still releases,
  built on the lowest line that has the fault, and merged upward (the contract,
  v1.33.0 on `maint/0.18`; #788).

The analysis
(`GUIDELINES/wip/2026-12-18_18-48_ANALYSIS_RequestHelpers_requests_of_tests.md`)
answers each, with the table of the 45 calls.
It was written before the decisions below;
where it and this plan differ, this plan holds.
On the same day the owner answered the four questions of the gate (D1 to D4)
and asked for this plan with `PLAN+`.
The build is a session of its own, started from this plan.

### What is decided

The owner's, on 2026-12-18; the next is D5.

- **D1-A.**
  The plan, its blocks and the build go on `maint/0.18` and are merged upward,
  as the fix-flow rule says.
  The calls that only `main` has,
  and the docs rows that name what only `main` has,
  are done by a commit on `main`, after the upward merge (Block 6).
  Not taken: on `main` only (D1-B).
- **D2-B.**
  The core gets all five extensions, for the eight calls that need one:
  a stream whose body is not read to the end,
  a goroutine-safe variant,
  a raw mode,
  `testing.TB` in place of `*testing.T`,
  and a Host override.
  Of the eight calls three need a stream, two the goroutine-safe variant,
  and one each the other three.
  Not taken: extend only where two or more calls share the need (D2-A);
  comment all eight calls and extend nothing (D2-C).
- **D3-B.**
  The guard covers the test files of every package under `cmd`, `internal`,
  `packaging` and `tools`, not `internal/server` alone.
  The consequence: the other packages have 8 `http.NewRequest(` lines in 7 files
  (Analysis, "What was measured") and no `callWith`,
  a helper of `internal/server`.
  So the core lives in `internal/testkit`,
  where every package's tests can take it,
  and `callWith` and its twins become thin wrappers on it (O1 asks to confirm that).
  Not taken: `internal/server` alone (D3-A).
- **D4-A.**
  The other guard candidates of the analysis (section 8) are not part of this plan:
  they are a separate plan, begun in a session of its own after a per-line read.
  This plan only says so.
  Not taken: add them here (D4-B).

The letters of D1 to D4 that are named above are fixed:
a new option of one of them takes the next free letter, and none is reused.

### Not this plan's

- **The other candidates**
  (D4-A), from the analysis, not re-measured here:
  `time.Sleep(` without `Scale` (42 lines in 31 files),
  `time.After(` (13 lines),
  `context.WithTimeout(` with a literal (7 to 10 lines),
  and the rest of the analysis' table.
  Each needs a read of its test: "must come" or "must not come".
- **`maint/0.17`** was checked, as the fix-flow rule asks: it has `callWith`,
  34 `http.NewRequest(` lines in 20 files and no `tools/helpers`,
  so there is no guard to keep.
  D1-A puts the work on `maint/0.18`; this plan does not touch `maint/0.17`.
- **The handler-level twins** (`sendFrom`, `sendFromWith`, `serveFrom`,
  `askProof`), which call a handler with a recorder and no server (see O3).
- **A client that does not follow a redirect** (`callback` of `oidc_test.go`),
  which is no extension of D2-B: Block 3 leaves it by hand, with its reason.

## Analysis

The analysis this plan rests on is
`GUIDELINES/wip/2026-12-18_18-48_ANALYSIS_RequestHelpers_requests_of_tests.md`:
the 45 calls with their classes,
the helpers that duplicate `callWith`,
the five forms,
the comments that stay,
and the candidates for other guards.
It was read on `origin/main` before the numbers below were taken again.

### What was measured

Measured on 2026-12-18, with `git grep` over `*_test.go`.
`maint/0.18` is at "merge(security/proxied):
Only a caller with settings sets the proxy's address for the announcement (#787)".
`main` is at "merge(AppPages/Block-16):
The password dialog keeps a wrong password, selected (#785)".
The analysis counted `main` at "merge(UiCleanup/Block-10):
Messages show as a few previews over a pile that counts them by kind (#782)".

| What | The analysis (main) | `maint/0.18` | `main` now |
|------|---------------------|--------------|------------|
| `http.NewRequest(` in `internal/server` | 45 lines, 26 files | 42 lines, 24 files | 45 lines, 26 files |
| `http.NewRequestWithContext(` there | 2 | 2, one file | 2 |
| `http.Get(` there | 18 lines, 8 files | 16 lines, 8 files | 18 lines, 8 files |
| `http.Post(` there | 2 | 1 | 2 |
| `ts.Client().Get(` there | 1 | 0 | 1 |
| `callWith(` there | 97 lines, 20 files | 79 lines, 17 files | 98 lines, 20 files |
| `http.NewRequest(` in other packages | 10 lines, 9 files | 8 lines, 7 files | 9 lines, 8 files |
| the other four forms in other packages | not counted | 12 lines in 8 files, and 2 lines of text | not counted |
| `httptest.NewRequest(` in `internal/server` | 25 lines, 17 files | 15 lines, 9 files | 25 lines, 17 files |

What the numbers say:

- The three calls that only `main` has are
  `app_link_api_test.go` (`TestAppLinkNotOfAProxiedRequest`) and `ca_api_test.go`
  (`getCA` and `TestCACertificateNotThroughAProxy`).
  So the 45 calls of the analysis are 42 on `maint/0.18`.
  The classes of the analysis' table minus those three rows are A 31,
  B 8 and C 3: 16 sit in package-level helpers (10 A, 3 B, 3 C),
  26 in test bodies (21 A, 5 B).
  Each row is found again by its function, since the lines moved.
- Two helpers of the analysis' table are `main`'s:
  `getCA` is only on `main`,
  and `openCubeStream` is `main`'s name of `openStreamAt` of `stream_admit_test.go`.
- The forms outside `internal/server` on `maint/0.18` are 20 sites in 12 files
  (8 `http.NewRequest(`, 5 `http.Post(`, 7 `http.Get(`), and 2 more lines,
  `http.Get(url)` in strings of `tools/helpers/refused_test.go`,
  which a text search finds and a parse does not.
  The analysis' "10 in 9 files" could not be reproduced:
  it is 8 in 7 on this line and 9 in 8 on `main`.
- `callWith` is on 79 call lines here, not 97.
  The wrappers' call lines on this line: `callAPI` 825, `getJSON` 239, `do` 232,
  `callWith` 79, `askedWith` 41, `postBackup` 30, `send` 22, `sendWith` 21,
  `postCode` 19 and the rest, about 1,500 in all (regex counts of `name(`;
  `do` and `call` may count a little over).
- Taken from the analysis without being counted again:
  the class of each of the 42 calls, the eleven comments of its section 6,
  what an empty `Bearer ` does to the server (the lockout and `?token=`),
  and the table of the other candidates.

Lines checked, for the pull requests' text:
`main` (45 `http.NewRequest(` lines, `callWith`, the guards of `tools/helpers`),
`maint/0.18` (42, the same),
`maint/0.17` (34, no `tools/helpers`).

### What the guard can find

It finds a text, read from a parse of each test file,
the way `refused_test.go` reads one.
The five forms:

- `http.NewRequest(`
- `http.NewRequestWithContext(`
- `http.Get(`
- `http.Post(`
- `<x>.Client().Get(`

(`http.Head(`, `http.PostForm(` and `http.DefaultClient.Get(` are none today.)
It reads every `_test.go` file of `cmd`, `internal`, `packaging` and `tools`,
every build tag, as the other guards of `tools/helpers` do,
and the local name of the `net/http` import, so that an alias is found.
A form in a string or a comment is no site:
the guard's own fixtures and the two lines of `refused_test.go` would be sites
in a text search.
It fails a site with no `// Built by hand: <reason>` comment on the line directly above,
a reason being text after the colon.
The core's own files, `internal/testkit/request*.go`, are the one exception.

It cannot tell whether a reason is true, and review reads it.
It cannot find a request built another way,
such as a `url.URL` and a `Transport`,
nor `client.Get(` on a client of the test's own (`callback` of `oidc_test.go`
and `tls_test.go` of `internal/serve` are two).
It does not fail a `Built by hand:` comment that has gone stale above a line
that is no site.
There is no list file:
the comment is the allowance, where `refused.txt` is the list of its guard.

### The default of `callWith` stays

`callWith` always sends `Authorization: Bearer <token>`,
and an empty token sends `Bearer ` (the word and a space).
The server counts that as a guess toward the lockout,
and on an event stream it then skips `?ticket=` and `?token=`.
`TestRequestsWithoutTokenAreNotCounted` (`auth_test.go`) is about that header,
and the tests of the key proofs use `{"Authorization": ""}` to send none.
So the default cannot change:
79 call lines on `maint/0.18` (98 on `main`) rest on it.
A call that meant "no token" and went through `callWith` needs `{"Authorization": ""}`,
or the core's none mode;
the analysis marks those calls with a dagger.
`callWith` also adds `Content-Type: application/json`;
the one reader of a request's content type is `restore_api.go` (`isYAML`),
and the analysis marks the calls where that matters with a double dagger.
The wrappers keep their own defaults, so neither mark arises for them.

## Implementation Plan

A session of its own builds the plan, starting with Block 1,
after its first act below.
It works on `maint/0.18` and its own branches off it;
local `go test` runs at `nice -n 10`,
and the whole suite is CI's, as the contract says.

**First act, before any project write (`/AGENTS.md` §5.1):**

- check this plan and its analysis in a scratch clone of the commit,
  with `GUIDELINES/shared/tools/check-plans.sh`,
  `check-citations.sh` and the reflow check;
- commit both in one `[UPDATE] APs:` commit of their own on `maint/0.18`,
  in the project's spelling `chore(aps): +RequestHelpers v1.0, with its analysis`,
  and push it alone, so that the plan is known to exist;
  its later revisions and NOTEs go with the code.

**Pull requests:**
one into `maint/0.18` for Block 1, one for Blocks 2 to 4 and one for Block 5,
in that order, each waiting for the one before it;
each titled `merge(RequestHelpers/Block-<n>): <headline>`,
its text in commit form, its tables in a comment.
Each is merged upward into `main`, on a branch of its own,
once the owner has merged it; Block 6 rides in the upward merge of Block 5's.
There is no CHANGELOG fragment: tests, the kit,
`tools` and `docs` are not shipped paths.

### Block 1: The core request helper in `internal/testkit`, with its five extensions

D2-B, D3-B; O1 first.
Read first: `internal/server/commands_test.go` (`callWith`),
`capabilities_test.go` (`callAPI`), `auth_test.go` (`send`, `ticketForWith`),
`crossorigin_test.go` (`sendWith`), `cubes_race_test.go`,
`update_api_test.go` and `users_api_test.go` (the three calls that need an extension),
`logcursor_test.go` (`logCursor.page`);
`internal/testkit/held.go` (`HoldRequest`,
a kit helper that sends a request) and `failure.go` (`FailureOf`,
the recording `testing.TB`); `docs/testing.md`, "Which helper do I need?",
"The requests of a server test" and "The kit"; `tools/helpers/kitlist_test.go`.

- **The core:**
  a new file `internal/testkit/request.go`, and its tests in `request_test.go`.
  Its name and shape are the block's proposal, settled in review;
  `testkit.Request` is a working name here.
  It takes a `testing.TB` and a base URL as a string,
  so that a package with no `httptest.Server` can use it,
  and it sends with `http.DefaultClient`.
  Its defaults are `callWith`'s:
  `Authorization: Bearer <token>` always, an empty token sending `Bearer `,
  `Content-Type: application/json`,
  the test's headers set after both and so over them,
  the whole body read, a transport error failing the test.
  The default of `callWith` cannot change (Analysis,
  "The default of `callWith` stays").
- **The five extensions**, as five switches of the core, not five helpers:

| # | Extension | Calls it serves | What its test shows |
|---|-----------|-----------------|---------------------|
| 1 | a stream whose body is not read to the end: headers only, a context (5 s, scaled), the body closed as `send` closes it; a second form hands the open body on | `send` (`auth_test.go`), `callAPI`'s 200 `/events`, the two stream calls of `server_test.go` and `ui_test.go`; with the open body `readStreamFrom` and `openStreamAt` | a server whose stream never ends: the call returns with the headers, the body unread |
| 2 | a goroutine-safe variant: returns the error, never calls `t.Fatal` | `cubes_race_test.go`, `update_api_test.go`, and a probe that expects no answer | a recording `testing.TB`: no failure, the error returned |
| 3 | a raw mode: no default `Authorization` and no default `Content-Type`, and a none token that sends no `Authorization` but keeps the content type | `sendWith` (`crossorigin_test.go`), `do`, `rawRequest`, `postBackup` | the server sees neither header |
| 4 | `testing.TB` in place of `*testing.T` | `logCursor.page` | a recording `testing.TB` (`testkit.FailureOf`) takes the failure |
| 5 | a Host override, which sets `req.Host` | the host of the request in `users_api_test.go` | the server sees the host; a `Host` key in the headers map does not change it |

- The Host case is proved once in CI:
  the Go client ignores a `Host` key of the headers map, and sends `req.Host`;
  this is from the `net/http` documentation and was not run.
  The block's test sets both and has the server say what it saw;
  its pull request's green CI is the proof.
- The tests, a table test of the core with a case for each:
  an empty token sends `Bearer ` as `callWith` does today;
  a none token sends no `Authorization`; the headers set over the defaults;
  the Host override reaches the server;
  the goroutine-safe variant returns an error and does not fail the recording
  `testing.TB`; a headers-only call leaves the body unread;
  the `testing.TB` variant takes a recording `testing.TB`.
  The kit's tests run on the Windows and macOS jobs as well (`GUIDELINES/project/CI.md`),
  so they use a loopback `httptest` server and nothing else.
- The core's name must not fold to a twin's name with the same parameter and result types,
  or the copy guard of `tools/helpers` (`allowed.txt`) fires.
- **Docs:**
  every exported name has its row in "The kit" (`TestKitListed` fails without it),
  a row of "Which helper do I need?" says "a request to a server a test started,
  in any package: a token, an empty one or none, headers, a body, a Host,
  a stream's headers" and names the core,
  and "The requests of a server test" says that `callWith` and its twins sit on it.

**Verification:**
the core's table test passes on Linux, and on Windows and macOS on CI;
`go test -count=1 ./internal/testkit ./tools/helpers` passes (the kit list is true);
`go vet ./internal/testkit`;
the Host case is green in the pull request's CI.

### Block 2: `internal/server`: `callWith` and its twins become wrappers on the core

D2-B, D3-B.
Read first: the table of the twins in the analysis, section 3,
and the helpers' files.

Each helper below keeps its file, its signature and its defaults,
so that its call sites, about 1,500 lines, stay as they are.
Its body becomes a call of the core with the defaults the helper had.

| Helper | Is | The core is asked for |
|--------|----|-----------------------|
| `callWith` | the base | the defaults |
| `callAPI` | `capabilities_test.go` | a token only where it is not empty, a content type only with a body; the status and the text; a 200 `/events` answer's body not read (extension 1) |
| `getJSON` | `server_test.go` | GET, a token where given, the 200 decoded |
| `do`, `rawRequest`, `postBackup`, `putProgram`, `call` | `config_api_test.go`, `errcodes_test.go`, `restore_api_test.go`, `etag_test.go`, `update_api_test.go` | raw mode (extension 3), the content type each had |
| `sendWith` | `crossorigin_test.go` | raw mode, headers only the test's |
| `lanCall`, `postCode`, `finish`, `ticketForWith` | `newbox_test.go`, `revoke_code_test.go`, `oidc_test.go`, `auth_test.go` | each one's fixed header or path, over the defaults |
| `logCursor.page` | `logcursor_test.go` | the `testing.TB` variant (extension 4) |
| `send` | `auth_test.go` | headers only (extension 1) |
| `readStreamFrom`, `openStreamAt` | `resume_test.go`, `stream_admit_test.go` | the open body handed on (extension 1), where it fits; else a `// Built by hand:` line |

`askedWith` already sits on `callWith`.
`getCA` and `openCubeStream` are `main`'s, and are Block 6's.
A helper that cannot sit on the core gets the `// Built by hand: <reason>` line
above its request (O2).

- **Docs:**
  the table of "The requests of a server test" says,
  where a helper is built on the core, that it is, and what it keeps of its own.

**Verification:**
for each wrapper, a scratch comparison,
not committed (`GUIDELINES/temp/requesthelpers/`):
the old body and the new send the same method, URL,
headers and body to a recording handler, the headers compared as a sorted list;
the restore tests, which read the content type, and the lockout tests,
which read an empty `Bearer `, run focused; `go vet ./internal/server`.

### Block 3: `internal/server`: the calls in the tests move onto the wrappers or the core, or say why not

D2-B.
The calls of the table, in test bodies: 26 on `maint/0.18` (21 A, 5 B),
and the other forms: `http.NewRequestWithContext(` 2 (one in `send`, Block 2's),
`http.Get(` 16 lines in 8 files, `http.Post(` 1.
Re-count at the block's start.

- A call that fits `callWith` or a wrapper moves to it,
  with the marks of the analysis:
  where the call sent no `Authorization`, it sends none after the move
  (`{"Authorization": ""}` or the core's none mode),
  and where the test is about the header, it says so.
- The eight calls that needed an extension take it:
  `server_test.go` and `ui_test.go` (headers only),
  `cubes_race_test.go` and `update_api_test.go` (goroutine-safe)
  and `users_api_test.go` (the Host override) in this block;
  `capabilities_test.go`, `crossorigin_test.go` and `logcursor_test.go`
  were done through their helpers in Block 2.
- The `http.Get(` and `http.Post(` sites are read one by one:
  a public route read with no token goes through the core's none mode or `do`;
  a site whose point is the client's own, such as a redirect, stays.
- `callback` of `oidc_test.go` needs a client that does not follow a redirect,
  which none of the five extensions gives (D2-B).
  It stays by hand and gets the `// Built by hand:` line, though its call,
  `client.Get`, is no form the guard reads.
  A sixth extension, a client of the core's own, would move it,
  and is not part of this plan.
- Every call that cannot or must not move gets its reason in a
  `// Built by hand: <reason>` line, on the line above, true in one sentence.
  The analysis proposed eleven such comments,
  for the three C and the eight B calls;
  with the five extensions the aim is none of them.
  What stays is the no-redirect client,
  and any stream call the open-body form did not fit.
- The classification of the calls other than the 42, A, B or C,
  goes in the pull request's comment.
- **Docs:**
  none of its own: the core's rows are Block 1's, the guard's are Block 5's.

**Verification:**
the tests of the files touched run focused;
every call that sent no token is listed in the pull request's comment with the
way it sends none;
`git grep` of the five forms in `internal/server/*_test.go` lists only sites
that carry a `// Built by hand:` line; `go vet ./internal/server`.

### Block 4: The other packages: their requests move onto the core, or say why not

D3-B.
Read first: each file below, and what its probe is for.
The sites on `maint/0.18`: 20 in 12 files:
`cmd/massimo` (`reload_test.go`, `restart_test.go`, `serve_stop_test.go`,
`serve_stop_windows_test.go`, `update_helper_windows_test.go`),
`internal/serve` (`serve_test.go`, `setup_test.go`, `tls_test.go`),
`internal/cubelan/fakecube` (`apply_test.go`, `reset_test.go`),
`internal/serverbackup/s3_test.go` and `internal/testkit/stream_test.go`.
Re-count at the block's start.

- Most are probes of a port a process or a test server holds,
  with a URL built from its address.
  The core takes a base URL as a string, so they fit;
  a probe that expects a refusal or a timeout takes the variant that returns the error.
- A site that needs a client of its own (a TLS client, a `Transport`,
  no redirects) stays by hand, with its `// Built by hand: <reason>` line.
- The two Windows-only files do not build on Linux:
  they are vetted by cross-compile, `GOOS=windows go vet ./cmd/massimo`.
- **Docs:**
  none of its own.

**Verification:**
the tests of the files touched run focused;
`GOOS=windows go vet ./cmd/massimo` and `go vet` of each package touched;
`git grep` of the five forms in the other packages lists only sites with a
`Built by hand:` line,
and the two lines of text in `tools/helpers/refused_test.go`.

### Block 5: The guard in `tools/helpers`, with the rule in the contract and the docs

D3-B; O2 and O3 first.
Read first: `tools/helpers/refused_test.go` and `refused.txt` (the form),
`helpers_test.go` (`sourceDirs`, `skippedDir`),
`kitlist_test.go`, `doc.go`.

- **`tools/helpers/requests_test.go`**, in the form of `refused_test.go`:
  a walk over `sourceDirs`, a parse of each `_test.go` file with its comments,
  the five forms found as calls (Analysis, "What the guard can find"),
  a check of the comment group that ends on the line directly above the site:
  it must start with `Built by hand:` and say a reason after the colon.
  Its failure names the file and line, the form,
  the core by its name, and `docs/testing.md`, "Which helper do I need?",
  and shows the line to write: `// Built by hand: <reason>`.
  The core's own files, `internal/testkit/request*.go`, are skipped.
- **Its own tests**, on fixture text, as `TestHandMadeRefusedFinds` does:
  each of the five forms with no comment is found;
  with the comment directly above, not; a comment two lines above, found;
  a comment with no reason after the colon, found;
  a trailing comment on the site's line, found (O2-A);
  a reason wrapped on a second line, directly above, not;
  a form in a string or in a comment, not; `httptest.NewRequest(` not (O3-A);
  an alias of `net/http` with a form, found;
  `client.Get(` on a client of the test's own, not (the limit,
  said in the test).
- A scratch run at the block's start finds exactly the sites that carry no comment: none.
- **Docs, with the guard:**
  `tools/helpers/doc.go` names it; `docs/testing.md`, "The guards and the soak",
  gets its row,
  "The authors' rule" its bullet (no request by hand where a helper exists),
  and "Still written by hand" the bullet of the exception:
  a request stays by hand only with its `// Built by hand:` reason;
  the contract's "Tests" bullet (`GUIDELINES/project/_CONTRACT.md`,
  then `sync-docs.sh` for `AGENTS.md` and `GUIDELINES/README.md`) names the
  guard beside the other two;
  the versions of the contract and of `GUIDELINES/project/CI.md` rise where
  `GUIDELINES/shared/tools/check` asks.
  The coordinating session's memory line on reading the kit before a test is left to it:
  the block's gate names the guard, so that the line can.

**Verification:**
`go test -count=1 ./tools/helpers` passes on the tree and fails on a scratch
site with no comment; the guard's own tests pass;
`GUIDELINES/shared/tools/check` is clean; the guard's run time is reported.

### Block 6: On `main`, with the upward merge: what only `main` has

D1-A.
Built on the branch of the upward merge that carries Block 5,
after the merge commit, and merged with it:
`main`'s guard would run on `main`'s own sites otherwise, and fail.
The owner's wording, "a commit on `main` after the upward merge", is read so.

- The upward merge: conflicts are expected in `docs/testing.md` and in the title
  lines of the contract and `GUIDELINES/project/CI.md` (take `main`'s higher version once,
  and raise it where the merge changes the text).
- The calls only `main` has, the three of the analysis at the time,
  `TestAppLinkNotOfAProxiedRequest`,
  `getCA` and `TestCACertificateNotThroughAProxy`, and `openCubeStream`,
  `main`'s name of the stream helper: moved as Blocks 2 and 3 moved the others.
  The guard run on the merged tree names every site left,
  the other forms among them (`second_test.go`, `server_test.go`, `ui_test.go`,
  `internal/serve/port_test.go`,
  `internal/serve/proof_test.go` at the last count).
- **Docs:**
  the rows of "Which helper do I need?" that name what only `main` has:
  the axe run, the animations, the media setting, the count after events.
  The session that built the lookup page (#788) saved them as a diff:
  ask the coordinating session for it.
- **The plan's retirement,** where all its work is done:
  a separate last commit of this branch's pull request,
  offered at the gate and made only on the owner's word,
  with the analysis offered for the owner to decide (`GUIDELINES/shared/COMMIT.md` §6).
  `maint/0.18` still holds the plan's files afterwards;
  a later upward merge keeps `main`'s deletion,
  since that line no longer changes them.

**Verification:**
`go test -count=1 ./tools/helpers` passes on the merge branch;
the pull request's CI is green;
`git grep` of the five forms across all test files lists only sites with their comments.

### Before the retirement

- O1 to O3 are settled.
- The analysis goes with the plan, or is kept or moved,
  as the owner decides at the retirement.
- The roadmap has no item for this plan.
- The other guard candidates (D4-A) are left to a plan of their own
  and do not hold the retirement.

## Open points

Each has options, the recommended one first, and a reason.
None has a decision number yet.

- **O1: the core's home.**
  Needed before Block 1.
  - **A (recommended).**
    `internal/testkit`: D3-B has the guard cover every package,
    and a request helper in `internal/server` cannot be taken by a test in `cmd`
    or `internal/serve`.
  - **B.**
    `internal/server` only, with the other packages' 20 sites each commented:
    their reasons would be "no helper can be reached", which is no reason.
- **O2: the comment's form.**
  Needed before Block 3.
  - **A (recommended).**
    `// Built by hand: <reason>` on the line above:
    `gofmt` leaves it, the parse sees it as the comment group above,
    and a reason of two lines wraps.
  - **B.**
    A trailing comment on the site's line: shorter,
    but `gofmt` aligns trailing comments and a long reason runs off the line.
- **O3: whether the guard covers `httptest.NewRequest(` too.**
  Needed before Block 5.
  It builds a request for a handler with a recorder, and no server.
  There are 15 lines in 9 files in `internal/server` on `maint/0.18` and 25 in
  17 on `main`.
  - **A (recommended).**
    No: it is another job, with its own helpers (`sendFrom`, `sendFromWith`,
    `serveFrom`), and the owner's list is five forms.
  - **B.**
    Yes: it would need a helper for the handler level first.

## Proposed commit messages

- The plan: `chore(aps): +RequestHelpers v1.0, with its analysis`
- Block 1:
  `test(testkit/request): One request helper takes a token, headers, a Host and a stream`
- Block 2:
  `test(server/request): callWith and its twins send through the kit's request helper`
- Block 3:
  `test(server/request): A test sends its request through a helper, or says why by hand`
- Block 4:
  `test(request/others): The other packages' tests send through the helper, or say why`
- Block 5: `test(helpers): A request built by hand without its reason fails the guard`
- Block 6: `test(server/request): The calls and docs only main had follow the helper`

Pull request titles: `merge(RequestHelpers/Block-<n>): <headline>`.
Each message cites `AP RequestHelpers v1.0, Block <n>`,
a merge or a fix included.

## Change History

- v1.0 (2026-12-18): first revision, by `PLAN+`,
  on the analysis of 2026-12-18 and the owner's answers of that day:
  D1-A, D2-B, D3-B and D4-A taken;
  O1 to O3 open, each with a recommendation.
  The analysis' numbers were counted again on `maint/0.18` and `main` (Analysis,
  "What was measured"):
  42 calls in `internal/server` on `maint/0.18` where the analysis had 45 on `main`,
  and 8 `http.NewRequest(` lines in other packages where it had 10.
  The build session starts with Block 1, after its first act.
