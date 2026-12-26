# Installing the Android app

The Android app and the repository it comes from,
with the release's APK files in the table of [Installing](overview.md).

The Android app, a client of a server on your network,
installs and updates through F-Droid's app from the project's own repository,
`https://massimo.metaworx.ch/fdroid/repo`.
In F-Droid's app add a repository and type `massimo.metaworx.ch`,
then compare the fingerprint it shows with the one on the page
<https://massimo.metaworx.ch/fdroid/>,
which also has a link and a QR code that add the repository.
A second repository, for testing, has the nightly app, `ch.metaworx.massimo.nightly`,
beside this one: its address, `https://massimo.metaworx.ch/fdroid/rolling/repo`,
is not reached by the host, so type it in full; its fingerprint, its link and its QR code
are on the same page, in a part of their own.
It holds the newest version of every minor line (0.17, 0.18 and so on)
of the current major version, and the newest version of every other major version,
so that a phone with an older Android still finds the last version it can run.
The current major version is that of the newest stable release,
or the highest one while no release is stable.
A pre-release (alpha, beta or release candidate)
older than the newest stable release is left out.
Every version is signed with the app's key, the same as the release's APK:
someone who installed the APK from the release is updated from the repository.
Until the first stable release the newest alpha is offered;
from then on the page says how to turn on beta versions in F-Droid's app,
which the pre-releases need.
The address and the repository's key are for good.
Details: [The F-Droid repository](../../packaging/README.md#the-f-droid-repository),
and [app/README.md](../../app/README.md) for building the app.

**Uninstall.**
Before the app is removed, take each server off its list with
**Remove server…** (the row's ⋯):
that signs out there and turns off the fingerprint login,
which an uninstalled app can no longer do.
Where a server is not reached,
revoke the phone's key under **My profile** at that server.
Then remove the app as any Android app.

The nightly app is an app of its own and is removed by itself.
Uninstalling the app leaves Massimo Server's data where it is.
Uninstalling Massimo Server, the add-on, loses the server on this phone:
its store, its key file and the box's CA.
Android restores none of it, and neither app makes a backup of the server
([the server on the phone](../app.md#the-store-the-data-and-the-owner)).
