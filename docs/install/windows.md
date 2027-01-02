# Installing on Windows

Massimo on Windows, tried, as a service and updated;
the table of binaries and the `.env` file are in [Installing](overview.md).
`<tag>` stands for the newest release's tag,
from the [releases page](https://github.com/metaworx/massimo/releases).

**Try it.**
In PowerShell, in a folder of your choice (`curl.exe` comes with Windows 10 and 11):

```powershell
curl.exe -fLO https://github.com/metaworx/massimo/releases/download/<tag>/massimo-windows-amd64.exe
curl.exe -fLO https://github.com/metaworx/massimo/releases/download/<tag>/SHA256SUMS
(Get-FileHash massimo-windows-amd64.exe -Algorithm SHA256).Hash.ToLower()
Select-String massimo-windows-amd64.exe SHA256SUMS
.\massimo-windows-amd64.exe serve -listen 127.0.0.1:8099
```

The two hashes must match.
With the `.env` of [Installing](overview.md) in the same folder,
open http://127.0.0.1:8099/.
The binary is not code-signed.
A download with `curl.exe` starts without a word;
one made with a browser carries the mark of the web,
and a double-click on it in Explorer meets SmartScreen's "Windows protected your
PC" dialog with "Unknown publisher"
([screenshot](../images/windows-smartscreen-unknown-publisher.png)):
"Run anyway" runs it, and starting it from a console shows no dialog at all.
The installed service and `massimo update` are not affected ([the test
report](../reports/windows-test-2026-11-05.md), observation 8).
For the proxy and discovery,
Windows Defender Firewall must let the program receive on TCP 62910, UDP
23272 and UDP 5353 on the private network (the installed service gets a rule for that,
a `serve` started by hand does not),
and the original MAX! software must not be running.

**As a service.**
In PowerShell opened with "Run as administrator", in that folder:

<!-- BEGIN GENERATED PARTIAL docs/fragments/_windows-install.md - do not edit; run "GUIDELINES/shared/tools/sync-docs.sh" -->
```powershell
.\massimo-windows-amd64.exe install -dry-run
.\massimo-windows-amd64.exe install
```
<!-- END GENERATED PARTIAL docs/fragments/_windows-install.md -->

installs the binary as `C:\Program Files\Massimo\massimo.exe`,
the settings as `C:\ProgramData\Massimo\env` (the commented template,
and the first start is then the owner's, as on [Linux](linux.md):
`& "C:\Program Files\Massimo\massimo.exe" -data "C:\ProgramData\Massimo" user add <name> -role owner`,
then `sc.exe start massimo`;
with `-settings .env` on both lines of a first install,
a copy of your `.env`, and the service starts at once)
with the logs `serve.log` and `service.log` next to them,
in a folder only SYSTEM and the Administrators can read,
the service `massimo` ("Massimo" in the Services console: automatic start,
LocalSystem, restarted after 10 s on failure, listening on `:8099`;
`-listen` changes that and later installs keep it) and the firewall rule
"Massimo" for the program on private and domain networks.
<!-- BEGIN GENERATED PARTIAL docs/fragments/_windows-network.md - do not edit; run "GUIDELINES/shared/tools/sync-docs.sh" -->
On a network Windows classes as public the firewall rule does not apply
and other devices get no answer: `Get-NetConnectionProfile` shows the profile,
`Set-NetConnectionProfile` makes a home network private;
check it again after a reboot, which can match the network to another,
public profile.
<!-- END GENERATED PARTIAL docs/fragments/_windows-network.md -->

```powershell
sc.exe start massimo
sc.exe stop massimo
sc.exe query massimo
Get-Content C:\ProgramData\Massimo\serve.log -Tail 20
```

Details: [The Windows service in detail](#the-windows-service-in-detail),
and the test on a real
PC in [docs/reports/windows-test-2026-11-05.md](../reports/windows-test-2026-11-05.md).

**Update.**
An installed service is updated with the installed binary,
again in PowerShell opened with "Run as administrator":

```powershell
& "C:\Program Files\Massimo\massimo.exe" update -check
& "C:\Program Files\Massimo\massimo.exe" update -restart massimo -health http://127.0.0.1:8099/healthz
```

`-check` only says whether a newer signed release is out on the update channel.
Without it, `update` asks before replacing anything (`-yes` skips the question),
downloads the release's Windows binary and verifies it against the signed manifest,
test-runs it,
renames the running `C:\Program Files\Massimo\massimo.exe` to `massimo.exe.prev`,
puts the new one in its place,
and stops and starts the service `massimo` through the service manager.
With `-health` it then waits up to two minutes (`-health-timeout`) until
`/healthz` reports the new version,
and otherwise puts `massimo.exe.prev` back and keeps the failed binary as
`massimo.exe.failed`;
a binary that cannot run as a service is given up by the service manager after 30 s,
so that case ends after about 35 s.
With another `-listen` address give it in `-health`;
over `https://` the certificate is verified unless the host is the loopback
or one of the box's own addresses.
`-version <tag>` installs a given release, older ones too.

```powershell
& "C:\Program Files\Massimo\massimo.exe" update -rollback -restart massimo
Get-Content C:\ProgramData\Massimo\service.log -Tail 10
sc.exe query massimo
```

`-rollback` swaps `massimo.exe` and `massimo.exe.prev` back and restarts the
service (once more goes forward again).
The result is in the command's own output,
in `C:\ProgramData\Massimo\service.log` ("stop requested", "serve stopped",
"stopped", "started as a service", "running",
and any error that ended `serve`), and,
for the service manager's view,
in
`Get-WinEvent -FilterHashtable @{LogName='System'; ProviderName='Service Control Manager'} -MaxEvents 10`.
Running `install` again from a newer downloaded binary also replaces the binary
and keeps the settings.
The Update button under ☰ → Maintenance → Software update
works as on [Linux](linux.md) (with
a user created or `MASSIMO_API_TOKEN` set):
the server starts the same `update` in the background,
which stops and starts the service,
rolls back when the new version does not come up,
and logs to `C:\ProgramData\Massimo\update.log`.
Details: [The Windows service in detail](#the-windows-service-in-detail)
and [Updating](../admin/updates.md).

**Uninstall.**
In PowerShell opened with "Run as administrator",
with the downloaded binary:

```powershell
.\massimo-windows-amd64.exe install -remove          # -purge: the whole data folder too
```

deletes the service, the firewall rule "Massimo"
and the program folder `C:\Program Files\Massimo`,
and keeps the data folder `C:\ProgramData\Massimo`.
`-purge` deletes `C:\ProgramData\Massimo` whole:
the settings, the store, the key file, the logs and the server's local backups in it.
Before `-purge`, copy the backups you want to keep off the box first,
**and the key file `identity.key` with them**:
without it a restore brings back no users and no sign-in,
unless the backups hold it (`-key-in-backups`)
([The key file](../admin/backup.md#the-key-file)).
Check too that you still have the secret key that opens the backups:
the server does not keep it.
A local backup target in another directory is left alone.
`-dry-run` shows what would be done.
Where you installed the box's CA in a browser or a system,
remove it there too (`Massimo box CA`, [ca.md](../ca.md)).

## The Windows service in detail

From a command prompt opened with "Run as administrator", in the folder
holding `massimo-windows-amd64.exe` from a release:

```bat
massimo-windows-amd64.exe install -dry-run
massimo-windows-amd64.exe install
```

With your own settings (a `.env` as described in docs/admin/configuration.md),
add `-settings .env` to both lines.

It installs the binary as `C:\Program Files\Massimo\massimo.exe`,
the settings as `C:\ProgramData\Massimo\env` (the commented template,
or a copy of `-settings <.env>`) with the log `serve.log` next to them,
in a folder only SYSTEM and the Administrators can read,
since the settings hold the Cube keys.
It creates the service `massimo` (Massimo in the Services console):
automatic start, running as LocalSystem, restarted after 10 s on failure,
running `massimo -env C:\ProgramData\Massimo\env serve -listen :8099 -log …`;
and a firewall rule for the program on private and domain networks (not public ones),
which covers the API, the Cube proxy, discovery and the mDNS announcement.
`-listen <addr>` changes the address, and installing again keeps it.
It starts the service by the rule of
[Install with `massimo install`](linux.md#install-with-massimo-install):
a box that never ran on the template's settings is left for its owner,
who creates the owner first from an administrator PowerShell,
`& "C:\Program Files\Massimo\massimo.exe" -data "C:\ProgramData\Massimo" user add <name> -role owner`,
or after `sc.exe start massimo` in the web UI.
`-tls-cert <pem> -tls-key <pem>` copies the files into `C:\ProgramData\Massimo\`
and sets `MASSIMO_TLS`,
`MASSIMO_TLS_CERT` and `MASSIMO_TLS_KEY` in the settings, as on Linux;
the helper's `-health` URL follows (`https://`).
A restart from the API starts `massimo restart -service massimo` detached,
which stops and starts the service through the service manager;
`massimo restart` from an administrator prompt does the same.
`sc.exe start massimo`, `sc.exe stop massimo` and `sc.exe query massimo` control it;
Updates from an administrator prompt:

```bat
"C:\Program Files\Massimo\massimo.exe" update -restart massimo -health http://127.0.0.1:8099/healthz
```

Windows lets a running `.exe` be renamed but not replaced,
so the update renames `massimo.exe` to `massimo.exe.prev` and puts the new one
in its place, then restarts the service through the service manager;
`-rollback` works as on Linux.
With `-health`, a release that cannot run as a service is given up after about
35 s (the service manager's 30 s for a process to answer it, error 1053);
one that runs but never reports the new version on `/healthz` after `-health-timeout`,
two minutes.

The web UI starts updates too (☰ → Maintenance → Software update,
or `POST /api/v1/update` with the API token).
Nothing on Windows watches a file, and the service already runs as LocalSystem,
so the server starts the helper itself:
it writes the channel into `C:\ProgramData\Massimo\update-request` and runs the
installed
`massimo.exe update -request … -status C:\ProgramData\Massimo\update-status.json -restart massimo -health http://127.0.0.1:8099/healthz` as a detached process, which outlives the service it stops and does exactly the update above (the `-health` URL follows the service's `-listen`).
The helper gets the server's environment without the settings (no Cube keys,
no API token; only `MASSIMO_GITHUB_TOKEN`),
and writes its output to `C:\ProgramData\Massimo\update.log`,
which is not rotated; its last result is in `update-status.json` and in the UI,
the server's `update requested` and `update helper started pid=…` lines in `serve.log`,
and the stop and start in `service.log` and the System event log.
The three files are in the data folder only SYSTEM and the Administrators can write,
and `-purge` removes them with it.
`install` passes `-update-request` and `-update-status` to `serve`;
`install -no-update-helper` leaves them out, which hides the button.
Should the helper die between stopping and starting the service,
the service stays stopped: `sc.exe start massimo` brings it back.
