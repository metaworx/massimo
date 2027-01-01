# The apps

The Android app, and the iOS one, which is being built,
are the web UI in a thin shell (AP MobileApp, roadmap items 16 and 17).
`docs/app.md` is the contract between the page and the shell, `window.massimo`;
this file is the developer's: how the Android app is built,
tested and put on a phone, and how the iOS app is built and tested.

| Directory | What |
|---|---|
| `android/` | the Gradle project of the Android app: the app (`app`), its add-on "Massimo Server", the server on the phone (`server`), and what the two say to each other (`link`) |
| `ios/` | the iOS app: `project.yml` with the Xcode project generated from it, and a Swift package with the code ("The iOS app", below) |
| `core/` | the server as a library, a Go package the apps carry, bound by `make app-core-android` and `make app-core-ios` (`docs/app.md`, "The core") |
| `version.json` | the newest release's version and versionCode, which `make release` writes (below, "Versions") |
| `android/signing/` | the public certificates of the app's signing keys and of the two F-Droid repositories' keys (below, "The signing keys") |

## The Android app

Kotlin, the Android Gradle Plugin, `compileSdk` 37, `targetSdk` 36,
`minSdk` 26 (Android 8.0).
The app is compiled against Android 17's interfaces,
which the AndroidX libraries ask for,
and behaves as an app made for Android 16.
Three flavours: `foss`, the F-Droid build, and `play`, the Google Play build,
the same app until Block 11 gives `play` Google's push distributor,
both with the application id `ch.metaworx.massimo`; and `nightly`,
`foss` as the devel and the nightly build publish it on GitHub,
`ch.metaworx.massimo.nightly`, "Massimo nightly",
an app of its own that installs beside the release (AP MobileApp, D18-A).
Its icon is the mark's one-colour layer,
white on a dark blue (`src/nightly/res/`);
a themed icon looks the same for both, and the label tells them apart.
Dependencies are AndroidX (Apache-2.0) alone, from Google's Maven
repository and Maven Central; the JVM tests add JUnit and org.json.

The web UI's files are copied into the app's assets under `ui/` at build
time from `internal/server/ui/` (the task `bundleUi<Variant>`), never a
second copy in git:
everything but `index.html`, `partials/` and the web page's parts (`src/` and the
`parts.js` that `make ui` bundles from it),
which are the server's page and served by the server.
`vendor/`, the OPAQUE client with its licences (but its `README.md`), comes along:
the connect page makes the proof of the password Store login may ask for with it
(AP MobileApp, D162-A).

So does `connect-parts.js`, the shared floating box and its confirmation
(`docs/app.md`, "A confirmation on the connect page"),
which `make ui` bundles from TypeScript and git does not keep:
building the app needs Go, of the version in `tools/uibundle/go.mod`,
and Gradle makes the bundle itself.
Its task `makeUi` runs the bundler, `make ui`'s command, before
`bundleUi<Variant>` copies the files, at every build,
so that no build carries a bundle older than `src/shared/` or `src/connect.tsx`,
whether it runs from the command line or from Android Studio
(which needs Go on the PATH it starts Gradle with);
the bundler leaves a bundle that would not change as it is.
Where Go is missing or older, the build stops with a message that says so.
`bundleUi<Variant>` still fails where the file is missing,
so that no APK goes out without it.
`-Pmassimo.ui=<dir>` takes the files from another checkout,
for a page that is not merged yet: `<dir>` is its `internal/server/ui`,
and `makeUi` runs that checkout's bundler, which writes its bundles there.

What the shell is, by class (`android/app/src/main/kotlin/ch/metaworx/massimo/`):

