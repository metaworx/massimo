# Versions and releases

How a version is named, how a release is cut, and which line a build is from.

Development happens on `main`.
`make release <flavour>` tags `main` as the next release of that flavour,
`alpha`, `beta`, `rc` or `stable` (also `make release FLAVOUR=<flavour>`,
or `make release-alpha` and its siblings),
which CI tests, builds, signs and publishes,
and then fast-forwards the branch `release/<flavour>` to it.
Before the release commit it dumps the store the release writes
into `internal/store/testdata/releases/` and commits it,
for the migrations' tests of every later binary (docs/store.md, "Migrations");
that needs go, curl, jq, python3 and sqlite3, and about a minute.
Everything below `v1.0.0`, and every version with a suffix (`-alpha.N`,
`-beta.N`, `-rc.N`), is a pre-release;
only a plain `vX.Y.Z` from `v1.0.0` on is stable.
Below `v1.0.0` a minor release may break things.
The version is the newest one any release has:
`make release alpha` counts the suffix up (`v0.2.0-alpha.2`),
`make release beta` and `make release rc` cut that version's next beta or rc,
and `make release stable` that version itself, `v0.2.0`.
A new feature or breaking change starts the next minor
(`make release alpha BUMP=minor` gives `v0.3.0-alpha.1`),
a fix of a stable release the next patch (`make release stable BUMP=patch`),
and `BUMP=major` the next major.
The next tag never sorts before one already out:
no alpha after that version's beta, no pre-release after its stable release
(`packaging/next-version.sh` says which `BUMP` starts the next one).
`make release` without a flavour stops,
and so it does with `VERSION=` or `RELEASE=`:
those are the build's, `make build-release`,
which `make release` was until 2026-11-12.

A release is made on `main`, or on a line's maintenance branch (below),
checked out, clean and equal to its `origin` copy.
`make release <flavour>` cuts `CHANGELOG.md`'s `[Unreleased]` into the release's
section with `GUIDELINES/shared/tools/changelog.sh`,
commits it on that branch as `chore(release): vX.Y.Z-beta.N`,
and tags that commit,
signed, with the section as the tag's message,
so the tag carries the release notes, and the GitHub release shows them.
It then pushes the branch and the tag together or not at all;
CI's run of the tag waits for the whole suite before it releases
(`GUIDELINES/project/CI.md`, "Releases"),
and moves `release/<flavour>` once the release is out,
so that the branch names what that flavour's boxes are offered.
It refuses when the branch's head is released already,
when `changelog.sh check` finds something,
and when `[Unreleased]` holds no bullet.
The release commit also carries `app/version.json`, the Android app's version
and its versionCode, which `packaging/app-version.sh` counts
and `changelog.sh check` holds to the changelog's newest release
([app/README.md](../app/README.md), "Versions").
`make release <flavour> DRY=1` shows what it would cut, tag and push,
and does none of it;
`ASSISTED_BY=agent:model` gives an agent's release commit its `Assisted-by` trailer.

**Before the cut, the screenshots.**
A release's documentation shows the committed pictures of `docs/screenshots/`,
so they are taken again from the branch the release is cut on:

1. `make ui-screenshots`, then `tools/ui-test/slideshow.sh`
   (`tools/ui-test/README.md`, "Screenshots",
   says what each needs);
2. look at the pictures that differ.
   Another machine's fonts and a Chromium update change pixels with nothing
   to see: commit those that show another page than before,
   and `git checkout` the rest;
3. commit them in a pull request of their own and merge it,
   then run `make release`.

`make release` takes no picture itself:
whether a changed picture shows anything is for a reader to say.

**After the release, the install test.**
CI does not run it (`GUIDELINES/project/CI.md`, section 4),
so it is a step of every release, once CI has published it:

1. check out the release's tag, so that the pages are the released ones;
2. `RELEASE=<tag> tools/install-test/test.sh`, with Docker;
3. a `FAIL` names the page and line:
   correct the page, or the release.

The pages of `main` may name what only the next release has:
run against the last one, the test then fails until that release is out.
That is why it runs on the released commit's tree.

At a line's feature freeze, `make freeze <x.y>`
(also `make freeze FREEZE=<x.y>`) cuts the maintenance branch `maint/<x.y>`.
`main` moves on to the next line, `x.(y+1)`.
It runs on `main`, checked out and equal to `origin/main`,
and the guidelines' `changelog.sh freeze` pushes the branch
and a signed commit that changes `packaging/line` alone, or nothing
(see "The release line", below);
it refuses where that branch exists, where the name is not two numbers (`0.17`),
where a release of a later line is out, where the line file says another line,
and where `[Unreleased]` holds a bullet,
and `DRY=1` shows what it would do and pushes nothing.
No local branch moves: `git pull --ff-only` brings `main` along.
From then on `main` takes the next line's features,
and `maint/<x.y>` the line's completions and fixes:
a pull request for x.y alone targets `maint/<x.y>`,
and every x.y release is cut there with `make release <flavour>`,
which counts the tags of x.y and the lines before it
(`BUMP=minor` starts a line that has no release yet,
`BUMP=patch` is a fix of its stable release).
On `main`, `make release` refuses a version of a frozen line.
Whoever merged into `maint/<x.y>`, or released there,
merges it upward into `main` straight away, with a `merge:` commit,
so that `main` holds every fix.
CI tests a push to `maint/<x.y>` as one to `main`,
but the `devel` and `nightly` builds and the site stay `main`'s.
An old maintenance branch releases nothing after the next freeze,
but for a security fix.
`release/<flavour>` only moves forward, so such a release,
of a version older than one already out, leaves `release/<flavour>`
and the Homebrew formula as the newer one made them.
Its run makes the repositories and deploys the site
([packaging/README.md](../packaging/README.md), "A release of an older line").
Approve one release run at a time.
The store's migrations are numbered in blocks of 100:
the line keeps numbering in its block,
and `main`'s next migration starts at the next hundred,
which `make freeze` prints;
a fix `main` needs as well gets a guarded copy at the top of `main`'s block
(docs/store.md, "Migrations").

