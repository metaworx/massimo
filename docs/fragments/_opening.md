> **Fragment** - a partial for `sync-docs.sh`; not a standalone document.

# What Massimo is

Open-source successor software for eQ-3 MAX! heating systems (MAX!
Cube LAN gateway, radiator and wall thermostats, window contacts;
eco switches are shown and kept, not operated) after the vendor's end of life.

One program, `massimo serve`, on a small box on the Cubes' network
(a Raspberry Pi 1 is enough) gives them a web UI for phone and desktop,
a JSON API, and a proxy through which the original MAX! software keeps working.
It runs on your own hardware, with no account and no cloud.
[Start here](docs/start.md): what it needs, what is supported
and what it writes to your Cube.

Status: early development;
every release is a pre-release on the `alpha` channel (see [Updating](docs/admin/updates.md)).