| Class | What it does |
|---|---|
| `MainActivity` | an `AppCompatActivity` with the one WebView: the connect page from `https://appassets.androidplatform.net/ui/connect.html` (`WebViewAssetLoader`), then the server's page; at a start, the server marked Open at start in place of the list, where it answers (`Addresses`); the server's certificate, under its CA or pinned, in `onReceivedSslError`; the notice of a server's new key; links to another origin open in the browser; for a server whose login is asked at each return, the cover while the app is hidden and no picture in Recents (`setRecentsScreenshotEnabled`, before Android 13 `FLAG_SECURE`); the app's appearance as AppCompat's night mode, set before the theme is applied |
| `Bridge`, `res/raw/bridge.js` | `window.massimo` (docs/app.md, contract version 13, which rises with every app release that changes what the app asks of a server or what a page of it needs, not for bridge changes alone: the server's `/healthz` names the lowest one its page works with, `app_contract.min`, and the app and the page say "Update the app" below it): the script, injected at the document's start by `addDocumentStartJavaScript`, makes each call a message over `addWebMessageListener`'s channel; `Bridge` answers it after checking its origin (`Origins`): the connect page gets the server list, the sessions the app holds and the app's settings, a server's page its own session, its login by fingerprint and `connect`, any other page nothing |
| `ServerStore` | the servers, in a JSON file of the app's own, each with when its fingerprint is asked (`ask`), whether it opens at start (`start`, one at most, the first added until the user chooses), when its fingerprint was trusted (`trusted_at`) and the keys and the sessions of the phone's left valid there (`unrevoked`, `unended`, user and id, no secret); version 1's switch is reset once, its session forgotten |
| `TokenStore`, `KeystoreSealer` | a session per server, sealed with AES-256-GCM under a key of the Android Keystore, the server's id bound into the seal |
| `SessionKeeper` | where a server's session is kept: in memory alone for a kept login asked at each return or start, else in `TokenStore` |
| `Opening` | what a tap on a server in the list does, by its `ask`, whether a login is kept and where a session is held: open the page, ask for the fingerprint without the key first, or with the key for a new session (docs/app.md, "Opening from the list"); `Bridge` withholds the session from a page whose prompt was cancelled, and from a server's page asked at each return once the list takes its place, so that its card shows; `MainActivity` forgets the pages before the list once it has loaded, so that Back from the list leaves the app |
| `Sessions` | the sessions the app holds, as the connect page sees them: checked at the address a probe found (`GET /api/v1/me`) and forgotten at a `401`, the check keeping the session's id, revoking the keys and sessions left there for the session's user and giving a login kept without its key's id the session's key; a session the page's new one replaces ended there; signed out of one server or of all (`POST /api/v1/logout`), a session the server did not end left in `KeysLeft` by its id; and Turn off's revoke, with the session or with the key; a failure in the phone's log (`Log.w`, tag `Massimo`), without any secret |
| `Revoker` | Turn off, Remove, which signs out first where no login is kept, and Forget all stored credentials: each kept login's key revoked with the session held, else with the key after one prompt for the run (one more for each login kept before the app key), one server after the other; a key not revoked left in `KeysLeft` where its id is known, then the session signed out before the login is forgotten |
| `KeysLeft` | the keys and the sessions of the phone's left valid, kept in `ServerStore`, revoked with the next session of their user there (`DELETE /api/v1/users/{name}/tokens/{id}`) where the user's list has the id as an API key, or as a session, and it is not the token in use: a `404` drops one too, a `403` or a failure keeps it |
| `Addresses` | the address a server opens at without the page, the LAN one first: the server opened at start, and Sign out of all |
| `AppSettings` | the app's own settings, the appearance, in a JSON file of the app's own; `res/values/themes.xml` and `res/values-night/themes.xml` set `android:isLightTheme` for day and night, which the WebView's `prefers-color-scheme` follows |
| `LoginStore`, `LoginKey`, `AppKey` | the login by fingerprint: an API key of the user's per server, sealed in software under the app key, 256 random bits, which one Keystore key that requires the prompt for every use seals (from Android 11 a strong biometric or the screen lock, before it the strong biometric alone), the server's id, node, pinned fingerprint and the user bound into the seal, and the key's id in clear beside it, for Turn off with a session; a prompt opens the app key for one step, Forget all's included, and the step drops it; a login kept before the app key under a Keystore key of its own |
| `ServerApi` | the adapter's own requests at an address of the server's, over the probe's trust: the user (`GET /api/v1/me`), the key (`POST /api/v1/users/{name}/tokens`, with the password's proof where the page made one), the two messages of that proof the connect page makes by OPAQUE (`POST /api/v1/login/start` and `/finish`, D162-A), the session from it (`POST /api/v1/login/key`), the revoke, a key's own with the key alone (`DELETE /api/v1/me/token`, at a server older than the route by its user and id), the logout; the kept key never over plain HTTP |
| `Biometric` | the prompt, with the key's cipher for a login, without one for the cover; one the stopped activity cannot show is answered at once as dismissed |
| `Link` | the link that adds a server (docs/app.md, "The link that adds a server"): the one place that reads it, from an intent or the Add form, and follows one that moved, asking nothing of the app's |
| `Prober` | `GET <url>healthz` of each address in parallel; a certificate the server's CA signed, else one of the pinned fingerprint or one the system trusts for the host counts, any other is reported with its fingerprint, nothing read; the certificate's subject, issuer, names and validity with it (`CertDetails`); it follows the hand-over to the CA, a new key and a redirect (docs/app.md, "The server's CA"); `PinningTrustManager` is the rule, `ServerApi`'s too |
| `CaTrust`, `SignedTexts`, `Proven` | the rules of a box's CA: which certificate is the server's, the signed answer and the key statements as they are verified, the requests for both, which carry nothing the app holds, and what was found of addresses while the app runs |
| `Discovery` | `NsdManager` browsing `_massimo._tcp`, each server resolved into a `found` event; its calls into the system, NsdManager's and the multicast lock's, on a thread of the activity's (`Discovery.worker`) that takes them in the order asked, a stop after its start and the lock let go last, as the network callback's are, so that the main thread never waits for them (AP MobileApp, D121-A); a search that cannot start, or whose call into the system throws, ends the page's `discover` with the error |
| `AddonClient`, `AddonRule`, `AndroidAddonHost` | the app's side of the link to the add-on "Massimo Server" (docs/app.md, "The server on the phone"): binds it only where its package is signed with the app's key, checks the link's version first, says whether the app is in front, passes its status on as `addon`; every call on a thread of its own, none on the main thread |
| `CoreCalls` | the connect page's `core.status`, `core.setMode`, `core.setLan`, `core.setBoot`, `core.install` and `core.setup`, which refuse what is not a mode or a boolean before anything is asked |