Every release has a flavour, from the least stable to the most:
`devel`, every commit of `main` whose tests passed;
`nightly`, once a day the newest of those;
`alpha`, the `-alpha.N` tags; `beta`, the `-beta.N` tags;
`rc`, the release candidates, `-rc.N`; and `stable`, a plain `vX.Y.Z`.
`devel` and `nightly` are one GitHub release each,
`release/devel` and `release/nightly`, replaced in place,
signed with a key of their own that boxes accept for those two alone.
Every flavour is also an apt suite and a Homebrew formula,
`massimo-alpha` to `massimo` for stable,
and `massimo-devel` and `massimo-nightly` in the tap `metaworx/massimo-rolling`,
each holding its own releases and every more stable flavour's.
A box follows an update channel, one of those names,
and takes its channel's releases and every more stable flavour's:
a box on `alpha` takes a later beta, rc or stable release too.
Its channel is `MASSIMO_UPDATE_CHANNEL`, else the setting `update.channel`,
else its build's flavour;
every channel's newest build is at `release/<channel>`,
a branch for the numbered flavours, a tag for the rolling ones.
The documentation of each channel's newest build is on the site,
<https://massimo.metaworx.ch/docs/>, with `main`'s beside it
(see [packaging/README.md](../packaging/README.md#the-site)).
Boxes get each release from `massimo update` or the web UI
(see [docs/admin/updates.md](admin/updates.md)).
`make` builds carry the version of `packaging/version.sh` (see "The release line", below),
`go run` builds report the commit only with `go run -buildvcs=true`.

## The release line

`packaging/line` names the release line the branch builds for, `X.Y`,
in its first line that is not blank or a comment
(the rule of the guidelines' `changelog.sh release-line`).
On `maint/X.Y` it says `X.Y`;
on `main` it says the line after the newest one frozen,
and `make freeze` moves it.
The changelog's fragments are kept per line,
`CHANGELOG.d/<line>/<Heading>/<slug>.md`,
so that a frozen line's fragments and `main`'s never mix.
CI's job Guidelines holds the file to its branch (`packaging/version.sh check`):
on a pull request the branch is the one it targets.

A build's version is the base tag's, as `git describe` names it:
`v0.18.0-alpha.2` for the tag itself,
`v0.18.0-alpha.2-3-g1a2b3c4` for a build three commits after it.
The base is the nearest tag of the build's own line where one is reachable,
though a tag of an older line is nearer,
which a release merged upward is:
`main` on 0.19, with `v0.19.0-alpha.1` behind it,
would otherwise take its name, its Debian version and its Android versionCode
from the merged `v0.18.0`, and they would fall below the branch's own.
Where the line has no tag yet, the base is the nearest tag there is.
Once `main` has moved on to a line that has no tag yet,
that name would be the previous line's,
and a box on the devel channel would be offered its next alpha as a newer version.
A build of a commit whose line is above the base tag's
is named for the line it is built for instead:
`v0.19.0-0.dev-4242-g1a2b3c4`,
where 4242 counts every commit the build holds.
`0.dev` sorts below the line's first alpha,
above every release and build of the lines before it,
and a later build above an earlier one;
its Debian package is `0.19.0~0.dev+4242.g1a2b3c4`,
its Android versionName `0.19.0-0.dev-4242-g1a2b3c4`
(its versionCode is still counted from the base tag, as for every build),
and the Homebrew formula of a rolling channel takes the name as it is.
The line is read from the commit that is built, not from the working tree,
and a branch without the file, or a shallow clone,
whose commits cannot be counted, keeps `git describe`'s name.

## Command names a program calls

Units, plists, the Homebrew formula, the Windows service's arguments,
the update helpers and `massimo update` itself start `massimo` by name,
`update` and a rollback also a binary of another release.
These names and flags are therefore part of the contract between releases:
their old words are never dropped, they print no note,
and a test (`cmd/massimo/frozen_test.go`) holds them.
The flags `-env` and `-data` before the command are frozen too.

| Command | Flags its callers pass |
|---|---|
| `serve` | `-listen`, `-log`, `-log-process-format`, `-proxy`, `-update-request`, `-update-status` |
| `update` | `-request`, `-status`, `-restart`, `-health` |
| `restart` | `-service` |
| `version` | none; the line's second word is the version |
| `install` | none |
| `store info` | none; `this binary: N)`, or of a store too new for it the refusal's `this one is for version N`, is its schema version |
| `store downgrade` | `-to` |

`serve`, `install`, `update` and `restart` have a second name,
`server run`, `service install`, `service update` and `service restart`;
their callers keep the words of the table.

Every other name may be renamed.
A name that was renamed still works for two minor releases,
with a note on standard error, and is then removed;
the table in `cmd/massimo/commands.go` holds them.
A unit, a service argument and a helper never use a new name:
after a rollback an older binary would meet it.
