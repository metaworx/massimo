# Packaging and publishing

The maintainer's document: the files of this directory,
how the packages, the repositories and the site are published,
and what a release needs.
Installing and running massimo: [docs/install/overview.md](../docs/install/overview.md)
and [docs/admin/updates.md](../docs/admin/updates.md).
The "Moved to" lines below stay for one release.

`massimo serve` is meant to run all the time on a small always-on Linux box next
to the Cubes, such as a Raspberry Pi.
`massimo service install` sets it up as a systemd service with the files of this directory,
which are compiled into the binary;
[Install by hand](../docs/install/linux.md#install-by-hand) lists the same steps.
On Windows it installs a Windows service instead
(see [Windows](../docs/install/windows.md#the-windows-service-in-detail)),
on a Mac LaunchDaemons (see [macOS](../docs/install/macos.md#the-service-in-detail)).

- `systemd/massimo.service`:
  the unit.
  Runs as the user `_massimo`, reads its settings from `/etc/massimo/env`,
  listens on port 8099 on every interface (API and web UI;
  `service install -listen` changes it),
  logs to `/var/log/massimo/serve.log` (JSON, 0640) and the journal (plain),
  and restarts on failure and after a restart from the API,
  which exits with 75 (`RestartForceExitStatus`, not counted as a failure).
  `systemctl reload massimo` sends SIGHUP (`ExecReload`):
  the settings file read again and the store checkpointed.
  `/var/log/massimo` is `_massimo:adm` 2750, made by the postinst and by
  `massimo service install` rather than by `LogsDirectory=`,
  which would give it back to the service's group at every start:
  the files serve makes there take the group `adm`, whose members read them
  (the service's own group where there is no `adm`).
- `systemd/massimo-update.path` and `systemd/massimo-update.service`:
  the update helper,
  which installs a new release when the web UI or the API asks for one
  (see [Updating](../docs/admin/updates.md#from-the-web-ui)).
- `launchd/ch.metaworx.massimo.plist` and `launchd/ch.metaworx.massimo-update.plist`:
  the service and the update helper on macOS
  (see [macOS](../docs/install/macos.md#the-service-in-detail)).
- `env.template`:
  the settings file every install starts from, embedded as well.
- `nfpm.yaml` and `deb/`:
  the Debian package `make packages` builds
  (see [Debian package](../docs/install/debian.md#debian-package)).
- `apt/`:
  the apt repository the release workflow publishes (see "The apt repository").
- `newer-line.sh` and `numbered-releases.sh`:
  whose scripts an older line's release makes its repositories with
  (see "A release of an older line").
- `fdroid/`:
  the F-Droid repository the release workflow publishes, its scripts, their
  requirements and their test (see "The F-Droid repository").
- `homebrew/`:
  the Homebrew formula's template and renderer (see "Homebrew").
- `site/`:
  the pages of the project's site, <https://massimo.metaworx.ch>,
  the home with the install routes, the privacy policy and the page of the
  F-Droid repository,
  which the apt repository's publishing puts beside it (see "The apt repository"
  and "The F-Droid repository").

`env.template` does not carry `MASSIMO_LOG_LEVEL`:
the package and `service install` start a stopped service only when the settings
set more than the template does, comments and blank lines aside,
so a new setting there would make an untouched file look filled in after an upgrade.

The repository's `.gitattributes` keeps everything in this directory with LF line endings,
also in a Windows checkout with `core.autocrlf`,
so that the binary embeds the files byte for byte as reviewed.
A binary file added here needs its own `-text` line there.

## Download or build

Moved to [docs/install/linux.md](../docs/install/linux.md#download-or-build).

## Preparing a Raspberry Pi 1

Moved to [docs/install/linux.md](../docs/install/linux.md#preparing-a-raspberry-pi-1).

## Install with `massimo install`

Moved to [docs/install/linux.md](../docs/install/linux.md#install-with-massimo-install).

## Debian package

Moved to [docs/install/debian.md](../docs/install/debian.md#debian-package).

The package is built by `make packages` (nfpm, at the version the Makefile pins,
through `go run`) from `nfpm.yaml`,
the scripts in `deb/` and the unit `deb/unit.sh` derives;
`make deb-test` installs,
checks and purges it in a Debian container (`deb/test.sh`),
as CI does on trixie and on bookworm.
That container has no systemd;
`make deb-systemd-test` runs the cases that need one (`deb/systemd-test.sh`),
each in a container of its own with systemd as its first process:
the first start left to the owner and the owner line as printed,
the restart of a running service,
the upgrade from v0.12.0-alpha.1 with the service running,
a person called massimo, a box an older release took over,
and `massimo install` over v0.12.0-alpha.1's hand install. lintian reports two
errors by design,
the statically linked binary and the missing Debian-format changelog (the
changelog is `CHANGELOG.md` on GitHub).

## The apt repository

Installing from it and following a channel moved to
[docs/install/debian.md](../docs/install/debian.md#the-apt-repository).

Both public halves of the apt keys are committed,
`packaging/apt/archive-key.asc` and `packaging/apt/rolling-archive-key.asc`,
so that either run makes the same keyring package,
and `publish.sh` refuses to sign a suite with a key whose fingerprint is not
the committed one for its kind.

A new key would reach the boxes only through a keyring package carrying both
keys in one file on a site the old key still signs,
which `publish.sh` does not make: it signs each kind of suite with one key.

The repository is built by `packaging/apt/publish.sh` in the release workflow
(the pool from GitHub's releases, `apt-ftparchive`, `InRelease` signed by gpg,
the keyring package by nfpm) and put on the site with the pages and the docs
(see "The site"); it has no state of its own,
so a release that is deleted on GitHub leaves the pool at the next release.
Each release also carries the signed index as `massimo-apt-index.tar.gz`,
so that the site can be rebuilt from `main` without the key,
which only the release tags reach:
`apt/dists/` as signed, `apt/massimo.asc` and `apt/massimo-rolling.asc`,
the snippet, `apt/massimo-archive-keyring.deb`, and `apt/pool.tsv`,
one line per package of the pool, tab-separated:
its path under `apt/`, its SHA-256,
and the download URL of the release file it is,
or `included` for a package in the tarball itself (the keyring package);
`publish.sh --index-asset <file>` writes it.
A rolling build's run writes the index of its one suite
(`publish.sh --rolling <flavour>`) and attaches it to `release/<flavour>`,
replacing the one before;
`packaging/site/build.sh` adds each rolling index beside the numbered suites,
and leaves out a suite whose index is missing or does not check out,
with a warning, so that a failed rolling build takes no site offline.
`packaging/apt/test.sh` builds it from `dist/` with two throwaway keys,
checks that `publish.sh` refuses a key that is not the committed one,
verifies `InRelease` and the index asset, the keyring package's two files,
and a rolling suite that verifies with the rolling key alone,
builds the site from the repository, from the index asset alone,
and from it with the rolling index,
and installs from that in a container as the snippet of
[docs/install/debian.md](../docs/install/debian.md#the-apt-repository) does,
the rolling suite beside it,
then upgrades to a newer package through the update helper while another
process holds apt's lock,
as CI does on trixie and on bookworm (`make apt-test`).
Until the owner has made the key and set the secrets,
the workflow skips the steps.

The owner's steps, once:

- Make the key, offline:
  `gpg --quick-gen-key "Massimo apt repository" rsa4096 sign 2y`;
  the fingerprint is `<fpr>` below.
- Put `gpg --armor --export-secret-keys <fpr>` into the secret `MASSIMO_APT_KEY`
  of the `signing` environment and the passphrase into `MASSIMO_APT_KEY_PASSPHRASE`
  (GUIDELINES/project/CI.md, section 5).
- In the repository's settings, Pages → Source: GitHub Actions.
- Then Environments → `github-pages` → Deployment branches and tags:
  add a rule for the version tags, `v[0-9]*.[0-9]*.[0-9]*`.
  The environment GitHub makes for Pages deploys from the default branch only,
  and a release's deploy runs for its tag,
  so without the rule a release's deploy is refused;
  a push to `main` deploys under the default rule.
- The domain (the CNAME, the custom domain and HTTPS set on 2026-11-09):
  verify `metaworx.ch` for the account under its settings → Pages,
  with the TXT record GitHub names, so that no other account can claim it;
  at the DNS provider, a CNAME record
  `massimo.metaworx.ch` → `metaworx.github.io` (the account's address,
  without the repository's name);
  in the repository's settings, Pages → Custom domain `massimo.metaworx.ch`,
  then "Enforce HTTPS" once GitHub has the certificate.
  A site deployed by a workflow needs no `CNAME` file.
- Before the key expires,
  `gpg --quick-set-expire <fpr> 2y` and the secret again;
  the next release publishes the renewed key and a newer keyring package.
- The rolling apt key (done on 2026-11-12):
  `gpg --quick-gen-key "Massimo apt repository (rolling)" rsa4096 sign 2y`,
  its secret key in `MASSIMO_ROLLING_APT_KEY` of the `signing-rolling` environment
  and its passphrase in `MASSIMO_ROLLING_APT_KEY_PASSPHRASE`;
  its public half committed as `packaging/apt/rolling-archive-key.asc`
  (`gpg --armor --export "=Massimo apt repository (rolling)"`),
  as the other key's is as `packaging/apt/archive-key.asc`.
  A renewed or new key is committed again before the run that signs with it.

### Moving from the old address

Moved to [docs/install/debian.md](../docs/install/debian.md#moving-from-the-old-address).

## The F-Droid repository

The Android app installs and updates through F-Droid's app from the project's
own repository, <https://massimo.metaworx.ch/fdroid/repo> (AP MobileApp,
Block 23), as the apt repository serves the Debian package.
Someone types `massimo.metaworx.ch` into F-Droid's app, compares the
fingerprint it shows with the one on the page <https://massimo.metaworx.ch/fdroid/>,
and gets the app and every later release.
The page shows the address, the fingerprint of the repository's certificate,
the `fdroid.link` link and its QR code, how to turn on beta versions,
and how to check the app's signer.

**What it holds.**
The app, `ch.metaworx.massimo`, as the APKs of the numbered releases
(`v<x>.<y>.<z>` and its alphas, betas and release candidates; a release without
`massimo-android.apk` is passed over, and so are the rolling releases).
Which of them (D176-E, `choose-versions.sh`, a function of the tags alone):
the newest version of every minor of the current major and the newest version
of every other major, since Android installs no older version over a newer one
and a phone with an old Android finds the newest version it can run;
the current major is the newest stable release's, or the highest while no
release is stable, so that the first alpha of a new major does not make it the
current one and the stable line keeps its minors;
a pre-release older than the newest stable release is left out,
since F-Droid marks as unstable only what is above the suggested version
and would offer such a one as stable; and the newest stable release stays
whatever the rule says, since it is the suggested version.
The suggested version is the newest stable release's, and none is named while
there is none: F-Droid then marks nothing unstable and everyone gets the
newest alpha.
From the first stable release on, F-Droid's app offers an alpha, a beta or a
release candidate above it to a user who turned on beta versions only,
for the app or for all; it has the one channel, so they cannot be kept apart.
The page says so before that release comes out.
The script fails above 200 MB of APKs (`--max-size-mb`),
the app's and the add-on's together,
for a person to decide what goes.
The nightly and the devel build have a repository of their own,
the rolling one ("The rolling F-Droid repository", below).

**The add-on, Massimo Server** (AP MobileApp v2.0, Block 7).
The repository holds a second package,
`ch.metaworx.massimo.server`, the add-on that runs the server on the phone,
from the releases that carry `massimo-server-android.apk` beside the app
(a release without the app gives no add-on).
It is signed by the app's key, since the app and the add-on check each other's signature,
and has the versionCode of its release's app.
The rule above is run for each package on the releases that carry it,
so that an add-on that the latest releases do not carry is not taken away:
Android installs no older version over a newer one.
Each package has its own suggested version, by the same rule.
A release without the add-on is as good as one with it,
and the repository of no add-on release is made as before there was one:
the app is listed, the add-on begins with the first release that carries it.

**How it is made**, by three scripts of `packaging/fdroid/`, so that no key runs
beside a Python package:

- `publish.sh`, without a key (modelled on `packaging/apt/publish.sh`):
  lists the releases through `gh`, takes each chosen release's APK
  (the app's and the add-on's) and its
  `SHA256SUMS` with the signature, and checks the signature against the release
  key, the APK's sum, its package, its one signer against
  `app/android/signing/app-cert.pem` and its v3 signature,
  and runs `fdroid update --nosign` with the repository certificate's public
  key.
  fdroidserver (AGPL-3.0, a tool of the build alone) and the Python packages
  under it are installed into a virtual environment from
  `requirements.txt`, pinned by version and hash;
  the app's name and texts in English and German are kept once in
  `app/android/fastlane/metadata/android/`, in Fastlane's layout,
  where `publish.sh` reads them (`--metadata` names another directory),
  and the add-on's in `app/android/server/fastlane/metadata/android/`
  (`--addon-metadata`), read only where a release carries the add-on.
  It writes `repo/`, unsigned, and `apks.tsv`.
- `sign.sh`, with the key and without fdroidserver, which takes nothing on
  trust that the first job made:
  it refuses a keystore whose certificate is not the committed one before it
  makes anything;
  it lists the releases itself, chooses among them by the rule above for each
  package, and requires `apks.tsv` to name exactly the chosen ones, each by the
  one address a release's APK has
  (`https://github.com/<repo>/releases/download/<tag>/massimo-android.apk`,
  the add-on's `massimo-server-android.apk`),
  so that the first job cannot leave the newest out or keep one the rule drops;
  it fetches every chosen release's `SHA256SUMS` and verifies it with the
  release key, and holds each APK to the sum there, to its package, to the
  app's one signer and to its v3 signature;
  a release's add-on has its app's versionCode;
  it reads each APK's versionCode and versionName, which the index must carry;
  and it holds the index to all of that with `check-index.py`:
  the app's package and, where the list has an add-on, the add-on's and no other,
  exactly those APKs, each with its sum and the app's
  signer, only the fields of a version that an APK alone gives, each package's
  newest stable release as its suggested version, no mirror, no other address, no
  request to install or uninstall, no link among the files, and timestamps at
  most 7 days in the past and 1 hour in the future.
  It passes on the three index files, the APKs of the list, and the icons and
  graphics (PNG or JPEG), and nothing else the first job left in its directory.
  It signs `entry.jar` with `apksigner` (the JAR signature alone, for Android 6
  and 7) and `index-v1.jar` with `jarsigner` (SHA1withRSA with SHA1 digests,
  which the old clients of that index read), and reads both back: each jar
  holds its JSON file as it was checked and nothing else, and has one signer,
  the committed certificate.
  The keystore's password is kept out of the environment and reaches only the
  three programs that sign or read the key: `keytool`, `apksigner sign` and
  `jarsigner`.
  A bad package in the first job can spoil a text and cannot slip an app in.
- `choose-versions.sh`, the rule above.

`publish.sh` and `sign.sh` take `--kind numbered|rolling`, numbered by default.
`lib.sh`'s `fd_profile` sets what a kind has of its own:
the packages, the key's alias, the certificates, the address,
the texts and the name of the index asset.
The rolling repository is made by the same functions, not by copies of their checks.

`test.sh` (`make fdroid-test`) runs them with throwaway keys,
APKs made and signed in the test and a `gh` of its own: the table of tags, the
repository and its index, what each script refuses (an APK of another signer, a
wrong sum, another package, a foreign key, an index that is not the releases',
a timestamp outside its window, the size limit), the signed result read back,
all of it for releases without an add-on and, at its end, for releases with one,
the index asset, and the site built from it (below) with a `curl` of its own,
and what that build refuses (a jar that does not verify or holds more than its
JSON file, an index or a list that is not the signed index's, a file in the
tarball that `sign.sh` does not write, an APK address off GitHub).
It also fails where `app/android/signing/fdroid-cert.pem` is committed without
`packaging/site/fdroid-qr.svg` (below).
CI runs it once, on trixie, in the Debian package job.

**The jobs** of `release.yml`, for a version tag:

1. "Index the F-Droid repository", after "Publish the Android app"
   (`needs`, since a job without an environment that waited inside for a job
   of the `signing` environment would start polling before anyone has approved
   it): no environment and no secret, `publish.sh` with fdroidserver.
   Its repository goes to the next job as an artifact.
   Nothing depends on it but the next job and the site:
   a failure holds back no binary, no apt and no app, and fails no release
   (`continue-on-error`).
   That is about the job: a fault that the site's build finds in a repository
   is another matter (below).
2. "Sign the F-Droid repository", in the `signing` environment, started beside
   "Sign and publish" under the one approval and waiting inside for the first
   (`packaging/wait-for-job.sh`): `sign.sh` with the key, no fdroidserver and
   no cache of any kind.
   It attaches `massimo-fdroid-index.tar.gz` to the release,
   from which the site takes the repository.
   Without the key's two secrets or without
   `app/android/signing/fdroid-cert.pem` it warns and signs nothing,
   as the app's signing job does, and so where the first job did not succeed
   or its artifact is not to be had (the download is `continue-on-error`, and
   its failure gives the same warning);
   a refusal of `sign.sh` fails the job.
   The job takes an index that is at most about an hour old:
   the first job runs after the app is published, and this one waits for it
   for 3600 s at most.
   `sign.sh` takes timestamps at most 7 days in the past and 1 hour in the
   future, which leaves room for the one late case, the signing job run again
   alone: it takes the same artifact, which is kept one day, and within that
   day signs the same index again; after it the download fails, and the job
   ends green with the warning and signs nothing.
   To get an index then, re-run "Index the F-Droid repository" on its own,
   then "Sign the F-Droid repository";
   the repository goes online with the next deploy of another commit,
   since Pages keeps the first deploy of a commit (see "The site").

The site (`site.yml`) waits for these two and for the rolling repository's two
and is built whatever they answer:
from the index made last (below).
A failed F-Droid job stops no deploy of the apt repository or the docs.
A fault that `build.sh` finds in a repository once a release carries an index
stops all of it: the build ends in exit 1 and nothing is deployed (below).

**The key** is an RSA key of 4096 bits in a PKCS#12 keystore, alias `fdroid`,
that the owner makes and keeps in two places, as `app/README.md`,
"The signing keys", has it for the app's.
The secrets `MASSIMO_FDROID_KEYSTORE` (the keystore in base64) and
`MASSIMO_FDROID_KEYSTORE_PASSWORD` are in the `signing` environment;
its certificate, which is public, is committed as
`app/android/signing/fdroid-cert.pem`, and `sign.sh` signs only with a key
that has it.
The owner's steps, once, are that section's commands with the alias `fdroid`
and the secrets above (the commands are `keytool -genkeypair` and
`keytool -exportcert`, then the keystore and its password into `signing`):
`app/README.md` has them written out for this key too.
The QR code of the page is drawn from the certificate's fingerprint (below):
it is committed together with the certificate, in the same commit, and
`packaging/fdroid/test.sh` fails where the certificate is committed without it.
The repository's code reached `main` with the upward merge of `maint/0.18`
(AP MobileApp v2.0, Block 23), before the next 0.18 tag,
so that a site built from `main` keeps `/fdroid/repo/` too,
from the newest index, once a release carries one (see "On the site", below).

The repository's fingerprint, the one the page shows and F-Droid's app asks
a user to compare, is the SHA-256 of that certificate's DER form;
`packaging/site/build.sh` computes it from the committed file at every build:
`openssl x509 -in app/android/signing/fdroid-cert.pem -outform DER | sha256sum`.

**The index asset.**
Each release also carries the signed index as `massimo-fdroid-index.tar.gz`,
so that the site can be rebuilt from `main` without the key,
which only the release tags reach:
`fdroid/repo/` as signed (`entry.json` and `entry.jar`, `index-v1.json` and
`index-v1.jar`, `index-v2.json`, the icons), without the APKs,
and `fdroid/apks.tsv`, one line per APK, tab-separated:
its path under `repo/`, its SHA-256,
and the download URL of the release file it is.
`sign.sh --index-asset <file>` writes it.

**On the site** (see "The site"): `packaging/site/build.sh` takes a repository
just signed (`--fdroid`), or, in a release's run too, the index asset of the
numbered release whose index was made last (`--fdroid-index newest`),
and puts the repository at `fdroid/repo/`.
The index asset's own time counts and not the highest version:
F-Droid's app leaves aside an index that is not newer than the one it has seen.
What the build checks, with no key, before it serves anything:

- the certificate exists, and `jarsigner` and `keytool` (the JDK's, JDK 17 or
  later; the site's job puts the runner's on the `PATH`) are there to read the
  jars: without any of them the build fails and says so;
- `entry.jar` and `index-v1.jar` verify with `jarsigner -verify` (by the JDK's
  own rules for `entry.jar`, which is signed with SHA-256; with the one rule that
  disables SHA1 lifted for `index-v1.jar`, which is signed with SHA1 for the old
  clients), and the one signer that `keytool` reads from what Java verified is
  that certificate;
- each of the two jars is one plain archive: it begins with a local file
  header, ends with the 22 bytes of its end-of-archive record with no comment
  after them, its central directory ends where that record begins and starts
  where the record says, and it uses no zip64; a second archive in the comment
  of the record, bytes before the first entry or a comment refuse it, since
  Java (which verified the signature) and Python (which reads the file) find
  the archive in a file by different rules and could be shown different ones;
- each of the two jars holds its JSON file, byte for byte equal to the one
  beside it, and nothing else but one signature, which is `META-INF/MANIFEST.MF`,
  one `<N>.SF` and its block `<N>.RSA`, `.DSA` or `.EC`, named in capitals:
  a block with no signature file beside it, a second one, or a member under
  `META-INF/` in another case refuses, since Java pairs the files of a signature
  without regard to case;
- `index-v2.json` is the file the signed `entry.json` names, by SHA-256 and
  size;
- the APK sums are the signed `index-v2.json`'s, by file name: `apks.tsv` names
  the same APKs, each once, with the same sums, and the APKs of a directory
  (`--fdroid`) are those the index names and no others;
- `index-v2.json` and `index-v1.json` list the app's package of the repository,
  and, or not, its add-on's, the same ones both, and no other (`index_apks`):
  `ch.metaworx.massimo` and `ch.metaworx.massimo.server` for this repository,
  `ch.metaworx.massimo.nightly` and `ch.metaworx.massimo.nightly.server`
  for the rolling one;
  an index of one package is served too,
  one made before there was an add-on or from releases that carry none;
- a repository directory (`--fdroid`) is held to the same names as an index
  asset: the five index files and the images (PNG and JPEG under `icons*/`,
  `ch.metaworx.massimo/` and `ch.metaworx.massimo.server/`), as plain files;
  the APKs of a directory are at its top and nowhere else, and the asset adds
  `apks.tsv` and holds no APK;
  a page, a status file or an APK in a subdirectory refuses;
- every image is the signed index's: `index-v2.json` gives the SHA-256 and the
  size of each image it refers to, and an image of that name has them;
  of the others only what `fdroid update` makes besides is let through, and by
  no sum the index has: the launcher icon of a version in `icons/` and in each
  `icons-<density>/` as `<package>.<versionCode>.png`, where the index lists
  that version (the file is a PNG, by its first eight bytes, of at most 2 MiB),
  and a copy under the package's directory of an image the
  index names, by its bytes (the plain name beside the one with the hash in
  it); any other image refuses the repository.
  The images the index names and the directory lacks are not asked for:
  `sign.sh` passes on no file whose name has a `=` in it, as the names
  `fdroid update` makes from a hash have;
- each APK is fetched, over https alone, from
  `https://github.com/<repo>/releases/download/<tag>/massimo-android.apk`
  (the add-on's `massimo-server-android.apk`),
  with this repository and a numbered version tag, and has the sum the signed
  index names.

Anything that does not check out fails the build.
A deploy replaces the whole site, so once a release carries an index
a build that cannot get it, or finds that it does not check out, deploys
nothing: that is `build.sh`'s exit 1, and the apt repository and the docs are not
deployed either (a failed F-Droid job is another case: the site takes the newest
index, and the apt repository and the docs are deployed).
While no release carries an index, the site is built without `fdroid/repo/` and
deployed as before, since there is nothing to take offline.
Deleting the asset from every release would take the repository offline at
the next deploy: nothing tells that from a repository never made.
The page `/fdroid/` (`packaging/site/fdroid.html`, English and German) and the
home's link to it are part of the site where it has the repository, which needs
the certificate (the page shows its fingerprint) and the QR code (below).
The repository's own address, `/fdroid/repo/`,
shows a small page in place of a 404 (`packaging/site/fdroid-repo.html`,
English and German,
with no fingerprint: it points to `/fdroid/`);
the app opens it to fetch the add-on.
What both pages say of the add-on stands between `BEGIN ADDON` and `END ADDON`,
and is kept only where the repository holds the add-on's APK;
it is the site's file and none of the repository's,
which `build.sh` writes after the checks above,
so that a repository or an index that brings an `index.html` of its own is refused.

**The QR code** of the link is a committed SVG, `packaging/site/fdroid-qr.svg`,
drawn once with `main`'s `internal/qrcode` from the `fdroid.link` link the
page shows, since the address and the key do not change;
`build.sh` includes it where the page is built and fails clearly where it is
missing.
The link carries the certificate's fingerprint, so the QR code is committed in
the same commit as `app/android/signing/fdroid-cert.pem`;
`packaging/fdroid/test.sh`, which the Debian package job runs, fails where the
certificate is committed and the QR code is not, so that CI says so before a
release's site build does.
`TestFDroidQRCodeHoldsTheCertificatesLink` of `internal/qrcode` reads the picture back,
as that package's own tests read the codes it draws (`internal/qrcode/qrtest`),
and requires the link it holds to be
`https://fdroid.link/#https://massimo.metaworx.ch/fdroid/repo?fingerprint=`
and the SHA-256 of the DER form of the committed certificate in capitals,
which is what `build.sh` puts into the page.
A certificate changed without a new picture,
or a picture of another link, fails `go test`, in Vet and test.
The rolling repository has a picture and a test of its own (below).

**A release from a line without the add-on.**
A release runs the scripts of its own tag,
and those of a line before 0.20 know one package, the app.
Where a newer version tag is on `origin`, of whatever flavour
(`packaging/newer-release.sh`), such a release makes no F-Droid repository
and deploys no site, so it takes nothing out of the repository.
So a 0.19.x cut after a 0.20 pre-release is published with its app on GitHub,
and the index made last stays the 0.20 release's, with the add-on.
F-Droid's app offers that 0.19.x
only once a later release of the newest line makes the repository again,
which holds the newest version of every minor (above);
until then a fix in it reaches nobody through F-Droid.
A tag made before that check, such as `v0.18.0-alpha.4`, has none:
a release run of it made again would index the app alone,
and that index, the newest made,
would take the add-on out until the next release of the newest line.
The `maint/0.17` tree has no F-Droid repository at all.

**What a thief of the key could do:** offer another app, or an old version of
ours, to whoever uses the repository; not an update of the installed app,
whose signature Android checks.
The answer is a new repository key, which every user adds by hand.
So **the address and the key are for good**:
both are in the clients of everyone who added the repository.

The files of `packaging/fdroid/`:

| File | What |
|---|---|
| `publish.sh` | the repository without a key: the releases' APKs checked, `fdroid update --nosign` |
| `sign.sh` | the checks again, `entry.jar` and `index-v1.jar` signed with the key, the index asset |
| `choose-versions.sh` | which releases it holds, from the tags |
| `choose-rolling.sh` | which of the rolling repository's two builds it holds, from their versionCodes |
| `check-index.py` | the index held to the APK list (standard library only) |
| `lib.sh` | the checks of a release's app and add-on that `publish.sh` and `sign.sh` share, and the two kinds' profiles |
| `requirements.in`, `requirements.txt` | fdroidserver, and with its hashes what it needs |
| `rolling/metadata/android/` | the nightly app's store texts, "Massimo nightly", English and German |
| `rolling/server/metadata/android/` | the nightly add-on's store texts, "Massimo Server nightly", English and German |
| `test.sh` | the test: `make fdroid-test` |
| `test-rolling.sh` | the rolling repository's test: `make fdroid-rolling-test` |
| `test-rolling-site.sh` | the site with both repositories: `make fdroid-rolling-site-test` |

## The rolling F-Droid repository

A second F-Droid repository, for testing, holds the app of the devel and the nightly build
(AP MobileApp v2.0, Block 24): <https://massimo.metaworx.ch/fdroid/rolling/repo>.
Its app is `ch.metaworx.massimo.nightly`, "Massimo nightly",
which installs beside the release app and replaces nothing of it.
The app is signed with the rolling app key (`app/android/signing/rolling-cert.pem`),
which now signs the devel build's app as well as the nightly build's,
and the repository's own key signs the index.
It is no source of stable releases: the numbered repository is.
Its address needs to be typed in full:
the host `massimo.metaworx.ch`, typed into F-Droid's app,
reaches the numbered repository alone.
The page <https://massimo.metaworx.ch/fdroid/> has the rolling repository's address,
its fingerprint, the nightly app's signer, the `fdroid.link` link and the QR code,
in a part of its own.
The rolling repository needs the numbered one on the site,
since that page is where its address and fingerprints are:
a site without the numbered repository has no rolling one either.

**What it holds.**
At most two APKs of the app, one per build,
each as `ch.metaworx.massimo.nightly_<versionCode>.apk`,
and at most two of its add-on, `ch.metaworx.massimo.nightly.server_<versionCode>.apk`
(`massimo-server-android-nightly.apk` and `-devel.apk` on the two releases,
signed by the rolling app key, with the versionCode of its build's app).
The add-on's builds are chosen by the same rule on their own versionCodes,
and a build without the add-on leaves the add-on to the other.
The nightly build's is always held, and is the suggested version (`CurrentVersionCode`).
The devel build's is held only where its versionCode is above the nightly's
(`choose-rolling.sh`),
and F-Droid's app offers it above the nightly build to a user who turned on beta versions.
Equal versionCodes are one commit, so one APK, the nightly's.
A devel build below the nightly's is left out,
as the numbered repository leaves out a pre-release older than the newest stable release.
With no nightly APK on its release, nothing is suggested and the devel build stands alone.
The versions are functions of the commit (`packaging/version.sh`
and `packaging/app-version.sh describe`),
so that the devel and the nightly build of one commit make the same one.
A build's release without its APK, its `SHA256SUMS` or the signature is passed over.

**The two kinds of run.**
A push to `main` whose tests passed is a devel build, and every night,
or a manual run on `main`, a nightly build.
Both publish their release (`release/devel`, `release/nightly`, replaced in place)
in the `rolling` job of `release.yml`.
Then two jobs make the repository from the two releases as they are:
"Index the rolling F-Droid repository" (`publish.sh --kind rolling`,
fdroidserver, no key, no environment)
and "Sign the rolling F-Droid repository"
(`sign.sh --kind rolling`, the key, no fdroidserver;
GUIDELINES/project/CI.md, section 6).
They run only where `rolling` published its build.
The kind that ran last attaches its signed index to its own release
as `massimo-fdroid-rolling-index.tar.gz`, which the next build's Publish step keeps,
and the site takes the newer of the two.
The releases' assets are replaced by every build,
so the index holds its APKs, as the apt index holds its packages,
and no address of one.
Signings are serialised by the concurrency group `fdroid-rolling`
on the signing job alone, and none is cancelled once it runs;
a group over `rolling` as well could cancel a nightly build's publishing for a devel build's.
A signing that waited in vain leaves its index to the next run's,
which is made from the releases as they are.

**Tamper and drift.**
`sign.sh --kind rolling` holds each APK of the list by itself,
trusting nothing of the first job:
its sum against the list, its package, its one signer against `rolling-cert.pem`,
its versionCode and versionName, which the index must carry, its name,
that a build's add-on has its app's versionCode,
and the list against `choose-rolling.sh`'s rule for each package,
and then the index as for the numbered repository.
What fails the job is a TAMPER, which no honest run makes:
an APK, a sum, a signer or a field that is not right,
an address or a request a client must not be given,
a stale or future-dated index, a link, a `SHA256SUMS` the rolling key did not sign,
a keystore that is not the committed certificate's,
any key, certificate or release key of the numbered repository,
and a certificate issued again over the numbered repository's key
(the public key is compared as well as the certificate),
and an index that holds what the releases do not carry,
with no release file newer than it (below).
What only warns is a DRIFT, with exit status 0, nothing signed and nothing written:
the index passed every check, and the releases are not what it was made from,
since a newer push replaced an APK in between.
A listed APK is then not the one the signed `SHA256SUMS` names now,
or a build's release carries none now,
or the rule keeps other builds of those now there.
A drift is looked for after the tamper checks,
so that a bad index is never passed off as a late one,
and only what the releases name now is signed.
Two rules keep the one from passing for the other.
The releases moved on only where one of their files,
a `SHA256SUMS` or an APK of either release, is newer than the index's own timestamp
(`entry.json`'s) less ten minutes for the clocks.
Where none is, the releases are what they were when the index was made,
and an index that does not hold what they carry is a tamper,
however genuine each of its builds is:
an index of an older build, of the devel build alone while the nightly's is live,
or with a build dropped.
And the other flavour's `rolling` job replaces the files of its release one by one,
outside the signing group, so that a read can meet a release half replaced
(the new APK with the old `SHA256SUMS`, the new `SHA256SUMS` with the old signature).
A check of the releases that fails is therefore made again once,
after `FDROID_RACE_WAIT` seconds (60; the tests set it by a `sleep` of their own),
and fails the job only where it fails again
with the files of the two releases (name, id and time of each)
unchanged since before the first read.
Where it passes the second time, or the files changed, it is a drift:
the releases were being replaced.
The signing step attaches the index only where `sign.sh` wrote one.
A tamper fails the job and stops no deploy:
the site keeps the signed index the release held before,
or leaves the rolling repository out (below).

**The key** is as the numbered repository's:
an RSA key of 4096 bits in a PKCS#12 keystore of its own, alias `fdroid-rolling`,
which the owner makes and keeps in two places.
The secrets `MASSIMO_FDROID_ROLLING_KEYSTORE` (in base64)
and `MASSIMO_FDROID_ROLLING_KEYSTORE_PASSWORD` are in the `signing-rolling` environment,
which `main` alone may use and which has no required reviewers,
so that the signing job follows `rolling` by plain `needs` and polls nothing.
Its certificate is committed as `app/android/signing/fdroid-rolling-cert.pem`,
and `sign.sh` signs only with a key that has it.
The numbered repository's key and the rolling one's refuse each other:
each script takes the other kind's certificate, app certificate and release key
as an error.
Without the two secrets or the certificate the signing job warns and signs nothing,
and the site keeps the rolling repository of the newest signed index, or has none.
The owner's steps are those of `app/README.md`, "The signing keys",
with the alias, the names and the environment above.

**The QR code** of the link
`https://fdroid.link/#https://massimo.metaworx.ch/fdroid/rolling/repo?fingerprint=<fingerprint>`,
the fingerprint the SHA-256 of the DER form of `fdroid-rolling-cert.pem` in capitals,
is a committed SVG, `packaging/site/fdroid-rolling-qr.svg`,
drawn once with `main`'s `internal/qrcode` as the numbered one is.
The certificate and the picture are committed in one commit.
`packaging/fdroid/test-rolling-site.sh` fails where the certificate is committed without it.
`TestFDroidRollingQRCodeHoldsTheCertificatesLink` of `internal/qrcode` reads the picture back
and requires that link;
it skips while no certificate is committed,
and requires the picture from the day the certificate is.
`build.sh` ends in exit 1 where the certificate is committed and the picture is not,
the one exit of 1 the rolling repository has.

**On the site** (see "The site"):
`packaging/site/build.sh` has `--fdroid-rolling <dir>`,
the signed repository of a run as `sign.sh --kind rolling` wrote it,
or `--fdroid-rolling-index <file|newest>`,
the signed index of a rolling release, `massimo-fdroid-rolling-index.tar.gz`;
`newest` takes the one made last of `release/nightly` and `release/devel`,
by the asset's own time.
`--fdroid-rolling-cert` and `--fdroid-rolling-qr` name the two files above
where they are not at their places.
Without one of the first two the site has no rolling repository,
and `--no-fdroid` takes neither.
`site.yml` passes `--fdroid-rolling-index newest` in every run.
The repository is put at `fdroid/rolling/repo/`,
with a page at its address (`packaging/site/fdroid-rolling-repo.html`,
written after the checks, like the numbered one's)
and its part of the page `/fdroid/`,
between `BEGIN ROLLING` and `END ROLLING` in `packaging/site/fdroid.html`.
What the pages say of the nightly add-on stands between `BEGIN NIGHTLY-ADDON` and `END NIGHTLY-ADDON`,
and is kept only where the rolling repository holds the add-on's APK.
Where the site has no rolling repository that part is dropped with its markers,
so that `/fdroid/` and the repository's files are the numbered ones
as they were, file for file.
The page `docs/<channel>/docs/install/overview.html` is not:
it carries one sentence about the rolling repository's certificate
(`docs/fragments/_trust.md`) even where the site has no rolling repository.
The checks are the numbered repository's, the same functions under the rolling profile:
the certificate for the two jars,
the package `ch.metaworx.massimo.nightly`, and, or not, its add-on, in both indexes,
the layout, the images and the links,
and `apks.tsv` against the signed index, one for one,
with the APKs inside the tarball, no network and no address.
The site does not read an APK's signer, versionCode or versionName:
that is the signing job's, where `apksigner` and `aapt2` are.
The site holds each APK to the sum the signed index names and to the list.
The failure policy is the rolling apt suites', not the numbered repository's:
a fault of the rolling repository of any kind leaves `fdroid/rolling/` out
with a `::warning::` line and does not change the exit status,
so that a faulty rolling build takes no site offline.
Such a fault is no release or asset yet, a listing that fails, a check that fails,
no certificate committed yet, or no numbered repository on the site.
A fault of the numbered repository still fails the build, as before.

**Known limits.**
- A signing job still pending in the group `fdroid-rolling` is cancelled when a newer one queues,
  since GitHub keeps one waiting job per group.
  The run can show it as cancelled; the next run indexes both releases.
- The numbered site stays the numbered one, file for file,
  in `/fdroid/` and in the repository's files;
  the install overview's page carries one sentence about the rolling certificate
  even where the site has no rolling repository.
- Block 23's gaps are open still:
  the index's `minSdkVersion`, `maxSdkVersion`, permissions, `nativecode` and `added`
  are not compared with the APK,
  and an index of an older genuine pair of builds is refused as a tamper
  only by the rule above (no release file newer than the index);
  where one is newer, it is a drift, which signs nothing.

`test-rolling.sh` (`make fdroid-rolling-test`) tests the repository
with throwaway keys, small APKs made and signed in the test and a `gh` of its own:
the table of versionCodes, what `publish.sh` and `sign.sh --kind rolling` refuse as tamper
and what they only warn of as drift, the half replaced release read again after a wait,
and the signed result read back.
`test-rolling-site.sh` (`make fdroid-rolling-site-test`) tests the site built with both repositories,
in both languages, and each fault that leaves the rolling one out.
CI runs both once, on trixie, in the Debian package job, after `test.sh`,
with fdroidserver installed once into a virtual environment that the three tests share (`FDROID_VENV`).
`packaging/rolling_fdroid_test.go` and `packaging/rolling_fdroid_site_test.go`
hold the workflows' jobs, conditions and wiring.

## A release of an older line

A release of a line, where a newer version is published,
reaches F-Droid, apt and the site, and takes nothing newer offline,
since both repositories list every published release.
What it does not take from its own tag is what a newer line may have added to:

- The site is `main`'s `site.yml`, building `main`'s tree (see "The site").
- The scripts of the repositories, their requirements and their certificates
  are the newest release's (`packaging/newer-line.sh`, in the jobs that build
  apt, index F-Droid and sign it): the newest newer release that carries the
  job's index asset, at the commit its manifest names,
  signed by the release key of the run's own tree, checked out into
  `newer-line/`; the job summary names the tag and the commit.
  Where no newer release carries one, F-Droid is skipped with a warning
  and apt fails.
  The two F-Droid jobs choose each for itself, and the signing one signs
  nothing where they differ: re-run "Index the F-Droid repository" on its own,
  then "Sign the F-Droid repository";
  the repository goes online with the next deploy of another commit,
  since Pages keeps the first deploy of a commit (see "The site").
- The apt job lists the releases again before it attaches its index,
  and attaches nothing where they changed: run the job again.

apt keeps the ten newest releases of each channel (`publish.sh --releases`),
by version, so an older line's patch can fall out of apt
once ten newer releases of its channel exist.

Approve one release run at a time, so that two runs do not overlap.

What an older line relies on in `main`'s side is listed and tested in
`packaging/older_line_test.go`: `site.yml`'s inputs and permissions,
the scripts' options, variables and outputs.
An input is added on `main` before a caller passes it.

## The site

The project's site, <https://massimo.metaworx.ch>,
is built by `packaging/site/build.sh`, without a key,
and deployed to GitHub Pages by `.github/workflows/site.yml`,
which the release workflow calls at every run: a release,
a push to `main` (the devel build) and the nightly build.
A release calls `main`'s `site.yml` and builds from `main`'s tree,
not from its tag's:
a deploy replaces the whole site,
so an older line's copy would drop what it does not know of.
A release commit is deployed by its tag's run alone:
its push to `main` runs no release workflow, since the tag's run tests it,
and a nightly build that finds it at `main`'s head builds and deploys nothing
(GUIDELINES/project/CI.md, section 6).
Pages keeps the first deploy of a commit:
deploy-pages names a deploy by the run's commit, `GITHUB_SHA`,
and a later deploy of the same commit reports success and changes nothing.
On 2026-11-11 a nightly build had deployed the release commit of
v0.14.0-alpha.1 with the index of the release before,
and apt did not offer the release until the next commit's deploy.
A redeploy therefore needs a commit Pages has not deployed yet:
the next push to `main`, or `gh workflow run nightly.yml --ref main`
where `main`'s head was never deployed,
such as a commit of documents alone, whose push deploys nothing.
It holds:

- `apt/`, the apt repository, from the `massimo-apt-index.tar.gz` made last,
  in a release's run too, its
  pool downloaded by `pool.tsv` and every package checked by its sum.
  v0.13.0-alpha.2 is the first release that carries one.
  A build that finds none deploys nothing,
  since a deploy replaces the whole site and one without `apt/` would take
  the repository offline (`build.sh` exits 3, and the job ends green).
- `fdroid/repo/`, the F-Droid repository (see "The F-Droid repository"),
  from the `massimo-fdroid-index.tar.gz`
  of the numbered release whose index was made last, its APKs downloaded by `apks.tsv`
  and every one checked by the sum of the signed index, the jars verified and held to
  the certificate, and `fdroid/`, its page, with the fingerprint of
  `app/android/signing/fdroid-cert.pem` computed at the build, and
  `fdroid/repo/index.html`, the page at the repository's address.
  While no release carries an index the site has none of them (the build is not an error);
  once one does, a build that cannot get it, or finds that it does not check out,
  deploys nothing: `build.sh` ends in exit 1, and the apt repository and the docs are not
  deployed either.
  A failed F-Droid job is another case: the site then takes the newest index.
  The code of the repository reached `main` with the upward merge of `maint/0.18`
  (AP MobileApp v2.0, Block 23), before the next 0.18 tag,
  so a site built from `main` has `/fdroid/repo/` too, from the newest index,
  once a release carries one.
- `fdroid/rolling/repo/`, the rolling F-Droid repository
  (see "The rolling F-Droid repository"), where there is one:
  the `massimo-fdroid-rolling-index.tar.gz` of `release/nightly` or `release/devel`,
  whichever was made last, with its APKs in it,
  checked as the numbered one is under the rolling profile,
  with the page at its address, `fdroid/rolling/repo/index.html`,
  and its part of the page `/fdroid/`.
  A fault of it, or no index yet, leaves it out with a warning and deploys the rest;
  it needs the numbered repository on the site.
  Runs of the site are not serialised across refs: a nightly run that listed the
  releases just before a release attached its index can deploy after that release's
  site, and the older index is then on the site until the next deploy, which fixes it.
- At the root, `index.html`,
  the landing page of the most stable channel (below), and the pages of `site/`:
  `privacy.html`, the privacy policy of the project and its apps,
  which the app stores' listings link, and `site.css`,
  the stylesheet of every page.
- Under `docs/<channel>/`, the documentation of each channel,
  built from its newest build, `release/<channel>` (a branch for `alpha`,
  `beta` and `stable`, a tag for `devel` and `nightly`),
  and under `docs/main/` from `main`.
  The documents are those `docs/fragments/_documents.md` lists,
  the list in README.md's "Documentation" too;
  each is converted by the guidelines' `md_html.py`,
  with the heading ids GitHub gives, links between the documents to their pages,
  and every other link to GitHub at that commit,
  or to the guidelines at its pin,
  by `packaging/site/site.py` into `doc.html.in`.
  A list item with the line `<!-- site: not listed -->`, as the old
  addresses have it, gets its page and is named in neither list;
  a document whose title is the project's name alone is named by what
  the list says of it.
  Each page has a header, a sidebar of the documents by the list's groups
  (one group for a list without them), the current page marked, and, from
  its headings, "on this page"; both are `details` elements and need no
  script, and in a narrow window the sidebar follows the text; the landing
  page, which lists the documents itself, has no sidebar there.
  Each channel's `docs/<channel>/index.html` is its landing page:
  the home of that build's own `site/index.html`, with its title and
  description, then the documents by title.
  The home says what Massimo is in the README's words, from the fragment
  `docs/fragments/_opening.md`, and links one install page per platform,
  so that the install text of a channel is that of the release a reader of
  that channel installs, not `main`'s.
  The install commands are in those pages alone, where a channel's apt suite
  is set and a line `<!-- site: suites -->` becomes the list of the published
  suites; a build whose home still holds commands or `{{SUITES}}` gets both
  filled there too.
  A home's anchors of the install parts it once held stay on the lines that
  link to those parts' pages.
  A link of it to `main` on GitHub is written with `{{REF}}` for the branch
  (`tools/doccheck/links.py` refuses `main`): the site leads it to the
  channel's page or commit, as it leads a link to an anchor of the site's
  root to that anchor on the channel's landing page.
  The root is a copy of the most stable channel's landing page,
  its links pointing into `docs/<channel>/`.
  `docs/channels.json` names the channels built,
  a selector on every page (`docs.js`) changes to the same page of another,
  and `docs/` sends a reader to the most stable one.
  A build without the list (every build before 2026-11-10) gets no docs:
  its `docs/` still held the working documents.

The build fails on a document under `docs/` missing from the list (for `main`),
unless `site.py` names it as left unlisted on purpose
(the test plans and their reports),
on a link to a file the commit does not have,
and on a link to a page or a heading that is not there.
CI's `Site` job builds the pages and the docs of every pull request that way,
and `make site` those of the checkout into `dist/site`;
the links are root-relative, so read it served,
`python3 -m http.server -d dist/site`.

## The app's host

`https://app.massimo.metaworx.ch` is the host of the links meant for the
Android app, one page for each action, apart from the project's site,
which takes no data from a link.
The link that adds a server is `…/add#…` (docs/api-v1.md, "The link"):
the data is in the fragment, which a browser does not send to the host.
The app declares the host with `autoVerify`,
and Android opens its links in the app once the host serves
`/.well-known/assetlinks.json` with the certificate the installed app is
signed with.

The host is a GitHub Pages site of its own, as one repository's site has one
custom domain: the repository `metaworx/massimo-app-host`,
and a DNS record `app.massimo`, a CNAME to `metaworx.github.io`.
Its pages and their tests are in this repository, `packaging/app-host/`
(AP ServerTrust, Block 10, D24-A, D43-C):

| File | Is |
|---|---|
| `index.html` | the home, `/`: what the app is and where to get it (below) |
| `add.html`, `add.js`, `app-host.css` | the page `/add` (below) |
| `privacy.html` | the host's own privacy note, English and German, with no script |
| `CNAME` | the custom domain, as the app's manifest declares it |
| `.nojekyll` | empty, so that no Jekyll build skips the folder `.well-known` |
| `build.sh` | makes the pages, and `/.well-known/assetlinks.json`, into a folder |
| `fingerprints.txt` | the fingerprints `build.sh` cannot read from a certificate |

**The home `/`** says what the Android app is, a thin native shell that keeps
several servers, signs in with biometrics and brings push notifications,
and where to get it, in English and German.
It runs no script, loads nothing from another host and sends no referrer.
Google Play, F-Droid and the project's own F-Droid repository are listed as
planned, each without a link, so that no address of a listing that does not exist is
written down; the APK on the project's releases page is the way until then.
A source's link comes in the change that goes with its release,
and `/add` points to the home for the install.

**The page `/add`** is static: one script of its own, `add.js`,
no resource from another host, no referrer sent, and kept out of search
engines.
A content security policy in the page lets it request its own script and style
and nothing else, a `fetch` included.
The script reads the fragment in the page and sends it nowhere:
it shows the server's name and addresses as text, never as markup,
a link of a newer form or with no data as a message,
and a button on Android that opens the app by an `intent:` link naming the
release's package, `ch.metaworx.massimo`, and the scheme `massimo:`,
with the data shown as its query, so that no other app takes it.
Only the keys the page knows go into it (`v`, `n`, `ca`, `a`, `name`,
and an invitation's `invite` and `user`),
never an unknown one or a later `otp`,
and a character outside the data's own alphabet is escaped there,
so that nothing of a link can add a setting to the intent.
The page drops the addresses and marks the app drops too:
the phone's own addresses, a port that is none, and more than two combining
marks on a character.
The link's text is shown beside the button, to paste into the app's Add form
where the button does nothing.
The nightly app has another package: it is in `assetlinks.json`,
so that a link can be tried before a release,
and the button, which names the release's package, does not reach it.
The page points to the home for how to install the app.
An invitation's link (docs/app.md, "How the page uses it") holds a login name
besides, and a one-time code for a guest who has none yet:
the page names who is invited, shows a malformed value nowhere,
gives the code to the app in the `intent:` alone, never in a bare `massimo:`
address, with all the data in that address's fragment in place of its query,
which Android writes into the system's log,
and has **Open in the browser**, naming the host it goes to,
to the link's first public address with the invitation's fragment,
or, with addresses of the home network alone, to the first of them,
saying that the server is reached there only
and that the browser will warn about its certificate.

**`assetlinks.json`** names each package with the certificates it is signed with:

| Package | Signed with | Fingerprint from |
|---|---|---|
| `ch.metaworx.massimo` | the app key | `app/android/signing/app-cert.pem` |
| `ch.metaworx.massimo` | Google Play's app signing key | `play` in `fingerprints.txt` or `--fingerprint play=…` |
| `ch.metaworx.massimo` | F-Droid's key, where it signs with its own | `fdroid`, likewise; left out where not given |
| `ch.metaworx.massimo.nightly` | the rolling key | `app/android/signing/rolling-cert.pem` |

The upload key is not in it: no phone sees it.
`build.sh` reads the fingerprints of the two certificates with `openssl`,
and takes the others as a fingerprint typed in, never made up:
it fails, and writes nothing,
where a certificate is missing, the Play fingerprint is not given,
or a value is no SHA-256 (an empty one, a word, a marker such as `<sha256>`,
a run of one byte or of a short pattern),
or the Play or F-Droid value is the upload key's
where `upload-cert.pem` is there.
`--without play` publishes without Play's key, as a choice made out loud.
Play's fingerprint is public (Android reads it from the file),
and the owner takes it from the Play Console, "App signing".

**Publishing** is the host repository's own workflow,
`.github/workflows/publish.yml` of `metaworx/massimo-app-host`,
run by hand (`workflow_dispatch`).
It tests its own checks, checks out this repository's public `main`
(`packaging/app-host/` and `app/android/signing/` only),
runs `packaging/app-host/build.sh --out site`,
checks the folder before anything is published
(exactly the files the host serves, the `CNAME`,
and an `assetlinks.json` that parses and names the two packages),
uploads it with `include-hidden-files`, deploys it to Pages,
and checks the published site:
the pages and `assetlinks.json` answer 200 with their content type,
without a redirect, and with the bytes deployed.
Its inputs are `play_fingerprint`, Play's certificate where `fingerprints.txt`
does not hold it, `without_play`, which passes `build.sh --without play` as a
choice made out loud (the run then warns that the app from Play does not open
the host's links), and `check_published`, which a run before the DNS record is
there turns off.
The run's summary names the commit of `main` it published and shows the
finished `assetlinks.json`.
No secret is anywhere, and a push publishes nothing by itself.
The workflow lives in the other repository, so that anything that can run a
workflow on `main` here cannot name another app;
that repository's README has the owner's steps, and no check of this
repository reads the workflow.

**Tests:**
`go test ./packaging/app-host`.
`apphost_test.go` builds the folder with certificates made for the test,
and with this repository's own, and fails on a placeholder that would be
published or a missing Play fingerprint that is not refused,
on a page that loads or does anything it should not,
and on a host, a package or a scheme that is not the app's.
`add_test.js` runs the page's script in a fake page with node's own runner
(the Go test skips where there is no `node`):
a link's fields are shown as text, markup in them is not run,
and every way to a request, a storage or a navigation is a trap.
The intent link's form was tried by hand on an emulator (Android 14, x86_64,
`am start -c android.intent.category.BROWSABLE 'intent://add?…#Intent;scheme=massimo;package=…;end'`)
with a debug build of the release package and of the nightly one:
the release package's activity opened with the link's data, cold and running,
and asked "Add this server?" with the name and addresses, a name holding
`#Intent;package=…;end` shown as that text; with only the nightly installed,
the same link of the release package found no activity.
That was a hand-made link, not the page's own output, in no browser,
and `include-hidden-files` was not tried (it runs on GitHub's side).
The page's button on a phone, the statement list tester and `pm get-app-links`
are not tested by any of it: they are the owner's checks, below.

**What is published** (looked at on 2026-12-25):
the host answers `/add` and `/.well-known/assetlinks.json`
with `200` and no redirect, over `https://`.
Its `assetlinks.json` names the app key's and the rolling key's certificates,
not Google Play's.

**What is not done, and is the owner's:**

- the SHA-256 fingerprint of Google Play's app signing key,
  as a `play` line of `fingerprints.txt`:
  until it is there, the publishing build refuses without `--without play`;
- whether F-Droid signs with a key of its own (an `fdroid` line);
- the checks on a phone with the app:
  Google's Digital Asset Links statement list tester,
  `adb shell pm get-app-links ch.metaworx.massimo`,
  and the button and a scanned code tried there.

Where a phone has not verified the host,
as with an install from Google Play so far,
the `https://` link does not open the app by itself,
and a link is pasted into the app's Add form.

## Install by hand

Moved to [docs/install/linux.md](../docs/install/linux.md#install-by-hand).

## The store

Moved to [docs/admin/updates.md](../docs/admin/updates.md#the-store).

## Moving to another network

Moved to [docs/admin/server.md](../docs/admin/server.md#moving-to-another-network).

## Updating

Development happens on `main`; `make release <flavour>` tags it,
CI tests the tag while `.github/workflows/build.yml` builds it,
and `.github/workflows/release.yml` signs and publishes the release,
then fast-forwards the release branch `release/<flavour>` to it.
A security release of an older line, where a newer version is out,
is published as the others are, but leaves the newer release what it has
(`packaging/newer-release.sh`): the release branch of its flavour and
that flavour's Homebrew formula.
Its F-Droid and apt repositories are made, and the site is deployed
(see "A release of an older line").

What a box does with a release, its flavours and channel and `massimo update`,
moved to [docs/admin/updates.md](../docs/admin/updates.md).

The release key: the workflow signs with `MASSIMO_RELEASE_KEY`,
a secret of the repository's `signing` environment that only version tags can use,
and where each run waits for the owner's approval;
its public half is `internal/update/release-key.pem`.
The rolling key signs the `devel` and `nightly` builds:
`MASSIMO_ROLLING_KEY`, a secret of the `signing-rolling` environment,
which only `main` can use;
its public half is `internal/update/rolling-key.pem`,
and a binary accepts it for those two flavours alone,
so that a box that follows `alpha` or above takes nothing signed with it,
unless it is switched to `devel` or `nightly`,
which a request to the update helper can do
([From the web UI](../docs/admin/updates.md#from-the-web-ui)).
`RELEASE_BRANCH_DEPLOY_KEY`, in `signing` too,
is the private half of a deploy key with write access,
with which the release fast-forwards `release/<flavour>`;
`ROLLING_TAG_DEPLOY_KEY`, in `signing-rolling`, that of another,
with which the rolling builds move `release/devel` and `release/nightly`.
`HOMEBREW_TAP_DEPLOY_KEY` and the apt key are in `signing` as well (see "Homebrew"),
and one approval lets every job holding one of them run.
The repository's rulesets keep the version tags from being moved or deleted
and let the `release/*` branches only fast-forward (GUIDELINES/project/CI.md,
section 6).
A new key needs a release built with the new public key before releases signed
with it are accepted.

### From the web UI

Moved to [docs/admin/updates.md](../docs/admin/updates.md#from-the-web-ui).

## Rebooting from the web UI

Moved to [docs/admin/updates.md](../docs/admin/updates.md#rebooting-from-the-web-ui).

## Windows

Moved to [docs/install/windows.md](../docs/install/windows.md#the-windows-service-in-detail).

## macOS

Moved to [docs/install/macos.md](../docs/install/macos.md#the-service-in-detail).

## Homebrew

Installing with it, and updating, moved to
[docs/install/macos.md](../docs/install/macos.md#homebrew).

The rolling channels have a tap of their own, `metaworx/massimo-rolling`,
with `massimo-devel` and `massimo-nightly`:
each rolling build's run renders its formula from the build's commit,
versioned as `packaging/version.sh` names it, `git describe`'s name
off the nearest tag of the branch's own line (`0.14.0-alpha.1-94-g38cfa28`),
which brew sorts after the tag it follows,
or, for the line `main` builds before it has a tag,
the line's own (`0.19.0-0.dev-4242-g1a2b3c4`; `render.sh` takes both),
or from the newest numbered release where that is newer,
and pushes it with a deploy key that only `main`'s runs reach
(`HOMEBREW_ROLLING_TAP_DEPLOY_KEY`, the `signing-rolling` environment),
so that the numbered tap's key stays out of their reach.

The formula is rendered from `homebrew/massimo.rb.in` by `homebrew/render.sh`
for each release,
conflicting with the tap's other formulae (all install `bin/massimo`),
and pushed to the tap with a deploy key by `.github/workflows/publish.yml`,
which the release workflow calls once the release is published;
CI's macOS job renders it for a tarball of the checkout,
builds and tests it, checks the marker,
and upgrades it to a second rendering through the update helper's command.
Until the owner has made the tap and the key, the workflow skips the push.

The owner's steps, once:

- Create the repository `metaworx/homebrew-massimo`;
  the workflow writes `Formula/<name>.rb`.
- Make a deploy key, `ssh-keygen -t ed25519 -f tap-deploy-key -N ''`:
  the public half as a deploy key of the tap with write access,
  the private half as the secret `HOMEBREW_TAP_DEPLOY_KEY` of this repository's
  `signing` environment (GUIDELINES/project/CI.md, section 5),
  `gh secret set HOMEBREW_TAP_DEPLOY_KEY --env signing < tap-deploy-key`.
  A repository secret of that name, where it was kept until 2026-11-11,
  is deleted once the environment holds it:
  any run on any branch can read a repository secret.
- For the newest release, published before the tap existed:
  `gh workflow run publish.yml --ref <tag> -f tag=<tag>`,
  approved as a release is;
  every later release pushes its formula itself.

## Resource use

Moved to [docs/admin/server.md](../docs/admin/server.md#resource-use).

## Learnings

From the install days on the Pi and the Mac,
kept here because they cost time to learn.

- Pi 1: Ethernet only, no networking over USB;
  the current Pi OS 32-bit still supports it and uses cloud-init user-data;
  about 9 MB RSS; memory cgroup accounting is off,
  so `systemctl status` shows no memory line;
  the first boot takes about 10 minutes.
- macOS: a signed binary overwritten in place gets SIGKILL,
  which is why `install` and `update` rename into place. launchd tests without
  root work in the `gui/<uid>` domain only while that user is logged in at the console;
  `user/<uid>` fails over SSH with "Bootstrap failed: 5";
  SIP blocks `launchctl setenv` in the system domain,
  so a root helper gets its environment only through its plist.
- GitHub's API allows 60 requests an hour per address without a token,
  which is what `MASSIMO_GITHUB_TOKEN` is for.
- For a sudoers line with a command list,
  check with `sudo -n <allowed command>`, not `sudo -n true`.
- A Cube's proxy address must be an address of the host.
  One the host takes on after `serve` starts,
  a second address added by hand or brought up late by the network manager,
  is picked up within 30 s,
  since a listener that cannot listen is tried again (docs/proxy.md);
  until then the Cube's panel and System Info say why it does not listen.
  Before that (seen on a Pi on 2026-11-13) it stayed down until `serve` restarted.