### The add-on, Massimo Server

`android/server/` is the server on the phone, an app of its own
(`ch.metaworx.massimo.server`, `.nightly.server` for Massimo nightly;
flavours `foss` and `nightly`),
with the app's version, icon and signing key;
its application id is the app's plus `.server`,
and the two check each other's signature.
`android/link/` is the AIDL and the constants both are built against.
By class (`android/server/src/main/kotlin/ch/metaworx/massimo/server/`):

| Class | What it does |
|---|---|
| `LinkService`, `LinkEndpoint`, `CallerCheck` | the link: an exported bound service with no intent filter, every call of which is answered only for the add-on's own app, signed as it is |
| `Clients` | who holds the link and says the app is in front, forgotten when its binder dies |
| `CoreHost`, `CoreLib` | the seam to the core: `CoreHost` is what the controller asks of it (`start`, `stop`, `status`, `setEvents`, the calls on the users, `users`, `createOwner`, `setPassword`, and those of the maintenance mode, `maintenance`, `setMaintenance`), `CoreLib.factory` makes one where the build has `core/core.aar` (`src/withCore/`, a wrapper of gomobile's `core.Core`) and is `null` where it has not (`src/noCore/`); `CoreOnPhone` (in `CoreAndroid.kt`) also makes it `null` on a 32-bit phone below Android 11 |
| `CoreSettings`, `CoreRule` | the three choices of the user, kept in a JSON file of the add-on's own and never in the core's store: the mode (`off`, `foreground`, `permanent`), the switch **Other devices may connect** and the switch **Start when the phone starts**; `CoreRule` is the rule of what runs when, pure, with a table of cases for each answer |
| `CoreController` | the one owner of the server on the phone: runs it only where it has an owner (`OwnerMark`), knows the choices and whether the app is in front, and brings the core and the service to what the rule wants after each change, one `Start` or `Stop` at a time on a worker thread of its own, never on a caller's; says what went wrong in the add-on's words and tries again only at the next change |
| `CoreService`, `BootReceiver`, `CoreAndroid` | the mode Always: a foreground service of type `connectedDevice` with a notification, its Switch off action and a Wi-Fi lock, started by the controller, by the add-on's screen, by the phone's start (`BOOT_COMPLETED`, where the choice is on) and again by an update of the add-on (`MY_PACKAGE_REPLACED`, `UpdatedReceiver`, for Always); `CoreAndroid` is what the controller asks of Android: the notification permission, the battery list, the model name, the data directory (`noBackupFilesDir/core`) |
| `SetupActivity` | the add-on's one screen and launcher entry: the server's state, Switch off and Open Massimo; started by the app with `setup`, it asks what Always needs and starts its service |

The icon is Massimo's mark as an adaptive icon,
with a monochrome layer for themed icons:
`android/app/src/main/res-brand/`, written by `make ui-brand`
with the web UI's brand files (`tools/brand/README.md`), never by hand.

The network security configuration allows plain HTTP (the page warns outside the
private ranges) and trusts the system's certificate authorities alone.
Nothing of the app is backed up or moved to a new phone:
the tokens could not be opened there anyway.
The add-on backs up nothing either: its data is the server's.
The WebView's metrics and Safe Browsing are off.
No emoji font is loaded from Google Play services:
the manifest removes the start-up initializer of androidx.emoji2,
which appcompat brings (AP MobileApp, D120-A):
Android ends an app with Google Play services' persistent process
while it holds that process's font provider;
the page's emoji are the WebView's own.
The WebView itself still fetches Google Sans and the emoji font from that provider
as it starts, and holds it some 10 s, which no setting of the app's turns off.
The User-Agent begins with `Massimo/<version> (Android <release>; <model>)`,
so that the session the server labels with it names the phone.

A server's page cannot save a file yet: its downloads are `blob:` URLs,
which a WebView hands to no one; the app says so and points to the browser.
Restoring a backup from a file works, through the system's file picker.

### Versions

`version.json` holds the newest release's `version` and `versionCode`;
`make release` writes the next one's just before the cut,
which commits it in the release commit as the changelog's manifest
(`GUIDELINES/config.ini`), so a tag's source builds as the tag,
and F-Droid's update check reads both at the tag.
`packaging/app-version.sh` is the formula's one place (D21-A):
the versionCode is `MMmmPPbbbb`,
the major (at most 20, as Play's largest code allows),
the minor and the patch (at most 99 each),
and the commits since the version's first tag (at most 9999).
The labels alpha, beta and rc have no digits of their own,
so every build of a version counts on from its first tag:

| Build | versionName | versionCode |
|---|---|---|
| `v0.16.0-alpha.1` | `0.16.0-alpha.1` | 16000000 |
| the nightly build 227 commits on | `0.16.0-alpha.1-227-g<commit>` | 16000227 |
| `v0.16.0` cut two commits later | `0.16.0` | 16000229 |
| `v0.17.0-alpha.1` | `0.17.0-alpha.1` | 17000000 |
| the nightly build on `main`, which builds for 0.18 before it has a tag (`packaging/line`), after `v0.17.0-alpha.1` | `0.18.0-0.dev-<n>-g<commit>` | 17000227 for the 227th commit after the tag, still counted from it |

A build between tags is named by `packaging/version.sh`:
`git describe`'s name, or the line's own, `0.dev`, as in the last row,
where `<n>` counts every commit the build holds.
Its versionCode counts from the base tag the script names with `base-tag`:
the nearest tag of the branch's own release line (`packaging/line`) where it has one,
so that an older line's release merged upward,
which `git describe` would find nearer, cannot bring the code down,
and Android refuses a lower one; else the nearest tag there is.
The nightly and the devel build give their version to Gradle as `-Pmassimo.version` and
`-Pmassimo.versionCode`, the same for both builds of one commit;
a debug build's versionName ends in `-dev`.
`packaging/app-version.sh check` says whether the file is its tag's,
and the CI job Android app runs it.

### The signing keys

The app is signed in the release workflow alone (`GUIDELINES/project/CI.md`,
"Releases"), with three keys the owner makes and keeps,
and two more keys sign the indexes of the project's two F-Droid repositories,
never an app:

| Key | Signs | Secrets, environment | Certificate |
|---|---|---|---|
| the app signing key, alias `massimo` | the released APKs, the app's and the add-on's (Massimo Server), which every phone and F-Droid's `AllowedAPKSigningKeys` know them by; it cannot be replaced | `MASSIMO_APP_KEYSTORE`, `MASSIMO_APP_KEYSTORE_PASSWORD`, `signing` | `android/signing/app-cert.pem` |
| Google Play's upload key, alias `upload` | the AAB for Play; Play can reset it | `MASSIMO_APP_UPLOAD_KEYSTORE`, `MASSIMO_APP_UPLOAD_KEYSTORE_PASSWORD`, `signing` | `android/signing/upload-cert.pem` |
| the rolling key, alias `rolling` | the APKs of the devel and the nightly build, the nightly app's and the add-on's; the one signer of every APK in the rolling F-Droid repository | `MASSIMO_APP_ROLLING_KEYSTORE`, `MASSIMO_APP_ROLLING_KEYSTORE_PASSWORD`, `signing-rolling` | `android/signing/rolling-cert.pem` |
| the F-Droid repository's key, alias `fdroid` | the index of the repository at `https://massimo.metaworx.ch/fdroid/repo`, never an app (`packaging/README.md`, "The F-Droid repository"); its address and its key are for good | `MASSIMO_FDROID_KEYSTORE`, `MASSIMO_FDROID_KEYSTORE_PASSWORD`, `signing` | `android/signing/fdroid-cert.pem` |
| the F-Droid rolling repository's key, alias `fdroid-rolling` | the index of the repository at `https://massimo.metaworx.ch/fdroid/rolling/repo`, which holds the nightly app and no release (`packaging/README.md`, "The rolling F-Droid repository"); a key of its own, never the numbered repository's and never an app's; its address and its key are for good | `MASSIMO_FDROID_ROLLING_KEYSTORE`, `MASSIMO_FDROID_ROLLING_KEYSTORE_PASSWORD`, `signing-rolling` | `android/signing/fdroid-rolling-cert.pem` |

Each is a PKCS#12 keystore with an RSA key of 4096 bits,
in base64 as its secret, with its password beside it.
`packaging/app-sign.sh` signs with one and checks the signer against its
certificate before a file is handed on;
without a key's secrets or its certificate the release warns and carries no app
and no add-on.
The two F-Droid keys are used by `packaging/fdroid/sign.sh` the same way,
with `--kind rolling` for the rolling one:
a keystore whose certificate is not the committed one signs nothing,
and without its secrets or its certificate
the release (the devel or nightly build, for the rolling one) warns
and the repository is not signed.
The two refuse each other's key and certificate.
The keys never enter the repository, a log or a chat;
the certificates are public and committed.
A lost app signing key cannot be registered again for Android's developer verification,
nor for Play App Signing with our own key,
so the keystore and its password are kept in two places of the owner's.
Made with `keytool` (here the app signing key; the others alike,
with their alias and name):

```bash
keytool -genkeypair -alias massimo -keyalg RSA -keysize 4096 -sigalg SHA256withRSA -validity 20000 -dname "CN=Massimo, O=The Massimo Authors" -storetype PKCS12 -keystore massimo-app.p12
```

```bash
keytool -exportcert -rfc -alias massimo -keystore massimo-app.p12 -file app-cert.pem
```

```bash
base64 -w0 massimo-app.p12 | gh secret set MASSIMO_APP_KEYSTORE --env signing
```

```bash
gh secret set MASSIMO_APP_KEYSTORE_PASSWORD --env signing
```

The last asks for the password without showing it.

The F-Droid repository's key is made the same way, with its alias and its own names,
and the repository's fingerprint (the SHA-256 of its certificate) is on the page
`https://massimo.metaworx.ch/fdroid/`:

```bash
keytool -genkeypair -alias fdroid -keyalg RSA -keysize 4096 -sigalg SHA256withRSA -validity 20000 -dname "CN=Massimo F-Droid repository, O=The Massimo Authors" -storetype PKCS12 -keystore massimo-fdroid.p12
```

```bash
keytool -exportcert -rfc -alias fdroid -keystore massimo-fdroid.p12 -file fdroid-cert.pem
```

```bash
base64 -w0 massimo-fdroid.p12 | gh secret set MASSIMO_FDROID_KEYSTORE --env signing
```

```bash
gh secret set MASSIMO_FDROID_KEYSTORE_PASSWORD --env signing
```

The rolling repository's key is made once more the same way,
with its alias, a name of its own, the `signing-rolling` environment
and the committed certificate `android/signing/fdroid-rolling-cert.pem`.
Its fingerprint is on the same page, in the part for the rolling repository,
and its QR code is committed in the same commit as the certificate
(`packaging/README.md`, "The rolling F-Droid repository"):

```bash
keytool -genkeypair -alias fdroid-rolling -keyalg RSA -keysize 4096 -sigalg SHA256withRSA -validity 20000 -dname "CN=Massimo rolling F-Droid repository, O=The Massimo Authors" -storetype PKCS12 -keystore massimo-fdroid-rolling.p12
```

```bash
keytool -exportcert -rfc -alias fdroid-rolling -keystore massimo-fdroid-rolling.p12 -file fdroid-rolling-cert.pem
```

```bash
base64 -w0 massimo-fdroid-rolling.p12 | gh secret set MASSIMO_FDROID_ROLLING_KEYSTORE --env signing-rolling
```

```bash
gh secret set MASSIMO_FDROID_ROLLING_KEYSTORE_PASSWORD --env signing-rolling
```

A downloaded APK is checked against the committed certificate with the
build-tools' `apksigner`; the digest it prints must be the certificate's
(the add-on's `massimo-server-android.apk` has the same signer as the app's):

```bash
apksigner verify --print-certs massimo-android.apk
```

```bash
openssl x509 -in app/android/signing/app-cert.pem -outform DER | sha256sum
```

### The toolchain in WSL

All of it lives in WSL (D10-A of the plan); nothing needs Windows.

- JDK 17 (`openjdk-17-jdk-headless`), the one CI and F-Droid build with.
  Where another JDK is the default, run Gradle with
  `JAVA_HOME=/usr/lib/jvm/java-17-openjdk-amd64`.
- The Android command-line tools in `~/Android/Sdk`, with `ANDROID_HOME`
  pointing there and its `cmdline-tools/latest/bin` and `platform-tools`
  on the `PATH` (in `~/.profile`); then
  `sdkmanager "platforms;android-37.0" "build-tools;36.0.0" platform-tools`.
  The NDK is for the core, `make app-core-android` (`docs/app.md`, "The core"),
  not for Gradle: `sdkmanager "ndk;27.2.12479018"`; the target takes the newest
  one under `ANDROID_HOME/ndk/`, or the one `ANDROID_NDK_HOME` names.
- Go, of the version in `tools/uibundle/go.mod`, on the `PATH`:
  Gradle runs the web UI's bundler with it (above, `makeUi`).
- The server on the phone, which is optional in the build too: with
  `app/android/core/core.aar` (`make app-core-android`, at the repository's root,
  with the NDK above and the JDK 17) the add-on carries the core and serves
  (not on a 32-bit phone below Android 11,
  which cannot run it whatever the build carries);
  without it the add-on builds and lints and passes its tests,
  and says that it cannot.
  The app holds nothing of the core either way. Gradle looks for the file at
  each build and takes the source set `server/src/withCore/` or `server/src/noCore/` by it,
  so a build after `make app-core-android` needs nothing else,
  and `make distclean` takes the file away.
  The target binds the `.aar` with 16 KB pages,
  which lint's `Aligned16KB` asks of the add-on
  (`docs/app.md`, "The server on the phone", "The build"), for the four ABIs.
  `make APP_CORE_ANDROID_TARGETS=android/amd64 app-core-android`
  makes the one an x86-64 emulator runs, a quarter of the size;
  `android/arm64` makes the one a release of the add-on carries.
- Gradle comes through the wrapper, `android/gradlew`, pinned by its
  SHA-256 in `gradle/wrapper/gradle-wrapper.properties`;
  the first build downloads it and the dependencies into `~/.gradle`,
  about 1.5 GB.

Android Studio under WSLg, or IntelliJ IDEA through JetBrains Gateway,
opens `app/android` as it is.

### Building and testing

```bash
cd app/android
./gradlew :app:assembleFossDebug :app:testFossDebugUnitTest :app:lintFossDebug
```

```bash
./gradlew :server:assembleFossDebug :server:testFossDebugUnitTest :server:lintFossDebug
```

The debug APKs are `app/build/outputs/apk/foss/debug/app-foss-debug.apk`
and `server/build/outputs/apk/foss/debug/server-foss-debug.apk`;
`./gradlew :server:installFossDebug` puts the add-on on a phone beside the app
(both debug builds are signed with the same debug key, which the two check).
The app holds nothing of the core: its unsigned release APK is 2.0 MB.
The add-on's holds the core's library, stored compressed:
43 MB for the four ABIs (the `.aar` is 44 MB, the library 27 to 29 MB each before),
10 MB for `arm64-v8a` alone, which a release of it carries.
Lint runs with every warning an error.
The unit tests run on the JVM (`app/src/test/`): the server store,
the token store with a JVM key, the probe against a local HTTP server,
the trust manager with a self-signed certificate, fingerprints,
origins and who may call what, the discovery event,
and where and in what order a search calls the system (`DiscoveryTest`);
the login store with JVM keys, the login's requests against a local HTTP server,
and where each choice of when the fingerprint is asked keeps a session;
what a tap in the list does, row for row of its rule (`OpeningTest`),
and what an opening withholds on leaving for the list (`OpenedTest`);
the sessions' check, sign-out and Turn off's revoke against a local HTTP server,
a failure logged without any secret,
Turn off and Forget all on every path and the keys they leave,
revoked at the next session (`FakeServer`),
the certificate's details (`src/test/resources/san.pem`, made for the test,
its key thrown away), the address the server opened at start is taken at,
the app's settings,
the merged manifest without the emoji font's initializer and with none of the server's
service, receivers or permissions, the exact list of permissions and the one package
the app sees (`ManifestTest`);
and the app's side of the link: what is trusted and said of the add-on, row for row
(`AddonRuleTest`), the client over a fake add-on and a fake phone (`AddonClientTest`)
and the connect page's calls (`CoreCallsTest`).
The add-on's tests (`server/src/test/`, `testFossDebugUnitTest` of `:server`)
check who may call the link (`CallerCheckTest`, `LinkEndpointTest`),
who is in front (`ClientsTest`), what the screen asks for (`SetupTest`),
the rule of the three modes row for row
(`CoreRuleTest`, `BootTest`, `UpdatedTest`, `CoreOnPhoneTest`),
the choices kept (`CoreSettingsTest`),
the controller over a fake core, a fake phone and a fake service
(`CoreControllerTest`, with `CoreRig`) and the merged manifest (`ManifestTest`).
The helpers both use are in `android/testing/`.
No JVM test bounds the time a thing takes, nor waits a fixed time for one,
which a loaded host overruns (AP SteadyTests, Block 25):
an answer the code waits for, a probe's or a server's,
is a `HeldAnswer` (`android/testing/`), which answers once the test lets it go.
The test lets it go after another answer
(`Addresses.pick`'s `took` is told the first answer it takes),
or never, and `given` says whether it came,
so that the test checks the code decided without it.
One never let go answers after 30 s all the same,
so that code that waits for it fails its test rather than hangs it.
A window the code times, such as `pick`'s grace,
is the test's to set:
as short as the check needs where nothing is to come in it,
as long as the ceiling where something is.
The WebView, the bridge,
the prompt and the Keystore's keys bound to it are checked on an emulator:
`make app-emulator-test`, at the repository's root,
runs the instrumented tests (`app/src/androidTest/`) on one,
against two servers on the host with the fake Cube,
the fingerprint simulated (`tools/app-emulator/README.md`,
which lists the cases).
It needs KVM and the SDK's emulator with the pinned system image,
says which is missing, and CI's job Android emulator runs it.
What only a phone shows stays the phone check's:
a real fingerprint sensor, the phone maker's autofill, the look,
and Google Play services:
the WebView's font provider, and the app's kill when that provider dies.
On a phone, by hand, the connect page's smoke test (`ConnectPageTest`) is the
one that runs, the others skipped without the servers the target passes;
the orchestrator clears the debug app's data before each test,
and Gradle uninstalls it afterwards:

```bash
./gradlew :app:connectedFossDebugAndroidTest
```

### On a phone, over wireless debugging

On the phone: Settings → System → Developer options → Wireless debugging,
then "Pair device with pairing code".
WSL reaches the phone, which is all `adb` needs; the phone cannot reach WSL.

```bash
adb pair 192.168.1.30:37000
```

```bash
adb connect 192.168.1.30:41000
```

```bash
./gradlew :app:installFossDebug
```

The two ports are the ones the phone shows, the first with the pairing code.
A server for the phone to try is a `serve` against the fake Cube in WSL,
reached through `adb reverse`.
`tools/app-phone/rig.sh` builds, starts and watches such servers
([tools/app-phone/README.md](../tools/app-phone/README.md)):
the stores that stay between runs, the audit, the ports,
and what the phone checks learned,
the port that stalls and the whole URL to type.

A debug build lets Chrome's DevTools inspect the WebView.
Its socket is `webview_devtools_remote_<pid>`, forwarded to a port in WSL:

```bash
adb forward tcp:9222 localabstract:webview_devtools_remote_$(adb shell pidof ch.metaworx.massimo)
```

Chrome then finds the page at `localhost:9222` (`chrome://inspect`,
"Configure…"), and `http://localhost:9222/json` lists it.

A VPN on the phone that does not let LAN connections through (its setting is
often called "Allow LAN connections") routes the LAN into its tunnel:
the phone reaches no server on the LAN, and adding one times out,
while the LAN still reaches the phone, `adb` among it.
Allow LAN connections in the VPN, or turn it off, for a server on the LAN.

Discovery needs a `serve` on the phone's LAN that announces itself
(AP ServerAnnouncements); a `serve` in WSL is not on it.

## The iOS app

Swift, UIKit and `WKWebView`, Apple's frameworks alone,
with no dependency from outside (AP IosApp).
The bundle id is `ch.metaworx.massimo`, as Android's, for the iPhone alone.
The lowest iOS is 15, but **only iOS 26 is tested**:
the compiler refuses an interface newer than 15,
and how an older iOS behaves is not known.
The app is at its second block:
it keeps, searches, probes and trusts servers,
and does not yet sign in or open them
(`docs/app.md`, "The bridge, `window.massimo`").

| Path | What |
|---|---|
| `ios/project.yml` | the source of the Xcode project: the one app target, its settings and the two scripts its build runs |
| `ios/Massimo.xcodeproj/project.pbxproj` | what XcodeGen makes of it, committed, so that a build needs no XcodeGen; never changed by hand or in Xcode |
| `ios/Info.plist` | the app's keys, written by hand |
| `ios/Massimo/` | the app's entry (`MassimoApp.swift`), a Debug build's check hook (`DebugHook.swift`) and the text of iOS's question for the local network (`*.lproj/InfoPlist.strings`) |
| `ios/Sources/MassimoKit/` | what needs no web view: the store (`ServerStore.swift`, `AppSettings.swift`), the trust (`TrustRule.swift`, `CaTrust.swift`, `CertFields.swift`, `PageTrust.swift`, `SignedTexts.swift`, `Proven.swift`), the requests (`Exchange.swift`, `Prober.swift`, `ServerApi.swift`, `TakeOn.swift`), the search and the network (`Discovery.swift`, `NetworkWatch.swift`), the origins (`Origins.swift`), the bridge's messages (`Bridge.swift`) and its script (`bridge.js`), the texts (`Texts.swift`, `Resources/`, Android's of the same names), the bundled page's files (`BundledUI.swift`) |
| `ios/Sources/MassimoShell/` | the adapter with the web view: `ShellViewController.swift`, `BundledPage.swift`, `Bridge.swift` |
| `ios/Tests/MassimoKitTests/` | the tests of `MassimoKit` |

A Swift file has the name of the Kotlin file with the same task where there is
one, so that a change of the contract is made twice in the same place.

### The toolchain

A Mac with Xcode (26.3 was used) and an iOS Simulator runtime,
and Go of the version in `tools/uibundle/go.mod`,
which the build runs for the web UI's bundles.
No Apple account, no signing identity and no package manager:
the Simulator takes a build signed ad hoc,
and no team is named in the project.
XcodeGen is needed only to change the project;
`tools/app-ios/` builds it from its pinned source
([tools/app-ios/README.md](../tools/app-ios/README.md)).

### Building and testing

All four run on a Mac, at the repository's root:

```bash
make app-ios-test
```

runs the tests of `MassimoKit` on the Mac itself, with no Simulator:
the store and the settings, the trust and the probe against HTTPS servers
that the tests start on the loopback with certificates made in the test,
the Go server's vectors, a search for a service that the test announces,
the bridge's messages and who may send them,
that the texts are Android's,
and what the bundled page's origin serves.
They need macOS 15: a test's server takes its identity
from `/usr/bin/openssl`, which writes the key and a PKCS#12
to a temporary directory for that moment; both are deleted,
and the identity is imported into memory alone, into no keychain.

```bash
make app-ios-build
```

builds the app for the Simulator from the committed project,
into `APP_IOS_DERIVED` (default `dist/app-ios-derived`);
`APP_IOS_DESTINATION` names one Simulator
(`platform=iOS Simulator,id=<udid>`).

```bash
make app-ios-project
```

generates the project anew after a change of `ios/project.yml`
or of the files under `ios/Massimo/`, and its result is committed.

```bash
make app-ios-drift
```

is the drift guard: it generates into a temporary copy and fails where the
committed `project.pbxproj` differs, byte for byte.
CI runs no iOS job yet.

The build's two scripts are `tools/app-ios/`'s.
`bundle-ui.sh` runs the web UI's bundler at every build,
as Android's `makeUi` does, and copies `internal/server/ui` into the app's
`ui/`, without the server's own page and parts.
`version.sh` sets the built app's version from `version.json`:
`CFBundleVersion` is its `versionCode`,
`CFBundleShortVersionString` its `version` without the suffix,
since the App Store takes numbers alone,
and what `about()` answers is the whole `version`, `-dev` added in a Debug build.
Xcode started from the desktop has no Go on its `PATH`:
`bundle-ui.sh` also looks where Go's installer and Homebrew put it,
and the build setting `GO` names it otherwise.

### In the Simulator

A Debug build takes four launch arguments, for checking the trust and the
bridge; a Release build holds none of them:
`-massimoOpen <url>` loads a server's page in place of the list,
`-massimoCA <key>` gives the CA key of the server there
(its SubjectPublicKeyInfo in base64), and
`-massimoCheck` logs whether the bridge answered each loaded page's calls,
and the code of those it did not, never what a call answered, and
`-massimoScript <base64>` runs the body of an async function on each loaded
page and logs what it returns, to drive the connect page without a hand.

The Simulator finds by mDNS a `serve` that runs on the Mac itself
and listens on the Mac's address on the LAN.

```bash
xcrun simctl launch <udid> ch.metaworx.massimo -massimoCheck
```

The app's log lines, the bridge's calls by their names, the trust's verdicts
and the pages loaded, are read with

```bash
xcrun simctl spawn <udid> log stream --predicate 'subsystem == "ch.metaworx.massimo"'
```
