> **Fragment** - a partial for `sync-docs.sh`; not a standalone document.

# The first owner with Homebrew

`brew` never starts the service by itself,
and until it has an owner every device on the local network may use it,
so create the owner in the web UI at once,
or before the start with
`massimo -data $(brew --prefix)/var/massimo user add <name> -role owner`;
the Cubes are added there too.
`brew upgrade` does not restart a running service;
`brew services restart massimo-alpha` does.
