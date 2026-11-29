- `make test` runs the tests with `MASSIMO_ENV_FILE=/dev/null`, as
  `make race` and `make test-armv6` do: no settings file of the
  checkout's is read (AP SteadyTests, docs/testing.md).
