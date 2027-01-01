> **Fragment** - a partial for `sync-docs.sh`; not a standalone document.

# The documents

The documents of the project, in the README and on the site's docs index.
`packaging/site/build.sh` builds a page of each one listed here,
and fails on a document under `docs/` that is neither listed here
nor named in `packaging/site/site.py` as left unlisted.

## Start

- [docs/start.md](docs/start.md): start here: what Massimo needs,
  what is supported, what it writes to the Cube, and going back
- [README.md](README.md): what Massimo is, installing it in short,
  and where each part is described
- [docs/install/overview.md](docs/install/overview.md):
  installing: which binary, what its checks prove, the first settings
- [docs/install/linux.md](docs/install/linux.md):
  installing on Linux and a Raspberry Pi
- [docs/install/debian.md](docs/install/debian.md):
  the Debian package and the apt repository
- [docs/install/windows.md](docs/install/windows.md):
  installing and updating on Windows
- [docs/install/macos.md](docs/install/macos.md):
  installing on macOS, Homebrew included
- [docs/install/android.md](docs/install/android.md):
  installing the Android app
- [docs/install/source.md](docs/install/source.md):
  building from source
- [docs/troubleshooting.md](docs/troubleshooting.md):
  symptom, check and fix: the Cube not found, one client at a time,
  the certificate warning, a public network on Windows, the logs

## Use

- [docs/use/screenshots.md](docs/use/screenshots.md):
  screenshots of the web UI
- [docs/use/web-start.md](docs/use/web-start.md):
  the web UI in brief, the browser it needs, signing in and the first owner
- [docs/use/web-basics.md](docs/use/web-basics.md):
  the web UI's menus, messages and header
- [docs/use/web-rooms.md](docs/use/web-rooms.md):
  the home page, its Cubes' cards and rooms, and repairs
- [docs/use/web-programmes.md](docs/use/web-programmes.md):
  the week programmes of all rooms
- [docs/use/web-roomsettings.md](docs/use/web-roomsettings.md):
  the settings of all rooms
- [docs/use/web-apartments.md](docs/use/web-apartments.md):
  apartments, inviting guests and what a guest sees
- [docs/use/web-devices.md](docs/use/web-devices.md):
  devices that move, return or are replaced
- [docs/use/web-log.md](docs/use/web-log.md): the log page
- [docs/use/web-account.md](docs/use/web-account.md):
  personal settings, the profile and notifications
- [docs/use/web-system.md](docs/use/web-system.md):
  Cube settings, restoring a Cube and System info
- [docs/use/web-settings.md](docs/use/web-settings.md):
  System settings
- [docs/use/web-maintenance.md](docs/use/web-maintenance.md):
  Maintenance and the maintenance mode
- [docs/use/web-email.md](docs/use/web-email.md):
  account mail: setting it up, one's address, the security notices
  and resetting a password by mail
- [docs/use/app-servers.md](docs/use/app-servers.md):
  the app's list of servers, a server's settings,
  and moving between servers
- [docs/use/app-trust.md](docs/use/app-trust.md):
  how the app knows that a server is yours
- [docs/use/app-phone-server.md](docs/use/app-phone-server.md):
  the server on the phone
- [docs/use/app-fingerprint.md](docs/use/app-fingerprint.md):
  the app's login by fingerprint

## Run

- [docs/admin/server.md](docs/admin/server.md): running `massimo serve`:
  the API, the log, restarts, the Cubes, the proxy, the original software
- [docs/admin/https.md](docs/admin/https.md): HTTPS,
  the certificates and the listener
- [docs/admin/backup.md](docs/admin/backup.md): the key file,
  moving to a new box, a stolen key
- [docs/admin/cli.md](docs/admin/cli.md): the command line, `massimo store`
  and `massimo user` included
- [docs/admin/configuration.md](docs/admin/configuration.md): the settings file
  and every variable
- [docs/admin/updates.md](docs/admin/updates.md): updating, rebooting
  from the web UI, and the store across an update
- [docs/proxy.md](docs/proxy.md): the server as a Cube for other clients
- [docs/homeassistant.md](docs/homeassistant.md): Home Assistant,
  through the proxy today and with an integration of its own later
- [docs/reverse-proxy.md](docs/reverse-proxy.md):
  `massimo serve` behind a reverse proxy
- [docs/ca.md](docs/ca.md): the box's certificate authority in a browser:
  installing it, what that lets it do, and the exception instead
- [docs/oidc.md](docs/oidc.md): signing in through an OpenID Connect
  provider such as Nextcloud, Google or Microsoft
- [docs/known-issues.md](docs/known-issues.md):
  what a release is known to do wrong, and the line that fixes it

## Reference

- [docs/api-v1.md](docs/api-v1.md),
  [docs/api-v1-openapi.yaml](docs/api-v1-openapi.yaml): the HTTP API
- [docs/cube-protocol.md](docs/cube-protocol.md):
  everything learned about the Cube, the portal and the radio commands

## How it works

- [docs/background.md](docs/background.md): the evaluation before the project,
  licence reasoning, routes to a public server, sources
- [docs/design.md](docs/design.md): the design proposal, target environments,
  phases and their status
- [docs/store.md](docs/store.md): the design of the server's persistent storage:
  engine, schema, users and roles, migration of installed boxes
- [docs/server.md](docs/server.md): the server mode: encryption at rest,
  the public server, sync, and what the store prepares for them
- [docs/update-windows.md](docs/update-windows.md):
  the design for updates from the web UI on Windows: the options,
  the recommendation, the changes per file, the CI and real-PC tests

## Contributing

- [CONTRIBUTING.md](CONTRIBUTING.md):
  where a contributor starts: building, testing, the documents,
  proposing a change
- [GUIDELINES/README.md](GUIDELINES/README.md): how the project is worked on:
  the guidelines, the project's contract and its coding standard
- [packaging/README.md](packaging/README.md): packaging and publishing,
  for maintainers: the repositories, the site, the app's host
- [docs/releasing.md](docs/releasing.md): versions, releases and channels
- [docs/roadmap.md](docs/roadmap.md): what comes next, in order
- [docs/testing.md](docs/testing.md): the front page of the tests:
  every suite and how it runs, the rules of a steady test, the authors' rule,
  the kits' helpers by pattern, then how a Go test waits
- [tools/ui-test/README.md](tools/ui-test/README.md): `make ui-test`,
  the web UI smoke test with Playwright, and its setup
- [docs/ui-testing.md](docs/ui-testing.md): testing the web UI:
  its kit first, for the page's own reads and its stream, and the guard of
  the page's parts; then the evaluation of 2026-11-06, the smoke test,
  Cypress and Playwright compared, screenshots, the recommendation
- [docs/app.md](docs/app.md): how the Android app is built:
  the connect page, the bridge, the server on the phone
  (installing it: docs/install/android.md)
- [docs/ui-internals.md](docs/ui-internals.md): how the web UI is built,
  for those who change it
- [docs/ui.md](docs/ui.md):
  the old address of "Using the web UI": where each of its sections is now
  <!-- site: not listed -->
- [docs/user-manual.md](docs/user-manual.md):
  the user manual's old address: where each of its chapters is now
  <!-- site: not listed -->
