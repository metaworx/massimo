# ANALYSIS RequestHelpers: the hand-built requests of the Go tests, and a guard

The analysis AP RequestHelpers v1.0 rests on: a copy of the one of 2026-12-18
that the session "Fix flaky tests" wrote for the owner.
Numbers counted again on 2026-12-18 are in the table under this line;
the text after the table is as written, a hash in its first lines excepted
(replaced by the commit's summary line).

**Re-measured on 2026-12-18,** where a number differs,
at the tip of `maint/0.18` ("merge(security/proxied):
Only a caller with settings sets the proxy's address for the announcement
(#787)") and of `main` ("merge(AppPages/Block-16):
The password dialog keeps a wrong password, selected (#785)"):

| What (section) | As written | `maint/0.18` | `main` now |
|----------------|------------|--------------|------------|
| `http.NewRequest(` in `internal/server` (1, 2) | 45 lines, 26 files | 42 lines, 24 files | 45 lines, 26 files |
| `callWith` call lines (1) | 97 lines, 20 files | 79 lines, 17 files | 98 lines, 20 files |
| `http.Get(` (5) | 18 lines, 8 files | 16 lines, 8 files | 18 lines, 8 files |
| `http.Post(` (5) | 2 | 1 (`login_test.go`) | 2 |
| `ts.Client().Get(` (5) | 1 | 0 | 1 |
| `http.NewRequest(` outside `internal/server` (7, 8) | 10 lines, 9 files | 8 lines, 7 files | 9 lines, 8 files |
| `httptest.NewRequest(` in `internal/server` (3) | 25 lines, 17 files | 15 lines, 9 files | 25 lines, 17 files |
| the 45 calls (4) | A 34, B 8, C 3 | 42 calls: A 31, B 8, C 3 | 45 |
| helpers of the table (3, 4) | `getCA`, `openCubeStream` | neither: `getCA` is `main`'s, and `openStreamAt` is `openCubeStream` of `main` | both |

The three rows that only `main` has are `app_link_api_test.go:75`,
`ca_api_test.go:24` and `ca_api_test.go:130`.
The other numbers and the table of section 8 are as written,
not counted again.

2026-12-18, session "Fix flaky tests".
Read-only findings; nothing is changed.
Counts are from `git grep` on origin/main ("merge(UiCleanup/Block-10):
Messages show as a few previews over a pile that counts them by kind (#782)")
unless a line says another line.
The 45 calls were classified by a Sonnet agent that read every call and its test;
I re-read the helper, three of the three C rows and four A rows.

## 1. What started it

`TestProxiedURLNotSetByAViewer` built its request by hand although `callWith` exists.
Its author copied the sibling tests,
and the siblings do both (this is the point):
`callWith` is on 97 lines in 20 files,
`http.NewRequest(` on 45 lines in 26 files.
`docs/testing.md` does not name `callWith` (the docs PR in
`claude/steady-test-lookup-018` adds it).

## 2. The lines

| Line | `http.NewRequest(` lines | files | `callWith` defined | `tools/helpers` guard |
|------|-------------------------|-------|--------------------|-----------------------|
| main | 45 | 26 | yes | yes |
| maint/0.18 | 42 | 24 | yes | yes |
| maint/0.17 | 34 | — | yes | no (no `tools/helpers`) |

A migration on maint/0.18 and then upward:
the two lines forked on 2026-12-16 (the last upward merge).
Of the 24 test files with calls on maint/0.18, 10 changed on main since;
none changed on maint/0.18; no server test file changed on both sides.
A conflict needs the same hunk, so it is unlikely but not excluded.
The 3 calls only main has are migrated by a commit on main after the upward merge.

## 3. `callWith` and the helpers that duplicate it

`callWith(t, ts, method, path, token, body, headers) (*http.Response, string)`
(`internal/server/commands_test.go:27`):
always sets `Authorization: Bearer <token>` and `Content-Type: application/json`,
then applies the headers map (which overrides both); `http.DefaultClient`;
`t.Fatal` on a transport error; reads the whole body.

**An empty token is not "no token":**
it sends `Bearer ` (the word and a space).
The server counts that as a guess toward the lockout,
and on a stream it skips `?ticket=` and `?token=`.
`auth_test.go:256` (`TestRequestsWithoutTokenAreNotCounted`) is about exactly that header,
and three tests use `{"Authorization": ""}` as the way to send none
(`key_from_test.go:293`, `:413`, `keyproof_test.go:594`).
So callWith's default cannot change: 97 call lines rest on it.

Helpers of the package that do the same job under another name (counts are regex counts):

| Helper | file:line | call lines (files) | what is different from callWith |
|--------|-----------|--------------------|---------------------------------|
| `callAPI` | capabilities_test.go:131 | 971 (81) | Authorization only for a non-empty token; Content-Type only with a body; returns the status; does not read a 200 `/events` body |
| `getJSON` | server_test.go:26 | 274 (76) | GET, optional token, decodes on 200 |
| `do` | config_api_test.go:33 | 246 (32) | no token, no Content-Type, decodes a JSON map |
| `askedWith` | asks_test.go:63 | 45 (5) | sits on top of callWith |
| `call` | update_api_test.go:77 | 36 (1) | `/api/v1/update` with `{}` |
| `postBackup` | restore_api_test.go:84 | 29 (3) | POST, content type given, no token |
| `send` | auth_test.go:86 | 22 (4) | 5 s context, closes the body after the headers: the stream-safe sender |
| `sendWith` | crossorigin_test.go:17 | 20 (4) | headers only, no token, no Content-Type (a cross-site fetch) |
| `postCode` | revoke_code_test.go:28 | 18 (4) | POST /tokens/revoke, returns headers |
| `putProgram` | etag_test.go:40 | 8 (2) | PUT at a full URL with If-Match |
| `finish` | oidc_test.go:172 | 8 (5) | POST OIDC finish |
| `ticketForWith` | auth_test.go:109 | 5 (4) | POST stream ticket (`ticketFor` wraps it, 11) |
| `getCA` | ca_api_test.go:22 | 5 (1) | GET /ca.crt |
| `rawRequest` | errcodes_test.go:420 | 3 (1) | like `do`, raw body |
| `lanCall` | newbox_test.go:72 | 2 (1) | fixed X-Forwarded-For |
| `logCursor.page` | logcursor_test.go:156 | 2 | takes `testing.TB` |
| `readStreamFrom`, `openCubeStream` | resume_test.go:38, stream_admit_test.go:59 | 2, 3 | the stream's body kept open as a watch (wrappers: readStream 7, readStreamURL 3, openStreamAt and others) |

Handler-level twins (`sendFrom`, `sendFromWith`, `serveFrom`, `askProof`;
recorder, no server) are out of scope.
`httptest.NewRequest(`: 25 lines in 17 files, also out of scope.

## 4. The 45 calls

**A = 34, B = 8, C = 3.**
17 of the 45 sit inside package-level helpers (11 A, 3 B, 3 C);
28 are in test bodies (23 A, 5 B).
A = callWith (or its wrapper) fits as it is; B = fits after a named extension;
C = stays by hand. † = an empty token sends `Bearer `;
the migrated call needs `{"Authorization": ""}` where the test is about no
token. ‡ = callWith adds `Content-Type: application/json`;
the only reader of the request's content type is `restore_api.go:366`
(`isYAML(ct)` or a first byte other than `{`).

| file:line | in | what the call does | class | note |
|-----------|----|--------------------|-------|------|
| app_link_api_test.go:75 | TestAppLinkNotOfAProxiedRequest | GET app-link as viewer with X-Forwarded-* | A | headers map; ‡ |
| auth_test.go:111 | ticketForWith (helper) | POST stream ticket, bearer and headers | A | |
| auth_test.go:256 | TestRequestsWithoutTokenAreNotCounted (closure) | GET cubes with an empty `Bearer ` | A | `callWith(…, "", …)` sends exactly that |
| ca_api_test.go:24 | getCA (helper) | GET /ca.crt with header pairs | A | pairs to map; public route |
| ca_api_test.go:130 | TestCACertificateNotThroughAProxy | GET system, bearer, X-Forwarded-Proto | A | |
| capabilities_test.go:137 | callAPI (helper) | method, path, token, body; skips a 200 `/events` body | B | stream not read to the end; † for its callers |
| commands_test.go:29 | callWith (helper) | callWith itself | C | the helper |
| commands_test.go:451 | TestReplayOfADroppedCommand | PUT setpoint, bearer, Idempotency-Key | A | |
| config_api_test.go:35 | do (helper) | no token, decodes JSON | A | † for callers; ‡ |
| crossorigin_test.go:19 | sendWith (helper) | no Authorization, no Content-Type, a cross-site fetch | B | raw mode (could be A with ‡) |
| cubes_race_test.go:121 | TestSerialLearnedWhileRead | four goroutines PUT, ignore errors | B | goroutine-safe variant (no `t.Fatal`) |
| errcodes_passed_test.go:270 | TestKeptErrorsAcrossARestart (closure) | PUT setpoint on two servers | A | pass `first.ts`, `second.ts` |
| errcodes_test.go:422 | rawRequest (helper) | no token, raw status and body | A | † for callers; ‡ |
| etag_test.go:42 | putProgram (helper) | PUT at a full URL, optional If-Match | A | helper takes ts and path instead |
| hidden_test.go:55 | TestHiddenDevicesInvisible | PUT setpoint or lock, expects 404 | A | open server |
| logcursor_test.go:158 | logCursor.page (helper) | GET log page, optional token | B | `testing.TB` (a recording TB via `testkit.FailureOf`) |
| newbox_test.go:74 | lanCall (helper) | X-Forwarded-For of a private LAN address, optional token | A | † needed (line 182 expects 401 with token "") |
| oidc_test.go:178 | finish (helper) | POST OIDC finish | A | public route |
| proxied_test.go:126 | TestSystemBehindAProxy (closure) | GET system, bearer, four X-Forwarded-* | A | inside a Within poll, same goroutine |
| proxied_test.go:175 | TestProxiedURL (closure) | GET, optional token, forwarded headers | A | anonymous call is on a public route |
| restore_api_test.go:86 | postBackup (helper) | POST bytes, no token | A | † for callers; ‡ |
| resume_test.go:40 | readStreamFrom (helper) | GET event stream, body kept as a watch | C | stream held open |
| revoke_code_test.go:30 | postCode (helper) | POST /tokens/revoke, X-Forwarded-For | A | public route |
| revoke_code_test.go:406 | TestRevokeCodeAtFirstUse (closure) | GET /me, bearer, X-Forwarded-For | A | |
| server_test.go:28 | getJSON (helper) | GET, optional token, decodes | A | † for callers; ‡ |
| server_test.go:99 | TestServerReadsAndSetpoints (loop of 2) | PUT setpoint on device and room | A | open server |
| server_test.go:116 | TestServerReadsAndSetpoints | PUT lock | A | |
| server_test.go:135 | TestServerReadsAndSetpoints (loop of 2) | DELETE rooms 6 and 42, expects 409 and 404 | A | |
| server_test.go:149 | TestServerReadsAndSetpoints | DELETE empty room 7, expects 200 | A | |
| server_test.go:156 | TestServerReadsAndSetpoints | PUT setpoint with unknown mode, expects 400 | A | |
| server_test.go:383 | TestHSTSAndHealthzTLS (closure) | GET /healthz or API, HSTS header | A | |
| server_test.go:453 | TestLockoutBehindProxy (closure) | GET cubes, X-Forwarded-For, bearer | A | |
| server_test.go:479 | TestLockoutBehindProxy | GET /events, bearer; headers only | B | existing `send` fits |
| serverbackups_test.go:520 | TestServerBackupAPI | GET file, then again with Range | A | two callWith calls |
| serverbackups_test.go:548 | TestServerBackupAPI | POST zip upload | A | headers override Content-Type |
| serverbackups_test.go:628 | TestServerBackupUploadOtherFile | same upload, expects 422 | A | |
| serverbackups_test.go:663 | TestServerBackupUploadOtherFile (closure) | GET file, optional Range | A | |
| stream_admit_test.go:61 | openCubeStream (helper) | GET event stream, body kept | C | stream held open |
| system_api_test.go:31 | TestGetSystem (closure) | GET system, optional X-Forwarded-For | A | |
| ui_test.go:199 | TestUIServed | GET UI file with If-None-Match, twice | A | public route |
| ui_test.go:226 | TestUIServed | GET events?token=secret, 2 s context | B | existing `send` fits; † needed (an empty Bearer makes the server ignore `?token=`) |
| ui_test.go:237 | TestUIServed | GET events?token=wrong, expects 401 | A | † needed, else the test passes for the wrong reason |
| update_api_test.go:79 | call (helper) | `/api/v1/update` with `{}` | A | † for callers; ‡ |
| update_api_test.go:526 | TestUpdatePostsOneAtATime | two goroutines POST, `t.Error` | B | goroutine-safe variant |
| users_api_test.go:1606 | TestUsersPasswordNames (closure) | method and path, bearer, Host override | B | `req.Host`; the client ignores a Host key in the map (net/http documentation, not run) |

**B extensions (8 calls):**
stream not read to the end 3 (two already fit `send`); goroutine-safe variant 2;
raw mode 1; `testing.TB` 1; Host override 1.
Not needed by any: a cookie, a client without redirects, multipart,
an own timeout.

## 5. What the pattern misses

The guard's obvious text, `http.NewRequest(`,
misses other hand-built requests to a test server in the same package:
`http.NewRequestWithContext(` 2 (auth_test.go:90 inside `send`, :449),
`http.Get(` 18 lines in 8 files, `http.Post(` 2 (login_test.go:154,
second_test.go:164), `ts.Client().Get` 1 (server_test.go:339),
and a client that does not follow redirects (oidc_test.go:154-155;
a real extension).
Not read: whether each of those has a helper that fits.

## 6. The comments that stay in the code (owner's rule, 2026-12-18)

A call that cannot or must not go onto callWith gets one line above it,
`// Built by hand: <reason>`.
The classifier proposes 11 (3 for C, 8 for B);
they drop when the extension exists or when `send` is used.

| file:line | comment |
|-----------|---------|
| commands_test.go:29 | Built by hand: this is callWith's own request, the one every other call here goes through. |
| resume_test.go:40 | Built by hand: the event stream's body is handed to a watch that reads it as it comes, and callWith reads to the end. |
| stream_admit_test.go:61 | Built by hand: the stream stays open and its body goes to a watch, but callWith would wait for the body to end. |
| capabilities_test.go:137 | Built by hand: the body of a 200 event stream is not read, and callWith would wait for it to end. |
| crossorigin_test.go:19 | Built by hand: it sends no Authorization and no Content-Type of its own, as another site's page would, and callWith always adds both. |
| cubes_race_test.go:121 | Built by hand: this runs in goroutines and ignores a failed send, but callWith calls t.Fatal on one. |
| logcursor_test.go:158 | Built by hand: the cursor's t is a testing.TB, and callWith takes only a *testing.T. |
| server_test.go:479 | Built by hand: only the stream's headers are read and the body is never read, so callWith would wait for the stream to end. |
| ui_test.go:226 | Built by hand: only the stream's headers are read, and callWith's empty Bearer header would make the server ignore ?token=. |
| update_api_test.go:526 | Built by hand: this runs in goroutines where t.Error is allowed and callWith's t.Fatal is not. |
| users_api_test.go:1606 | Built by hand: it sets the request's Host, which callWith's headers map cannot do. |

## 7. What a guard can and cannot find

It finds a text: here the five forms of sections 4 and 5 (`http.NewRequest(`,
`http.NewRequestWithContext(`, `http.Get(`, `http.Post(`, `ts.Client().Get(`),
in `internal/server/*_test.go` only (other packages have 10 more
`http.NewRequest(` lines in 9 files; callWith is a helper of `internal/server`,
so they have none to use).
It can require that each is under a `// Built by hand:` line with a reason after
the colon.
It cannot tell whether the reason is true,
nor that a request is built another way (a `url.URL` and a `Transport`).
The precedent is `tools/helpers/refused_test.go` with `refused.txt` (empty):
a test file in `tools/helpers/` and a list.
Here the comment is the allowance, so the list needs no entries for the 11.

## 8. The other candidates (Haiku search, re-measured where noted)

| # | pattern | lines (files) | kit helper | risk |
|---|---------|---------------|------------|------|
| 1 | `time.Sleep(` without `Scale` in Go tests | 42 (31) *re-measured* | `testkit.Never`, `Eventually`, `Within` | each needs a read: "must come" or "must not come"; the agent read 6 |
| 2 | `t.Parallel()` outside the five packages that list their serial tests | 232 (49) | none | `docs/testing.md` says the other packages "run one after the other"; the count says many opt in: a docs question, not a guard |
| 3 | `time.After(` without `Scale` or `Wait` | 13 (10) *re-measured* | `testkit.Never`, `Within` | |
| 4 | a polling loop with a deadline written by hand | 4 (4) | `testkit.Eventually` | |
| 5 | `.Events(ctx` read direct outside `internal/store` | 5 (2) | `storekit.Events` (flushes the writer first) | flake only if a writer runs |
| 6 | `store.Open(` by hand outside `internal/store` | 22 (11) | `storekit.Open`, `OpenAt`, `Box` | slow under `-race`, not flaky |
| 7 | `context.WithTimeout(` with a literal and no `Scale` | 7–10 (7) | `testkit.Scale` | some are intended "not to happen" windows |
| 8 | an own fake clock outside `internal/store` | 26 (11) | `testkit.NewClock` | fixed values carry no risk |
| 9 | `http.NewRequest(` outside `internal/server` | 10 (9) | none: would need one | probes of a bound port are the point |
| 10 | a fixed pause inside `page.evaluate` | 3 (3) | none | one is already excluded by `literal_timeout.txt` |
| 11 | a two-frame wait written in a page script | 7 (6) | `helpers.frames(page)`, Python only | low |
| 12 | `time.sleep` in a UI route handler | 1 (1) | the kit's hold | low |

Not read: whether the 22 waiting helpers (`wait*`, `await*`,
`poll*`) wrap `Eventually` or `Within`.
