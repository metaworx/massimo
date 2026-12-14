# The Public Suffix List

The box's CA permits a public suffix (`box`, `co.uk`, `ck`) as a name
itself and nothing below it (AP ServerTrust, Block 4;
`internal/certs/namelimit.go`, docs/store.md,
"The box's certificate authority"),
by Mozilla's [Public Suffix List](https://publicsuffix.org/).

No copy lies here:
the list reaches the binary compiled into the tables of
`golang.org/x/net/publicsuffix`, under the Mozilla Public License 2.0,
where the module's own licence is BSD-3-Clause.
This directory is there for the credits (`make credits`,
`tools/credits/README.md`):
`LICENSE` is the Mozilla Public License 2.0,
byte for byte as fetched on 2026-12-14 from
<https://www.mozilla.org/media/MPL/2.0/index.txt>
(16,726 bytes, SHA-256
`3f3d9e0024b1921b067d6f7f88deb4a60cbe7a78e76c64e3f1d7fc3b779b9d04`),
and `NOTICE` says where the list's source form is.

The note names no version:
the list's is the one the `golang.org/x/net` of `go.mod` was made with,
and an update of that module changes it with nothing to edit here.
An import of the package taken out of Massimo takes this directory with it.
