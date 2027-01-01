# The box's CA in a browser

The server signs the certificate it serves
with a certificate authority (CA) of its own
([HTTPS,
"The box's certificate and its CA"](admin/https.md#the-boxs-certificate-and-its-ca)),
so a browser warns about it once per device.
There are two ways on:

- **The browser's exception for the one certificate.**
  The browser trusts that certificate at that address, and nothing else.
  It asks again after a renewal or a new address.
- **Installing the box's CA.**
  The browser warns no more, also after a renewal or a new address.
  It costs more trust, as the next section says.

The Android app needs neither: it trusts the server by its CA's key
([docs/app.md](app.md), "The server's CA").

## What an installed CA can do

The CA certificate carries a **name limit**:
the box's CA may sign server certificates only,
and only for names below `.local` and `home.arpa`, `localhost`,
the box's short name, the private, link-local and loopback addresses,
and the names and addresses added with `MASSIMO_LOCAL_NAMES`
(and with `MASSIMO_TLS_NAMES` with `-tls off` and `self-signed`).
☰ → **System info** shows the limit,
as `sudo -u _massimo massimo tls show` does on a Linux box
(other systems: "Get the certificate, and check it").

Inside that limit, a browser with the CA installed takes any certificate
the CA's key signed.
The key derives from the box's key file, `identity.key`.
**Whoever gets hold of that file, or of a backup that holds it
(`server run -key-in-backups`, and any backup made before the key file
left the backups), can pose, to that browser,
as any host inside the limit: your router and the other devices
of your home network among them.**
The limit holds every private address range, not only your home's,
so this is true in any network the device joins.
The browser's exception for the one certificate does not have this cost.

The name limit is for browsers.
The Android app keeps the CA's key, not its name limit:
it takes any certificate this CA's key signed, whatever its name
(it compares signature and dates, never a name),
so that the limit protects nothing inside the app,
and a holder of the key file poses to an app that pinned the CA
as any host, the public name included
([docs/app.md](app.md), "The server's CA").

And it is not the browser alone.
On Windows, macOS and iOS the steps below, but Firefox's own import,
put the CA into the system,
so that **every program of that user, or of that device on iOS,
trusts it**, not only the browser.

A browser applies the limit, and not every browser does.
Install the CA only where it was seen applied:

| Where | Install |
|---|---|
| Windows: Chrome, Firefox | yes |
| macOS: Safari, Chrome, Firefox | yes |
| Desktop Linux: Chrome, Firefox | yes |
| iOS 27 or newer: Safari | yes |
| Older iOS | **no**: iOS 12.5.8 ignored the limit; the versions between were not tried |
| Android: any browser | **no**: use the app ("Android", below) |
| Anything else | **no**: not tried |

System info offers the download only where this table says yes,
as far as a browser says what it is.

## Get the certificate, and check it

Open the server at its own address, sign in,
and under ☰ → **System info**,
"The server's certificate authority (CA)",
follow **Download the CA certificate**; the file is `ca.crt`.
The address is `<server>/ca.crt`, and needs no sign-in.
Behind a reverse proxy there is no download:
the browser sees the proxy's certificate there, not the box's.

Or take it from the box, without the network in between,
as the service's user, and copy the file to the device:

```sh
sudo -u _massimo massimo tls ca > ca.crt
```

That is for Linux.
The other `massimo tls` commands on this page are run the same way.
On macOS after `massimo service install`, name the program in full,
`/usr/local/bin/massimo`, which sudo's `PATH` there lacks.
Under Homebrew there is no such user:
name its settings and data,
`massimo -env "$(brew --prefix)/etc/massimo/env" -data "$(brew --prefix)/var/massimo" tls ca ca.crt`.
On Windows, in PowerShell opened with "Run as administrator":
`& "C:\Program Files\Massimo\massimo.exe" -env "C:\ProgramData\Massimo\env" -data "C:\ProgramData\Massimo" tls ca ca.crt`.

**Check the fingerprint before you install it.**
Whoever stands between the box and the browser while the file is downloaded
can hand over another CA, one without any limit.
Compare the SHA-256 fingerprint **of the file you downloaded**,
as the installation dialog or the commands below show it,
with the line `box CA:`
that `sudo -u _massimo massimo tls show` prints on the box itself.
The number on the web page proves nothing about the file:
someone in between can replace the file alone and leave the page right.
(`box CA key:` there is the other fingerprint, the key's,
which the app shows.)

| On | Command |
|---|---|
| Linux, macOS | `openssl x509 -in ca.crt -noout -fingerprint -sha256` |
| Windows, PowerShell | `(Get-PfxCertificate -FilePath .\ca.crt).GetCertHashString('SHA256')`, which prints the digits without the colons |

If they differ, delete the file.

In the browser's lists the certificate is named `Massimo box CA` and
eight hex digits.

## Windows

**Chrome and Edge** use Windows' store.

> **The certificate must end up under
> Trusted Root Certification Authorities.**
> The import wizard's automatic choice puts it under
> **Intermediate Certification Authorities**,
> and there the browser **still warns**.

Check the file first ("Get the certificate, and check it"):
the thumbprint Windows' dialogs show is SHA-1, not the number to compare.
Then, in PowerShell, as yourself and in the folder of the file:

```powershell
Import-Certificate -FilePath .\ca.crt -CertStoreLocation Cert:\CurrentUser\Root
```

Windows warns that you are about to install a certification authority's
certificate; answer **Yes**.

**Or by the dialogs:**

1. Double-click `ca.crt`, **Install Certificate**, **Current User**, **Next**.
2. **Do not keep "Automatically select the certificate store".**
   Choose **Place all certificates in the following store**, **Browse**,
   **Trusted Root Certification Authorities**, **OK**.
3. **Next**, **Finish**, and confirm the warning with **Yes**.

**Check where it is:**

```powershell
Get-ChildItem Cert:\CurrentUser\Root |
  Where-Object Subject -like '*Massimo box CA*' |
  ForEach-Object { $_.Subject; $_.GetCertHashString('SHA256') }
```

It prints the certificate's name, and under it the fingerprint of `box CA:`
without the colons.
If it prints nothing, the certificate is not where it counts.
The same in `certmgr.msc`: the `Massimo box CA` entry stands under
**Trusted Root Certification Authorities** → **Certificates**.
One that stands under
**Intermediate Certification Authorities** → **Certificates** only
is in the wrong place: delete it there, and import it as above.

Then restart the browser.

To remove it: run `certmgr.msc`,
open **Trusted Root Certification Authorities** → **Certificates**,
and delete the `Massimo box CA` entry;
delete one under **Intermediate Certification Authorities** too.

**Firefox** does not use Windows' store and imports the CA itself.
Following the download link, it does not save a file
but opens its own **Downloading Certificate** dialog:
press **View** and compare the SHA-256 fingerprint there
with `box CA:` **before** ticking any trust.
With a file you already have:
Settings → **Privacy & Security** → **Certificates** →
**View Certificates** → **Authorities** → **Import**,
choose `ca.crt`, tick **Trust this CA to identify websites**.
To remove it, delete the entry in the same list.

## macOS

**Safari and Chrome** use the keychain, and Firefox used it too when tried.
Double-click `ca.crt` to add it to your **login** keychain.
In **Keychain Access**, open the `Massimo box CA` entry, unfold **Trust**,
set **Secure Sockets Layer (SSL)** to **Always Trust**
and leave the rest as it is, then close and confirm.
To remove it, delete the entry there.
**Firefox**, following the download link, opens its own dialog instead,
as under "Windows": press **View** and compare before ticking any trust.

## Desktop Linux

**Chrome and Chromium:** open `chrome://certificate-manager`,
and among the certificates installed by you,
import `ca.crt` as a trusted certificate.
To remove it, delete it in the same place.

**Firefox:** following the download link, it does not save a file
but opens its own **Downloading Certificate** dialog:
press **View** and compare the SHA-256 fingerprint there
with `box CA:` **before** ticking any trust.
With a file you already have:
Settings → **Privacy & Security** → **Certificates** →
**View Certificates** → **Authorities** → **Import**,
choose `ca.crt`, tick **Trust this CA to identify websites**.
To remove it, delete the entry in the same list.

The system's own store (`update-ca-certificates`) is not needed
for these browsers, and would give the CA to every program on the computer.

## iPhone and iPad (iOS 27 or newer)

Use Safari.

1. Follow **Download the CA certificate**, and allow the profile's download.
2. In **Settings**, open the downloaded profile.
   Before installing it, open its details and the certificate,
   and compare the SHA-256 fingerprint there with `box CA:`.
   Then install it.
3. **Settings → General → About → Certificate Trust Settings:**
   switch the `Massimo box CA` on.
   Without this step iOS does not use it.

If Safari does not offer the profile,
send the file that `sudo -u _massimo massimo tls ca > ca.crt` wrote on the box
to the device, by AirDrop for example,
and go on with step 2.

To remove it: **Settings → General → VPN & Device Management**,
the profile, **Remove Profile**.

## Android

**Use the app, and install no CA certificate** — in no browser, Firefox included.
Chrome on Android does not apply the limit of an installed CA,
so the box's key could pose to it as **any** site, your bank's among them.
Firefox on Android applies it,
but a CA installed for it lies in the store that Chrome reads.
In a browser on Android, keep the exception for the one certificate.

## When the CA certificate is made again

The box makes its CA certificate again, with the same key,
for a name or an address added to the limit,
with `sudo -u _massimo massimo tls ca -renew`,
and before it ends.
A device then installs the new one:
remove the old one first.
This matters most after `-renew` narrowed the limit:
a browser keeps trusting the wider one it has installed
until it is removed.

## After a stolen key

If the box's key file, or a backup that holds it, may be in other hands,
the box takes a new one, and with it a new CA
([docs/server.md](server.md), "A stolen key").
**Remove the old CA certificate from every browser and device
that installed it, then install the new one.**
Until it is removed, whoever has the old key
still poses to that browser as hosts inside the old limit,
whatever the box does.

## How this was tried

The limit was tried with a scratch CA of the same form,
installed by hand, on 2026-12-14:
Windows with Chrome 158 and Firefox 162,
macOS Sequoia with Safari 27.2, Chrome 159 and Firefox 162,
desktop Linux with Chrome 156 and Firefox 162,
iOS 27 with Safari, iOS 12.5.8 with Safari,
and Android 17 with Chrome 159 and Firefox 163.
All refused a certificate outside the limit,
but iOS 12.5.8 and Chrome on Android, which accepted it.
The menu names above may differ between versions,
and Edge was not tried.
Firefox's dialog at the download link was not tried either.
