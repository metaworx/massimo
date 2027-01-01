# Unicode CLDR's table of Windows time zones

On Windows the registry names the host's time zone in Windows' own words
(`W. Europe Standard Time`), which Go does not translate, and the setting
`server.time_zone` starts from the system's zone as an IANA name
(`Europe/Berlin`; AP Apartments v1.4, Block 4, D51-E).
Massimo maps one to the other with the table of the Unicode Consortium's
Common Locale Data Repository (CLDR), `common/supplemental/windowsZones.xml`
at <https://github.com/unicode-org/cldr>, which is under the Unicode License v3
(SPDX `Unicode-3.0`).

What is taken: the 142 rows of the territory `001`, each Windows zone's default
IANA zone, from the file's `mapTimezones` of `otherVersion="7e11800"` and
`typeVersion="2021a"`, as the file stood on the `main` branch on 2026-12-16
(<https://raw.githubusercontent.com/unicode-org/cldr/main/common/supplemental/windowsZones.xml>,
49,892 bytes, SHA-256
`5f902f94106a396cb7774f0b0e1ca4dfecb686494045350c0b4935d378e3913b`).
Nothing is changed but the form: one Go map entry for a row, in the file's order.

The data lies in `internal/server/windowszones.go`, where `systemZoneFrom`
(`internal/server/timezone.go`) reads it, on any platform, so that a test
holds every row to a zone Go loads (`TestSystemZoneFrom`).
It stays in the package that uses it, as the word list's copy stays with the UI
(`third_party/eff-wordlist/`), and its header names both licences;
this directory holds the licence and the notice.
`LICENSE` is the Unicode License v3,
byte for byte as fetched on 2026-12-16 from <https://www.unicode.org/license.txt>
(1,995 bytes, SHA-256
`e7a93b009565cfce55919a381437ac4db883e9da2126fa28b91d12732bc53d96`).
`NOTICE` is the copyright and permission notice the licence asks to travel with the data.

An update takes the file again and writes the table anew, the file's version here and
in the Go file's header with it. Taking the Go file out of Massimo takes this directory with it.

| Path | Package | Version | Licence |
|------|---------|---------|---------|
| `.` | `cldr-windows-zones` | 7e11800 | `Unicode-3.0`, `LICENSE` |

The version is `windowsZones.xml`'s `otherVersion`; its `typeVersion` is 2021a.
