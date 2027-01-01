# Testing: every suite, and how a test stays steady

The front page of the project's tests:
the suites and how each runs,
the rules a steady test keeps,
the authors' rule for every test helper, the fix of a flaky test among them,
and the kits' helpers by the pattern each closes,
the Go tests' and the web UI's, each with where it is described in full.
How a Go test waits follows them, in full ("How a Go test waits").
The web UI's kit in full is in [docs/ui-testing.md](ui-testing.md),
its sections 1 and 2;
how its suite runs, in [tools/ui-test/README.md](../tools/ui-test/README.md).
Which suites and checks a change needs before its pull request,
the contract says ([AGENTS.md](../AGENTS.md), "Project Facts"):
its test gate and its lint command.

## The suites

No suite but the plans on hardware reaches a real Cube:
the fake Cube (`massimo dev fakecube`) stands in for one, with placeholders,
and a run on the machine sets `MASSIMO_ENV_FILE=/dev/null`:
the checkout's `.env` points at real hardware,
as the contract says ("Secrets and identities").
CI's jobs run the same targets (`GUIDELINES/project/CI.md`, section 2).

| Suite | Run with | What it runs | In full |
|-------|----------|--------------|---------|
| Go | `MASSIMO_ENV_FILE=/dev/null go test ./...` after `make ui`, the contract's gate; `make test`, which builds the bundle first and sets `MASSIMO_ENV_FILE=/dev/null` itself, as `make race` and `make test-armv6` do | every package's tests against the fake Cube, the guards among them: `tools/identifiers` (placeholders only) and `tools/ui-test/idioms` (the UI suite's old idioms counted) | "How a Go test waits", below |
| Go with the race detector | `make race`; one package or test with `RACEPKGS=` and `TESTFLAGS=` | the packages whose goroutines meet (`RACEPKGS`) under `-race`, every wait twice as long | "The scale", "The race detector" |
| Go on 32-bit ARM | `make test-armv6`, with `qemu-arm` (Debian's `qemu-user`); on a 64-bit ARM machine that runs 32-bit programs (`packaging/arm32-probe.sh` says whether it does) `make test-armv6 QEMU_ARM=`, then `make test-armv6-qemu`. CI takes the second way where its machine runs them and the first where it does not | every package's tests with `-short`, run by QEMU as the Raspberry Pi 1's core, every wait four times as long, or as they are; the short run a few packages' under QEMU; all with `GODEBUG=asyncpreemptoff=1`, which the `Makefile` sets, so that the 32-bit heap's dead argon2 states are not pinned | "The scale"; `GUIDELINES/project/CI.md`, section 2 |
| Fuzz | `make fuzz` (`FUZZTIME`, 10 s a target) | the fuzz targets of the packages that parse untrusted bytes, one after the other; in CI on a push to `main` | the `Makefile`'s `fuzz` |
| Web UI | `make ui-test`; a file or a test with `PYTEST_ADDOPTS`, some cases with `UI_TEST_CASES`, a third of the tests with `UI_TEST_SHARD`, 1 to 3 (CI: three jobs a case) | the pytest suite of `tools/ui-test/`, Playwright with Chromium, in four cases (1100 and 390 px, English and German), each worker against a server set of its own over a fake Cube | [tools/ui-test/README.md](../tools/ui-test/README.md); its kit [docs/ui-testing.md](ui-testing.md), sections 1 and 2 |
| UI soak | [ui-soak.yml](../.github/workflows/ui-soak.yml): daily at 00:20 UTC, by hand `gh workflow run ui-soak.yml --ref main` (`-f repeat=<n>`, `-f seed=<n>`); on a machine `UI_TEST_REPEAT=3 UI_TEST_SHUFFLE=<seed> make ui-test` | the UI suite, each test three times, in the order of a seed, the four cases a job each; red where a test failed once, and gating nothing: a report of the tests to fix | `GUIDELINES/project/CI.md`, section 2; [tools/ui-test/README.md](../tools/ui-test/README.md) |
| LAN | `make lan-test`, with Docker and Compose v2 | discovery, `serve`'s mDNS announcement, `massimo discover` and the proxy's switch (`proxy.enabled`: the proxy leaves discovery, comes back on the same address) on a LAN of hosts in Docker, against avahi | [tools/lan-test/README.md](../tools/lan-test/README.md) |
| Android app | `./gradlew :app:testFossDebugUnitTest` in `app/android`, with JDK 17 and Go (Gradle bundles the web UI) | the app's unit tests on the JVM (`app/android/app/src/test/`): its stores, its probe and its requests against a local HTTP server, its rules | [app/README.md](../app/README.md), "Building and testing" |
| Android emulator | `make app-emulator-test`, with KVM, the pinned Android SDK and JDK 17; CI runs it in three legs of test classes (`tools/app-emulator/legs.txt`, artifacts `app-emulator-results-<leg>`), and a new test class is placed in one of them | the app's instrumented tests on an emulator, against two servers built from the tree with the fake Cube, the fingerprint simulated | [tools/app-emulator/README.md](../tools/app-emulator/README.md) |
| Android phone | `tools/app-phone/rig.sh`, by hand, with `sqlite3` and `adb`; its script's tests are `go test ./tools/app-phone/` | the rig for the app on a real phone: servers built from the tree, each with a store of its own, the fake Cube, the audit, a server frozen or stopped on a step, the adb watcher | [tools/app-phone/README.md](../tools/app-phone/README.md) |
| Packages | `make deb-test`, `make deb-systemd-test`, `make apt-test`, after `make packages`, with Docker; `make fdroid-test` (`packaging/fdroid/test.sh`), `make fdroid-rolling-test` (`packaging/fdroid/test-rolling.sh`) and `make fdroid-rolling-site-test` (`packaging/fdroid/test-rolling-site.sh`), each with a JDK 17, the Android SDK's build-tools 36.0.0 and the network for fdroidserver (or `FDROID_VENV`), without Docker | the Debian package installed and purged in a container, under systemd, and from an apt repository built with a throwaway key; the F-Droid repository made and signed with throwaway keys from APKs made in the test and a `gh` of its own, what its scripts refuse, the signed index read back, and the site built from it (the page `/fdroid/`, the index alone, the newest index); the same for the rolling repository, its tamper and its drift, a half replaced release read again, and the site built with both, each fault that leaves the rolling one out of it | [packaging/README.md](../packaging/README.md), "Debian package", "The apt repository", "The F-Droid repository" |
| Install pages | `tools/install-test/test.sh` by hand, with Docker, `python3` and the network; `RELEASE=` names the release, else the newest of the site's apt suite `alpha`; not run by CI, except for the classification of the blocks, which `links.py` runs | the Linux install blocks of `docs/install/linux.md`, `debian.md` and their apt and service fragments, read from the pages by `blocks.py`, against the published release: try it, the service and its removal, the armv6 block (run with the amd64 asset), the `.deb` and the apt repository; each in a container with systemd; only a block's first downloads and preparations run with the network, and the run stops where `massimo` runs before the network is gone | `tools/install-test/blocks.py`, which lists the blocks it runs and why it leaves the others out (`--list`), and tests itself (`--self-test`) |
| On hardware | by hand, at the owner's word | the configuration writes on a real Cube; the Windows service on a real PC; each plan's report in `docs/reports/` | [docs/testing-writes.md](testing-writes.md), [docs/testing-windows.md](testing-windows.md) |

A local run gives way to the host's normal work (AP SteadyTests,
Block 44, D37-A):
`make test`, `make race`, `make test-armv6` and `make fuzz` run their tests
at `nice -n 10`, and `tools/ui-test/run.sh` (`make ui-test`) runs itself,
its servers, fake Cubes, pytest and Chromium at the same niceness,
whether make starts it or not, and names it in its first line.
At 10 a test still gets about a tenth of a core against each busy program;
at 19 it would get a sixty-fifth, and its waits would time out on a busy host.
`TEST_NICE=<n>` sets the niceness, and 0 runs without `nice`;
where `CI` is set, as GitHub sets it, it is 0,
since a runner has nothing else to run.
An agent's own `go test` outside make runs at `nice -n 10` as well (the contract,
"Tests").
The emulator (`make app-emulator-test`) stays at normal priority,
since a starved one makes Android kill SystemUI,
and so do the suites in Docker (`make lan-test`, `make target-test`'s servers,
the packages' tests), which a niceness does not reach.
Nice inside WSL does not reach Windows,
which schedules the whole virtual machine.

`TestCommandReference` of `cmd/massimo` holds the command line's page,
[docs/admin/cli.md](admin/cli.md), to the program:
its generated parts, and the command lines of its hand-written text.
Read are its fenced code blocks, in backticks or tildes,
those in a block quote too,
its indented code blocks outside lists, and its code spans.
A line is split at `|`, `&&`, `||`, `;`, `&` and `$(`,
also inside quotes,
and each part is read where it starts with `massimo`
(also `./massimo`, a path that ends in it, `massimo.exe`,
`go run ./cmd/massimo`, the path after `ExecStart=`,
or a release's binary such as `massimo-linux-arm64`,
`massimo.failed` or `massimo.prev`,
which count only where the part starts with them),
with a command's name, or with a flag.
Before it may stand a prompt, as `$`, `PS C:\>` or `pi@pi:~ $`,
`sudo` (with `-u <user>`), `env`, `time`, `nohup`, `if`, `then`, `do`, `!`
and a variable's assignment;
a command, subcommand or flag the program does not have fails the test.
Where `massimo` is what another program is given, the line is not read.
Not read: prose, backtick substitution, HTML such as `<pre>`,
indented code inside a list, the code spans after a lone backtick,
a fence opened on a list item's own line,
a line continued with PowerShell's backtick,
the prompts `#`, `%`, `>` and `PS>`,
and what stands behind any other word or option:
`exec`, `doas`, `while`, `elif`, `until`, `{`, `timeout`, `xargs`,
`docker exec`, `ssh`, `sudo --user <name>`.
`make cli-docs` rewrites the generated parts.
It writes nothing where a marker is missing, doubled or renamed,
where an end marker stands so that a part holds what the program does not write,
or where the page holds a conflict's markers.

`TestCommandReferenceDocuments` holds the other documents to the program
with the same reader (`cmd/massimo/docs_commands_test.go`):
every tracked `.md` but `CHANGELOG.md`, `CHANGELOG.d/`, `docs/reports/`,
`GUIDELINES/wip/`, `third_party/`, the UI's vendored files
and the command line's page itself.
It reads their fenced blocks of a shell alone:
those marked `bash`, `sh`, `shell`, `zsh`, `console`,
`powershell`, `pwsh`, `ps1`, `bat` or `cmd`, and those with no mark.
A block of any other language holds data,
such as a program's printed version in `text` or an arrow in `mermaid`.
The marks read are listed, not those skipped,
so that a new data language needs no entry.
In a `console` block only the lines behind a prompt are read.
Of a block's lines only those that run `massimo` are read,
in the forms above:
a line that starts with a command's name or a flag may be another program's there.
Not read, besides what the list above names:
code spans, indented code blocks, the site's HTML pages,
and a program named by a variable (`"$bin" serve`).
A flag is looked up by its name; its value and the arguments are not checked.
The failure names the file, the line and what to correct;
under GitHub Actions each fault is also printed as an error annotation
of its file and line.
`TestCommandReferenceDocumentsFaults` plants faults in a made-up document.

CI on a branch needs no pull request:
`gh workflow run ci.yml --ref <branch>` starts the suites on the branch's head,
`-f only='go ui'` runs the groups of jobs it names and
`-f skip='android macos windows'` all but the groups it names
(the words are in `GUIDELINES/project/CI.md`, section 2, "The manual run"),
and `gh run watch <id> --exit-status` follows it, the id from
`gh run list --workflow ci.yml --branch <branch> --event workflow_dispatch --limit 1 --json databaseId --jq '.[0].databaseId'`.
Its checks are named "Guidelines (manual run)" and "All tests passed (manual run)",
and it builds, releases and records nothing.
The branch's own `ci.yml` must hold the trigger, which a merge of `main` or of
`maint/0.18` brings once they have it; the Actions page's Run button needs it in
`main`'s too.

A radio write costs duty cycle:
the plans on hardware send nothing to a real Cube without the owner's go,
as the contract says ("The Cube").

## Which helper do I need?

Before the first line of a test, look the helper up here by what the test does,
never by a name guessed for it.
A helper that is not here is searched in the lists of "The kit"
and of [docs/ui-testing.md](ui-testing.md), section 1, the index.
A test that needs a thing the lists lack extends a helper,
and says in its pull request why none could be extended ("The authors' rule").

| What the test needs | The helper | Where it is described |
|---------------------|------------|-----------------------|
| a server over a fake Cube and a store of its own, to send requests to | `startServer(t, …)` of `internal/server` (`start_test.go`) and the rig it returns: `r.ts`, `r.fc`, `r.lines`, `r.st` | "The start" |
| a request to a server a test started, in any package: a token, an empty one or none, headers, a body, a Host, a stream's headers | `testkit.Request(t, base, method, path, token, body, opts...)` with `testkit.WithHeaders`, `testkit.WithHost`, `testkit.WithoutToken`, `testkit.WithoutEmptyToken`, `testkit.WithoutContentType`, `testkit.Raw`, `testkit.HeadersOnly` or `testkit.OpenBody`; `testkit.TryRequest(base, ...)` from a goroutine other than the test's | "The requests of a server test", below; "The kit" |
| a request that must stay by hand: a client of its own, a request only signed and never sent | no helper: the line `// Built by hand, not through <helper>: <reason>` directly above the call, `<helper>` the function it skips (`testkit.Request`) | "Still written by hand"; "The guards and the soak" |
| a request to a test server with a token, a body and headers of its own, the answer's headers read | `callWith(t, ts, method, path, token, body, headers)` of `commands_test.go` | "The requests of a server test", below |
| a request with a token and a body, the answer's status and text; a GET decoded into a value | `callAPI(t, ts, method, path, token, body)` of `capabilities_test.go`; `getJSON(t, ts, token, path, v)` of `server_test.go` | "The requests of a server test", below |
| a request as another client: from an address of its own, or through a forwarding header | `sendFrom`, `sendFromWith` of `keepopen_test.go`; `serveFrom` of `openlocal_test.go`; `lanCall` of `newbox_test.go` | "The requests of a server test", below |
| a push subscription made through an integration for one of its users, the 201 checked | `subscribeThrough(t, s, key, subject, svc, path, what)` of `push_integration_test.go` (the row back, as `subscribed`); `ownUserOf(t, st, i, subject)` of `linked_removal_test.go` for the integration's own user of that identity | "The requests of a server test", below |
| an event stream of the server opened, or the ticket that opens one | `openStream`, `openStreamWith`, `openTicketStream`, `openCubeStream` (another Cube's serial), `openEventStream` (any stream's path, the units' among them) of `stream_admit_test.go`; `ticketFor`, `ticketAt` (any ticket route) of `auth_test.go` | "The requests of a server test", below; "The watcher" |
| the next line or event after an action: the fake Cube's lines, the server's log, a stream | `testkit.Watch`: `Mark`, then `Await`, `AwaitN` or `AwaitAll`; `r.lines`, `withLog(level)` with `r.log`, `testkit.StreamWatch` | "The watcher" |
| the log's next line as its API gives it, or the log's rows as the store holds them | `logMark`, `logAfter`, `logAfterN`, `logLines` (`logcursor_test.go`); `storekit.Events(t, st, q)` | "The log's cursor" |
| a state that is to come, or one that is not to come before an end | `testkit.Eventually(t, what, cond)`, `testkit.Within(d, cond)`, `testkit.Never(t, what, cond, end)` | "The kit" |
| a count the server keeps, waited for once its events are out | `waitSteps`, `waitStepsAtLeast` of `stepcount_test.go` | "A count after its events" |
| the server's event pump, after a change seen through the API and before its effects | `pumpSync` of `pumpsync_test.go` | "The pump" |
| a Cube client's first greeting, before its first step | `testkit.Ready(t, c)` | "The kit" |
| a clock the test moves on, for a day, a window or a timer | `testkit.NewClock(at)`; `storeOn(clock)` of the rig | "The kit" |
| a time the product set, checked between the moments the test read | `testkit.Between(t, what, got, before, after, d)` | "The kit" |
| a write on its way, or a write's deadline | `fc.HoldApply()` of the fake Cube; `r.dueNow(room)` of the rig | "A write on its way"; "A write's deadline" |
| a step of the product, or a request in flight, held until the test lets it go | `testkit.Gate`; `testkit.HoldRequest(t, addr, method, path, header, body, n)` | "The kit" |
| a deadline of the test's own that the kit's waits do not hold | `testkit.Scale(d)`, `MASSIMO_TEST_SCALE` | "The scale" |
| a wait that stays written by hand: a pace, a window with no end, a product's own timer | the comment `// Built by hand, not through <helper>: <reason>`, the helper the closest one the site skips; `TestUnscaledWaits` of `tools/helpers` fails a wait by a literal that has neither the scale nor the comment | "Still written by hand" |
| a port the test holds, or an address a product takes alone | `testkit.Listen(t)`, `testkit.Ports`; `testkit.FreeAddr(t)` | "Ports" |
| a dead address, where a dial is to be refused | `testkit.RefusedAddr(t)` | "Ports" |
| a product that stopped listening, where a dial of its port is not to be asserted | `testkit.Closed(t, ln)`; `ports.Closed(t, addr)` of `testkit.Ports` | "Ports" |
| a fake Cube of the test's own, and the lines it received | `cubewatch.Start(t, …)`, `cubewatch.Lines(fc)`, `cubewatch.Except('l')` | "The kit"; "The watcher" |
| a smarthost to send mail to, its refusals, its silence, and what it took | `smtpfake.Start(t, smtpfake.Options{…})`, `s.Messages()`, `s.Lines`, `s.Gate` | "The kit" |
| a Cube that goes and comes back on its address, or whose error flags last | `fc.Pause()`, `fc.Resume()`; `fc.KeepErrors(true)` | "Ports"; "The kit" |
| a store of the test's own | `storekit.Open(t, dir)`, `storekit.OpenAt(t, dir, now)` | "The store's template" |
| a test that changes what the whole process shares | `serialTests`, `testkit.Swapping(t)` | "Parallel tests" |
| UI: a sign-in of the test's own, by password or key | `sign_in(page, user, password)`, or `sign_in(page, key=True)` | [docs/ui-testing.md](ui-testing.md), "The sign-in" |
| UI: the page's start, after a load, a reload or a sign-in | `wait_started`, `wait_rooms`; `started_again` | [docs/ui-testing.md](ui-testing.md), "The page's start" |
| UI: the page's reads answered, or the answer an action brought | `answered(page)`; `taken(page, predicate)` | [docs/ui-testing.md](ui-testing.md), "The page's reads all answered"; "The answer taken" |
| UI: a request held and then let go, and what a request carried | `hold`, `released(page, route)`; `wait_held`, `sent_requests` | [docs/ui-testing.md](ui-testing.md), "A held request let go"; "The request itself" |
| UI: a route of the test's own | `safe_route(page, pattern, handler)` | [docs/ui-testing.md](ui-testing.md), "One safe route" |
| UI: a save the server does not take, and the next one that it does; what the page says on its message line | `Refusal(page, pattern, method, armed=…, status=…, error=…, watch=…)`; `message_line(page)` | [docs/ui-testing.md](ui-testing.md), "A save the server does not take" |
| UI: a stub of what the page reads, kept through its polls | `reads.change(pattern, fn)`, `reads.cube(…)`, `reads.device(…)` | [docs/ui-testing.md](ui-testing.md), "The page's reads answered" |
| UI: the page signed in with given capabilities | `stub_me(page, capabilities)` | [tools/ui-test/README.md](../tools/ui-test/README.md), "The fixtures" |
| UI: axe on a page that may show a message | `axe_results(page, context=None, options=None)` | [docs/ui-testing.md](ui-testing.md), "axe, with a message on the page" |
| UI: the levels of a page's headings, none skipped, each title the element of its level | `heading_levels(page, where)` | [docs/ui-testing.md](ui-testing.md), "The levels of the page's headings" |
| UI: an animation or a transition ended before a style, a box or a colour is read | `animations_done(page, sel, but=…)`; `toasts_placed(page)` | [docs/ui-testing.md](ui-testing.md), "A style read after a change"; "axe, with a message on the page" |
| UI: what follows a transition read in the middle of it (a box beside a moving bar) | `hold_transitions(page, sel)`, `transitions_at(page, fraction)`, the frames by `page.clock.run_for(16)` | [docs/ui-testing.md](ui-testing.md), "A style read after a change" |
| UI: a system setting the page follows, such as less motion | `motion(page, setting)` of `helpers.py`, with `LATE_MEDIA` of `test_toast_column.py` | [docs/ui-testing.md](ui-testing.md), "A setting the page follows by an event" |
| UI: time on the page: its clock run by the test, a timer held, a value's age | `pause_clock(page)`, `held_timers(page, *kinds)`; `reads.age(rid, seconds, already=False)` | [tools/ui-test/README.md](../tools/ui-test/README.md), "The fixtures"; [docs/ui-testing.md](ui-testing.md), "A timed state held"; "How old the values are" |
| UI: what a message at the page's foot says, or how its card looks | `wait_toast(page, text, …)`, which returns the message's `ToastWords` (its words by the page's text); `toast_says(page, key)`; `toasts_placed(page)` before a box, a colour or whether it shows | [docs/ui-testing.md](ui-testing.md), "A message's words, not its rendered text" |
| UI: a question box open over the page: the column steps aside and drops no message | `toast_aside(page, text, aside=True)`, the message raised by `show_toast(page, text, …)` under `held_timers(page, "toast")` | [docs/ui-testing.md](ui-testing.md), "A timed state held" |
| UI: the page's next event of the stream | `stream.mark()`, `stream.wait(…)` | [docs/ui-testing.md](ui-testing.md), "The stream watched" |

### The requests of a server test

The kit's general request, `testkit.Request`,
is the one a test of any package takes:
`testkit.Request(t, base, method, path, token, body, opts...)`.
`base` is the server's URL as a string (`ts.URL`, or `"http://" + addr`
where the test holds no `httptest.Server`),
and the request goes through `http.DefaultClient`.
Its defaults are those of `callWith`, below:
`Authorization: Bearer <token>` always,
so that an empty token sends the header with the bare word `Bearer`,
which the server counts as a guess toward its lockout and not as none;
`Content-Type: application/json`;
the test's headers set after both and so over them;
the whole body read, and the response back with its body closed.
A request that cannot be sent, or whose answer breaks off, fails the test,
naming the method and the URL.
Its options are the kinds of request the helpers below send between them:

- `testkit.WithHeaders(h)` sets the headers `h` over the defaults;
  `{"Authorization": ""}` sends the header with no value.
- `testkit.WithoutToken()` sends no `Authorization` at all and keeps the content type.
- `testkit.WithoutEmptyToken()` sends the token's header
  only where the token is not empty:
  an empty token sends none, where the default sends the bare `Bearer`.
  `testkit.WithoutToken()`, `testkit.Raw()`
  and an `Authorization` of `WithHeaders` go over it.
- `testkit.WithoutContentType()` sends no default content type
  and keeps the token's header, an empty token's bare `Bearer` too:
  a helper that sends the header only for a token that is not empty
  adds `testkit.WithoutEmptyToken()`.
- `testkit.Raw()` is `WithoutToken` and `WithoutContentType` together:
  neither default, only the test's headers,
  as a browser's fetch from another page sends.
- `testkit.WithHost(host)` sets the host the server reads (`r.Host`).
  Go's client sends the request's host and ignores a `Host` key of the headers,
  so a test that needs a host of its own takes this.
- `testkit.HeadersOnly()` returns at the answer's headers, within 5 s scaled,
  with the body unread and closed:
  for a stream whose end the test does not wait for.
- `testkit.OpenBody()` returns at the headers with the body open,
  to hand to `testkit.StreamWatch`; the test's end closes it.

`testkit.TryRequest(base, method, path, token, body, opts...)` takes no test
and returns the error instead of failing,
so that a goroutine other than the test's may send a request,
as a test that races several or probes a port in a loop does.
`Request` takes a `testing.TB`, so that a recording test
(`testkit.FailureOf`) takes its failure.

A request that fails the test is sent from the test's own goroutine alone:
`t.Fatalf` ends only the goroutine that calls it,
and the test goes on, or hangs where it waits for an answer that never comes.
A goroutine of the test's own sends with `testkit.TryRequest`,
or with `tryDo` or `tryPostBackup` below, which return a `reply`
(the status, the answer and the error);
the test waits for it with `testkit.Eventually`
(with `testkit.For` where the request does radio work)
and fails on the error itself.
`tools/helpers` holds the rule ("The guards and the soak").
It does not see a callback that the product, a server or a fake Cube runs:
such a function returns or keeps its error, which review reads for.

The helpers below are `internal/server`'s own,
each of a test file that needed a request of its own kind.
Each of them that sends over the network sits on `testkit.Request`:
it keeps its signature and its defaults,
and its body is a call of the core with the options that give them.
`callback` is the one that does not,
since it needs a client that follows no redirect,
and it says so in its `// Built by hand, not through testkit.Request:` line.
`callWith` is the package's general one:
a request with a token, a body and headers of the test's,
and the whole response back.
A test that needs a header of its own, a forged or a missing one among them,
takes `callWith` and sets it in `headers`,
and builds no request by hand with `http.NewRequest`:
`tools/helpers` fails one ("The guards and the soak").
A request of a kind none of them sends takes the core with the options it needs,
or a helper is built on `callWith`, as `askedWith` of `asks_test.go` is.
"What it adds" says what the helper does beyond `callWith`, or in its place,
and which options of the core it asks for:

| Helper | File | What it adds to `callWith`, or leaves out | Take it when |
|--------|------|-------------------------------------------|--------------|
| `callWith(t, ts, method, path, token, body, headers)` | `commands_test.go` | the base, `testkit.Request` with its defaults, which are this helper's: `Authorization: Bearer <token>` and `Content-Type: application/json` always, the test's `headers` set after them and so over them; the `*http.Response` and the body's text back | the request carries a header of the test's own, or the test reads the answer's headers |
| `callAPI(t, ts, method, path, token, body)` | `capabilities_test.go` | on `testkit.Request`; no header of the test's; the token's header only where `token` is not "" (`WithoutEmptyToken`), the content type only where there is a body (`WithoutContentType`); the status and the text back, and no text for an event stream that answers 200 (`OpenBody`, closed unread) | the test checks a status and a text and sends no header: the commonest request of the package |
| `getJSON(t, ts, token, path, v)` | `server_test.go` | on `testkit.Request`; GET alone, the token's header only where `token` is not "" (`WithoutEmptyToken`), no content type; the body of a 200 decoded into `v`; the status back | a read the test checks as a value, not as a text |
| `do(t, ts, method, path, body)` | `config_api_test.go` | on `testkit.Request` with `Raw`: no token, no content type; the answer decoded into a `map[string]any` | a route of a server that asks for no key, its answer read as an object |
| `tryDo(ts, method, path, body)` | `config_api_test.go` | `do` on `testkit.TryRequest`: no test; a `reply` with the status, the answer and the error | `do`'s request from a goroutine other than the test's |
| `rawRequest(t, ts, method, path, body)` | `errcodes_test.go` | on `testkit.Request` with `Raw`: no token, no content type; the status and the answer's text as it came | an open server's answer whose text is checked as it came |
| `sendWith(t, ts, method, path, body, headers)` | `crossorigin_test.go` | on `testkit.Request` with `Raw` and the test's `headers`: the headers the test gives and nothing else, as a browser's fetch from another page sends: no token, no content type | a request as a page of another site makes it |
| `send(t, method, url, token)` | `auth_test.go` | on `testkit.Request` with `HeadersOnly`: the whole URL, no body, a context of 5 s, scaled; the token's header only where `token` is not "" (`WithoutEmptyToken`), no content type; the response back with its body closed | a status or a header of a route, a stream's among them, whose body is not read |
| `askedWith(t, ts, method, path, bearer, body, proof)` | `asks_test.go` | on `callWith`, so on the core: the password's proof in `ProofHeader`; the status and the refusal's code back | a write that asks for the password again; an example of a helper built on `callWith` |
| `sendFrom(s, method, path, addr, token, body)`, `sendFromWith(…, headers)` | `keepopen_test.go` | no network: the server's handler is called with a recorder, `addr` the request's `RemoteAddr`; the `*httptest.ResponseRecorder` back | the answer depends on the client's address |
| `serveFrom(s, method, path, addr, headers)` | `openlocal_test.go` | the same as `sendFromWith`, with no token and no body | a server that asks for no key, its answer to an address and a forwarding header |
| `lanCall(t, ts, method, path, token, body)` | `newbox_test.go` | on `testkit.Request`: `X-Forwarded-For: 192.168.1.20` through the loopback the options trust as a proxy; the token's header only where `token` is not "" (`WithoutEmptyToken`), no content type; `ts` is the server's URL, a string | a client of the local network that is not the box itself |
| `ticketFor(t, ts, token, sn)`, `ticketForWith(…, headers)` | `auth_test.go` | on `testkit.Request`: `POST …/cubes/<sn>/events/ticket`, `Bearer <token>` always, no content type; the ticket back, a failure where there is none | a stream ticket for a token |
| `openStream(t, ts, token)`, `openStreamWith`, `openTicketStream`, `openStreamAt`, `openCubeStream` | `stream_admit_test.go` | on `testkit.Request` with `OpenBody`, through `openCubeStream`: `GET …/cubes/<sn>/events`, the token's header only where `token` is not "" (`WithoutEmptyToken`), no content type; the watch of what the stream sends back (`testkit.Watch[testkit.Event]`), with the headers, the ticket, the query or the serial the helper's name says (the others take `KEQ0000100`) | a Cube's event stream |
| `readStream(t, ts, header, param)`, `readStreamFrom(t, url, header)` | `resume_test.go` | on `testkit.Request` with `Raw` and `OpenBody` (`readStreamFrom`): a stream resumed at `Last-Event-ID` or `last_event_id`, no token; the watch back | a stream that is to take up where an earlier one ended |
| `call(t, ts, method, token)` | `update_api_test.go` | on `testkit.Request`: `/api/v1/update` alone, with the body `{}`, the token's header only where `token` is not "" (`WithoutEmptyToken`), no content type; the answer decoded into a `map[string]any` | the update route's tests |
| `postCode(t, ts, body, from)` | `revoke_code_test.go` | on `testkit.Request` with `WithoutToken`: `POST /api/v1/tokens/revoke` alone, `X-Forwarded-For` set to `from` where it is not ""; the headers back too | a code posted to revoke a key |
| `postBackup(t, ts, path, contentType, body)` | `restore_api_test.go` | on `testkit.Request` with `Raw`: a body of bytes with the content type given where it is not "", no token; the answer decoded into a `map[string]any` | the restore's routes |
| `tryPostBackup(ts, path, contentType, body)` | `restore_api_test.go` | `postBackup` on `testkit.TryRequest`, with its options: no test; a `reply` | a restore's route from a goroutine other than the test's |
| `putProgram(t, url, ifMatch, body)` | `etag_test.go` | on `testkit.Request` with `Raw`: `PUT` to the whole URL with `If-Match` where given, no token, no content type; the answer decoded into a `map[string]any` | a programme's tag |
| `getCA(t, ts, header...)` | `ca_api_test.go` | on `testkit.Request` with `Raw` and the headers given, as pairs of a name and a value: `GET /ca.crt` with no sign-in and no content type; the response and the body as bytes | the CA's download |
| `askProof(t, s, a)` with `proofAsk` | `proof_test.go` | no network: `POST /api/v1/server-proof` to the server's handler with the host, the TCP peer, the TLS state and the headers of `a`; the recorder and the proof back | the server's signed proof |
| `callback(t, ts, query)`, `finish(t, ts, run, header...)` | `oidc_test.go` | `callback` by hand, a client of its own that follows no redirect, which the core has no option for; `finish` on `testkit.Request` with `WithoutToken`: the trade of the code for the session | the OIDC sign-in |
| `postDiscovery(t, ts)` | `discovery_test.go` | `POST /api/v1/cubes/discover` through `do`, so on the core, failing where the run it answers with began before the call | a search the test asks for |

## A steady test

A steady test fails only where the product is wrong:
it passes on a slow, loaded or shuffled run as it passes alone.
A test that failed once and passed when run again is flaky:
CI's retry names it, the soak finds it,
and it is fixed at its cause, never with a longer wait or a retry.
The rules:

- **It waits for what it checks, never for a fixed time.**
  A thing that is to happen is waited for until it holds;
  a thing that is not to happen is checked against an end
  that shows it would have come by then.
- **Every deadline takes the scale**
  (`MASSIMO_TEST_SCALE`, `UI_TEST_SCALE`), so that a slow runner waits longer;
  a window that waits for nothing to come does not,
  nor a time the test checks as the product's.
- **A window the product times is the test's to set**:
  through an option, a hold or a clock of the kit's,
  never by fitting the test's steps into it.
- **A store that ages its entries by the clock gets its clock from the test.**
  The test pins it near its fixture dates, never to the real day:
  a fixture that is fresh today has expired some day later,
  and the test then fails with no change to the code
  (the Android app's `RevokeCodeTest` pins `GoneStore`'s clock).
- **It marks the moment before its action and waits from it**:
  for the line, the event, the request or the answer the action brought,
  not for a state that may have held before it;
  what it compares, it reads at one moment.
- **It starts from a known state and leaves it as it found it.**
  A Go test starts a server, a fake Cube and a store of its own;
  a UI test file starts from the recorded Cube
  and leaves the server it shares as it found it.
  What a test shows the page, it tells the page's reads, not the page alone.
  Where its premise needs a property of a random draw,
  as a name made of a suggested password's first characters needs its letters,
  it hands the page the numbers (`STUB_RANDOM` of `test_password_suggest.py`),
  and never builds on what the dice happened to give.
- **Where the fake does less than a Cube, the fake learns it**,
  or the test names what it stands in for.
- **The host's noise is the host's**:
  a test holds the ports it uses,
  skips only where the platform lacks what it needs,
  and waits longer on a slow, loaded or busy host.
- **Its failure says what it waited for and what came**,
  so that a flake seen once, in the soak or in CI's retry,
  is fixed at its cause without being caught again.

## The authors' rule

The owner's rule for whoever writes a test helper, in the contract's "Tests" too
(AP TestHelpers v1.1, 2026-12-10):
a helper is extended or updated, always towards generalization,
unless thorough reasons speak against it.
The shared guidelines say it as well:
`GUIDELINES/shared/CODE_STYLE.md` section 3
and `GUIDELINES/shared/lang/go/TESTING.md` section 9,
"Test Helpers and Flaky-Test Fixes".
A fix of a flaky test is one case of it (AP SteadyTests, 2026-11-27):
a fix that is a pattern is no local fix.
A fix of a flaky test follows the contract's rule for fixes too
("Branches and pull requests"):
a line whose old test has the pattern gets the fix there, and then it goes up.

- **The lists first.**
  Before a helper is written, its author looks through the kits' lists:
  "The kit" below for the Go tests:
  `internal/testkit`, `cubewatch` and `storekit`;
  the index of `docs/ui-testing.md`, section 1, for the web UI's
  (`tools/ui-test/helpers.py` and `conftest.py`).
  The closest helper is extended, a parameter or a case added,
  and every place that had its own variant takes it.
- **A new helper says why.**
  It says why none of the existing ones could be extended,
  in its comment or in the commit that adds it;
  a thorough reason is, for example,
  an extension that would break another meaning of the same name.
  The general form replaces the variants in the same change.
  A helper that more than one file needs joins the kit,
  with its row in the list.
- **The lists are kept true.**
  `tools/helpers` fails where a name of the Go kit has no row in "The kit"
  or a row names one that is gone,
  and the idioms guard of `tools/ui-test/idioms/` does the same
  for the index of `docs/ui-testing.md`;
  the failure says which line to add or remove.
- **The sweep first**, for the fix of a flaky test.
  Before the fix is written,
  its author looks for the pattern's other places in every suite.
- **The fix is a helper of the kit**:
  of `internal/testkit`, the fake Cube or a package's rig for the Go tests,
  of `tools/ui-test/helpers.py` or `conftest.py` for the web UI's;
  every place the sweep found takes it.
- **It is documented** in full where its kit is described:
  this page's sections below "How a Go test waits" for the Go tests,
  `docs/ui-testing.md`, section 1, for the web UI's;
  and by name on this page, under its pattern ("The kit by pattern"),
  so that the next test's author finds it before writing a copy.
- **A local fix stays only where the sweep finds the pattern once**,
  and its commit says so.
- **No test file copies a helper of the kit**:
  the idioms guard counts a copy ("The guards and the soak").
- **No test file takes a helper from another test file, nor copies one**:
  the idioms guard counts the names a test file imports from another,
  and fails a pair of functions of two files of the suite that are alike
  (AP TestHelpers v1.1, Block 3);
  a pair that stays carries its reason in the guard's list.
  The Go tests have the same guard, `tools/helpers`:
  a helper whose body is another package's word for word,
  or that has the name and the types of a function of `internal/testkit`,
  fails `go test` unless `tools/helpers/allowed.txt` names the pair with its reason.
  The list started with the copies there were and only falls:
  a pair is not added to get past the guard,
  the author extends the kit's helper or moves the helper to the kit under a name of its own,
  and documents it under "The kit".
- **No request by hand where a helper exists.**
  A test sends its request to a server it started through `testkit.Request`,
  or through a helper of its package that sits on it ("Which helper do I need?"),
  and builds none with `http.NewRequest`, `http.NewRequestWithContext`,
  `http.Get`, `http.Post` or `Get` on a call of `Client`.
  `tools/helpers` fails such a call that has no
  `// Built by hand, not through <helper>: <reason>` line directly above it
  ("Still written by hand"), and the failure names `testkit.Request`.
  A kind of request the core lacks is an option of the core,
  not a request written out again.

## The kit by pattern

The flaky tests the suites had fell into five patterns (AP SteadyTests),
and each pattern has the helpers below.
"In full" is the section that describes a helper:
of this page for the Go tests,
of `docs/ui-testing.md`, section 1, by its entry's title, for the web UI's,
unless it names another document.

### A window the test should set

A product timer or a rig's window that a slow runner overruns:
a write applied before the test read it as pending,
a deadline run out before the test's check,
a client's timeout, a fade that the test's next step came after.
The test sets the window, or holds what it checks while it checks it.

| Suite | Helper | When a test takes it | In full |
|-------|--------|----------------------|---------|
| Go | `fc.HoldApply()` of the fake Cube | a write checked while it is on its way: pending, its tag, a 412 for a tag from before it | "A write on its way" |
| Go | `r.dueNow(room)` of `internal/server`'s rig, the writes' deadline an hour (`confirming`) | what a write's deadline brings: its warning, its re-send | "A write's deadline" |
| Go | `r.holdQueue()` and `r.queueHeld()` of `internal/server`'s rig; `testkit.Gate` through `engine.Options.OnHold` for a queue of the test's own | a step within the queue's hold for free memory slots or the duty cycle, which only the hold's own wait would end: a newer write behind a held re-send, a pairing given up behind a held command | "A write's deadline", "A hold the test lets go" |
| Go | the follow-up's re-reads an hour out (`noFollowUp`), `startServer`'s where the options set no `FollowUpDelays`; `fastFollowUps()` or the test's own delays | a count of the fake Cube's lines after a configuration write, which the product's first re-read, 15 s on, would add a `c:` to; a test that checks a re-read sets its own | "The start" |
| Go | `testkit.NewClock(at)`; the drift tests' `checkClock` | a day, a window or a timer the test moves on itself | "The kit" |
| Go | `storeOn(clock)` of `internal/server`'s rig, which `resetsOn(clock)` sets; `storekit.OpenAt` | a test whose clock stands in the past: the store keeps its events 30 days from its own time, and on the real one the events of a first start were pruned as the next start began, once the real day was 30 past the test's | "The kit" |
| Go | `testkit.Between(t, what, got, before, after, d)` | a deadline or a moment the product set, such as a hold's end, a session's end or a reboot's time: checked from `before+d` to `after+d`, the times the test read around the action, never within a margin of `time.Now()` at the check, which a pause of the runner overruns | "The kit" |
| Go | `testkit.DayBetween(t, what, day, before, after)` | a date the product took from its clock, such as a greeting's or a printed one: the day of a moment from `before` to `after`, never compared with `time.Now()` at the check, which midnight may have passed | "The kit" |
| Go | `r.tickets`, the clock of the stream tickets that `startServer` holds standing; `r.lateTicket(ticket, what)` of `internal/server`'s rig | a ticket redeemed late that is to be refused for what the test did meanwhile, a revoked key, a new secret, another installation accepted: never for its minute run out | "The kit" |
| Go | `r.keepAliveByTest()` and `r.keepAlive(what, stays, ends)` of `internal/server`'s rig, the server's `streamNudge` | an event stream's end, or that it goes on, at the question its keep-alive asks: asked once by the test after its change, not keep-alives counted every 30 ms | "The kit" |
| Go | `r.toldOn(userID, from, streams...)` of `internal/server`'s rig | what a user's streams were told, and nothing more, once all the test delivered is written: it sends one last notification and waits for it, a keep-alive overtaking a queued event | "The kit" |
| Go | a child or a hold the test lets go: `startChild(t)` and `c.letGo()` of `internal/install`, the update helper's `let-go` file in `cmd/massimo`, the close `hold(p)` returns in `internal/safefile` | a check that needs a child process running or a file held, which a fixed life ran out before | "The kit" |
| Go (Windows) | `testkit.HoldAsRename(t, path)` | a read in the moment another process renames the file over, which a test that races the two hits only now and then | "The kit" |
| Go | an option of the product's that only the test sets, 0 for its default (`cubelan.NetWaits`, `Options.discoveryLate`) | a product timer the test would wait out | "The scale" |
| Go | `MASSIMO_TEST_SCALE`, `testkit.Scale(d)` | a deadline the kit's waits do not hold, such as a `select` on a channel, a dial or a client's timeout for an answer that comes; a product window the test must catch a state in, or a context within which the product must act | "The scale" |
| Go | `testkit.Gate` in a fake server's handler: `Pass` there, `Hold`, `Held` and the release in the test | an answer that is to come only once the product has done something by itself, such as printed its progress, or once another request is under way: never a sleep in the handler | "The kit" |
| Go | `testkit.LiveReplyTimeout()` | the reply timeout of a test's Cube client whose connection must stay up, a held one that is to resume among them: never the short `testkit.QuickReplyTimeout`, which only a test waiting it out against a silent fake takes | "The scale" |
| UI | `held_timers(page, *kinds)` | a state the page takes back on a timer of its own: "Copied", the toast, the settings' push | "A timed state held" |
| UI | `held_poll(page)` | a measure of what the page does by itself, which its poll would change | "The poll held" |
| UI | `held_timers(page, *CLOCK)`, the parts' clock (`MassimoParts.clock`) | a count of what the page draws by itself, which the page's minute or an open window's warning or alert time would draw again, at a moment the test does not choose | "A timed state held" |
| UI | `held_stream(page)` | a count of what the page draws or reads by itself, which the server's own events would draw or read again, at a moment the test does not choose: a follow-up's re-read of a C line up to 345 s after a configuration write, an earlier file's too; the structure check's "done" line two minutes after a pairing or a removal, which lifts a list of a full page | "The stream held" |
| UI | `toasts_placed(page)`, `toasts_at_rest(page)`, `toast_calm(page)`; `animations_done(page, sel, but=…)` | a box, a place or a colour of a message's card, read after its entry fade (0.3 s) or its move (0.35 s), which run in the browser's own time and not on the page's clock, the paused one among them: never read at the moment the store says the card is placed; the time line's width, which starts anew at each tick, is left out of the wait | "axe, with a message on the page"; "A style read after a change" |
| UI | `hold_transitions(page, sel)`, `transitions_at(page, fraction)`, with `page.clock.run_for(16)` for a frame | what follows a thing that moves by a CSS transition, read in the middle of its move: the transitions are held as they start and put at a fraction of their time, and the page's frames (`requestAnimationFrame`, the paused clock's) run one at a time, so that no real time counts | "A style read after a change" |
| UI | `axe_results(page, context=None, options=None)` | axe-core on a page that may show a message: waits until the messages are at rest and holds their times while it runs, so that a card half way in is not read with the page's colour blended into it; the one way a test runs axe, no test file calls `Axe()` (`axe_run.txt`) | "axe, with a message on the page" |
| UI | `held_proof_window(page)`, with `bridge_proofs(page, *answers)` | a page in the app, whose requests the phone signs for a window of 30 s: a test that gives it signatures of its own or checks what the phone is asked, so that no window ends while it does | "The phone's signature held" |
| UI | `fixed_read(page, sel, by)` | a control that a flag or a variable makes read-only: its line naming what decides, never its `disabled` alone, which a control saved at once has before the settings are read too | "A setting read, not a control disabled" |
| UI | `pause_clock(page)`, with the marker `clock` | a timer of the page's that the test runs itself | `tools/ui-test/README.md`, "The fixtures" |
| UI | `scaled_ms(seconds)`, `look_ms()`, `scaled(seconds)`, `UI_TEST_SCALE` | a time a test states: a Playwright call longer than the page's default or within a look of `settled`, a page script that gives up, a kit's wait longer than its default | "The scale" |
| UI | `page_defaults(context)`, which `new_context` of `conftest.py` gives every context | a Playwright call that states no time: every page's default, 5 s scaled | "The scale" |
| UI | `api_call`, `api_open` of `conftest.py` | a request of a test's own to the server or to the fake Cube's control | "The scale" |
| UI | `reads.age(rid, seconds, already=False)` | a look that depends on a value's age, which grows with the run | "How old the values are" |
| App | `HeldAnswer` of the JVM tests; `Addresses.pick`'s `took` | an answer the code waits for, a probe's or a server's, that is to come after another or not before the code decides: let go by the test, never timed by it | [app/README.md](../app/README.md), "Building and testing" |

### A wait on the wrong moment

A wait that holds before the moment its check is about:
a state that held before the action, a line the action did not cause,
a check before the request it checks,
an answer that Playwright has and the page has not read yet,
a card the page has added and not drawn yet, read by what is rendered,
two reads where one moment is compared,
the one value of a display that counts on, which shows for a second.

| Suite | Helper | When a test takes it | In full |
|-------|--------|----------------------|---------|
| Go | `testkit.Watch`: `Mark`, then `Await`, `AwaitN` or `AwaitAll` from the mark; `Has`, `HasNot` once the action is over; `Never` with an end | the next line or event after an action: the fake Cube's lines (`cubewatch.Lines`), the server's log (`testkit.LogWatch`), a stream (`testkit.StreamWatch`), a channel (`testkit.ChanWatch`) | "The watcher" |
| Go | `testkit.Eventually`, `testkit.Within`, `testkit.Never` | a state that is to come, or one that is not to come before an end | "The kit" |
| Go | `testkit.FailureLog(t, level)`; `serverLog(t)` in `internal/serve` | a product the test starts whose log it does not check: the log is printed where the test fails, so that a wait that timed out says what the product logged | "The watcher" |
| Go | `testkit.Ready(t, c)` | a Cube client the test has just started, before its first step: its first greeting, the one wait the tests of `internal/cubelan`, `cubeio`, `proxy`, `backup`, `engine` and `server` take | "The kit" |
| Go | `testkit.HoldRequest(t, addr, method, path, header, body, n)`, then `Held()` and `Finish(what)`; `testkit.NewMoments(t)` | a request that is to be in flight when the server is stopped or cut off: sent in part and held until the server says it holds it (`100 Continue`), never by a sleep after its head, with the step that follows it waiting for a sign of the server's own; the moments of every step logged | "The kit" |
| Go | `logMark`, `logAfter`, `logAfterN`, `logLines` | the next line of the log's API after an action, in `internal/server` | "The log's cursor" |
| Go | `storekit.Events(t, st, q)` | the log's rows read from the store itself, a count before an action among them: the lines handed to the store's writer written first | "The log's cursor" |
| Go | `stepCount` with `waitSteps`, `waitStepsAtLeast` (`internal/server`) | a count the tests wait for that a watch of the server keeps (the Cube's clock check, the slots' readings, the congruence check): counted once the step's events are out, so that the log read after the wait has them | "A count after its events" |
| Go | `pumpSync` | after a change seen through the API, before the log, the stream's events, the alerts or the next change | "The pump" |
| UI | `answered(page, held=…)`, `ApiReads` | before a test counts what an action read, checks what the answers drew, or measures where a row is for a later measure to be compared with (`row_top`); a read the page's document left open at a `page.goto` that loads from the network (not `about:blank`) or a reload is forgotten, not waited for or worked around | "The page's reads all answered" |
| UI | `reboot_says(page, answer, want)`, `restart_says(page, code, want)`, `software_says(page, element, want)` of `test_error_texts.py` | a route answered anew on one page and its view shown again: the wait is for the text of this answer, `want`, never for what every answer says, which the first answer's text meets already (`show_view` waits for the view alone) | "A second ask on the same page" |
| UI | `show_view_again(page, view)` | a floating question open (restart, reboot, Update) that the test needs open until the answer of the page's reads takes it away: the view shown again by the page's own call, never `show_view`, whose click outside closes the question at once, so that a wait for "the question gone" holds before the answer is drawn; the wait is for all that the answer draws, in one look | "A view shown again, without a click" |
| UI | `motion(page, setting)` of `helpers.py`, with `LATE_MEDIA` of `test_toast_column.py`; `less` of `toast_look` | a system setting emulated with `emulate_media` that the page follows by the browser's `change` event, which a frame of its own brings, late on a slow runner: the test waits until the page shows it, never reads it right after the call or a tick of the page's clock; the other tests that emulate a setting wait for what they check already | "A setting the page follows by an event" |
| UI | `touch_drag(page, x, y, dx, dy, hold_ms=…, lift=…)`, `touch_lift(held)`; `motion(page, "reduce")` before a read of where a smooth scroll ends; `toast_open(page)`, `toast_box(page, text)`, `click_in(page, box, fx, fy)` of `helpers.py` | a finger's gesture (a swipe, a hold): a mouse drag selects text, so the browser's own touch events are sent, a hold run on the paused clock; a scroll that the page makes smooth runs in the browser's time, so a test emulates less motion first and waits for the place it ends at, never one on its way; a click or a box read on the open pile waits for the column's transitions to end | "A finger and a smooth scroll on a paused clock" |
| UI | `taken(page, predicate)` | a check of what an answer drew, or a step it must come before: the page has read its body | "The answer taken" |
| UI | `wait_toast(page, text, …)`, which returns the message's `ToastWords`; `toast_says(page, key)`; `toasts_placed(page)` before a look | what a message at the page's foot says, or how it looks: a card the page has added is hidden until it is drawn (`waiting`, for the first frames, or for as long as the pointer on a preview holds arrivals back), and `inner_text` and `is_visible` read none of it, which a wait that found the card by its text does not wait out: the words by the page's text (`wait_toast`), never `inner_text` of a card's part (`toast_text.txt`), and a look, its box, colour or whether it shows, after `toasts_placed` | "A message's words, not its rendered text" |
| UI | `toast_aside(page, text, aside=True)`, with `show_toast(page, text, …)` under `held_timers(page, "toast")` | what the column of messages does while a question box is open: it steps aside (the class `aside` of `#toasts`) and drops nothing, a message that has a time included (UiCleanup.D107-A): read from the store (`toast_look`) and from the class, waited for, never from a timer; the message is held, so that its reading time does not take it on a slow runner | "A timed state held" |
| UI | `released(page, route, fallback=False, **answer)` | a request the test holds, let go: its answer taken by the page, waited for as long as the page waits for it, before a check of what it drew or of what the server holds, and before a cleanup it must come before | "A held request let go" |
| UI | `after_pages(lambda: remove_user(name))`; `answered(page)` before a removal in the test's body | a user or a Cube taken off the server: in a cleanup once the test's pages are closed, never in a `finally` with a page open, whose next read meets a 404; where the test looks at the page after it, once the page's reads are answered | "Data removed under the page" |
| UI | `wait_held(page, sent, n=…)`, `sent_requests(page, method, pattern)` | what a request carried, or that a write was not sent again | "The request itself" |
| UI | `boxes(page, *targets)`, `assert_over_rooms(page, target)` | where several elements are, compared: their boxes read at one moment, inside `settled(page, lambda: boxes(page, a, b), ok)` where the layout may still be moving, never with a `bounding_box()` each (the idioms guard fails two of different elements whose results are used together); a notice that lies over the rooms | "One moment for several boxes" |
| UI | `heading_levels(page, where)` | the headings of a page, whose order and levels are compared: every one read in one turn of the page's, in the order of the page, and each taken for its kind of title by the headers' model, so that no level is skipped, never heading by heading through locators, between which the page may draw | "The levels of the page's headings" |
| UI | `x_room(page, line, boxes)`, `assert_error_x(page, line, boxes, field, back)` | what a result line's × takes, or that a dialog's error has its × and moves nothing: the line's height and the buttons' tops read in one page call with the ×, with a spacer of its width and with it away, never reads a frame apart; with `field` or `back` the × is pressed and the focus is back there | "A result line's ×" |
| UI | `assert_error_colour(page, line, dialog)` | that an error line is in the colour of an ordinary result line's error, read in the same page in light and in dark (a `p.cubes-msg.bad` probe set beside it, which must differ from the text's colour), and with `dialog` that axe finds nothing in it in either | "A result line's ×" |
| UI | `close_result(page, line, focus)` | a result line's × pressed and the line closed: gone, hidden or, where it is kept, empty, waited for with the scaled deadline; the focus given back to `focus` | "A result line's ×" |
| UI | `wait_until`, `settled(page, look, ok)`, `open_details(details)` | a state the page is to draw, one whose element is not drawn yet among them (`looked`, `LookThrew`); a look that takes several calls, one that opens a list among them; a loop that would answer or look again | "Waits and cleanups"; "What a test tells of a device or a room"; "The scale" |
| UI | `QUIET_JS` | a page script that applies a source and reads the page again within the page, once its requests are quiet | "The scale" |
| UI | `SECONDS_FROM` and `SAID` of `test_header.py`, with `wait_until(page, expr, seconds)` | a display that counts on, such as a time "ago" or a clock, shows each value for one second only: the test reads the moment it set the value from, and waits until the display shows any of the values from then on (`SECONDS_FROM`, a set of them), never the single value computed from its start, which a browser that stalls on a busy runner skips; `SAID` words what the display said for the failure | `tools/ui-test/test_header.py`, `test_reads_times_ago` |
| UI | `stream.mark()`, `stream.wait(…)` | the page's next event after a mark | "The stream watched" |
| UI | `wait_rooms`, `wait_started`, `wait_log_live` | the page's start, after a load, a reload or a sign-in of a test's own too; the log taking the stream's state events | "The page's start"; "The log live" |
| UI | `sign_in(page, user, password)`, or `sign_in(page, key=True)`; `wait="started"` or `wait=None` | a sign-in of a test's own, by password or key: the card closed, the page's start over (`started_again`) and the tiles shown, with no fixed pause; no test fills the card for a sign-in, and a new way to sign in extends `sign_in` | "The sign-in" |
| UI | `stream_tickets(page)`, then `started_again(page, seen)` | what the reads after a sign-in of the test's own bring, the settings or the notice of the changes not saved, where `sign_in` is not used (`wait=None`): never `state.eventsOpen` alone, which a session ended on a running page leaves true | "The page's start after a sign-in" |
| UI | `own_page(new_context, guard, watch, me=…)`, `answer_all(held, …)`, `remove_user(name)`, `revoke_keys(label)` | a page of the test's own (bare, loaded with who is in stubbed, in the app, under the clock), the held writes answered, a user or the keys a test made removed: the helper has an option for what a caller needs, and no test file starts a page or removes a user in a way of its own | "The near-copies of helpers" |
| UI | `open_fold`, `close_fold`, `toggle_fold` | a step inside a fold, after the fold's `toggle` | "A fold opened" |
| UI | `commit_field(field, value, keep_focus=False)` | a value typed into a field the page saves or pushes at its `change`: one change, the browser's as the field is left, not one of the test's that the field's blur repeats later | "A value typed and committed once" |
| UI | `mark`, `replaced`, `frames` | that data which came took nothing from the user | "The same element" |
| UI | `safe_route(page, pattern, handler)` | every route of a test's: a request still on its way when its page closes is let go | "One safe route" |
| UI | `Refusal(page, pattern, method, armed=…, status=…, error=…, watch=…)`, with `message_line(page)` and `settled` | a write the server does not take, then the next one that it does, in one test (a 401 by default, any status with `watch`): the page's line for the failure, and what takes it back | "A save the server does not take" |
| UI | `stub_for_life(page, pattern, answer, status, handler)`; `stub_integration_users(page)` | a stub of what the server does not have (an integration's user and its keys and identities): never removed, since a read of an open panel that is still on its way when the route goes meets the server's 404, which the guard fails | "A stub for the page's whole life" |
| UI | an end of the page's own: a later read through the same route, a timer it has not set | that an action brought nothing | "Nothing came, against an end" |
| UI | `ask_from(page, user)`; `frames(page)` after another call of a part, for its passive effect | the password dialog opened from a control of the page's own, before a step that moves the focus or reads it: the form's passive effect gives the field the focus a frame after the dialog is open, with no signal that it ran, so the wait is for the draws that carry it (`frames`), never for a time | "The password dialog settled" |

### The server's own traffic, or an earlier test's leftovers

What reaches a test that it did not cause:
the server's poll, a reconnect and the events they bring,
and what a test before it left on a server or a fake Cube it shares:
a write on its way, a session, a warning, an integration, a setting;
the numbers the server writes into its lines and rows,
where six digits of a code are found by chance.

| Suite | Helper | When a test takes it | In full |
|-------|--------|----------------------|---------|
| Go | `startServer(t, …)` | every test of `internal/server`: a server, a fake Cube and a store of its own | "The start" |
| Go | `testkit.HoldsSecret(text, secret)` | a check that a log, the audit or the store holds no secret, where the secret is a one-time code of six digits (the app's code, a first code, a wrong one): the digits of a longer number in the text (the fraction of a time, an id) are no leak, and a plain `strings.Contains` of the code fails once in ten thousand runs of the sign-ins' log; a token, a base32 secret or a code with a dash stays a plain `strings.Contains` | this row; "The kit" |
| Go | `quiet()` | a test that no poll or refresh of the server's may meet | "The start" |
| Go | `cubewatch.Except('l')` | what the fake Cube received since a mark, without the polls | "The watcher" |
| Go | `storekit.Open(t, dir)` | a store of the test's own, a copy of the template | "The store's template" |
| Go | `serialTests`, `testkit.Swapping(t)`, `testkit.ParallelOrListed` | a test that changes what the whole process shares | "Parallel tests" |
| Go | the drift rig's `r.check()`, `r.checkWhile(room, why)`, through `scanRooms` | a room check the server's own work would leave a room out of: a structure change, a command to the room queued, a write to it open | "The kit" |
| UI | `serve -poll 0`; `POST …/cubes/<serial>/refresh` | the server sends its fake Cube nothing between a test's steps; a test that needs a read asks for it | "The server sets"; "A test that needs a read asks for it" |
| UI | `known_cube`, which resets the fake Cube (`Reset`, through its control's `POST /reset`), and `writes_shown` | each test file from the recorded Cube, with no write on its way | "A test file starts from the recorded Cube" |
| UI | `server_as_found`, `server_left`, `LEFT_FOR_GOOD` | each test file leaves the server as it found it, or fails naming what it left | "A test file leaves the server as it found it" |
| UI | `pairing_clean`, `pairing_settled()` | a test that pairs: the fake Cube's pairing stopped and its paired device removed, before and after | "The kit" |
| UI | `ended_sessions` | the sessions a test's sign-ins made, ended after it | "A test's sessions ended" |
| UI | `clear_preferences`, `alerts_after` | before every page: the token's user's preferences gone, the log's warnings seen and left out of the page's alerts | "The warnings seen" |
| UI | `failed_sign_ins_settled` | after every test: the failed sign-ins the server holds open settled, so that no later page shows their notice | "A test's failed sign-ins settled" |
| UI | `own_id(what)` | what a test makes on the shared server that no API removes | "An id of the test's own" |
| UI | `server_holds_settings(holds, token=None, **values)` | a test whose outcome depends on whether the server holds the user's settings | "Whether the server holds the user's settings" |
| UI | `start_pushed(page)` | two readings of what the server holds compared, or a change that is to be a push of its own: the settings the page's start sends by itself, landed | "Whether the server holds the user's settings" |
| UI | `Reads`: `reads.cube`, `reads.device`, `reads.room`, `reads.change`, `reads.keep` | what a test shows the page, kept through the page's reads and the server's own events | "The page's reads answered"; "What the reads keep"; "What a test tells of a device or a room" |
| UI | `isolate_log(page, reads)` | a log of the test's own lines | "A log of the test's own lines" |
| UI | `stub_me(page, capabilities)` | the page signed in with given capabilities, as `viewer1`, a user the runner makes in every set | `tools/ui-test/README.md`, "The fixtures" |

### The fake doing less than a Cube

A test that passes against the fake only because it does less than a Cube,
or fails because of it:
a command the fake answers and never applies,
a line it records only while it answers,
a device or a problem it never has,
an event it delivers at once, a stub that answers calls it was not meant for.

| Suite | Helper | When a test takes it | In full |
|-------|--------|----------------------|---------|
| Go | `TestFakeHandlesEveryCommand`, with its `acknowledgedOnly` | a new command builder: the fake carries it out, or the test names why not | "A write's deadline" |
| Go | `fc.OnReceive` and `cubewatch.Lines`, with `fc.SetSilent` | a line written behind a poll the fake's silence holds | "The watcher" |
| Go | `takeConfig` | a C line a reconnect is to keep, as a Cube's greeting carries what its devices took | "Parallel tests" |
| Go | `fc.Pause()`, `fc.Resume()` | a Cube that goes and comes back on its address | "Ports" |
| Go | `fc.KeepErrors(true)` | an error flag that is to last through the server's `r:`, as a device the Cube cannot reach is flagged again at each radiogram: the fake's `r:` clears the flags of the devices it lists otherwise, as a Cube's does | "The kit" |
| UI | the fake's `-free-slots 50` and `-pair` (`run.sh`) | a Cube's free memory slots; a device that joins pairing | "The server sets"; `tools/ui-test/README.md` |
| UI | `reads.device(rf, like=…)`; the guard's stubs (`CUBES_STUB`, `FOUND_STUB`, `JOINED_STUB`) | a device, a problem or a found Cube the fixture lacks, told with GETs alone | "What a test tells of a device or a room"; section 2, "How the regions came to pass it" |
| UI | `AlertsStub(page, alerts)` | the log's open alerts and their settle, as the test tells them: an alert of a kind a person settles, which the server set never has, in place of the server's, which change with the run | "The log's open alerts answered" |
| UI | a stub of something the page shares, such as random numbers (`crypto.getRandomValues`), the clock, `fetch` or a media query: it answers only the calls the test means and hands every other call to the original | a source the page draws from for other reasons than the test's: an idempotency key on a write, on one branch, drew from the same `crypto.getRandomValues` that a test had replaced, and so took the test's numbers | this row |
| UI | the hold options of `fake_bridge.js` (`holdSettings`, with `window.__fakeBridge.answerSettings()` to let the answer go); its header says each option | an event the fake bridge delivers at once, where the app keeps events in order behind an answer still in flight: a test that needs the event ahead of an answer holds the answer, lets the event come, and then lets the answer go | `fake_bridge.js`, its header; `test_connect.py`, `test_connect_appearance_waits_for_the_app` |

### Host noise

What the host does beside the test:
a slow or loaded runner, the pace of the race detector or of QEMU,
a port another program takes, the tests running beside it.

| Suite | Helper | When a test takes it | In full |
|-------|--------|----------------------|---------|
| Go | `testkit.Listen(t)`, `testkit.ListenPacket(t)`; `testkit.Ports` with `Hold`, `Taken`, `Keep`, its `Listen` handed to a product's listen hook (`server.Options.ProxyListen`) | a port the test uses, held from its first listen to its end; a port a product listens on, held until the product's listen, or `Keep`'s across a stop and a new start | "Ports" |
| Go | `testkit.FreeAddr(t)` | an address a product takes as an address alone, with no listener and no listen hook to hand it: the built binary's `-proxy`, the Windows service's `-listen` | "Ports" |
| Go | `testkit.FreeUDPAddr(t)` | a UDP address the product opens by itself and shares, where a socket at port 0 can be given a port another test's holds: the server's `Options.DiscoveryAddr`, which the rig sets from `127.0.0.1:0` | "Ports" |
| Go | `testkit.BindOrSkip(t, err)` | a listen that failed: a skip only where the platform lacks the address | "Ports" |
| Go | `testkit.RefusedAddr(t)` | an address where a dial is to be refused, for a Cube, a proxy or a server that is not there: held by a socket until the test ends (on unix bound and connected to a second socket, on Windows bound alone), never a listener closed, whose freed port another package's test, running beside this one, can take and answer (a 404 where the test expected a refusal) | "Ports" |
| Go | `testkit.Closed(t, ln)`, `testkit.Ports.Closed(t, addr)` | a test that a product stopped listening: it asks the listener the product was handed or opened, never a dial of the freed port that is to be refused, which another package's test, running beside this one, can take and answer | "Ports" |
| Go | the host's load per core, the scale where `MASSIMO_TEST_SCALE` is not set; `testkit.TimedOut` in a failure of the test's own words | a local run beside other runs, on a loaded host: no test sets it, and a wait's failure names the scale it used | "The scale" |
| Go | `make race`, with its scale and `RACEGCFLAGS` | a `-race` run, by hand too | "The scale"; "The race detector" |
| Scripts | `workdir_start <dir> <log> [NAME=value…] <program> [<arg>…]` of `tools/workdir/workdir.sh` | a script that starts a program in the background and stops it later, never with a `&` of its own around a subshell or a function: in `<dir>`, with a clean environment, its output in `<log>`, and `$!` the program's own PID, so that its `kill` stops the program | [tools/workdir/README.md](../tools/workdir/README.md), "The functions" |
| Scripts | `workdir_until <pid> <seconds> <command>` of `tools/workdir/workdir.sh` | a suite's script that waits for a program it started to say it listens, or to answer: as long as the program runs, for two minutes at most, one that has exited failing at once | [tools/workdir/README.md](../tools/workdir/README.md), "The functions" |
| Go | `awayWait` | a wait for the Cube client to see a fake that closed: the kit's wait, a poll on its way ending with the connection | "Parallel tests" |
| Go | `regreeted(t, fc, rt)` | the fake Cube drops the client's connection, as a Cube that closes it does, and the test goes on once the client has read the next greeting, within `awayWait` | "Parallel tests" |
| Go | `movedTo3` of the moving Cube's rig, its client's backoff 50 ms (`cubeOptions`) | a wait for a Cube at its new address: the connections since the move, a refused dial tried again soon | `internal/server/discovery_test.go`, `movingCube` |
| UI | `UI_TEST_SCALE`, where it is not set the host's load per core, named in the run's first line; `run.sh`'s retry, at four times the scale, with the trace | a slow or loaded runner, a local run beside other runs; the retry's trace slows the page too | "The scale" |
| UI | the run's ports (`UI_TEST_API_PORT`, `UI_TEST_CUBE_PORT`, `UI_TEST_DISCOVERY_PORT`, `UI_TEST_CONTROL_PORT`) | a run beside another, each on ports of its own | `tools/ui-test/README.md` |
| UI | `HOST_NOISE` of `conftest.py` | a console line of the host's, not the page's: Chromium's `net::ERR_NETWORK_CHANGED` when the host's network changes | "The host's console lines" |
| App | `run.sh`'s deadline for the emulator's first boot, 420 s times the host's load per core where `APP_EMU_BOOT_TIMEOUT` gives none | the boot and the first setup on a loaded host, where the emulator waits for the host's CPUs and the system kills and starts SystemUI again until one starts in time | [tools/app-emulator/README.md](../tools/app-emulator/README.md), "The first boot's time" |
| App | `Page(sc)`'s `waitFor` and `run`; `Wait.until`, `Wait.within` | an answer the app's main thread gives late, held up as at the WebView's first start: each try asked again within 30 s, never a loop or a latch of the test's own | [tools/app-emulator/README.md](../tools/app-emulator/README.md), "How a test waits" |
| App | `Wifi.settled(ms)`, `Wifi.cycle(ms)` | a test that changes the phone's network by Wi-Fi off and on: the app hears of the default network alone, which a Wi-Fi not yet checked or not connected leaves to the mobile data, so Wi-Fi is taken only once it is the default, and a failure names the device's networks, not only that the default did not change | [tools/app-emulator/README.md](../tools/app-emulator/README.md), "How a test waits" |
| App | `Page(sc)`'s `waitConnectPage` | the first wait after a launch: the blank document before the connect page is complete too and has the app's channel, and a script run in it is lost when the page replaces it | [tools/app-emulator/README.md](../tools/app-emulator/README.md), "How a test waits" |
| App | `Host.stamp()`, `Host.refusedSince(stamp)` | rows of refused requests, which the server writes once their minute is over, so that a row's id comes after the later steps and is blamed on one: judged by the time of the first refused request, from the server's clock before the step; a row that straddles the stamp fails the test, and a row names only its first request's action | [tools/app-emulator/README.md](../tools/app-emulator/README.md), "How a test waits" |

### The guards and the soak

A guard keeps a pattern closed once its helper is there;
the soak finds a flaky test that the runs of its pull request did not.

| Suite | Guard | What it holds | In full |
|-------|-------|---------------|---------|
| UI | `tools/ui-test/idioms/` (`go test ./tools/ui-test/idioms`) | per test file, the fixed pauses (`wait_for_timeout`), the plain routes, a copy of a kit helper's name, the writes of the page's state, the fills followed by a change of the test's own, the deadlines of a test's own, the users and Cubes removed in a `finally` and the boxes of two elements read apart (two `bounding_box()` reads of different expressions whose results are used together, outside `settled(…)` and `boxes(…)`, not in a function that pauses the page's clock), and per file of the suite the literal timeouts of 1000 ms or more, and the names a test file imports from another test file, each against its list, whose counts may fall and may not rise; and two functions of two files of the suite that are copies of each other, unless `copies.txt` lists the pair with its reason | "The old idioms counted"; "A helper taken from a test file, or copied"; "The page's state written"; "Data removed under the page"; "One moment for several boxes" |
| UI | `guard` (`conftest.py`, autouse) | a test fails on a console error, a page error, a route's problem (`safe_route`) or a horizontal scroll left at its end | `tools/ui-test/README.md`, "The fixtures" |
| Go | `tools/helpers` (`go test ./tools/helpers`) | a helper, a function without a receiver that is no test, of a test file under `app`, `cmd`, `internal`, `packaging` and `tools`, whose body (comments and blanks apart) is another package's, or whose name, its first letter folded, and parameter and result types are those of an exported function of `internal/testkit`: a pair not in `tools/helpers/allowed.txt`, with its reason, fails the test, and so does a line no pair needs, so the list only falls | "The authors' rule"; "The kit" |
| Go | `TestKitListed` of `tools/helpers`; `TestKitIndex` of `tools/ui-test/idioms` | the kits' lists: a name of `internal/testkit` and its packages with no row in "The kit", or a row of a name gone, and a public name of `helpers.py` or `conftest.py` with no line in the index of `docs/ui-testing.md`, section 1, or a line of one gone: the failure says which row or line to add or remove | "The authors' rule"; "The kit" |
| Go | `TestNoHandMadeRefusedAddr` of `tools/helpers` (`go test ./tools/helpers`) | a dead address made by hand: a test file that opens a listener (`net.Listen`, `testkit.Listen`) or a test server (`httptest.NewServer`) and uses it for its address alone, closes it and uses the address after; a place that stays is listed in `tools/helpers/refused.txt` with its reason, and the list is empty; the dead address of a test is `testkit.RefusedAddr` | "Ports" |
| Go | `TestNoHandMadeRequests` of `tools/helpers` (`go test ./tools/helpers`) | a request built by hand: a call of `http.NewRequest`, `http.NewRequestWithContext`, `http.Get`, `http.Post` or `Get` on a call of `Client`, in a test file under `app`, `cmd`, `internal`, `packaging` and `tools`, fails unless the comment directly above it reads `// Built by hand, not through <helper>: <reason>`: the helper a function of `internal/testkit` (`testkit.Request`) or of a test file of the same package (`callWith`), the reason not empty; the comment is the allowance and there is no list file, and the core's own files (`internal/testkit/request*.go`) are the one exception; a form in a string or a comment is no site, `httptest.NewRequest` (a request for a handler) and `Get` on a client of the test's own are not read, and a reason's truth is for review | "Which helper do I need?"; "The authors' rule"; "Still written by hand" |
| Go | `TestNoFailingRequestOffTheTest` of `tools/helpers` (`go test ./tools/helpers`) | a request that fails the test from another goroutine: a call of `testkit.Request`, or of a function or method of the package's test files that reaches it, in a `go` statement, a `.Go(func…)`, `time.AfterFunc`, `context.AfterFunc` or a function handed to a runner of the package's tests (`atOnce`); no list and no comment excuses a place; it does not see a callback that the product, a server or a fake Cube runs, nor a helper reached through a struct field or an interface, and it takes two methods of one name for one | "The requests of a server test" |
| Go | `TestUnscaledWaits` of `tools/helpers` (`go test ./tools/helpers`) | a wait by a literal that the scale does not give (`time.Sleep`, `time.After`, `time.AfterFunc`, `time.NewTimer`, `time.NewTicker`, `time.Tick`, `context.WithTimeout` and `WithDeadline` with their `Cause` forms, a connection's `SetReadDeadline`, `SetWriteDeadline` and `SetDeadline`, an elapsed-time guard `time.Since(start) > d` or `time.Now().Sub(start) > d`, also through a variable assigned from either, of a duration written out), in a test outside the benchmarks: it fails unless the duration is `testkit.Scale`'s (a variable or a function of which every value is), or the line, or the line above it, says `// Built by hand, not through <helper>: <reason>`, the helper a function or a method the module declares and the reason at least three words; it does not read the reason, nor whether the helper is the closest one | "Still written by hand"; "The scale" |
| Go | `TestOnlyTestsImportTheKit`; `TestParallelOrListed` | only test files import the kit and the fake push receiver (`internal/push/pushtest`); each test runs in parallel or is listed with its reason | "The kit"; "Parallel tests" |
| Documents | `tools/doccheck/links.py`, `headings.py`, `settings.py` (`python3 tools/doccheck/links.py`, `…/headings.py`, `…/settings.py`; `--self-test` tests each); CI's Guidelines job | a `MASSIMO_*` setting the program reads without a row in `docs/admin/configuration.md`, or a row for one it does not read; a relative link or anchor of a document or of the site's pages that resolves to nothing (in a document only a heading is an anchor, as the site's converter reads it: an id or name in its raw HTML is none, since the site shows raw HTML as text), an image one names that is not committed, a picture of `docs/screenshots/` that the screenshot run does not take or one it takes that is not committed, a block of commands of the Linux install pages that `tools/install-test/blocks.py` does not classify, or one that no scenario runs and that changed, a link out of the channel in the landing page or `docs/fragments/`, a "(since x.y)" above the line of `packaging/line`, and a cited heading or document that is not there, a released migration's excused by exact citation in `headings.py` | each script's description; `GUIDELINES/project/CI.md`, section 4 |
| UI | the soak: `UI_TEST_REPEAT`, `UI_TEST_SHUFFLE`, `soak_summary.py` | each test three times in a seed's order: one that leans on the test before it, on a file before it on its worker or on a window a loaded runner overruns fails in some of its repeats | `GUIDELINES/project/CI.md`, section 2; `tools/ui-test/README.md` |

## How a Go test waits

The Go tests run against the fake Cube and need no hardware and no network (the contract,
"Tests").
Most of what they check happens a little later than the call that caused it:
a line reaches the fake Cube, the event pump hands an event on,
a backup is written.
The sections from here to the end say how a test waits for that.

## The rule

A test waits for the thing it checks, never for a fixed time.

- **A thing that is to happen** is waited for until it holds,
  and the test goes on the moment it does.
- **A thing that is not to happen** is checked until something that shows it
  would have happened by then: a later line, an event, a count.
  A sleep proves nothing on a slow runner,
  where the thing would have come later.
- **Every wait's length takes the scale**, so that a slow runner waits longer:
  every deadline after which the test fails.
  Lengthening that can only let a slow runner pass;
  lengthening any other time can change what the test checks.
  A wait that stays by a literal says why, in a comment of one form
  ("Still written by hand"), which `go test ./tools/helpers` asks for.

## The kit

`internal/testkit` holds the waits; only test files import it,
and its `TestOnlyTestsImportTheKit` fails where another file does.
The guard holds the fake push receiver, `internal/push/pushtest`, alike:
neither is shipped (`GUIDELINES/config.ini`, `project.shipped`),
and a package taken out of the shipped paths so joins its list, `testOnly`.

| Call | What it does |
|------|--------------|
| `testkit.Eventually(t, what, cond)` | checks `cond` every 10 ms until it holds; fails after 5 s, scaled: "timed out after 10s (scale 2 from MASSIMO_TEST_SCALE) waiting for *what*", the length as scaled, then the scale and where it came from ("The scale") |
| `testkit.Within(d, cond)` | reports whether `cond` holds within `d`, scaled, and fails nothing |
| `testkit.Never(t, what, cond, end)` | fails where `cond` holds before `end` does, or where `end` does not come within 5 s, scaled; checks `cond` once more when `end` holds |
| `testkit.Scale(d)` | `d` times the scale: for a deadline the kit does not hold, such as a `select` on a channel |
| `testkit.TimedOut(d)` | how a wait's failure begins, "timed out after *d* (*the scale*)": for a helper that words its own failure, as `pumpSync` does |
| `testkit.Ready(t, c)` | waits for the first greeting of a Cube client (`cubelan.Client`, through the interface `testkit.Greeter`, so that the client's own tests take it); fails after 5 s, scaled, naming the Cube's address and whether the client stood connected or lost |
| `testkit.Between(t, what, got, before, after, d)` | fails unless `got`, a time the product set `d` after a moment of its own, lies from `before+d` to `after+d`, both bounds and the moments in its failure; `d` 0 checks the moment itself |
| `testkit.DayBetween(t, what, day, before, after)` | fails unless `day`, a date as YYYY-MM-DD, is the day of a moment from `before` to `after`, in `before`'s time zone (`before.UTC()` for a date written in UTC) |
| `testkit.Gate` | a wait of the product's that the test holds until it lets it go, through the product's hook for the tests: `Pass` waits while the gate is held (`Hold`, until its release; `Open`), and `Held(t, what)` waits until something waits there ("A write's deadline", "A hold the test lets go") |
| `testkit.HoldRequest(t, addr, method, path, header, body, n)` | sends a request's head, with `Expect: 100-continue`, and the first `n` bytes of its body, and keeps the rest: `Held()` waits until the server answers `100 Continue`, which Go's server does when the handler first reads the body, that is, until it holds the request; `Finish(what)` sends the rest and reads the answer, and fails with the read's error where none comes ("A request in flight at a stop"); `Mark(what)` and `MarkAt(what, at)` add the test's own steps |
| `testkit.Request(t, base, method, path, token, body, opts...)` | sends a request to the server at `base`, its URL as a string, through `http.DefaultClient`, and returns the response, its body closed, and the body's text: `Authorization: Bearer <token>` always (an empty token sends the bare word `Bearer`, which a server counts as a guess toward its lockout), `Content-Type: application/json`, the headers of `WithHeaders` over both; a request that cannot be sent, or an answer that breaks off, fails the test with the method and the URL ("The requests of a server test") |
| `testkit.TryRequest(base, method, path, token, body, opts...)` | `Request` with no test: the error comes back and no call fails or logs, so that a goroutine other than the test's may send; for an answer that broke off the response and the text so far come back too; of the options with `OpenBody`, the caller closes the body |
| `testkit.HoldsSecret(text, secret)` | whether `secret` stands in `text`, for a test that a log, an audit or a store keeps no secret: `strings.Contains`, except for a secret that is only digits, a one-time code, which is found only where no digit stands directly before or after it, since six digits taken at random are in the numbers of a log now and then (the fraction of a time, an id); an empty secret is found in every text, so that a test that was not given its secret fails ("The server's own traffic, or an earlier test's leftovers") |
| `testkit.NewMoments(t)` | the times of a test's steps, one line each by time, as the test marks them (`Mark`, `MarkAt`), logged as the test ends: go test shows them for a test that failed, and for every test with `-v` ("A request in flight at a stop") |
| `testkit.For(d)`, `testkit.Every(d)` | options of the three waits: another length than `testkit.Wait` (5 s), another tick than `testkit.Tick` (10 ms) |
| `testkit.Cleanup(t, f)` | `t.Cleanup(f)` that lets go of `f` as it runs, so that a finished test keeps no store or server that `f` closes ("A cleanup that holds something big") |

The rest of `internal/testkit`,
a row for each exported name that the table above does not hold
(`go test ./tools/helpers` fails where one lacks its row,
or a row names one that is gone):

| Call | What it does |
|------|--------------|
| `testkit.Wait`, `testkit.Tick` | the length of a wait (5 s) and the tick of its check (10 ms), before the scale |
| `testkit.ScaleVar` | the environment variable that scales every wait, `MASSIMO_TEST_SCALE` ("The scale") |
| `testkit.QuickReplyTimeout`, `testkit.LiveReplyTimeout` | the reply timeout of a quick test Cube client, 50 ms, which a fake that answers nothing soon loses; and of one whose connection must stay up, a scaled second |
| `testkit.QuickPollInterval` | the poll interval of a quick test Cube client, 100 ms, the client's own pace and so not scaled |
| `testkit.Option` | what `For` and `Every` give a wait |
| `testkit.Greeter` | the interface `Ready` takes: a client with a first greeting |
| `testkit.NewWatch(show)`, `testkit.ChanWatch(t, ch, show)` | a watch of items fed by the test, or from a channel the test would read itself; `show` words an item in a failure |
| `testkit.Watch`, `testkit.Cursor` | the items of a feed and a place in them: the cursor is taken before an action (`Mark`) and a wait goes on from where the last stopped |
| `testkit.Watch.Add(items...)`, `testkit.Watch.End(err)`, `testkit.Watch.Ended()`, `testkit.Watch.Err()` | the feed's side: items in, the feed's end with its reason, whether it ended, why |
| `testkit.Watch.Mark()`, `testkit.Watch.Since(from, match)`, `testkit.Watch.Count(from, match)`, `testkit.Watch.Seen(from, match)` | the reading side: the cursor after the last item, the matching items from a cursor, their number, and a condition that holds once one came |
| `testkit.Watch.Await(t, from, what, match)`, `testkit.Watch.AwaitN(t, from, what, n, match)`, `testkit.Watch.AwaitAll(t, from, what, matches...)` | waits for the next matching item, for n of them, for one item per match in any order; each returns the cursor after what it took |
| `testkit.Watch.Never(t, from, what, match, end)` | fails where a matching item comes before `end` holds |
| `testkit.Watch.Has(t, from, what, match)`, `testkit.Watch.HasNot(t, from, what, match)` | the check, once the action is over, that a matching item is there or none is: no wait |
| `testkit.Record`, `testkit.LogWatch(level, tee...)`, `testkit.FailureLog(t, level, tee...)` | a log record as a watch keeps it, a logger with the watch of its records, and the same that prints the records of a failed test at its end |
| `testkit.Msg(msg, attrs...)`, `testkit.MsgAt(level, msg, attrs...)`, `testkit.Contains(has...)`, `testkit.ContainsAt(level, has...)` | matches for a record: by its whole message and attributes, or by parts of its line; the `At` forms for one level only |
| `testkit.ReadLog(w, r)` | feeds a watch with the records of a child process's log, a line of slog's text or JSON handler each |
| `testkit.Event`, `testkit.Kind(kind, has...)`, `testkit.StreamWatch(t, body)`, `testkit.ReadEvents(w, r)` | an event stream's event or comment, a match for one by its kind and data, the watch of a stream's body (its `Err` tells an end from a cut), and the reader that feeds one |
| `testkit.Clock.Now()`, `testkit.Clock.Add(d)`, `testkit.Clock.AfterFunc(d, f)`, `testkit.Clock.Pending()` | the clock `NewClock` makes: its time, moving it on and running the timers that came due, a timer, the timers still to fire |
| `testkit.NewClock(at)`, `testkit.Clock`, `testkit.ClockTimer`, `testkit.ClockTimer.Stop()` | a clock that stands at `at` until the test moves it, its type and its timer; `Stop` as `time.Timer`'s |
| `testkit.Gate.Pass()`, `testkit.Gate.Hold()`, `testkit.Gate.Open()`, `testkit.Gate.Waiting()`, `testkit.Gate.Held(t, what)` | the gate's calls: the product's hook waits in `Pass`; the test holds (`Hold` returns the release), opens whatever holds, counts what waits, and waits until something does |
| `testkit.HeldRequest`, `testkit.HeldRequest.Held()`, `testkit.HeldRequest.Finish(what)`, `testkit.HeldRequest.Mark(what)`, `testkit.HeldRequest.MarkAt(what, at)` | what `HoldRequest` returns and its calls, as described in its row |
| `testkit.RequestOption` | what `Request` and `TryRequest` take after their arguments: the options below, applied in order, the later setting over the earlier |
| `testkit.WithHeaders(h)`, `testkit.WithHost(host)` | `h` set on the request after its defaults and so over them (`{"Authorization": ""}` sends the header with no value); the host the server reads, which Go's client takes from the request and not from a `Host` key of the headers |
| `testkit.WithoutEmptyToken()` | the token's header only where the token is not empty: an empty token sends no `Authorization` at all, where the default sends the bare `Bearer`; `WithoutToken`, `Raw` and an `Authorization` of `WithHeaders` go over it |
| `testkit.WithoutToken()`, `testkit.WithoutContentType()`, `testkit.Raw()` | no `Authorization` header at all, the content type kept; no default `Content-Type`, the token's header kept (an empty token's bare `Bearer` too); the raw mode, both of these, with only the test's headers, as a browser's fetch from another page sends |
| `testkit.HeadersOnly()`, `testkit.OpenBody()` | the answer's headers and no more: the body unread and closed at once, within 5 s scaled, for a stream whose end the test does not wait for; the body unread and open, for `testkit.StreamWatch`, closed at the test's end (`Request`) or by its caller (`TryRequest`) |
| `testkit.Moments`, `testkit.Moments.Mark(what)`, `testkit.Moments.MarkAt(what, at)` | the times of a test's steps and the calls that mark one |
| `testkit.Listen(t)`, `testkit.ListenPacket(t)`, `testkit.BindOrSkip(t, err)` | a loopback listener or UDP socket at a port the system chose, open until the test ends, to hand to a fake Cube or a product's listen hook; the skip of a platform that lacks the address, a failure on any other error |
| `testkit.Closed(t, ln)` | whether a listener is closed, asked of its own socket, at once and without taking a deadline or a connection from an accept in progress: the check that a product stopped listening, where a dial of its port would not show it, since the freed port is another program's to take; a kept port's listener is closed where the product closed it ("Ports") |
| `testkit.FreeAddr(t)` | an address of the loopback that was free a moment ago, for a product that takes an address alone: its port lies below those the system gives to a listener at port 0 or an outgoing connection ("Ports") |
| `testkit.FreeUDPAddr(t)` | a UDP address of the loopback where no socket is, for a product that opens a socket there by the address alone and shares it: in FreeAddr's range, below those the system picks from for a socket at port 0, and none twice in the process ("Ports") |
| `testkit.UnderFIPSOnly(t)` | whether the top-level test runs under `GODEBUG=fips140=only`; where it does not, it runs the test again in a process of its own under it, fails where that run does not pass, and returns false, the caller then returning; skips with `-short` |
| `testkit.RefusedAddr(t)` | an address of the loopback where a dial is refused until the test ends, for a Cube, a proxy or a server that is not there: its port is held by a TCP socket, bound and connected to a second socket on unix and bound alone on Windows, so that the system gives it to no other socket that asks for any port, as it can give the port of a listener closed (a bind at the exact address fails on Linux and Windows, and can succeed on macOS and the BSDs) ("Ports") |
| `testkit.HoldAsRename(t, path)` | Windows only: holds the file as a rename does for its moment, so that `os.Open` is refused with a sharing violation until the returned function or the test's end lets go |
| `testkit.Ports`, `testkit.Ports.Hold(t)`, `testkit.Ports.Taken(t)`, `testkit.Ports.Keep(t)`, `testkit.Ports.Closed(t, addr)`, `testkit.Ports.Listens(addr)`, `testkit.Ports.Listen(addr)` | a product's listen hook for ports the test holds: one handed once (`Hold`), one that the test gives (`Taken`), one kept through stops and starts (`Keep`); whether the product closed the listener of the last listen (`Closed`), the count of listens and the hook itself ("Ports") |
| `testkit.Swapping(t)`, `testkit.SwapVar` | marks a test that swaps a package variable, so that a swap in a parallel test fails at once ("Parallel tests") |
| `testkit.ParallelOrListed(t, dir, serial)` | a package's check that each test runs in parallel or is listed with its reason ("Parallel tests") |
| `testkit.FileTemplate(name, build, check)`, `testkit.WriteNew(path, b)` | a file built once per test binary and copied for each test, and the copy's write ("The store's template") |
| `testkit.SettingsFile(t, text)` | a settings file (`.env`, mode 0600) with the text, in a temporary directory; its path |
| `testkit.CertPair(t, dir)` | a self-signed certificate for localhost, valid an hour, and its key, as `cert.pem` and `key.pem` in dir; their paths and the certificate's DER bytes (`certs.Fingerprint` of them is its fingerprint) |
| `testkit.FileTree(t, root)` | what is under root as a map: each file's content, each directory as "dir", by path, to compare before and after |
| `testkit.FailureOf(t, f)` | runs f with a test that records its failure instead of failing, in a goroutine of its own, and returns the failure ("" for none): for a test of what a helper's failure says |
| `testkit.DecodeJSON[T](t, text)`, `testkit.DecodeInto(t, text, v)` | the JSON text decoded into a T, or into v; a failure shows the text |
| `testkit.DecodeBase64URL(t, text)` | the base64 text (URL alphabet, no padding) decoded; a failure shows the text |

The fake Cube's helpers, `internal/testkit/cubewatch`:

| Call | What it does |
|------|--------------|
| `cubewatch.Lines(fc)` | the watch of every line the fake Cube receives, from its first on, shown as the Cube received it |
| `cubewatch.Type(types...)`, `cubewatch.Except(types...)` | matches for a line of one of the types, or of none: `Type('s')` for the radio commands, `Except('l')` without the polls |
| `cubewatch.Start(t, opts...)`, `cubewatch.Address(t, opts...)` | a fake Cube with the recorded greeting on a loopback port, closed at the test's end (through `testkit.Cleanup`); the fake and its address, or the address alone. The greeting file is found from the kit (from its source file, else from the `go.mod` above the working directory, as in a test binary run in a copy of the tree) and read once, only where no option gave other lines; no test passes a path |
| `cubewatch.WithGreeting(lines)`, `cubewatch.SingleClient(hold)` | options for `Start`: other lines in place of the greeting; one client at a time, a lost session held for `hold`. Any other change is a `func(*fakecube.Server)` of the test's own |
| `cubewatch.Greeting(t)` | the recorded greeting's lines, read once for the test binary: a copy the test may change |
| `cubewatch.WithFlags(t, lines, rf, change)` | the lines with the state byte of rf's entry in each `L` line changed (valid 0x10, initialized 0x02): a device that fell silent, or one without values |
| `cubewatch.Strings(lines)` | the lines as the Cube received them, a list of strings (nil for none) |
| `cubewatch.SetTemperature(t, to, temp, mode, until)` | the line of a 0x40 to a device or to a room (`cube.Target{RFAddress: master, RoomID: n, Room: true}`) as the Cube receives it, a failure where it cannot be built |

The store's helpers, `internal/testkit/storekit`:

| Call | What it does |
|------|--------------|
| `storekit.Open(t, dir)`, `storekit.OpenAt(t, dir, now)` | the store of a directory (a temporary one for ""), a copy of the template, closed at the test's end; `OpenAt` with the store's clock |
| `storekit.Box(t, dir)` | the store of a directory with a node id of its own, as another installation has one: for a test of two boxes, such as a restore of one box's backup onto another |
| `storekit.Raw(t, st)` | a second connection to the store's file, past the store, for a test that writes what the store never writes or holds the file's lock |
| `storekit.Events(t, st, q)` | the store's events as `q` asks, once the writer has written every one handed to it |

The fake smarthost, `internal/testkit/smtpfake`,
a package of its own since the kit's other fakes speak other protocols
and none could be extended to SMTP:

| Call | What it does |
|------|--------------|
| `smtpfake.Start(t, options)`, `smtpfake.Server`, `smtpfake.Options` | a fake SMTP server on a loopback port, closed at the test's end, with `testkit.CertPair`'s certificate for `localhost`; the options: implicit TLS, no STARTTLS, the AUTH mechanisms and the credentials that pass, AUTH only over TLS, further EHLO lines, the newest TLS version, a connection dropped at the handshake, a reply of the test's own for a step, the step held at the server's `Gate` (a `testkit.Gate`), a delay before each reply; it refuses MAIL before AUTH where a user is set, RCPT before MAIL and DATA before RCPT; its `Lines` is the watch of every line received |
| `smtpfake.Step`, `smtpfake.Greeting`, `smtpfake.EHLO`, `smtpfake.HELO`, `smtpfake.STARTTLS`, `smtpfake.AUTH`, `smtpfake.MAIL`, `smtpfake.RCPT`, `smtpfake.DATA`, `smtpfake.End` | the points at which the server answers, `End` being the reply to the message's final dot: keys of `Options.Replies`, the value of `Options.Hold` |
| `smtpfake.Server.Port()`, `smtpfake.Server.CA()` | the port it listens on, and its certificate as PEM text; a client that verifies it connects to `localhost` |
| `smtpfake.Server.SetReply(step, reply)` | the reply to a step from now on, `""` for its own: a smarthost put right, or one that fails, while the client waits |
| `smtpfake.Server.Messages()`, `smtpfake.Message` | the mails it took: the envelope's sender and recipients, the data with its dots unstuffed, whether over TLS |

`what` names what the test waits for, as the failure will read:
"the second backup", "the disconnect".
Like `t.Fatal`, `Eventually` and `Never` are called from the test's own goroutine;
`Within` fails nothing and may be called from any.

Where the failure should show what the test saw,
the test says it itself:
`if !testkit.Within(5*time.Second, cond) { t.Fatalf("…: %v", seen) }`.

A helper that names what it waits for keeps its name and waits through the kit,
as `waitConnected` in `internal/server` does:
the name says what the test needs, the kit how long it waits.

A test that starts a Cube client waits for its first greeting with `testkit.Ready(t, c)`,
never with a `select` of its own on `c.Ready()` (AP SteadyTests, Block 34):
four packages had a copy of that wait and five tests wrote it inline,
and their failures did not say where the client stood.

A test of a request in flight at a stop waits for the server
instead of sleeping while it runs (AP SteadyTests v2.1, Block 8):
`TestServeAnswersRequestInFlightAtStop` and `TestServiceStopClosesTheStore`
sent a request's head and 8 bytes of its body, slept 300 ms, stopped serve,
slept 500 ms and sent the rest,
and failed once on a macOS runner with "unexpected EOF",
the answer never written:
whether the sleeps had raced the runner or the handler had been slow,
nothing the test logged could say.
`testkit.HoldRequest` sends the head with `Expect: 100-continue`,
and `req.Held()` returns once the server's `100 Continue` shows
that the handler is reading the body:
the request is in flight, and the test stops serve only then.
The rest of the body comes once the stop has begun,
which the test waits for in a sign of the server's own:
the built serve's log line "server stopping" (`s.log.Await`),
and for the service test, which runs serve in its process and reads no log,
its listener closed (a dial that is refused).
`req.Finish(what)` sends the rest and reads the answer.
Every step is a moment (`testkit.Moments`, which `HoldRequest` makes):
the head sent, the request held, the signal, the stop seen, the rest sent,
the answer or the EOF,
and serve's own times of "server stopping" and "store closed"
(`markLog` of `cmd/massimo`'s `builtServe`).
A failure shows them with serve's log,
so that it says where the time went: the server slow to hold the request,
slow to begin the stop, or slow to answer.
`Held` takes the server's refusal before it reads the body, a 401 say,
for a failure of its own, and not as a request held.

A time the product sets, a deadline or the moment of an event,
is checked between the moments the test saw:
`testkit.Between(t, "the hold's end", c.HeldUntil(), before, seen, time.Minute)`,
`before` read before the action and `seen` once the test has seen its effect
(AP SteadyTests, Block 35).
A margin around `time.Now()` at the check holds only while the runner
does not pause between the two:
`TestAHeldConnectionResumes` wanted the hold's end within 10 s of the check,
and failed with a pause of 11 s that the bounds now pass.
A time that went through the store or a format loses its finer part,
and the test truncates `before` to it:
the store writes milliseconds, so `before.Truncate(time.Millisecond)`.

A fake server's answer that is to wait for the product -
for what the product does on a timer of its own,
or for another request of its to be under way -
is held at a `testkit.Gate` (AP CommonPasswords):
the handler calls `Pass`,
and the test lets it go once it has seen what the answer was to wait for,
through a watch or `Held`.
`tools/pwnedtop`'s `TestProgress` holds a range's answer until the progress is printed,
where a sleep of 50 ms in the handler ended before it on a slow runner,
and `TestFailureStopsTheOthers` fails one request only once another is under way.
A count of the requests that several workers send is exact only where they cannot go on meanwhile:
with one worker, or with the others' requests held.

A refusal an expiry would give too proves nothing (AP SteadyTests, Block 36):
a stream ticket lives a minute (`TicketLifetime`),
and a test that took one, revoked its caller and then redeemed it
got its 401 for the ticket's age once the run between took a minute,
whether the revocation worked or not.
`startServer` therefore gives the server's tickets a clock of the rig's,
`r.tickets`, a `testkit.NewClock` that stands until the test moves it on,
so that no ticket runs out by itself;
`r.lateTicket(ticket, what)` redeems one and fails unless it is refused,
which is then for what the test did.
A test of a ticket's own end moves the clock past `TicketLifetime`.

The fake Cube's `r:` clears the error flag of each device it lists,
as a Cube's does (AP SteadyTests, Block 40).
A test of a flag that lasts through the server's resets says so
with `fc.KeepErrors(true)`,
as for a device the Cube cannot reach, which each radiogram flags again;
so does any test that reads a flag set with a report of the device,
since the server resets such a flag at once (TestCubeProblems,
TestLogAlertsRoute).
So does a test that counts on the device's entry staying
as the Cube's answer to the reset found it,
as one does that hands the server's error watch a report read before that answer, late:
the poll after the `r:` would change the entry, whenever it came.
Such a test clears the flag itself,
where the Cube's clear is meant (TestErrorWatchBack).

A test of a day, a window or a timer moves a clock on instead of waiting:
`testkit.NewClock(at)` stands at `at` until the test's `Add`,
which runs the timers of `AfterFunc` it passes, in their order.
A product that takes a clock with a timer type of its own takes the kit's
through a small adapter of the test's package,
as `kitClock` is the server's `notify.Clock`.
The room checks' clock of the drift tests (`checkClock`) is another:
the real time plus an offset the test moves on,
so that the Cube's time, read at the greeting, moves on by itself too.
The drift rig's `r.check()` runs the checks only once they would check every room:
it waits until none of the reasons `scanRooms` (`drift.go`) gives the checks holds -
a structure change sent or read back, a command to the room in the queue,
a write to it open, a window open -
since a check that left a room out starts its ten minutes later than the test counts.
A test that leaves a room out on purpose says why:
`r.checkWhile(2, leftOutConfirming)`.

A test whose check needs another process running, or a file held,
lets it go itself once it has checked (AP SteadyTests, Block 27),
never on a time of the child's own:
a fixed life is a window a slow runner overruns,
as 500 ms ran out on CI's Windows runner before the check of the rename
a running child's image refuses.
`internal/install`'s `startChild(t)` runs a copy of the test binary,
which holds its image until `c.letGo()` closes its stdin,
a scaled minute at most, and the cleanup ends it;
`cmd/massimo`'s test of the update helper's starter gives it a `cmd.exe`
that looks for a file `let-go` in its directory about once a second,
since the starter gives the helper no stdin;
`internal/safefile`'s hold of a file returns the close,
which the test calls after the check that needs the hold.
`testkit.HoldAsRename(t, path)` holds a file on Windows
as a rename does for its moment,
so that `os.Open` is refused until the test lets go:
a test of a reader of a file another process writes whole
(`safefile.Open`, `safefile.ReadFile`) takes it
instead of racing the two.

An event stream asks at each keep-alive whether its caller would be let in now,
and ends where not (`docs/api-v1.md`).
A test of that asks the question itself, once, after its change,
and never counts keep-alives (AP SteadyTests, Block 31):
`r.keepAliveByTest()` sets the keep-alive of the streams the test opens after it
to an hour, so that none asks between the test's steps,
and `r.keepAlive(what, stays, ends)` has every stream of the server ask at once
(the server's `streamNudge`, which nothing but the tests calls)
and waits for each stream given to answer:
a keep-alive from each of `stays`,
the end of each of `ends`, ended by the server, not cut, with no keep-alive.
Each answer is waited for from the call,
so the test gives every stream it holds open, as one or the other,
and none is still answering an earlier call.
A keep-alive does not say that the events queued before it are written:
a stream that has both takes either first.
A test that reads what a user was told uses `r.toldOn`.

```go
r.keepAliveByTest()
old, stays := openStreamWith(t, ts, key, as(haAnna, LevelControl)), openStream(t, ts, "secret")
r.keepAlive("before the change", []eventStream{old, stays}, nil)
// the change
r.keepAlive("after the change", []eventStream{stays}, []eventStream{old})
```

The tests before set the keep-alive to 30 ms and waited for three keep-alives
of a stream that stays:
each keep-alive's question is a run of the store's reads,
on its one connection,
and five streams' questions every 30 ms kept that connection busy.
On a loaded runner their keep-alives came seconds apart,
and `TestStreamEndsWithItsInstallation` failed 11 of 14 runs of the package;
the question asked once has nothing in its way.

A date the code under test compares with the real clock is never a literal:
it is future when written and past some day later,
and the test then fails with no change to the code
(`TestUserCommands` gave a guest an end date written out).
The test takes the day from the clock, as `time.Now().UTC().Add(48 * time.Hour)`,
or pins the code's clock.

## A cleanup that holds something big

A cleanup that closes a store, a server or another thing of megabytes
is registered with `testkit.Cleanup(t, f)`, not `t.Cleanup(f)`.
It runs `f` at the test's end as `t.Cleanup(f)` does,
in the same order among the test's cleanups,
and lets go of `f` as it runs:
the closure the test keeps is a cell that `f` has left empty.
The testing package takes a cleanup off the end of the test's list
without clearing its place there,
so that a finished test keeps the closure of every cleanup it ran,
and the closure what it captured,
and the test binary's root test keeps each finished parallel test until the binary ends.
A store's event buffer is 4096 events, half a megabyte and more,
and each of `internal/server`'s tests that opened a store
kept its own to the end of the run:
in a subset of 119 tests 91 buffers were alive after the last of them,
68 MiB of the 105 MiB the heap held,
and the whole package's run, a 32-bit process in the armv6 job,
ran out of memory.

`storekit.Open` and `OpenAt` close their store through it,
and so do the start of `internal/server`'s rig
(the server's stop and the fake Cube's close) and `keepStore`.
A test that registers a cleanup over a store, a server, a fake Cube
or a client of its own takes it too.
A cleanup of a socket or a small value needs no such care.
What stays alive after it is held by a timer of the runtime:
a stopped one stays in a processor's heap
until the stopped ones are a quarter of it (the notify sink's scan),
a running one until it fires (the timer of a pairing that a test left running),
and each holds the closure it was made with, and what the closure captured:
a few servers of a run, not one of each test.

## The scale

`MASSIMO_TEST_SCALE` multiplies every wait: a positive number.
A value that is not a positive number stops the tests at their first wait.
Where it is not set,
the scale is the host's load per core (AP SteadyTests, Block 28):
the one-minute load average over the CPUs where that is above 1,
to the hundredth and at most 8, and 1 otherwise,
read once per test binary, at its first wait,
from `/proc/loadavg` and `runtime.NumCPU()`;
1 on a host that is not Linux, or where the load cannot be read.

| Run | Scale | Why |
|-----|------:|-----|
| `go test ./...`, `make test` | the host's load per core, 1 to 8 | other runs beside it, on a loaded host |
| `make race` | 2 | the race detector slows the tests down |
| `make test-armv6`, `make test-armv6-qemu` | 4 under QEMU | QEMU runs them several times slower than the host; without it (`QEMU_ARM=`) none is set |
| `make ui-test` (`UI_TEST_SCALE`) | the host's load per core, 1 to 8 | the same rule, `tools/ui-test/run.sh`'s; its retry at four times it |
| CI's jobs | 1, but `make race`, `make test-armv6-qemu` and a `make test-armv6` under QEMU | the workflow sets both variables (below) |

- **The load's scale** is the rule of the emulator's first boot
  ([tools/app-emulator/README.md](../tools/app-emulator/README.md),
  "The first boot's time"):
  a test's goroutines get the share of the host's CPUs that the load leaves them.
  A local `go test ./...` beside other sessions' suites, at a load of 25 to 30
  on 16 cores, failed `TestAutoResetWaitsForTheStoresRow` at its start,
  the rig's 5 s for the Cube's connect at scale 1,
  where the test alone passed 10 runs of 10.
- **Its ceiling of 8** keeps a failing test within `go test`'s own timeout
  of ten minutes per test binary:
  the kit's 5 s becomes 40 s, a scaled minute 8 minutes.
  A host loaded beyond it runs no test steadily.
- **A value given wins**, and the load is not read:
  `make race` and `make test-armv6` under QEMU set theirs,
  and `MASSIMO_TEST_SCALE=1` is the scale of 1 whatever the load.
- **A wait's failure names its scale** and where it came from,
  after the length it waited (`testkit.TimedOut`);
  a helper that words its own failure begins it so too, as `pumpSync` does:

  ```
  timed out after 10s (scale 2 from MASSIMO_TEST_SCALE)
  timed out after 9.4s (scale 1.88 from the host's load per core)
  timed out after 5s (scale 1: MASSIMO_TEST_SCALE unset, the host's load per core 0.36)
  ```

**The UI suite takes the same rule**
(AP SteadyTests, Block 33): where `UI_TEST_SCALE` is not set,
`tools/ui-test/run.sh` reads the one-minute load average over the CPUs (`nproc`)
the same way, to the hundredth, at most 8, and 1 where it cannot be read,
and a value given wins.
The run's first line names the scale, where it came from,
its retry's, four times it, and the run's niceness ("The suites"):

```
ui-test: scale 2.62 from the host's load per core; a retry's, 10.48; niceness 10 (TEST_NICE unset)
ui-test: scale 2 from UI_TEST_SCALE; a retry's, 8; niceness 5 (from TEST_NICE)
ui-test: scale 1: UI_TEST_SCALE unset, the host's load per core 0.38; a retry's, 4; niceness 0 (TEST_NICE unset, CI set)
```

**CI's runners stay at 1**
(Block 33): `ci.yml` sets `MASSIMO_TEST_SCALE` and `UI_TEST_SCALE` to 1 for every job,
and `ui-soak.yml` sets `UI_TEST_SCALE`,
so that a runner's own load is no reason to wait longer;
`make race` and `make test-armv6` under QEMU set theirs in the Makefile,
which the workflow's does not change, and the UI retry runs at four times the 1.
The job Vet and test's `go test ./...` had set none and took its runner's load.
A wait that holds returns at once, so a larger scale costs time only where a
test would fail anyway.

**A `-race` run by hand** takes what `make race` gives its tests:
scale 2, and `RACEGCFLAGS` ("The race detector").
A plain `go test -race` on an idle host gives each wait half that time,
and a store-heavy test needs about twice its time with `checkptr` on in SQLite,
so a wait that holds under `make race` can time out there:
that timeout is the run's, not a flaky test's.
Where a document names `go test -race ./...`, as the shared Go baseline does,
it means `make race` here.
One package or one test runs through the target:

```
make race RACEPKGS=./internal/server TESTFLAGS='-run TestLogAfter'
```

or, after `make ui`, by hand with both:

```
MASSIMO_ENV_FILE=/dev/null MASSIMO_TEST_SCALE=2 go test -race -count=1 \
	'-gcflags=modernc.org/...=-d=checkptr=0' ./internal/server
```

What does not take the scale:

- **A window after which the test passes** because nothing came,
  such as a read that is to time out:
  a longer one may meet a later line that belongs there.
- **A sleep**, which paces the test against the product's own timers.
- **A time the test checks as the product's behaviour**,
  such as "connected within 700 ms after the address changed".
- **A time the test gives the product** as an option,
  such as a poll interval or a backup window:
  the product's own clock is not the test's wait.
  But where the test must catch a state within it,
  the window is a deadline after which the test fails, and takes the scale
  (AP SteadyTests, Block 53):
  a hold of the Cube client's that the test's wait is to see,
  as in `TestAStaleCubeAfterTheHold` and `TestAHoldEndsAtItsTime`.
  What the wait saw is checked as it saw it, not read again after it,
  when the window may be over by then.
  So does a context within which the product must act before it ends,
  such as the queue writing a line or a fake's first answer coming
  (`TestReachedAfterTheContextEnds`, `TestRetryWaitEndsWithTheContext`);
  a fake's delay that is to outlast such a context is scaled alike,
  so that the two keep their order at every scale.
  A context the product is to wait out, as a lock refused at its end, is not.

Where a wait stays unscaled for one of these reasons,
it says so in the comment of "Still written by hand",
and `TestUnscaledWaits` of `tools/helpers` fails the one that does not:
a `time.Sleep`, `time.After`, `time.AfterFunc` or timer,
the duration of which the scale does not give,
a context's timeout or deadline, a connection's deadline,
and an elapsed-time guard (`time.Since(start) > d`) of a duration written out.
A duration passes if it comes from `testkit.Scale`,
or from a name, a function or a package value of the module,
all of whose values do.
`testkit.For(d)` is an option of a kit wait, which scales its `d` itself:
it is no duration, and no argument of a call the guard reads.

**A product timer a test waits out** - a wait for an answer that never comes,
a window that runs to its end - is shortened through an option:
a field of the product's options or of the call's, 0 for the product's default,
which only the test sets.
A new one is never a package variable the test swaps,
which keeps the test off the parallel ones ("Parallel tests");
the tests that still swap one,
such as `TestWallReset` its `wallSilence` and `cmd/massimo`'s apt tests `healthEvery`,
are on their package's `serialTests`.
The network configuration's reads and writes take `cubelan.NetWaits`,
which `massimo cube network` leaves 0.
Its tests against the fake Cube give the calls it answers deadlines of half a second,
scaled, and 5 s for a restart;
the calls it leaves unanswered get short waits of their own (`silentWaits`),
not scaled, since those are waited out in full.
The search's wait for the N and c answers of an answer is
`cubelan.SearchOptions.LateWait`, the server's `Options.discoveryLate`:
a second from the answer, which outlasts a test's run of 200 ms
wherever a proxy answers the identify request alone;
500 ms, scaled, in the runs of `discovering`.
Of such an option, a deadline for an answer that comes takes the scale,
since a slow runner would fail it, as `NetWaits.Ask` does;
a window waited out where nothing answers, as `NetWaits.Reread`,
and a pace the product keeps, as `NetWaits.Settle`, do not.
Where the length is what the test checks,
such as the second a late Cube gets (`TestSearchWaitsForALateAnswer`),
the test keeps the product's.
Its fake then times nothing to fall just inside a window,
which a late goroutine would miss (AP SteadyTests, Block 21):
it answers what is to come within the window at once,
and holds what is to come after it for the whole window
from a request the product sends only once the window has begun.

**A client's timeout against a local fake** is such a deadline
where the fake's answer is to come:
`internal/update`'s `shortAnswerWait` is 250 ms, scaled,
since a slow runner's answers take longer.
Where the timeout is what the test checks,
it is given to the call the test checks alone:
`TestDownloadOutlastsTheClientTimeout` reads the release with a client without one,
and only its download gets the client's 250 ms, which it outlasts;
the release's first answers took longer than that once on Windows.
A Cube client's `ReplyTimeout` is a deadline for the fake's answers too.
The short timings of a quick test client are named in the kit:
`testkit.QuickReplyTimeout`, 50 ms,
and `testkit.QuickPollInterval`, 100 ms.
The short timeout is for a test that waits it out against a silent fake
and goes on without that connection,
as `TestAStaleCubeAfterTheHold` does.
A test that gives a length of its own, to wait it out so
and check the loss it brings against the poll's interval, which is not scaled,
keeps that length.

A client whose connection must stay up takes `testkit.LiveReplyTimeout()`,
a second, scaled (AP SteadyTests, Block 48):
one that the test uses, or checks, once the fake speaks.
In `internal/cubelan`'s tests that is the held client that is to resume (`heldClient`),
the client of a greeting that comes as its session ends (`lateGreeting`)
and the one a single missed poll is to leave up (`TestOneMissedPollKeepsTheConnection`);
the tests of a held Cube in `internal/proxy` and `internal/server` take it too.
With 50 ms, two answers a slow runner delays past it end such a connection,
or count a held one lost once more,
and a command's late answer fails its `Send`.
A loss that such a test waits for comes after two polls unanswered for a second each,
well within the kit's wait of 5 s; both take the scale.

**A line the fake loses** (`fc.LoseIf`) is recorded as received,
but neither carried out nor answered,
so that the client's `ReplyTimeout` ends the command it belongs to
and the connection stays, as a radio line lost on its way leaves it.
A test that loses one,
such as the replacement's runs that stop (`losing`,
in `devicelife_replace_retry_test.go`),
gives the client a timeout of its own, 3 s, scaled:
it waits that out once, for the line lost,
but every other answer on that connection is to come within it too,
and on a loaded runner under `-race` a second is tight for them.
It checks nothing of the timeout's length,
so the scale costs it the one wait alone.

A test that waits longer than it needs to shows in CI:
the jobs Vet and test, Race and armv6 (ARM runner)
name their 20 slowest tests and their 10 slowest packages in the run's summary
(`GUIDELINES/project/CI.md`, section 3).

## A write on its way

The fake Cube applies a radio command once it acknowledged it:
at once, or `ApplyAfter` later, as a device takes it at its wakeup.
A test that checks a write while it is on its way -
pending, its tag, a 412 for a tag from before it -
does not race that window:
on a slow runner its read comes after the apply,
or after the re-read that confirms it.
It holds the fake's apply instead, for as long as it needs:

```go
release := fc.HoldApply() // the devices asleep: the write stays on its way
t.Cleanup(release)
// the write, and what the test checks while it is on its way
release() // they wake and take it
// the wait for the confirmation
```

- **While a hold lasts** the fake applies nothing:
  each command that falls due meanwhile,
  at its acknowledgement or `ApplyAfter` later,
  is applied at the release, in the order they fell due,
  before the release returns.
- **Holds nest**, and only the last release applies;
  a second call of one release does nothing,
  so `t.Cleanup(release)` beside the test's own call is safe.
- **A test that never releases** keeps the write on its way to its end,
  as `TestRoomProgramTagOfTheMembers` does.
- **A helper that checks a write's answer** holds the apply over its own
  call and releases it as it returns, as the drift rig's `setRoom2` does:
  a rig that polls often, as that one every 50 ms,
  shows the devices' new state to a slow handler before it judges the write,
  which it then finds confirmed, not pending.
- **`ApplyAfter` stays** for a test of the delay itself,
  as `TestApplyDelayDiscardAndOff`.

**The follow-up outlasts the release.**
The server re-reads a written C line after each of its `FollowUpDelays`
and judges the write not confirmed at the last re-read:
a release after it leaves the write unconfirmed.
`TestProgramTag` re-reads every 100 ms, 600 times.
The follow-up ends at the first re-read that shows the write,
so only a held write waits for more;
a write that changes nothing is re-read once (`TestUnchangedWriteReadOnce`,
and `TestUnchangedWriteFollowedAsBefore` for the writes that keep all their re-reads).
A write the L entry confirms, such as a setpoint, needs no re-read,
but its deadline (`confirmWithin`) counts from the answer,
and takes the scale, as in `TestRoomCommandConfirmed`,
or the test sets it ("A write's deadline").

## A write's deadline

A write that a device does not show is judged at its deadline,
`confirmWithin` after the Cube's answer (`confirm.go`):
its warning, and for a room setpoint of the API's its re-send (`resend.go`).
A test of what comes then does not race that window either:
it would have to check all it checks while the write is pending,
and make each newer write, before the window ran out.
It gives its writes a deadline they never reach, an hour,
and sets the moment itself:

```go
r := startServer(t, confirming(time.Hour, 0)) // the drift rig: resendOptions(time.Hour, …)
// the write, and what the test checks while it is pending
r.dueNow(2) // room 2's write is due: the follow-up judges it at once
// the wait for its warning, its re-send
```

- **`r.dueNow(room)`** (`confirm_test.go`) makes the deadline of the room's
  open write now and wakes the follow-up, which judges it at once.
  It waits for a write to the room whose deadline is still to come:
  called again after a warning, it makes the re-send's own write due,
  once the re-send has gone.
  Where none comes, it fails naming the room's unconfirmed lines,
  such as a `not_resent` and its why.
- **Before the call** the test waits for what the deadline is to find,
  such as the members that hear showing the write,
  since the deadline judges what the Cube's snapshot shows at that moment.
- **The queue's hold** is no write's deadline, and only its wait ends it
  (`engine.Options.SlotWait`, `DutyWait`).
  A test of a re-send behind it checks the hold's length as the product's:
  the re-send's line comes the hold's wait after the hold's line,
  as in `TestUnconfirmedRoomCommandResentBehindTheHold`,
  not that nothing came by a moment the test happens to read.
  A test that must act during the hold holds it itself, below,
  as `TestUnconfirmedRoomCommandNotResent`'s "superseded behind the hold" does
  since AP SteadyTests, Block 30:
  a hold of its own length, 800 ms there, ended before the test's newer write
  in 10 runs of 12 under four whole-package `-race` runs.

**A hold the test lets go.**
The rig's gate holds the queue's holds, of each Cube it serves,
from `r.holdQueue()` to its release:
a hold that begins meanwhile,
too few free memory slots or the duty cycle used up,
waits at its start, after its event (`hold` in the log), until the release,
and then its own wait, which the test makes short:

```go
r := startDrift(t, nil, resendOptions(400*time.Millisecond, time.Millisecond)) // SlotWait 1 ms
r.fc.SetFreeSlots(2)     // the write's answer: 2 free, so that its re-send waits
release := r.holdQueue() // before the write, whose deadline enqueues the re-send
r.setRoom2("22")
r.waitOutcome("not_confirmed", 1)
r.queueHeld() // the re-send waits at the gate
// what the test does while the re-send waits: the newer write, asked for
release() // the re-send's turn: superseded
```

- **`r.queueHeld()`** waits until a hold waits at the gate:
  its command is in flight then (`r.rt.queue.Pending`).
- **A command queued behind the held one** waits as well,
  and so does an API write's request:
  the test sends it from a goroutine of its own,
  waits for what it is to have done before the release,
  such as the newer write asked for (`r.rt.confirms.askedSince`),
  and reads its answer after the release.
- **Holds nest**, and only the last release opens the gate,
  as `fc.HoldApply`'s do;
  a second call of one release does nothing.
- **The rig's stop opens the gate** before it closes the API,
  whose close would otherwise wait for a request held behind it,
  so `holdQueue` needs no cleanup of the test's.
- **A queue of the test's own**, without the server,
  takes the kit's `testkit.Gate` through its `engine.Options.OnHold`,
  as `internal/cubeio`'s `TestTimedOutPairingIsWithdrawn` does:
  `OnHold: func(engine.Hold) { gate.Pass() }`,
  then `gate.Hold()` and `gate.Held(t, what)`.
  The rig's gate is one too, behind the server's `Options.holdGate`,
  which only the tests set.

**The fake carries out every command the server builds, or says why not.**
`TestFakeHandlesEveryCommand` in `internal/cubelan/fakecube`
reads the builders of `internal/protocol/cube` from their source,
sends each command to a fake, and checks its effect in the fake's lines.
A command the fake only answers, as it answers `z:`,
is named in the test's `acknowledgedOnly` with its reason,
and changes none of the fake's lines.
A new builder fails the test until its case does one or the other.

## The race detector

`-race` turns on `checkptr` too, which checks, as the code runs,
each conversion of an `unsafe.Pointer` to a typed pointer and its arithmetic.
`modernc.org/sqlite` is SQLite's C translated to Go and made of such steps:
under `-race`, checking them was half the time of opening a fresh store,
which the migrations make and most tests now copy ("The store's template").
So `make race` turns `checkptr` off for the packages under `modernc.org` alone
(`RACEGCFLAGS` in the `Makefile`),
and the store-heavy tests take about half as long.
The race detector stays on in every package, SQLite's included,
and `checkptr` in Massimo's own packages and in every other dependency.
SQLite's pointer steps are its own project's to test.
Go gives a package the last `-gcflags` whose pattern matches it, not their sum,
so a `-gcflags=all=…` in `TESTFLAGS` checks SQLite's steps again,
as `make race RACEGCFLAGS=` does alone.
A `-gcflags` in `GOFLAGS` comes before the `Makefile`'s,
so under `make race` a `-gcflags=all=…` there no longer reaches SQLite's packages:
put it in `TESTFLAGS`.

## The watcher

`Eventually` waits for a state: a count, a flag, an answer of the API.
A test that waits for **the next line or event after an action** -
the fake Cube's next `s:`, the server log's next warning,
the stream's next state -
waits through a watch instead,
and for the next line of the log's API through the log's cursor (below):
a state can already hold from before the action,
or be met by a line that is not the one the test caused.

A `testkit.Watch[T]` keeps every item it is fed, in the order fed.
The test marks it **before** the action, and waits from the mark:

```go
lines := cubewatch.Lines(fc)
m := lines.Mark()
// the action
got, next := lines.Await(t, m, "the s: line", cubewatch.Type('s'))
```

| Call | What it does |
|------|--------------|
| `w.Mark()` | the cursor after the last item fed: "from now on" |
| `w.Await(t, from, what, match)` | the first item from the cursor that matches, the rest skipped, and the cursor after it, from which a next wait goes on; fails after 5 s, scaled |
| `w.AwaitN(t, from, what, n, match)` | the first `n` items from the cursor that match, and the cursor after the last: "three failed retries"; the failure says how many came |
| `w.AwaitAll(t, from, what, matches...)` | an item for each match, in any order, each item for one match at most |
| `w.Count(from, match)`, `w.Since(from, match)` | how many items from the cursor match, and those items: for a test that compares them as a whole once they have come |
| `w.Seen(from, match)` | a condition that holds once a match came: the `cond` of an `Eventually`, or the `end` of a `Never` |
| `w.Never(t, from, what, match, end)` | as `testkit.Never`: fails where a match comes before `end` holds |
| `w.Has(t, from, what, match)`, `w.HasNot(t, from, what, match)` | the check, once the action is over, that a match has come, and returns it with the cursor after it; or that none has: fails at once, with what came |
| `w.Ended()`, `w.Err()` | whether the feed is over, such as a stream that ended; and why, as `End` said: `nil` while it goes on or where it ended plainly, a stream's read error where it was cut |

A `nil` match takes every item.
`Await`, `AwaitN` and `Never` take the kit's options (`testkit.For`,
`testkit.Every`).
A wait is woken by each item, so it goes on the moment its item came.
Where it times out, the failure says what it waited for,
how long and at which scale, and what came since the mark, the last 20 items:

```
timed out after 5s (scale 1: MASSIMO_TEST_SCALE unset, the host's load per core 0.36) waiting for the s: line; 3 since the mark:
	1 l:
	2 f:ntp.homematic.com,ntp.homematic.com
	3 l:
```

A feed that ended (`w.End`) fails a wait at once, with its reason.

- **Mark before the action**, never after:
  an item that comes before the mark is not waited for,
  and one that comes between the action and a late mark is lost.
- **A filter in place of an exact count:**
  `w.Since(m, cubewatch.Except('l'))` is what the Cube received since the mark
  without the polls, which come whenever the poll's clock says.
- **A wait after a wait** goes on from the cursor the first returned,
  not from a new `Mark`, which would skip what came meanwhile.
- **"Nothing came"** is `w.Never` with an end that shows it would have come:
  often an item of the same watch, `w.Seen(m, isPoll)`.
- **"At least n"** is `w.AwaitN`, not an `Eventually` on a `Count`,
  whose failure would not say what came.
- **A count of tries** a retry loop makes is counted from the change too,
  where the test changes what the tries meet:
  `TestProxyRetriedUntilTheAddressIsThere` counts the listens since its error changed,
  since the slot's own count reaches any number before the change.
- **Once the action is over** - the process ended, the call returned
  with its log written - nothing of it is on its way any more:
  `w.Has` checks that an item came, `w.HasNot` that none did, at once.
  Where an item could still be on its way, they are `Await` and `Never`.

The feeders:

| Feed | Call | Item |
|------|------|------|
| a logger the test hands the product | `log, w := testkit.LogWatch(level, tee...)` | `testkit.Record`: `Level`, `Msg`, `Attrs` (groups joined by dots, values as text), `Line`; matched by its whole message with `testkit.Msg(msg, key, value, …)` or `testkit.MsgAt(level, msg, …)`, by a part of its line (without the time) with `testkit.Contains(text…)` or `testkit.ContainsAt(level, text…)` |
| a logger the test hands a product whose log it otherwise discards, such as a server it starts | `log, w := testkit.FailureLog(t, level, tee...)` | the same `Record`; where the test fails, it prints each record with its time at its end, after the cleanups registered later, such as the server's stop: a wait on the server that timed out then says what the server logged, as why its proxy did not listen (AP SteadyTests, Block 16) |
| a child process's log (`cmd/massimo`) | `testkit.ReadLog(w, stderr)` | the same `Record`, read from slog's text or JSON lines |
| an event stream the test opened | `testkit.StreamWatch(t, resp.Body)` | `testkit.Event`: `ID`, `Kind`, `Data`, or a `Comment` such as the keep-alive; matched with `testkit.Kind(kind, contains…)`; `w.Err()` tells a stream the server ended (`nil`) from one that was cut |
| a channel the test would read, such as a Cube client's `Events()` | `testkit.ChanWatch(t, ch, show)` | the channel's |
| the lines a fake Cube receives | `cubewatch.Lines(fc)` | `cube.Message`; filtered with `cubewatch.Type('s')` and `cubewatch.Except('l', 'f')` |

`testkit` imports no package of the module:
their tests import the kit, and an import back would be a cycle.
The fake Cube's lines are watched in `internal/testkit/cubewatch`,
a test-only package too,
through the fake Cube's hook `OnReceive`, which changes nothing the fake does.
The fake receives each line as it reads it,
also while it is silent (`SetSilent`), when it holds every answer:
a wait for a command written behind a poll the silence holds sees it come.
`cubewatch.Start` starts the fake Cube with the recorded greeting,
whose file it finds from its own source,
so that no test starts one by hand with `fakecube.LoadGreeting`;
`cubewatch` does not import the Cube client,
so that the client's tests can use it;
the client's events are a `testkit.ChanWatch`.
The fake Cube's own tests cannot import `cubewatch`;
one that waits for its lines feeds a `testkit.Watch` from `OnReceive` itself.
A `ChanWatch` takes its items from the channel in a goroutine of its own,
so "once the action is over" holds for it only once the item that shows it
came through the watch: a `Has` or `HasNot` right after the action can miss
an item still in the channel.

## The log's cursor

The log's API (`GET …/log`, `docs/api-v1.md`) is no feed a watch could take:
a client reads it,
and a watch fed by a goroutine reading it would need a read to catch up at each mark.
A test of `internal/server` that waits for the log's next line after an action -
a device's state line, an `error_reset`, a warning of a write not confirmed -
marks the fake Cube's log before the action and waits from the mark,
as with a watch (`logcursor_test.go`, AP LogCursor):

```go
m := logMark(t, ts)
// the action
ev, next := logAfter(t, m, "the error_reset", logLine("error_reset", "0a010d"))
```

| Call | What it does |
|------|--------------|
| `logMark(t, ts)`, `logMarkAs(t, ts, token)` | the cursor after the newest line of the fake Cube's log, at any level: "from now on"; its read writes the store's pending lines first, so that a line kept before the mark is behind it; `logMarkAs` for a server that asks for a token |
| `logStart(ts)` | the cursor before the log's first line, for a helper that counts the whole log, "the log has n", as `waitWatch`, `waitOutcome` and `waitSlotsEvents` do, or takes its first line of a kind, as `waitUnconfirmed` |
| `logAfter(t, c, what, match)` | the first line after the cursor that matches, and the cursor after it, from which a next wait goes on; fails after 5 s, scaled |
| `logAfterN(t, c, what, n, match)` | the first `n` lines after the cursor that match, and the cursor after the last; the failure says how many came |
| `logLines(t, c, match)` | the lines after the cursor that match, as the log holds them now: once the action is over, what came since the mark, or that none came after the lines a wait took |
| `logLine(kind, device)` | a match of a line of `kind`, and of `device` where it is not `""`, at info and above: the line a page shows without `level=` |

A cursor is the id of the last line before it.
Each check of a wait reads the log forward with `after=<id>` from the last line it read,
at every level, page after page,
in the test's own goroutine:
it reads each line once, misses none, and stops at no page's `limit`,
where a count over one page stopped at its 500 or 1000 lines.
Since it reads every level, a match says the level it takes:
`logLine` and `atInfo` take what a page without `level=` shows,
a match of its own takes a debug line too.
A `nil` match takes every line.
A failure says what came since the cursor, the last 20 lines,
each with its id, level, kind, device, changes and summary,
as a watch's does.
A cursor beyond the log's newest line, one the log never gave out,
is the API's `409`, and fails the test at once (AP LogCursor, D3-A).

The helpers read one route, a Cube's own:
the fake Cube's, `GET /api/v1/cubes/KEQ0000100/log` (`cubeLogPath`).
A test of every Cube's log, `GET /api/v1/log`, reads that route directly.
A Cube without its row in the store keeps its log in memory,
whose ids lie far above the store's:
a mark taken then is beyond the store's newest line
once the Cube's log moves to the store with its row,
and every read from it is answered `409`.
With `stored()` the Cube has its row before the start returns.

- **Mark before the action**, never after, as for a watch;
  after `pumpSync` where the pump could still write an earlier report's line,
  which the wait would take for the action's, as `settleState` marks.
- **A wait after a wait** goes on from the cursor the first returned.
- **"The log has n"** - n warnings, n slots lines -
  is `logAfterN` from `logStart`,
  and `logLines` after the cursor it returned is empty:
  none came after them.
  So is "this line, and no second one" after a mark,
  as TestAutoReset checks its second `error_reset`.
- **Right after the start**,
  the log holds what the start waited for ("The start"):
  the greeting's lines, the connected line, `server_started`,
  what the pump's turn of the connected line writes.
  A test reads them directly, without a wait.
- **A line written by a call that returned**, such as `s.logServer`'s,
  is in the log at the next read, the store's pending lines written first;
  a wait from a mark before the call returns it at its first read.
- **The store's rows, read past the API** -
  a test's own count of a kind's lines, the row's cube, its level -
  are read with `storekit.Events(t, st, q)`,
  which has the store's writer write what it was handed first,
  as the API's read does,
  and fails the test on an error.
  The writer writes a second after a line, or at 100 of them:
  `TestServerBackupManualNotRetried` counted the lines
  before a wake of the backups' loop with `Store.Events` alone,
  and under load the writer wrote the lines of the backup made by hand before it
  between the count and the next,
  which read as three lines of a retry (AP SteadyTests, Block 31).
  A store without a writer, read-only or stopped, is read at once.

The cursor or a watch of the server's log (`withLog`, `testkit.LogWatch`):

- **The cursor** is for what a client of the API reads:
  a line of the log as the store or the memory keeps it,
  with its id, its level, its summary, its command and who started it;
  a filter's page (`kind=`, `device=`, `command=`) is read directly
  once the cursor has its lines.
- **`testkit.LogWatch`** is for what the server writes to its process log,
  serve's text log:
  the message and attributes a user reads there, the Cube client's lines,
  a warning that is no line of the API's log.
  A line of the API's log is printed there too,
  but a test of what the API's log keeps waits through the cursor:
  the printed line has no id,
  and is printed before the store keeps it, or drops it.

## A count after its events

A watch of the server that a test waits on keeps its count in a `stepCount`
(`internal/server/stepcount.go`): the Cube's clock check (`clockCheck.checks`),
the slots' readings (`slots.readings`) and the congruence check (`cong.checks`).
A step counts itself with `done()` only once its events went through `rt.emit`,
never before:
the log's route flushes the store's writer before it reads,
but an event that `emit` has not yet handed to the store is not in what it flushes,
so a test that read the log on seeing the count found the warning and missed the "ok" next to it
(AP ClockWakeup v1.2, Block 3; the Race job of CI run 48621598872).

- **`waitSteps(t, what, &count, n)`** waits until the count is exactly `n`,
  the wait of the tests that start one step and wait for it.
- **`waitStepsAtLeast(t, what, &count, n)`** waits until it is `n` or more,
  for a test that holds no exact count.
- **A new watch the tests wait for** takes a `stepCount`,
  counts after its emit, and waits with these helpers;
  the count is never a field the step bumps under its own lock before its events.

## The pump

The API shows a Cube's devices,
rooms and connection from the Cube client's snapshot,
which changes the moment the client reads the Cube's line.
The server's event pump takes the client's event after that,
and only then writes the log's line, publishes the stream's event,
confirms a write or queues a reset.
A test that saw a change through the API and goes on to read the log,
the stream or an alert, or changes the Cube again,
can be ahead of the pump: on a loaded runner it is.

In `internal/server`'s tests, `rt.pumpSync(t)` waits until the runtime's pump
has handled every event its client had sent out at the call,
those of the Cube's lines the client was handling then included;
`pumpSync(t, s)` does it for each of the server's Cubes.
After it:

- **the log** holds the pump's lines: `GET …/log` writes the store's pending
  events before it reads;
- **a subscriber's channel** holds the pump's events,
  as `TestWallReset`'s does;
  a stream read over HTTP still needs a watch's `Await`,
  since the handler writes it in a goroutine of its own;
- **what the pump does in its turn** is done:
  a room's confirmation, a reset queued, a backup's window touched.

When a test needs it:

- **after the start, before the first action**, where what the test checks is
  measured against the greeting:
  a configuration's or a list's changes, a state line's.
  The start calls it ("The start");
- **after it saw a change through the API**,
  before it reads the log, the stream's events or the alerts,
  or changes the Cube again;
- **before a test event** (`mark`) that ends a `Never` on the stream:
  what the pump makes of the steps before is then published before it.

What it does not cover:

- **a change the client makes outside the Cube's lines** -
  a lost connection, a first dial that fails
  (the `disconnected` of a Cube that never answers, `secondCube`),
  a held connection that resumes, a pairing -
  which the test waits for by its event or its line,
  or by the call that made it, as a device forgotten by the removal;
- **what the pump starts and does not wait for**:
  a command it queues (its line on the fake Cube, through `cubewatch`),
  a re-read, a notification;
- **the server's timers**,
  such as a backup window, a follow-up's delays or a write's deadline.

It rests on three values that exist for tests:
the Cube client's count of the Cube's lines it is handling,
and the number of the last event it sent out (`cubelan.Event.Seq`;
both through `Client.EventCounts`),
and the pump's number of the last event it handled (`runtime.pumped`).
An event dropped because no one read it leaves no gap:
a newer one follows it, and the pump that handled that one is past both.

## The start

Every test of `internal/server` starts its server with
`startServer(t, opts...)` (`start_test.go`),
over a fake Cube KEQ0000100 with the recorded greeting.
It returns once the Cube is connected,
through its runtime whatever the API's token asks,
the pump has handled the greeting (`pumpSync`),
and the store's writer has written what came before,
the server's start included: the same for every test,
which waits for none of it again.
With `withCubes` it waits for nothing:
no Cube, and not the store's writer, which `Run` may not have started yet.
`Run` starts the writer before it starts a listener or a Cube:
the writer is registered when `Run` has started it,
so that a flush or a read of the log waits for it from then on,
and the events queued before `Run` are written before the first Cube is dialled
(`TestRunWritesWhatWasQueuedBeforeIt`).
The rig it returns:

| Field | What it is |
|-------|------------|
| `r.fc`, `r.addr`, `r.lines` | the fake Cube, its address, and the watch of every line it received (`cubewatch.Lines`); `nil` with `withCubes` |
| `r.s`, `r.ts`, `r.rt` | the server, its API (`httptest`), and KEQ0000100's runtime; `r.rt` is `nil` with `withCubes` |
| `r.st` | the store, `nil` without one |
| `r.log` | the watch of the server's log, with `withLog` |
| `r.stop()` | stops the API, then `Run`, and waits for its end; the cleanup calls it, and a test that stops the server itself, as a restart does |

The options:

| Option | What it does |
|--------|--------------|
| `withOptions(o)` | the server's options; the start sets their Cubes, a gap of 1 ms where `o.Queue` sets none, and the follow-up's one re-read an hour after a configuration write (`noFollowUp`) where `o.FollowUpDelays` sets none: the product's first, 15 s on, would add a `c:` line to a test that counts the fake's lines on a slow runner; a test that checks a re-read sets its own delays (`fastFollowUps()`, `confirming`) |
| `editOptions(f)` | changes them, after `withOptions` whatever the order |
| `stored()`, `onStore(st)` | a store, a copy of the template ("The store's template") or one given, whose row of KEQ0000100 is the Cube, added where it has none; `seedStore(f)` writes to it before the server starts, an event of the log through `seedEvent` (below the table) |
| `storeOn(clock)` | with `stored()`: the store counts its times on `clock`'s, not on the real ones (`storekit.OpenAt(t, dir, now)`, `Open` with the store's clock), for a test whose clock stands in the past: the store keeps its events `log.keep_days`, 30 days, from its own time, and on the real one the events of a first start were pruned as the next start began, once the real day was 30 past the test's; `resetsOn(clock)` sets it |
| `withGreeting(g)`, `changeGreeting(f)`, `rooms()` | another greeting, a change to it, the rooms fixture (`fakecube.RoomsFixture`) with the commands applied |
| `withFake(f)`, `withCube(f)` | a change to the fake before it starts, to the Cube's configuration |
| `withCubes(cfg…)`, `alsoCube(cfg)` | other Cubes in place of the fake's, for a Cube that is late, held or found; one beside it; the start waits for neither |
| `again(r)`, `overFake(fc, addr)` | the store and the fake of an earlier start: the server started again; a fake started already |
| `beforeRun(f)` | a change to the server before it runs |
| `quiet()` | a poll once an hour, so none while the test runs, and no refresh |
| `withLog(level)` | the server's log into `r.log` |
| `listenOn(ports)` | the proxies' listeners from the ports the test holds ("Ports") |

An event of the log is seeded by `seedEvent(t, st, cubeID, ev)`,
in the function `seedStore` is given:
it writes at once (`Store.InsertEvent`) and fails the test on an error,
so that the seed does not depend on the start.
`st.AddEvent` only queues the event for the writer that `Run` starts after the seed;
`Run` writes it before the first Cube is dialled,
so that a watch that reads the log once, at the Cube's first greeting,
as the slots' and the mismatches' do, finds it there too.
The writer prunes the events older than `log.keep_days`, 30 days, as it starts,
the log's newest row excepted:
a seed dated more than that before the real day takes `storeOn(clock)` too.
An event the server emits after the start, a watch's at the first greeting,
is queued by the pump, which the test's read can be ahead of ("The pump"):
a test that reads one waits for it, as `waitSlotsEvents` does,
and does not read the log once.

A test file bundles what all its tests need into an option of its own,
as `storedRooms`, `resetsOn`, `confirming` and `discovering` do;
a rig with waits of its own builds on the start and keeps its name (`startDrift`,
`startSlotsCube`, `startMismatchCube`, `startMovingCube`).
The recorded greeting is read once for every test:
`recorded(t)` returns a copy of it, the test's to change.
A test of a route's change line reads it with `changeSummaries(t, r, action, target)`
(`logchange_test.go`, AP KeyLife, Block 4):
once the store has written what the server handed it,
the summaries of the change lines of that action on that target (`token:4`),
oldest first, from the newest 100 of KEQ0000100's log,
as the owner's key reads them,
whose `changes` and `subject` the test then checks (`TestPutToken`,
`TestKeyEndDate`, `TestKeyHeirs`).
One test runs the server by hand, since it tests `Run`'s start and end:
`TestNothingStartsAfterRun`.

## Parallel tests

The tests of `internal/server`, `internal/store`, `cmd/massimo`,
`internal/cubelan` with its fake Cube, and `internal/serve` run in parallel:
every test calls `t.Parallel()` as its first statement,
but those on its package's `serialTests` in `parallel_test.go`,
each with its reason.
Go runs the listed tests first, one after the other,
and the parallel ones once the listed ones have ended,
as many at a time as `-parallel` says (by default as many as there are CPUs).
The other packages are not guarded:
a test there runs in parallel where its author called `t.Parallel()`,
as many of `internal/testkit`'s and `packaging`'s do,
and one after the other where not;
the serial ones of a package run first, as above.
Nothing checks them, so a parallel test there follows the same rules (no `t.Setenv`,
no swapped package variable, no fixed port) on its own.

A test goes on the list where it:

- **swaps a package variable** (`lookupCNAME`, `argonKey`, `pruneChunk`)
  or calls `t.Setenv`, which panics in a parallel test;
- **changes what the whole process shares**:
  its environment, its working directory (`t.Chdir`),
  a signal sent to it (`TestCatchSighup`),
  or what it counts for all its goroutines,
  such as the allocations of `runtime.MemStats`;
- **binds a fixed port**,
  such as a Cube added through the API as the only one,
  whose proxy listens on the Cube's port, :62910;
- **checks a time as the product's**,
  such as "the observer's calls return within 500 ms",
  which the tests beside it would stretch.

`cmd/massimo` keeps its options in package variables,
such as the selected Cube of `-sn`, the log level and the update's hooks,
and reads its settings from the environment;
`internal/serve` reads the settings file's Cubes from the environment.
A test of either that sets them stays on the list,
until the product takes them as arguments.

A swap goes through `testkit.Swapping(t)`, called before it,
in the test or in the helper that makes the swap, as `fakeDiscovery` does.
It sets an environment variable through `t.Setenv`,
so a swap in a parallel test panics at once instead of racing with the tests beside it.

`TestParallelOrListed` in each of the packages calls
`testkit.ParallelOrListed(t, ".", serialTests)`,
which reads the package's test files, those of every system,
and fails where a test neither calls `t.Parallel()` first nor is on the list,
where a listed test calls it,
where the list names a test that is not there or gives no reason,
and where `Parallel()` is called outside a test's own body and a subtest's
function literal, such as in a helper.
The kit's own test holds the guard to each of these.

A subtest calls `t.Parallel()` where it builds its own server,
as those of `TestUnconfirmedRoomCommandNotResent` do;
one that goes on from what the subtest before it left does not.
The guard does not check which subtests call it.

What the parallel tests share:

- **the recorded greeting**, read once;
  `recorded(t)` returns the test's own copy;
- **a helper's state across tests**,
  such as `serverStore`'s map of each test's store, which is a `sync.Map`;
- **the environment as `TestMain` left it**:
  `internal/serve`'s unsets every `MASSIMO_CUBE_*` variable before the tests run,
  its parallel tests fail where one is set (`noCubeEnv`),
  and `clearCubeEnv` makes the plain forms the serial test's,
  so that what a settings file it loads sets is undone at its end;
- **massimo built once** (`builtBinary` in `cmd/massimo`),
  which the tests that run `massimo serve` as a process start side by side,
  each with a data directory of its own and the API at port 0,
  in `massimo-test-bin-*` in the temp directory:
  `TestMain` removes it, trying for 5 s,
  and names on stderr one it could not remove (seen with `-v`),
  and a run sweeps one a killed run left once it is a day old;
- **the store's template**, made once per test binary and only read;
  each test writes a copy of its own ("The store's template");
- **SQLite's allocator**,
  since `modernc.org/libc` takes one lock for every `malloc` and `free` of the process:
  the tests that open a fresh store wait for each other while its migrations run,
  which is why most tests open a copy of the template instead.
  The store's tests still take no less time on more than four cores:
  under `make race` their time is that of the migrations' own tests,
  which migrate released stores and take up to 50 seconds each.

On a busy machine, a step that a quiet one always wins can come second:

- **a wait for the Cube client to see a fake that closed** is `awayWait`,
  the kit's wait:
  a poll on its way at the close ends with the connection,
  and no longer waits out the client's reply timeout first (AP SteadyTests,
  Block 42);
- **a wait for the client's next greeting after the fake dropped it**
  is `regreeted(t, fc, rt)` (`start_test.go`):
  it has `fc` drop its clients, waits `awayWait` until the client of `rt`
  has read a greeting on a connection made after the drop,
  and until the pump has handled it,
  so that the snapshot and the log hold the new greeting;
- **a C line set with the fake's `SetConfig`** is not in its greeting,
  so a reconnect brings the old one back:
  `takeConfig` sets both, as the Cube's greeting carries what its devices took.

## The store's template

A store the migrations make costs about a tenth of a second,
and under `make race` most of a second,
much of it under the one lock of SQLite's allocator ("Parallel tests"):
sixteen opened side by side take as long as sixteen one after the other.
The migrations therefore run once per test binary, into a template,
and a test that opens a store itself opens a copy of it,
which costs a few milliseconds, 25 under `make race`,
unless it needs a fresh store (below).

`storekit.Open(t, dir)` (`internal/testkit/storekit`) opens the store of `dir`,
of a new temporary directory where `dir` is `""`,
and closes it at the test's end (through `testkit.Cleanup`,
"A cleanup that holds something big");
where `dir` has no `massimo.db`, its file is first a copy of the template,
and a file already there is opened as it is, as a restart's is.
The start's `stored()` in `internal/server`,
and the tests of `internal/server`, `internal/serve` and `cmd/massimo`
that open a store for a server they build
open their stores through it.
`storekit.OpenAt(t, dir, now)` is `Open` with the store's clock `now`,
a `testkit.Clock`'s `Now`, for a test that moves the store's days on
where the product counts them from the times it wrote,
as the idle limit of API keys does (AP KeyLife, Block 3;
`internal/server`'s `storeOptionsAt`).
Only the store's times follow it; a server's own checks keep the real time,
so such a test starts the store's clock days back and lets it catch up with the
real time rather than run ahead of it (`TestKeyIdle` of `internal/server`:
an ended token is told from a guess by the server's clock).

`storekit.Raw(t, st)` opens a second connection to the file of `st`,
past the store, as another process holds one,
waiting for a lock as the store does, and closes it at the test's end:
for a test that writes what the store never writes,
such as a row an older version left,
or that holds the file's lock while the store works.

- **The template** is a store that `store.Open` makes in a temporary directory,
  at the version `test`, the first time a test asks for it:
  it is closed, its file read, and the directory removed at once.
  The close brings the WAL into the file;
  a `-wal` or `-shm` left behind, which would hold what a copy lacks,
  or a file below the binary's schema version, which every copy would migrate,
  fails each test that asks for the template.
- **A copy** is the template's bytes, mode 0600.
  `store.Open` finds nothing to migrate,
  and, the template being made without keys,
  makes `identity.key` and `opaque.key` as it does for a fresh store.
  A test of the keys' own start (`internal/store/identitykey_*_test.go`) opens a
  store without the template;
  the known-answer file `internal/store/testdata/identity_key_vector.json` is
  written again by
  `MASSIMO_WRITE_IDENTITY_VECTOR=1 go test -run TestIdentityKeyVector ./internal/store`.
  What the file holds is the template's in every copy of the binary:
  `node.id` and `tenant.id`, the seeded rows and their times;
  and `Created()` reports false.
- **A test opens a fresh store** where a copy is not what it checks:
  a migration's own test, an upgrade, a raise or a downgrade,
  and a test of what the migrations make of an empty file,
  such as the schema (`TestStoreSQL`, `TestSyncColumns`),
  the seeded roles and the node's identity.
  An additive migration's own test is
  `additiveMigration(t, prev, v, name, fill, older...)`
  (`internal/store/additive_test.go`, AP KeyLife, Block 3): a file at `prev`,
  migrated to `v` alone and filled there in plain SQL,
  keeps `min_reader` 24 and opens with a binary for `prev` and for each version
  of `older`, such as 26, the 0.17 line's,
  and the migration's down part takes it back to the schema of `prev`,
  every row of every table kept; it returns a copy of the filled file at `v`,
  which the test opens with this binary, migrated to the newest version.
  A test does not read a file at `v` with this binary's reads,
  which need every later migration's columns:
  `TestTokenMakerMigration` did, and broke at the next migration.
  A test that needs two distinct node identities,
  such as a test of two nodes' sync,
  opens fresh stores too: copies share `node.id` and `tenant.id`.
- **Where the product opens the store itself**,
  as `serve.Open`, a `massimo serve` process and `massimo user` do,
  it makes its store on the empty data directory, as at a first start,
  and the test copies nothing into it.

The half of the template that needs no store is the kit's,
as `testkit` holds the watch that `cubewatch` builds on ("The watcher"):
`testkit.FileTemplate(name, build, check)` makes the file `name` once per test binary
in a temporary directory, refuses a `-wal` or `-shm` beside it,
takes its bytes, runs `check` on it, and removes the directory;
`testkit.WriteNew(path, b)` writes a copy, mode 0600,
where no file is at `path` yet.
`storekit` builds on them with `store.Open` and a read-only open,
and so do `internal/store`'s own tests (`template_test.go`),
which cannot import `storekit`, since it imports the store:
`open(t, dir)` opens a copy where `dir` has no store yet,
`copied(t)` is a temporary directory that holds one,
for a test that opens it with options of its own, such as a clock or a log,
and `openFresh(t, dir)` runs the migrations.

## Ports

A test holds a port for as long as it needs it, and hands the listener on.
It never closes a listener to learn a free port,
nor closes one and opens another on its port:
between the two, another program can take it,
such as another package's tests under `make race`.
A test that needs several ports holds them all before the first is closed,
by the test or by the product it handed the listener to.
The system can give the port of a listener closed to the next one that asks,
as Windows has done,
so that a `Hold`, `Taken`, `Keep` or `Listen` after the close gets that port,
and `Closed` of `testkit.Ports`, which answers by address,
then names the listener of the port's earlier use.
`TestPortsClosed` takes its four ports first.

- **`testkit.Listen(t)`, `testkit.ListenPacket(t)`**:
  a TCP listener, a UDP socket, on the loopback at a port the system chose,
  closed at the test's end.
  The test hands them on: `fc.Serve(testkit.Listen(t))`,
  or to a product's listen hook.
  A UDP socket held and never read is an address where nothing answers,
  such as a discovery target without a Cube.
- **`testkit.BindOrSkip(t, err)`** ends a test whose own listen failed:
  it skips where the platform lacks the address,
  as macOS has 127.0.0.1 alone of the loopback's 127.0.0.0/8,
  and fails on any other error, such as a port another program holds,
  which a skip would turn into a green run with the test not run.
  CI's jobs Vet and test,
  Race and armv6 (ARM runner) name every test that skipped, with its reason,
  in the run's summary (`GUIDELINES/project/CI.md`, section 3);
  the Windows and macOS jobs do not report their skips.
- **`testkit.FreeAddr(t)`** is for the one case where nothing can be handed on:
  a product that takes an address alone,
  as the built binary's `-proxy` and the Windows service's `-listen`.
  It closes a listener to learn the port,
  so it chooses the port itself, from 20000 to 29999,
  below those the system gives to a listener at port 0 or an outgoing connection
  (from 32768 on Linux, 49152 on macOS and Windows).
  A port the system chose went to `serve`'s own API listener,
  at `-listen 127.0.0.1:0`,
  before its proxy listened on it.
- **`testkit.FreeUDPAddr(t)`** is its counterpart for a UDP socket
  the product opens by its address alone and shares with other programs
  (`internal/sharedport`): the server's discovery socket.
  At port 0 the system can give such a socket a port another one on the host holds,
  since two sockets that set `SO_REUSEADDR` and `SO_REUSEPORT` never conflict;
  a Cube's answer then reaches either of the two searches,
  as in `TestSearchListsOnlyCubesThatAnswered` and
  `TestDiscoveryLeavesOutItsProxySerialFromAnywhere`,
  which failed together once in a `-race` run.
  Its port lies in the same range as `FreeAddr`'s, below the system's,
  and none comes twice in the process.
  The `server` package's start gives it to an `Options.DiscoveryAddr` of
  `127.0.0.1:0`, so that a test needs nothing but that address;
  a test that sends to its own discovery socket takes one from it.
- **`testkit.Closed(t, ln)`** says whether a listener is closed.
  A test that a product stopped listening asks the listener the product
  was handed or opened, never a dial of its port that is to be refused:
  a port the product has given up is nobody's,
  so that another program, such as another package's tests,
  can take it, and the dial then connects and says nothing of the product.
  It asks the listener's own socket, and answers at once:
  it takes no deadline and no connection from an accept in progress,
  and it fails the test for a listener that gives no socket (a TLS listener).
  `internal/serve`'s `TestCloseWithoutRun` asks the instance's listener,
  and the server's `ports.Closed(t, addr)` the proxy's, as below.
- **The server's proxies** listen through `testkit.Ports`,
  whose `Listen` the test hands to the hook `server.Options.ProxyListen`:
  the `server` package's start with `listenOn(ports)`,
  `internal/serve`'s `runSetup` and its tests that start a server themselves.
  `ports.Hold(t)` is an address whose listener goes to the first listen at it.
  `ports.Taken(t)` is one the proxy gets only once the test frees it:
  until then its listens fail as at a port another program holds,
  since the test holds it.
  `ports.Keep(t)` is one the test holds to its end:
  each listen gets it while none of its listeners is open,
  and the product's close hands it back,
  so that a test stops a server and starts another on the same port,
  as `TestServePlainCubeNotReachedThenAdded` does;
  a client that dials it meanwhile waits for the next listen,
  where at a port nothing holds its dial would be refused.
  `ports.Listens(addr)` counts the listens at an address:
  `TestProxyRetryStops` holds a port it never gives,
  and checks that a stopped slot tries it no more.
  `ports.Closed(t, addr)` is whether the proxy closed the listener the last
  listen at the address got, a `Keep`'s too, whose port stays the test's;
  it fails the test for an address where no listen got a listener of the test:
  `TestPutCube` checks that the old address of a moved proxy is closed
  and was listened at once.
- **The announcer** takes its two sockets through `options.listen`
  (`heldSockets` in `internal/announce`).
- **The Cube goes and comes back** with `fc.Pause()` and `fc.Resume()`,
  in place of a fake closed and a second one started on its address.
  `Pause` drops the clients and refuses new ones;
  the address stays the fake's.
  On Linux a client's dial is refused, as at an address where nothing listens:
  the listener closes, and a socket bound without listening holds the port.
  Elsewhere the listener stays open, and the fake resets each connection it
  accepts before any line: the dial succeeds, and the connection ends at once.
  The Cube client takes both as a failed attempt.
  `Resume` greets as before, with what changed in the fake meanwhile,
  and the port is its listener's alone again.
  A `SingleClient` fake keeps a dead session it holds across the pause,
  and refuses as before once resumed.
  A fake that is never paused is unchanged,
  but for a `SingleClient` fake on a listener that is not TCP's,
  which refuses a second client by a close;
  `massimo dev fakecube` has no pause, and listens on TCP.
  For the moment of a `Resume`, another listener can take the port,
  as in the race of a port freed and taken again; `Resume` then fails.
- **An address where no Cube is** is a paused fake
  (`goneFake` in `internal/cubelan`'s tests).
- **An address where a dial is refused**, for a client, a proxy or a server
  that is to fail where no fake Cube stands for it, is `testkit.RefusedAddr(t)`:
  `127.0.0.1:<port>`, held until the test ends by a TCP socket,
  so that a dial gets "connection refused" and the system gives the port
  to no other socket that asks for any port (a bind to port 0),
  as it can give the port of a listener closed.
  A test that closed a listener or a test server and dialled its old address was flaky:
  another package's test, running beside it under `go test ./...`,
  took the port, and its server answered 404 where the test expected a refusal.
  How the socket holds the port differs by system:
  - **On unix** it is bound and connected to a second socket the helper holds
    (a listener that nothing accepts from or serves),
    with `SO_LINGER` and no time, so that its close sends a reset
    and leaves no `TIME_WAIT`, and the port is free at once at the test's end.
    A socket that is only bound does not do there:
    macOS and the BSDs drop a SYN at a port that a socket only binds,
    so that a dial times out instead of being refused;
    a connected socket's port is answered with a reset, on Linux too.
  - **On Windows** it is bound and never connects or listens:
    Windows answers a SYN at a bound port with a reset,
    after the system's retries, so that a dial takes a second or two.
  - **Elsewhere** the address is a listener's closed at once,
    which holds nothing.

  The socket sets neither `SO_REUSEADDR` nor `SO_REUSEPORT`,
  and it is made close-on-exec,
  so that a child the test starts does not hold the port.
  What it holds is the port against the system's choice of a port for another socket,
  on every system: a bind to port 0 never gives it away.
  A bind at the exact address, which a Go listener makes with `SO_REUSEADDR`,
  fails on Linux and Windows, as at any port held,
  but can succeed on macOS and the BSDs:
  their bind check refuses a bind at a port that a stream socket holds
  only where that socket has no foreign address,
  and the unix socket is connected.
  Nothing in the project binds a port it was not given,
  so the address stays refused.
  `TestRefusedAddr` checks the exact bind on every system but those,
  where it logs that it does not.
  The port is free again at the test's end.
  CI's Windows and macOS jobs run the kit's own tests (`./internal/testkit/`),
  since each system treats the held port in its own way (`GUIDELINES/project/CI.md`,
  section 3).
  `go test ./tools/helpers` fails a test file that opens a listener
  or a test server for its address alone, closes it and uses the address after
  (`TestNoHandMadeRefusedAddr`, its list `tools/helpers/refused.txt`, empty).

Where a product takes an address alone, no listener can be handed on,
and the free-port helper stays there, its comment saying why:

- `freeAddr` in `cmd/massimo`, for serve's `-proxy`
  and the Windows service test's `-listen`.

## Still written by hand

A wait that stays by a literal, because the kit has no wait for it,
says why in one comment, on the line above the statement or after the call:

```go
// Built by hand, not through callWith: it sets the request's Host, which the headers map cannot.
```

The form is `// Built by hand, not through <helper>: <reason>`.
It names the helper the site skips,
so that a reader who copies the neighbour learns that the kit has one.
The helper is the closest one,
written as the module declares it (`X`, `pkg.X`, `Type.X` or `pkg.Type.X`):

- `Eventually` or `Within` for a wait for something that must come;
- `Never`, or `Watch.Never`,
  for a window for something that must not come, where an end exists;
- `Gate.Pass` for a hook the test could hold:
  `Gate` is a type, and `Pass` is what the product's hook calls;
- `Scale` for a deadline of the test's own,
  or a time that a timer of the product sets;
- `Watch.Await` for the next line of a log or a feed;
- a helper of the test's own package where that is the closest,
  as `callWith` is for a request ("Which helper do I need?").

What stays, and the comment it carries:

- **A sleep before "nothing came"** stays where the test has no end to wait for yet,
  and takes no scale: the server's timers, which `pumpSync` does not end,
  are such waits.
  Its comment names `Never` and says that no end exists.
- **A request built by hand** stays only with its line directly above the call:
  `// Built by hand, not through <helper>: <reason>`.
  `<helper>` is the function it skips, and it exists:
  `testkit.Request` or another function of `internal/testkit`,
  named with `testkit.`,
  or a function of a test file of the same package,
  such as `callWith`, named bare:
  an external test package (`p_test`) is another package than `p`.
  `<reason>` is one true sentence that may go on over the lines of the same comment.
  `tools/helpers` fails a call with no such line, a helper that does not exist
  and an empty reason; review reads whether the reason is true.
  The comment is the allowance: there is no list to add the place to.
  A line left above a call that is no such request any longer is not found,
  so whoever takes the request away takes its line with it.
  The four that stay are a request built only to be signed and never sent
  (`TestS3SignatureExamples` of `internal/serverbackup`),
  a client that follows no redirect (`callback` of `internal/server/oidc_test.go`),
  the request of `TestPortPlainHTTP` of `internal/serve`,
  which goes through a client that follows no redirect (the 302 is what the test checks),
  and that of `TestPortServerProof`,
  which goes through a client with the TLS configuration the test sets.
  The guard does not read `Get` on a client the test made
  (`callback` of `oidc_test.go` and `shows` of `internal/serve/port_test.go` are two),
  nor `httptest.NewRequest`, which builds a request for a handler with no server
  and has its own helpers (`sendFrom`, `sendFromWith`, `serveFrom`).
  The site is the line of the call,
  so a call that is an argument on a later line
  takes its comment inside the outer call's parentheses.
  A local variable named like the `net/http` import,
  or any `.Client().Get(` of a type that has a `Client()` method, is reported;
  neither is in the tree.
- **A pace** stays and takes no scale ("The scale"):
  a feeder's pause, the product's own timer, a time the test gives the fake.
  Its comment names the wait it is not (`Eventually`, `Never`) or `Scale`,
  and says what the pause is for.
- **A deadline the product waits out**, such as a context that ends the wait,
  names `Scale` and says that the product waits it out.

`go test ./tools/helpers` asks for the comment of a request built by hand
(`TestNoHandMadeRequests`, the bullet above)
and of a wait by a literal (`TestUnscaledWaits`).
`TestUnscaledWaits` reads every test file under `app`, `cmd`, `internal`,
`packaging` and `tools`, every build tag, a benchmark's function apart.
It reads these, and no others:

- a call of `time.Sleep`, `time.After`, `time.AfterFunc`,
  `time.NewTimer`, `time.NewTicker` or `time.Tick`,
  whose duration is not the scale's, a literal or any other;
- a `context.WithTimeout`, `context.WithDeadline`,
  `context.WithTimeoutCause` or `context.WithDeadlineCause`,
  and a connection's `SetReadDeadline`, `SetWriteDeadline` or `SetDeadline`
  of `time.Now().Add(d)`,
  where the duration is written out:
  numbers, units of `time` and arithmetic, or a package constant of those;
- `time.Since(start)` or `time.Now().Sub(start)`,
  compared with `<`, `>`, `<=` or `>=` to a duration written out,
  directly or through a variable the function assigns from either
  (`took := time.Since(start)`, then `took > d`),
  where `start` is a plain variable.
  The age of a time the product set, `time.Since(row.At)`, is no wait,
  and `time.Since(start).Seconds() > 5` is not read:
  the elapsed time is converted before it is compared.

A package is read by its own name: `tm "time"` is read as `time`.
A function is known by its package's directory and its name,
so the `nap()` of one `main` is not the `nap()` of another.

A duration passes where it comes from the kit's scale:
a call of `testkit.Scale` in it,
a variable of which every value is scaled (`wait := testkit.Scale(testkit.Wait)`),
a variable the package declares from one,
or a call of a function that gives a duration
and of which every return is scaled (`testkit.LiveReplyTimeout()`).
Every means every:
a name that the function, or a closure in it,
assigns a literal in another place,
takes as a parameter or as a range variable, is not scaled,
and neither is a function with one return that gives a literal.
A name that gives itself again adds nothing:
`wait *= 2`, `wait = wait * 2`.
A literal that it adds to itself is a value:
`wait += 5 * time.Second` and `wait = wait + 5*time.Second` fail alike.
Otherwise the comment must be there,
after the statement or in the comment lines that end on the line above it,
and:

- the helper is one name, `X`, `pkg.X`, `Type.X` or `pkg.Type.X`,
  that a function or a method of the module declares (every Go file is parsed once):
  a typo, or a helper renamed since, fails at once;
- the reason is at least three words,
  on the line or on the comment's lines below it.

The failure names the file and line, the call,
the kit's waits by what each waits for, and the form of the comment.

**What the guard cannot check** stays the review's:

- **Whether the reason is true**, and whether the helper is the closest one:
  the guard reads that a helper exists, never that a better one does.
- **A time that is not the argument of a call it reads**:
  an option field (`ReplyTimeout:`, `Timeout:`, `Idle:`),
  a dial's timeout (`net.DialTimeout`),
  a duration passed through a function's parameter (`answered(300 * time.Millisecond)`),
  and a duration held in a variable that is no scale
  (`context.WithTimeout(ctx, d)` with `d := 2 * time.Second`),
  where `time.Sleep(d)` is read, since a sleep is a wait whatever its length.
- **A scale applied elsewhere**, as a child process told its length
  through the environment.
- **A name assigned in another way**, through a pointer
  or as a package variable that a function sets,
  and **`min` or `max` of a scale and a literal**,
  **a field of a struct that has one scaled field** (`p.short` beside `p.long`):
  each is read as scaled where the scale is in it.
- **A scale and a literal in one argument**:
  `time.Sleep(testkit.Scale(d) + 5*time.Second)` passes,
  since a call of `testkit.Scale` is in it,
  as `min` and `max` do.
  The same sum through a name, `w = w + 5*time.Second`, fails.
- **A name looked up without scope**:
  a closure's parameter or a range variable of the name of a scaled variable
  makes the name unscaled in the whole function,
  and the guard fails the sleep falsely: the names differ then.
  A function that gives its duration as a named result and a bare `return`
  is not read as scaled, which fails likewise.
- **An elapsed time that a function returns** (`took := s.stop(t)`),
  and **a method value** (`sleep := time.Sleep`).
- **A helper that is any function of the module**:
  the guard reads that the name is declared, so a bare `String` passes.
- **A `testkit.Within` whose answer is dropped**:
  the test fails on the lines after it that check what it waited for,
  so the timeout fails the test, with a message of its own.
- **A sleep inside a script a Go test writes**,
  a string with `sleep 0.1` in it.
- **A wait on the wrong moment** where nothing sleeps:
  a step that runs before the state it needs.
- **A shell that a test signals** waits for the test in reads of a second,
  not in one long `read -t`:
  a signal that reaches bash just before a read blocks is seen only when that read ends,
  so the shell's trap would run late by the whole wait
  (`slotWaits` in `tools/app-emulator/scripts_test.go`).
  A read for data the test writes to a fifo loses nothing:
  the data stays queued.
