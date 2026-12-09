# pwnedtop: the commonest passwords as cut hashes

`pwnedtop` reads every range of Have I Been Pwned's Pwned Passwords range API
(`https://api.pwnedpasswords.com/range/<5 hex>`)
and writes the hashes of the passwords seen most often:
the list of common passwords that a new password is held to
(AP CommonPasswords).
A maintainer runs it once;
it is not part of the program and nothing runs it by itself.

```sh
go run ./tools/pwnedtop -o common.bin -short-list passwords.txt
```

## What it costs

All 1,048,576 ranges are fetched, about 45 GB, in up to an hour:
about 6 minutes at 1 Gbit/s, an hour at 100 Mbit/s.
Nothing is kept on disk, and the memory used stays small,
but for the short list's, about 20 bytes for each short password
(twice that for one with capitals).
Nothing is sent but the requests for the ranges,
with the user agent `pwnedtop`.

## Flags

| Flag | Default | Meaning |
|---|---|---|
| `-o` | none, required | the file to write |
| `-n` | 10000 | how many of the commonest to write |
| `-bytes` | 5 | how many bytes of each SHA-1 to write, 4 to 20 |
| `-workers` | 64 | how many ranges to fetch at a time, 1 to 512 |
| `-short-list` | none | a file of passwords in clear text, one a line |

## The short list

A password of fewer than 8 characters (`password.MinLength`)
is refused for its length, so it needs no place in the list.
A hash does not tell how long its password is;
a clear-text list does, such as SecLists' list of the 1,000,000 commonest,
RockYou's, or one's own.
Each of its lines of 1 to 7 code points is hashed,
as written and lower-cased,
and those hashes are left out;
empty lines are passed over.
Lines may end in LF or CRLF, need not be UTF-8
(such a byte counts as one character) and may be of any length.
A short password the list does not hold stays in,
which costs a place and no more.

The list is read from your disk and never committed or shipped.
Without the flag nothing is left out.
A file that cannot be read, or has no such short line,
stops the run before the first range is fetched.

## The file

`n` × `bytes` bytes: each entry the first bytes of a password's SHA-1,
sorted, each once, with nothing between them.
The commonest are those with the highest counts;
of two with the same count, the one whose hash comes first.
Where two hashes are the same once cut,
they take one place and the next commonest the other.

## A run

The progress is printed every 30 seconds.
Each answer is held to its `Content-MD5`.
A range that fails is asked for again, after a wait that grows to a minute:

- where the failure is likely to pass (no connection, no answer within
  30 seconds, an answer cut off, the status 408, 429 or 5xx),
  for 30 minutes, so that an outage of the network or the server does not
  cost the whole scan;
- where the answer is wrong (an MD5 that differs, a line that is not one,
  any other status), 10 times, over a few minutes.

A range that is given up on stops the run with its name.
Ctrl-C stops it.
A run that stops writes nothing and leaves a file of that name as it was;
there is no resuming, the next run starts over.
Where the scan is done but the file cannot be written,
the list is saved in the temporary directory instead,
and the error says where.

At the end it prints the date, the ranges read, the entries seen,
the count of the N-th and the file's SHA-256,
and with a short list its SHA-256, its lines, the short ones
and how many entries they left out.
Keep that printout: the list's `NOTICE` is written from it.

## The bytes cannot be had again

Pwned Passwords grows every day, so a later run gives another file.
The committed file is not something to rebuild and compare:
its test pins it by its SHA-256, and a new scan is a change of its own,
with the new hash, counts and date.

## Tests

`go test ./tools/pwnedtop/...` runs offline,
against a server of a few made-up ranges.
