# Pwned Passwords' commonest passwords

A new password that is one of the commonest is refused (AP CommonPasswords),
by Have I Been Pwned's [Pwned Passwords](https://haveibeenpwned.com/Passwords):
`internal/password/common.bin` holds the first 5 bytes of the SHA-1 of each of
the 10,000 seen most often, sorted, those left out that a clear-text list
shows to be shorter than 8 characters.
The server holds it (`internal/password`) and serves it to the web UI at
`/ui/common-passwords.bin`; `serve -common-passwords=off` or
`MASSIMO_COMMON_PASSWORDS=off` turns the refusal off.
`LICENSE` quotes the terms' words with their addresses and the day they were
read; `NOTICE` says how the list was made, the attribution, and the one clause
the terms leave unsettled.

It was made by [`tools/pwnedtop`](../../tools/pwnedtop/README.md):

```sh
go run ./tools/pwnedtop -o internal/password/common.bin \
  -short-list xato-net-10-million-passwords-1000000.txt
```

The short list is SecLists'
`Passwords/Common-Credentials/xato-net-10-million-passwords-1000000.txt`
(<https://github.com/danielmiessler/SecLists>, MIT, SHA-256
`424a3e03a17df0a2bc2b3ca749d81b04e79d59cb7aeec8876a5a3f308d0caf51`),
read from the maintainer's disk and never committed or shipped.

Pwned Passwords grows every day, so the bytes cannot be had again:
`TestCommonList` (`internal/password/password_test.go`) holds the file to its
SHA-256, and a new scan is a change of its own.

| File | Scanned | Entries | Bytes | SHA-256 |
|------|---------|---------|-------|---------|
| `common.bin` | 2026-12-09 | 10,000 | 50,000 | `1250efdb1039c45c1cdb2c69023eb88ce783f4d3e608309d9caa0fe15a276f07` |

System info's credits (`make credits`, `tools/credits/README.md`) take the
entry from this table, its licence cell empty, since the terms are no licence
with a name:

| Directory | Package | Version | Licence |
|-----------|---------|---------|---------|
| `.` | `pwned-passwords` | 2026-12-09 | |
