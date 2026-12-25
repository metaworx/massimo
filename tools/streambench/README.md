# streambench: what the stream of all Cubes costs

Measures the server with `GET /api/v1/events`, the stream of all Cubes,
against one Cube's stream per client, which the page holds today,
and against a stream of each Cube per client (AP HomePage v1.0, Block 5).
The server runs as its own process, held to one core (`taskset`,
`GOMAXPROCS=1`), over five fake Cubes, with three clients.
Linux only, with `taskset`;
the checkout's `.env` is not read and no real Cube is reached.

```sh
make stream-bench
```

It builds the program, then takes the three layouts in turn, five runs each,
about 17 minutes, and prints a table:
the server's resident memory and processor time, idle and while every
thermostat changes each second, the delay from an event's time to its receipt,
and the time of a page's first reads (each Cube's rooms and devices),
each as the median of the runs with the lowest and the highest.
`go run ./tools/streambench -h` lists the flags.

The processor time and the delays depend on what else the machine does:
compare the layouts within one run of the tool,
and repeat before judging a small difference.
It judges nothing itself;
the plan's limits for the stream of all Cubes against one Cube's stream are 20
MB of memory and twice the processor time.

The last measurement:
[docs/reports/stream-of-all-cubes-2026-12-25.md](../../docs/reports/stream-of-all-cubes-2026-12-25.md).
