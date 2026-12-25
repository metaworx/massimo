# The app's signing certificates

The public certificates of the Android app's three signing keys
and of the two F-Droid repositories' keys, in PEM,
which the release workflow compares each signer with
before a signed file is published (`packaging/app-sign.sh`,
`packaging/fdroid/sign.sh`):

| File | Key |
|---|---|
| `app-cert.pem` | the app signing key, the released APKs': the app's and the add-on's, Massimo Server |
| `upload-cert.pem` | Google Play's upload key, the AAB's |
| `rolling-cert.pem` | the rolling key, the APKs of the devel and the nightly build, the nightly app's and the add-on's, which is also the one signer of the APKs in the rolling F-Droid repository |
| `fdroid-cert.pem` | the F-Droid repository's key, which signs the repository's index and no app; its fingerprint is on the page `https://massimo.metaworx.ch/fdroid/` |
| `fdroid-rolling-cert.pem` | the rolling F-Droid repository's key, alias `fdroid-rolling`, which signs that repository's index and no app; its fingerprint is on the same page, in the part for the rolling repository, and its QR code, `packaging/site/fdroid-rolling-qr.svg`, is committed in the same commit as this file |

The owner makes the keys and adds the certificates here;
until one is here, a release carries no file of its key
(the repository's index, for the last two).
The keys themselves never enter the repository (`app/README.md`,
"The signing keys").
