# UnscaledWaits: the unscaled waits of the Go tests, read line by line

Written for the owner's PLAN of 2026-12-18 (the unscaled waits become a plan of their own, apart from AP RequestHelpers, after a per-line read); AP UnscaledWaits rests on it, and where the two differ the plan holds.
The reading was read-only: no file of the repository changed, no test or stress loop run. Line numbers are those of the bases named below; a later reader matches by content.
The comment form of sections 5 and 8 is the owner's (`// Built by hand, not through <helper>: <reason>`), which replaced the `// Unscaled: <reason>` this analysis first proposed.

Base: `origin/main` a5e8ef5e, `origin/maint/0.18` 9c4e18e4, `origin/maint/0.17` d900d221.
Method: the search of the brief re-run on `origin/main` (same counts: `time.Sleep(` without `Scale` 42 lines in 31 files, 45 sleeps in all; `time.After(` without `Scale` or `Wait` 13 lines in 10 files; `context.WithTimeout(` without `Scale` or `LiveReplyTimeout` 10 lines in 7 files; the 4 hand polling loops, one of them (`serve/setup_test.go:98`) already a sleep line).
That is **68 distinct lines**. Five Sonnet readers (one per group of packages) read every line with its whole test and the helpers the test calls, and classified it; I checked the claims that carry a decision against the code (section 7). Nothing was run.

## 1. The classes

