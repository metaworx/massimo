# The iOS app's scripts

What runs on a Mac for `app/ios`
([app/README.md](../../app/README.md), "The iOS app").
POSIX sh, with macOS's own tools.

| Script | What | Run by |
|---|---|---|
| `xcodegen.sh` | prints the path of the pinned XcodeGen, building it first where needed | `generate.sh` |
| `generate.sh [<directory>]` | writes `Massimo.xcodeproj` from `project.yml`, by default in `app/ios` | `make app-ios-project` |
| `drift.sh` | generates into a temporary copy and fails where the committed `project.pbxproj` differs | `make app-ios-drift` |
| `bundle-ui.sh` | puts the web UI into the built app | the Xcode build |
| `version.sh` | sets the built app's version from `app/version.json` | the Xcode build |

## XcodeGen

[XcodeGen](https://github.com/yonaskolb/XcodeGen) (MIT) makes the Xcode project.
It is a tool of the build and no part of the app.
`xcodegen.pin` names the release and the SHA-256 of its source tarball.
`xcodegen.sh` downloads that tarball, refuses it where the checksum differs,
and builds it with `swift build -c release`,
the versions of XcodeGen's own dependencies as its `Package.resolved` has them;
SwiftPM fetches them from GitHub.
The first build takes about five minutes.

The download, the build and SwiftPM's caches are under `APP_IOS_TOOLS`,
by default `dist/app-ios-tools`, which `make clean` removes with `dist/`:

```bash
make app-ios-project APP_IOS_TOOLS=$HOME/build/app-ios-tools
```

XcodeGen gives the same bytes at two runs and at two checkout paths
(checked with 2.49.1), on which the drift guard rests.
The project names its package after the directory, `ios`,
so the guard's copy has that name too.

**A new release:** put its version in `xcodegen.pin`,
download `https://github.com/yonaskolb/XcodeGen/archive/refs/tags/<version>.tar.gz`,
put `shasum -a 256` of it beside the version,
run `make app-ios-project` and commit the project with the pin.
