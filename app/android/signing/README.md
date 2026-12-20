# The app's signing certificates

The public certificates of the Android app's three signing keys and of the
F-Droid repository's key, in PEM, which the release workflow compares each signer with
before a signed file is published (`packaging/app-sign.sh`,
`packaging/fdroid/sign.sh`):

| File | Key |
|---|---|
| `app-cert.pem` | the app signing key, the released APK's |
| `upload-cert.pem` | Google Play's upload key, the AAB's |
| `rolling-cert.pem` | the rolling key, the nightly app's APK of the devel and the nightly build |
| `fdroid-cert.pem` | the F-Droid repository's key, which signs the repository's index and no app; its fingerprint is on the page `https://massimo.metaworx.ch/fdroid/` |

The owner makes the keys and adds the certificates here;
until one is here, a release carries no file of its key
(the repository's index, for the last).
The keys themselves never enter the repository (`app/README.md`,
"The signing keys").