| class | what it is | lines |
|---|---|---:|
| M | a wait for something that **must come**: a poll or a pause for a state or a moment (kit: `Eventually`, `Within`, `Watch`) | 12 |
| N | a window for something that must **not** come, and an end exists to wait for (kit: `Never`, `Watch.Never`) | 6 |
| N0 | nothing is to come and **no end exists** (the docs' "Still written by hand"); stays, with its reason | 13 |
| P | a pause that is the **product's own timer or pacing**, or the test's own input; stays (some can drop through a hook) | 22 |
| Dfix | a **deadline of the test's own**, not scaled: `testkit.Scale` | 5 |
| Dctx | a context the product waits out: not scaled by the docs' own rule ("The scale"); stays | 5 |
| bench | a benchmark's sampler tick | 1 |
| false | a grep **false hit**: the scale is applied through a variable | 4 |
| | | **68** |

Where the time goes, in plain words:

- **Can go red with no fault on a slow runner** (the ones that matter, from reading): `store/commands_test.go:367` (a slow `Audit` fails the test), `tools/app-emulator/scripts_test.go:1077` (1 s inside a 3 s trap), the Dfix lines (a guard that runs out first on a slow runner), and, found beside the list, `cmd/massimo/reboot_test.go:80` (`rebootTake` = 300 ms, unscaled, the window in which a goroutine must take the file: a real flake candidate) and the elapsed-time guards (`time.Since(start) > 2*time.Second` and the like, 4 lines, section 3).
- **Cannot go red, but proves less on a slow runner**: most of the 13 N0 windows (a window that closes early passes with less proof), `cubelan/client_test.go:469` (a false pass), `update/update_test.go:1174` (above scale 3 the body no longer outlasts the window), `server/update_api_test.go:515`.
- **Hand-written, and the kit already has it**: the 12 M and 6 N lines. Of them 3 are Windows-only (`serve_stop_windows_test.go:71` and `:99`, `service_windows_test.go:61`) and cannot run on the Linux host.
- **Stays, and should say why**: 13 N0 + 22 P + 5 Dctx + 1 bench = 41 lines; 13 carry a reason comment already, 3 a partial one, 25 none (24 without the benchmark).
- **The list is a start, not the whole**: the readers met about 60 more unscaled waits beside it, 19 of them only counted by me and not read (section 3).

## 2. The 68 lines

`0.18 / 0.17`: `=` the same text is in that file on that line, `~` the file is there and the line differs, `–` the file is not there.
"Reason comment" is whether a comment on or above the line already says why: `y`, `part` (a trailing word only), `n`.
The classes are the readers' (Sonnet), cut by me into one table; a replacement named here is the reader's reading of the code, **not run**.

### M: a wait for something that must come (to the kit's Eventually, Within or Watch) — 12 lines

| file:line | test | waits for | to do, or why it stays | 0.18 / 0.17 | reason comment |
|---|---|---|---|---|---|
| `cmd/massimo/reboot_test.go:85` | TestRebootRequester | a goroutine posing as the helper polls for the request file; deadline already Scale 5 s | Within(Wait, cond, Every(5ms)): a goroutine cannot t.Fatal, so not Eventually | = / = | n |
| `cmd/massimo/serve_stop_test.go:135` | removeBuilt (TestMain; a Windows test too) | RemoveAll retried until a file held open lets go; deadline already scaled | Within(builtRemoveFor, cond, Every(100ms)): needs no t, so it fits TestMain | = / = | n |
| `cmd/massimo/serve_stop_windows_test.go:71` | TestServiceStopClosesTheStore (Windows) | serve is up and has stored the fake Cube's connect; deadline already Scale 15 s | Eventually(For(15s), Every(50ms)); the custom message moves into `what` | = / = | n |
| `cmd/massimo/serve_stop_windows_test.go:99` | TestServiceStopClosesTheStore (Windows) | after fc.Close(), serve has seen the Cube go, before the stop | Eventually on GET /api/v1/cubes showing connected:false; NOT the log (the test holds that batch pending). Low confidence | = / = | n |
| `internal/certs/dns01_test.go:508` | TestHookTimeoutEndsTheChildren | poll until the hook's child process is gone; the deadline is already Scale 2 s, the sleep is only the tick | Eventually(For(2s), Every(20ms)) | = / = | n |
| `internal/cubelan/client_test.go:645` | TestGreetingCLineAnsweringASend | a spin that calls Send until it stops answering ErrNotConnected, so one Send goes out mid-greeting | Eventually(isConnected), then one Send (Eventually cannot wrap Send itself: a Send that gets in blocks until its reply) | = / = | n |
| `internal/proxy/responder_test.go:202` | TestDiscoverCutShortByAnotherProgramsSearch | a pause so another program's search comes after the responder's 20 ms own-echo window | Eventually(time.Since(r.ownSend) > r.ownEcho) under r.mu, as the same file does at :126-130 | = / = | n |
| `internal/proxy/responder_test.go:258` | TestResponderWarnsOfAnswersItDidNotAskFor | a pause past opGrace (1 ms) so the R answer counts as unasked | Eventually(time.Since(r.opEnd) > r.opGrace): the sleep is a lower bound, so it cannot redden | = / = | n |
| `internal/serve/setup_test.go:98` | proxyGreeting (TestServeSingleCubeWithoutSerial) | dial the proxy until it listens and greets (hand loop and sleep on one line) | Within(d, cond, Every(20ms)); the parameter becomes a duration, the error text stays | = / = | n |
| `internal/server/backups_api_test.go:356` | TestRestoreDoneAfterItsReference | hand spin for the restore state "done" read with no HTTP; deadline already Scale 5 s; the comment above says why | Eventually(Every(50µs)) with a cond that keeps the early "failed" exit | = / = | y |
| `internal/server/backups_api_test.go:362` | TestRestoreDoneAfterItsReference | the same spin's 50 µs yield | goes with :356 | = / = | n |
| `internal/server/cubes_race_test.go:130` | TestSerialLearnedWhileRead | four PUT goroutines hammer before the fake serves its greeting, so the serial is written while handlers read it | Eventually on an atomic count of answered PUTs; medium confidence | = / = | n |

### N: a window for something that must not come, with an end that exists (to Never) — 6 lines

| file:line | test | waits for | to do, or why it stays | 0.18 / 0.17 | reason comment |
|---|---|---|---|---|---|
| `cmd/massimo/service_windows_test.go:61` | TestServiceStopWaitsForServe (Windows) | the handler must not return before serve does | an end exists: send request(Interrogate) first (only stopServe's select loop takes it), then a non-blocking select. Low confidence | = / = | n |
| `internal/cubelan/client_test.go:774` | TestLostFromALossToTheNextGreeting | Lost() must stay false during a deliberate Reconnect (a sampler ticking every 100 µs) | Never(..., end = reconnected, Every(100µs)); or stay, since the end exists already and the later Disconnected count also catches a loss | = / = | n |
| `internal/server/followup_test.go:212` | TestFollowUpAfterAProxyClientsWrite | no further re-reads of the device after "budget refreshed" (5 × 40 ms = 200 ms) | received.Never from a Mark at that log line, end = fc.Connections()==3 | = / = | n |
| `internal/server/serverbackups_test.go:139` | TestServerBackupNoCatchUp | no backup after the fake clock moved 6 min; the loop's timer is not due, so nothing wakes it | end: n := armed(); wakeServerBackups(); Eventually(armed() > n), then check (see section 4) | = / – | n |
| `internal/server/serverbackups_test.go:168` | TestServerBackupSchedule | no backup 4 min after the start, before the 5-min catch-up | the same end | = / – | n |
| `internal/server/serverbackups_test.go:190` | TestServerBackupSchedule | no backup at 03:29, before the 03:30 slot | the same end; three sites of one pattern, so one helper next to r.advance | = / – | n |

### Dfix: a deadline of the test's own, not scaled (to Scale) — 5 lines

| file:line | test | waits for | to do, or why it stays | 0.18 / 0.17 | reason comment |
|---|---|---|---|---|---|
| `internal/server/users_keyonly_test.go:447` | TestKeyOnlyCheckReadsNothingInTheTransaction | a 5 s guard that turns a store deadlock into DeadlineExceeded | Scale(5s); :476 and :494 beside it (time.Since > 2 s) are unscaled failure thresholds the search missed | – / – | n |
| `internal/serverbackup/s3_test.go:986` | TestS3Live (skipped without its env) | the whole live run against MinIO must end in 5 min | Scale(5min); run.sh passes -timeout 10m, so a scale above 2 gives no room | = / – | n |
| `internal/serverbackup/smb_live_test.go:103` | TestSMBLive (skipped without its env) | the whole run against Samba must end in 3 min | Scale(3min) | = / – | n |
| `internal/serverbackup/smb_live_test.go:111` | TestSMBLive, cleanup | removing the test's folder must end in 1 min | Scale(1min) | = / – | n |
| `internal/update/update_test.go:374` | newFakeGitHub (hang) | the fake's 10 s backstop "so that Close never waits longer" | Scale(10s); the client timeouts are scaled, so the order inverts only above scale 40 | = / = | y |

### P: a pause that is the product's own timer, or the test's own input (stays; some can drop through a hook) — 22 lines

| file:line | test | waits for | to do, or why it stays | 0.18 / 0.17 | reason comment |
|---|---|---|---|---|---|
| `internal/cubelan/client_test.go:469` | TestSendReturnsWithTheReplyApplied | the test's own beforeApply hook delays every L/C line 50 ms, so a Send that returns before the apply shows | stays; or Gate in c.beforeApply (deterministic). Today a runner stall gives a false PASS, never a false failure | = / = | n |
| `internal/cubelan/fakecube/oneclient_linux_test.go:30` | TestSingleClientDialTimesOutOnLinux (Linux) | the slot frees after the 2nd dial's first SYN was dropped, before the kernel's 1 s retransmit | stays: it paces the test against the kernel; scaling would push the close past the retransmit | = / = | n |
| `internal/cubelan/hold_test.go:228` | TestAHoldEndsOnceTheCubeIsHeard | a goroutine calls c.Heard() every 20 ms, standing in for discovery | stays: the pace of a stand-in, not a deadline | = / = | n |
| `internal/cubelan/poll_end_test.go:178` | TestASendBehindAPollFailsAtTheEnd | the second Send reaches its turn wait before Drop | stays: that wait is invisible (no count, log or hook); a Send after the Drop fails the same way | = / – | y |
| `internal/cubelan/search_test.go:183` | TestSearchWaitsForALateAnswer | the fake holds N and c until `wait` after the first one, past the search's own wait | stays: the product's own timer; docs "The scale" name this test as keeping the product's length | = / ~ | y |
| `internal/cubelan/send_turn_test.go:108` | TestWaitingSendEndsWithItsContext | a Send waiting its turn ends with its own 50 ms context | stays: a context the product waits out; the test is on serialTests | = / = | n |
| `internal/cubelan/send_turn_test.go:142` | TestWaitingSendEndsWhenTheConnectionDrops | the second Send reaches its turn wait before Drop | stays, as poll_end_test.go:178; copy that reason comment here | = / = | n |
| `internal/proxy/proxy_test.go:551` | graceFromEachLoss (TestProxyGraceCountsFromEachLoss) | pause until the first loss's 300 ms grace has run out | stays: comment "a pace against the watch's timer, not scaled"; a proxy clock option would remove it | = / = | y |
| `internal/safefile/safefile_windows_test.go:69` | TestRenameRetriesAHeldFile (Windows) | the reader's hold lasts 300 ms while Write's rename retries every 50 ms inside a 5 s wait | stays: headroom 16×; at worst the test becomes vacuous | = / = | n |
| `internal/server/discovery_test.go:784` | TestALostCubeIsSearchedForWhileLost | the discovery loop's last tick (AddressRetry 200 ms plus a run of 200 ms), armed before the Cube was back | stays: the server's own timer; a hook would be a product change. 600 ms is about 3 retries: a flake risk on a starved runner | = / = | part |
| `internal/server/log_api_test.go:227` | TestLogLastEvents | a stand-in goroutine emits after Run's other goroutines stopped, so the store writer must outlive them | stays: the stand-in's own delay | = / = | n |
| `internal/server/logafter_test.go:153` | TestLogAfterReadsABurstOnce | writer pacing, 1 ms per 20 lines, so lines keep coming while pages are read | stays: comment above: "A pace, not a wait" | = / = | y |
| `internal/server/update_api_test.go:515` | TestUpdatePostsOneAtATime | the fake update helper's work (200 ms), so the 2nd POST overlaps the 1st's start | stays: a slow runner makes the overlap rarer (weaker, never red); Scale would strengthen it | = / = | n |
| `internal/serverbackup/webdav_test.go:302` | TestWebDAVPutBrokenOff | after cancel() each read sleeps 10 ms so net/http sees the cancel before the 8 MiB reader ends | stays: a feeder's yield, no hook; margin at least 2 s | = / – | n |
| `internal/store/commands_test.go:367` | TestCommandsPruneSoon | 2 ms in the pruneStep hook slows each of about 20 prune chunks so the test's Audit write lands between them | Gate in pruneStep: hold after chunk 1, release after Audit. Today a slow Audit (over about 40 ms) is a FALSE FAIL | = / ~ | n |
| `internal/store/events_test.go:1013` | TestEventsPruneYields | the same 2 ms hook over 50 chunks, so a flush is answered between chunks | the same Gate (one pattern twice: a helper); flush() uses context.Background(), so the Gate version needs a scaled context | = / = | n |
| `internal/testkit/ports_test.go:96` | TestPortsKeep | the accept goroutine is blocked before Close | stays; an Accept counter in the kit's keptListener (ports.go:156) would remove it | = / – | y |
| `internal/testkit/watch_test.go:124` | TestAwaitFailsWhenTheFeedEnds | a feeder ends the feed after 5 ms so the wait is blocked first | stays: the sleep is the input | = / = | n |
| `internal/testkit/watch_test.go:28` | later (four watch tests) | a feeder: one item per millisecond, so a wait meets them as they come | stays: the sleep is the test's input | = / = | y |
| `internal/testkit/watch_test.go:63` | TestAwaitIsWoken | a feeder delays the item 20 ms so the Await is already blocked when it arrives | stays: the sleep is the input | = / = | n |
| `internal/update/update_test.go:831` | slowBinary (three callers) | the fake pauses between the pieces of a body | stays for :857 and :876 (both sides literal); :1174 passes 200 ms against answerWait = Scale(250ms): make it Scale(200ms), else above scale 3 the test passes and checks nothing | = / = | n |
| `tools/app-emulator/scripts_test.go:1077` | TestSlotHoldOutlivesASignalToTheGroup | 1 s sleep "inside the trap's 3 s" (a sleep 3 in the test's own script), then a check that both locks are held | rework: the trap writes a marker and reads the fifo slotWaits makes; the test waits for the marker with Eventually. On a loaded host the 1 s can pass the 3 s: a false fail. Design untested | = / = | part |

### N0: nothing is to come and no end exists to wait for (stays, with its reason) — 13 lines

| file:line | test | waits for | to do, or why it stays | 0.18 / 0.17 | reason comment |
|---|---|---|---|---|---|
| `cmd/massimo/reload_test.go:100` | TestWatchSettings | no reload for 150 ms (unchanged file, after a reload, missing file), three calls of quiet() | stays: watchSettings has no look hook and no injectable ticker | = / = | n |
| `cmd/massimo/reload_test.go:151` | TestWatchSettingsFromTheStart | no second reload 150 ms after the first | stays, as :100 | = / = | n |
| `internal/certs/scope_test.go:295` | TestBoxIssuesWait | IssueBox and Check must not finish while the test holds the box's lock file | stays: safefile.Lock polls every 100 ms with no hook | – / – | n |
| `internal/cubelan/client_test.go:290` | TestClientWaitsForItsAddress | a client with no address dials nothing; Run blocks silently | stays: no end exists | = / = | y |
| `internal/cubelan/hold_test.go:217` | TestAHoldEndsOnceTheCubeIsHeard | the hold must not end while discovery heard nothing | stays: the hold's ticker has no hook and logs nothing | = / = | y |
| `internal/cubelan/hold_test.go:76` | TestAHeldConnectionResumes | a held client writes no l at its 3 poll ticks | stays: a held client leaves no trace at a tick | = / = | y |
| `internal/cubelan/send_turn_test.go:173` | TestPollSkipsABusyLine | the 50 ms polls write no l while a command waits for its reply | stays: the ErrBusy path writes and logs nothing | = / = | y |
| `internal/cubelan/send_turn_test.go:75` | TestSendWaitsForTheCommandInFlight | the second Send writes no second f: while the first waits | stays: a Send waiting its turn leaves no trace | = / = | y |
| `internal/engine/queue_busy_test.go:46` | TestQueueCommandWaitsForAPollInFlight | the queued s: command must not end or write while the silent poll's reply is pending | stays; on a slow runner the window may close early: weaker, never red | = / = | y |
| `internal/engine/queue_test.go:324` | TestQueueObserverHearsEnqueuedFirst | the queue must not start b while b's Enqueued observer call is blocked | stays: Enqueue holds q.mu through the observer call | = / = | y |
| `internal/server/discovery_test.go:786` | TestALostCubeIsSearchedForWhileLost | no search after the Cube is back (500 ms = 2.5 AddressRetry) | stays: the loop sleeps with next = -1; scaling would only strengthen it | = / = | n |
| `internal/server/discovery_test.go:823` | TestALostFixedCubeWithoutAnIntervalIsNotSearchedFor | no search and no warning after a fixed-address Cube is lost (5 × 100 ms) | stays: no sure end on a slow runner; the trailing comment gives only the unit | = / = | part |
| `internal/server/serverbackups_retry_test.go:103` | TestServerBackupLoopDoesNotSpin | at most one timer armed in 500 ms after a retry: a rate check on the real clock | stays: the 500 ms is what the test checks | = / – | n |

### Dctx: a context the product waits out (stays; docs "The scale") — 5 lines

| file:line | test | waits for | to do, or why it stays | 0.18 / 0.17 | reason comment |
|---|---|---|---|---|---|
| `internal/certs/selfsigned_test.go:132` | TestOpenSelfSigned | a 200 ms context that ends Watch; nothing is asserted about ticks | stays: a context the product waits out | = / = | n |
| `internal/cubeio/pairing_test.go:48` | TestTimedOutPairingIsWithdrawn | the caller gives up while its n: sits behind the held command (a Gate) | stays: a context the product waits out; 8× slower gives the same result | = / = | n |
| `internal/cubelan/client_test.go:1678` | TestAFailedReconnectIsALoss | Reconnect with every dial refused must not succeed; the 200 ms context is a window the product waits out | stays: a slow runner only ends it earlier | = / = | n |
| `internal/serverbackup/catalogue_test.go:477` | TestLockJobs | a second job lock waits, then is refused when this 300 ms context ends | stays: docs "The scale" names it (a lock refused at its end); it passes at any speed | = / – | n |
| `internal/store/password_read_test.go:95` | TestCheckPasswordCallerContextEndsFirst/deadline | the caller's own 30 ms deadline; the connection is held and readWait is 1 h, so only this deadline can end the check | stays; on a slow runner the deadline may pass before the wait begins (still the asserted error): it tests the wait path less, never red | = / – | n |

### bench: a benchmark — 1 lines

| file:line | test | waits for | to do, or why it stays | 0.18 / 0.17 | reason comment |
|---|---|---|---|---|---|
| `internal/store/password_test.go:201` | BenchmarkPasswordChecksAtOnce | a heap sampler's 1 ms tick inside a BENCHMARK | stays: a benchmark waits for nothing; a guard must skip Benchmark functions | = / = | n |

### false: a grep false hit, already scaled through a variable — 4 lines

| file:line | test | waits for | to do, or why it stays | 0.18 / 0.17 | reason comment |
|---|---|---|---|---|---|
| `internal/cubelan/client_test.go:86` | changedUntil | already scaled: `wait := testkit.Scale(testkit.Wait)` the line above | none: a grep false hit (the scale is in a variable) | = / = | n |
| `internal/cubelan/fakecube/apply_test.go:210` | TestApplyBoost | already scaled: 2*boost, boost = Scale(200ms); "no end to wait for" is in the comment above | none: a grep false hit | = / = | y |
| `internal/install/windows_exit_test.go:58` | TestHelperChild (Windows) | ms is Scale(time.Minute) put into the child's environment by startChild; the child normally ends by letGo | none: a grep false hit (0.17 still has the old fixed life, see section 4) | = / ~ | n |
| `internal/serve/port_test.go:284` | TestPortHeaderWait | already scaled: wait = Scale(500ms), the handler waits 2*wait; a fake's delay that outlasts the window is scaled alike | none: a grep false hit; main only | – / – | n |

## 3. What the search missed (met by the readers beside the listed lines)

Not part of the 68; **not classified by me**, named so that the plan's first block reads them. File:line as the readers gave them on `origin/main`; only the ones marked (v) did I check myself.

| kind | places |
|---|---|
| a window the test sets that an answer must come within, unscaled | `cmd/massimo/reboot_test.go:80` `rebootTake = 300ms` (v: the goroutine at :85 must take the file within it; the second call waits it out and checks the text "300ms", so the first call scales and the second stays) |
| elapsed-time guards, `time.Since(start) > N*time.Second`, unscaled | `server/users_keyonly_test.go:476`, `:494` (v); `update/update_test.go:884`, `:1077` (v: 5 s) |
| a test's own deadline, unscaled | `install/windows_exit_test.go:204` (10 s, Windows); `certs/dns01_test.go:500` (`took > 3s`) |
| short stalls and timeouts given to the product, 300/300/50 ms, each with an unscaled elapsed guard; the 300 ms stall also runs over earlier steps that must answer inside it (a reading, no more) | `serverbackup/s3_test.go:935`, `:972`; `webdav_test.go:514`, `:532`; `smb_test.go:615`, `:622` |
| a "must not come" window handed through a parameter | `proxy/proxy_test.go:332` `answered(300 * time.Millisecond)` |
| `ReplyTimeout:` with a literal and no `Scale`, `LiveReplyTimeout` or `QuickReplyTimeout` on the line | 11 lines in 6 files (v: count); named by the readers: `cubelan/send_turn_test.go:67,102,135,163`, `poll_end_test.go:25,32` (10 s and 5 s, must take the scale together), `engine/queue_busy_test.go:24`, `proxy/proxy_test.go:43,861`, `proxy/virtual_test.go:56`, `cubelan/client_test.go:853` (a silent fake waited out, then a greeting expected: the late-answer case) |
| single dials with a literal timeout, unscaled (1 s, and 150 ms in the two `link_linux` files, which I did not read) | `cmd/massimo/serve_stop_windows_test.go:111`, `serve/setup_test.go:100` (the same dial is scaled at :615), `testkit/ports_test.go:24`, `server/followup_test.go:140`, `server/link_linux_test.go:47`, `cubelan/link_linux_test.go:22`, `server/proxy_quiet_test.go:45`, `fakecube/fakecube_test.go:473,485`, `fakecube/oneclient_test.go:40` |
| `time.AfterFunc` let-go delays, same class as the P lines | 10 lines in 6 files (v: count): `safefile_windows_test.go:86,115,122`, `update/helper_windows_test.go:31,49,62`, `update/install_windows_test.go:36`, `cmd/massimo/serve_stop_test.go:443` |
| `SetReadDeadline(time.Now().Add(literal))`, `context.WithDeadline(` | 7 and 2 lines (v: count; not read) |
| a result that is dropped | `server/cubes_race_test.go:176` `testkit.Within(5*time.Second, …)` with its result unused: a timeout fails nothing there |
| the same kind of wait inside a bash script that a Go test writes | `tools/app-emulator/scripts_test.go:944-949` (a `seq 20` / `sleep 0.1` loop, 2 s), `:1002`, `:1063-1064` |
| a flake risk the reader named | `cubelan/fakecube/oneclient_linux_test.go:23`: the 400 ms dial must time out, and the 3 s dial equals the third SYN retransmit (1 s + 2 s): marginal at scale 1 if the closer goroutine is late by about 0.7 s |
| legitimate, outside `_test.go` | `fakecube/fakecube.go:930` (`time.Sleep(s.ReplyGap)`, the fake's own configured delay), `testkit/testkit.go:258` (the kit's own tick) |

Whether the 9 test helpers named `wait*`, `await*`, `poll*` wrap the kit (a question the other analysis left open): all 9 do (`logAfter`, `waitSteps`, `logAfterN`, `Eventually`…); the other analysis's 22 must include methods and other names, which I did not read.

## 4. The lowest live line

The fix-flow rule (owner, 2026-12-18): check each live line, build on the lowest line that has the fault, PR into it, merge upward line by line; a test-only fix goes to a line only when its old test has the pattern.

- **Where the 68 lines are**: on `maint/0.18` the same text is in the same file for all but 3 (`certs/scope_test.go`, `serve/port_test.go`, `server/users_keyonly_test.go` exist on main only); on `maint/0.17`, per class (same text there): M 12 of 12, N 3 of 6, Dfix 1 of 5, P 17 of 22, N0 11 of 13, Dctx 3 of 5. Line numbers shift on the older lines (by a few lines up to a few dozen); the readers matched by content, and so should the plan.
- **The kit on 0.17** has `Eventually`, `Within`, `Never`, `For`, `Every`, `Scale`, `Watch`, `ChanWatch`, `StreamWatch`, `LogWatch`, `NewClock`. It has **no** `Gate`, `Ready`, `LiveReplyTimeout`, `HoldRequest`, `Between`, `TimedOut`, `Moments`. So the 12 M and the 3 N lines present there can be built on 0.17; a Gate fix (the store's prune hook at `commands_test.go:367` and `events_test.go:1013`, `cubelan/client_test.go:469`) starts on 0.18 (`commands_test.go` is not on 0.17 at all; `events_test.go:1013` is, but with no `Gate` to take).
- **Main is ahead of the lines in the other direction too**: main has already fixed some unscaled waits that 0.17 and 0.18 still have. The same search on each tree, minus the lines main has with the same text: 0.18 has 5 lines main does not (`certs/dns01_test.go` 1, `tools/app-emulator/scripts_test.go` 4); 0.17 has 16 in 9 files (`serve_stop_test.go` 2 and `serve_stop_windows_test.go` 2, which commit ab1957f3 "The stop tests wait for the server, not for 300 and 500 ms" removed on main and 0.18; `windows_exit_test.go` 1, which 34069219 fixed on main and 0.18; `search_test.go` 2, the old late-answer test with two sleeps; `pairing_test.go` 1; `update_test.go` 1; `dns01_test.go` 1; `scripts_test.go` 4; `server/config_api_test.go` 2, a file main lacks). `search_test.go:130` still has `Wait: 200ms` unscaled on 0.18, which main scales. 0.17 is an ancestor of 0.18 (checked); 0.18 is not an ancestor of main now (it has commits main lacks).
- These are "maint-only gaps" in the owner's earlier sense (2026-12-05: what main already has solved is not fixed on a maint line): the plan should leave them, and say so.

## 5. What a guard can find, and what it cannot

The precedent is `tools/helpers/refused_test.go` with `refused.txt` (an AST detector over the test files; a list that only falls), and AP RequestHelpers' guard that asks `// Built by hand: <reason>` above a hand-built request (the comment is the allowance, so no list). The UI suite has the same idea as counts per file (`literal_timeout.txt`, `deadline.txt`: counts may fall, never rise).

**It can find** (text, better AST, in `_test.go` files, outside `Benchmark` functions): `time.Sleep(`, `time.After(`, `time.AfterFunc(`, `context.WithTimeout(` / `WithDeadline(` with a literal duration, `SetReadDeadline(time.Now().Add(` with a literal, and a hand polling loop (`for … time.Now().Before(deadline)` with a sleep), and require, above it, one line `// Built by hand, not through <helper>: <reason>` (or a duration that comes from `testkit.Scale`). With the AST rule that follows a variable to its assignment in the function, 4 of the 68 pass at once (scaled through `wait`, `boost`, `ms`), and the benchmark is skipped: **63 lines need an answer**: 23 to change (12 M + 6 N + 5 Dfix) and 40 to explain (13 N0 + 22 P + 5 Dctx), of which 13 already carry a reason and 3 a partial one. With a text-only rule (the search's own) it finds all 68 and the 4 false hits need the comment too.

**It cannot find**:
- **the class**: that a "pause" is really a wait for something that must come (M) or a window that has an end (N). It only sees that someone wrote a reason; it cannot tell whether the reason is true. The 25 stays without a reason each need a human line.
- **a time that is not a call's argument**: an option field (`ReplyTimeout:` 11 lines, `Timeout:` 15 lines: the docs say a time given to the product is not scaled unless the test must catch a state in it, so a rule that flags them floods); a duration passed to a helper (`answered(300 * time.Millisecond)`); an elapsed guard (`time.Since(start) > 2*time.Second`, 4 lines); a sleep inside a bash script in a Go string (`scripts_test.go`); a sleep in kit or fake code that is not a `_test.go` file.
- **a wait on the wrong moment** where there is no sleep at all, and a result thrown away (`cubes_race_test.go:176`; that one an AST rule can find on its own: a call statement of `testkit.Within` whose result is not used).
- **whether a literal handed to the kit is already scaled by it**: `Within(3*time.Second, …)` and `Eventually(…, For(…))` scale themselves; a rule that flags every literal duration would flood.

**Patterns the readers found more than once** (the authors' rule: a pattern becomes a documented helper; a local fix stays only where a sweep finds it once):
1. *wait until a product's clock window has passed*: `Eventually(time.Since(x) > window)`, written once at `proxy/responder_test.go:126-130` and wanted at :202 and :258.
2. *wake the loop and wait for its next arm, then check nothing happened*: `server/serverbackups_test.go:139`, `:168`, `:190`, and the same wake at `serverbackups_retry_test.go:204-206` (verified in `serverbackups.go:248-258`: the loop re-arms only after handling a wake): one helper beside `r.advance`.
3. *the store's `pruneStep` hook held by a Gate* instead of 2 ms per chunk: `commands_test.go:367` and `events_test.go:1013`.
4. *a hand polling loop with a deadline*: 5 now (the four of the brief and `certs/dns01_test.go:504-510`); no new helper, `Eventually` or `Within` does it.
5. *an elapsed guard with a literal*: 4 lines; `testkit.Scale`.

## 6. Docs: "Parallel tests" ("the other packages … still run one after the other")

**Which is true: the sentence is not.** In Go a test runs in parallel exactly where it calls `t.Parallel()`; the serial ones of a package run first, the parallel ones after. A package has no promise either way unless a guard checks it, and only six directories are guarded (`TestParallelOrListed` in `cmd/massimo`, `internal/cubelan`, `internal/cubelan/fakecube`, `internal/serve`, `internal/server`, `internal/store`: the page's "internal/cubelan with its fake Cube" covers fakecube).
The sentence dates from 2026-11-19 (the commit "The server's tests run in parallel"); the packages were added to the list above it one by one, others grew parallel tests with no guard, and the last sentence stayed. It is identical on `main`, `maint/0.18` and `maint/0.17`, and wrong on all three:

| line | unguarded packages with `t.Parallel()` | lines in files |
|---|---|---|
| `main` | 16 packages | 263 in 53 |
| `maint/0.18` | 9 (`certs` 3 lines, `serverbackup` 70, `cause`, `env`, `update`, `testkit`, `cubewatch`, `protocol/cube`, `packaging` 30) | |
| `maint/0.17` | 5 (`certs` 2, `update` 6, `env` 1, `testkit` 12, `packaging` 30) | |

On main (lines of `t.Parallel()`): serverbackup 104, certs 52, packaging 30, testkit 21 (+ cubewatch 1), totp 12, devclock 7, applink 6, update 6, cause 5, qrcode 5, view 4, uibundle 4, protocol/cube 3, env 2, install 1. Every test calls it first in applink, cause, devclock, qrcode and uibundle (6, 5, 7, 5, 4); in totp 12 of 13, serverbackup 101 of 123, certs 45 of 90 (tests counted as `func TestX(t *testing.T)` whose first statement is it). The brief's "232 lines in 49 files" is not what I get on `a5e8ef5e` (263 in 53, `fakecube` left out as guarded); I did not look for the difference.

**What the page should say** (count-free, so that it does not go stale again; its examples, `internal/testkit` and `packaging`, are the ones that hold on all three lines: `maint/0.17` has no `internal/serverbackup` tests with `t.Parallel()`), in place of the last sentence:

> The other packages are not guarded: a test there runs in parallel where its author called `t.Parallel()`, as many of `internal/testkit`'s and `packaging`'s do, and one after the other where not; the serial ones of a package run first, as above. Nothing checks them, so a parallel test there follows the same rules (no `t.Setenv`, no swapped package variable, no fixed port) on its own.

Option for later, not now: extend `TestParallelOrListed` to `serverbackup` and `certs` (101 of 123 and 45 of 90 already parallel), which needs a `serialTests` list with a reason for each of the rest.
The edit is docs-only and goes into `maint/0.17` first (the page and the sentence are there), then up.

## 7. What I checked against the code, and what I did not

Checked (read the code myself): `cmd/massimo/reboot_test.go:60-125` (rebootTake 300 ms unscaled beside a scaled goroutine, the second call checks "300ms"); `server/serverbackups_test.go:120-196` and `server/serverbackups.go:236-262` (the loop arms a timer, `armed` counts it, it re-arms only after a wake; the retry test already waits so); `store/commands_test.go:335-376` (the 2 ms hook, `after.Load() == 0` fails the test); `update/update_test.go:1165-1185` (`slowBinary(…, 200ms)` against `shortAnswerWait`); `proxy/responder_test.go:118-135, 190-210, 248-266`; `server/cubes_race_test.go:112-136`; `server/followup_test.go:196-232`; `engine/queue_busy_test.go:28-62` (its own comment "No end to wait for"); `store/password_read_test.go:78-118`; `tools/app-emulator/scripts_test.go:1052-1090` (the 1 s sleep and the trap's `sleep 3` are there); the four false hits (`client_test.go:80-87`, `apply_test.go:186,205-211`, `port_test.go:268-272`, `windows_exit_test.go:93`); the kit's names on each line; the counts of sections 4 and 6; the commit histories named.

Not checked, the readers' reading only: every replacement named in section 2 (none was run: no `go test`, per the brief), the Windows-only ones least (they cannot run on this host), the `scripts_test.go:1077` design, the untouched `serverbackup` stall tests, the whole of section 3.

## 8. The proposed shape (long form of the gate)

1. **Block 1, read the rest**: the waits of section 3, classified like these (sub-agents, no code). Its rows are the analysis "UnscaledWaits: the waits the first search missed", beside this one.
2. **Block 2, the tests that can go red with no fault**: `reboot_test.go:80`, the store prune Gate (+ helper), `users_keyonly_test.go` 447/476/494, `update_test.go` 374/884/1077/1174, `scripts_test.go:1077`, the live tests' Scale, the stall tests after Block 1.
3. **Block 3, the hand waits to the kit**: 12 M and 6 N, the helper for pattern 2 and 1, the 3 Windows-only ones through CI's Windows job.
4. **Block 4, reasons and the guard**: a `// Built by hand, not through <helper>: <reason>` line on the stays, `TestUnscaledWaits` in `tools/helpers`, "Still written by hand" and the kit's rows in `docs/testing.md`.
5. **Block 5, docs**: "Parallel tests", count-free, into `maint/0.17` first.

Each fix on the lowest line that has both the fault and the helper, PR there, merged upward.
