- CI builds the web UI's bundle before every job compiles Go, and checks
  the parts by `make ui-check`, whose tools are installed once for all
  checkouts (`tools/ui-check/README.md`).
