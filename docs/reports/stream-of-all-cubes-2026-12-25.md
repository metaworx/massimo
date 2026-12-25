# The stream of all Cubes, measured, 2026-12-25

What `GET /api/v1/events`, the stream of all Cubes,
costs a server against one Cube's stream per client,
which the web page holds today (AP HomePage v1.0, Block 5).

**Result: within the plan's limits.**
Against one Cube's stream per client,
the server takes 0.4 MB more resident memory under events (limit 20 MB) and 1.34
times the processor time under events (limit twice),
while its clients receive five times the events.

## Setup

- A development machine: x86-64, 16 threads, Linux under WSL2, Go 1.26.
  Not the small boards a server also runs on.
- The server as a process of its own, held to one core (`taskset`,
  `GOMAXPROCS=1`), plain HTTP on loopback, `-log-level warn`,
  polling each Cube every second.
- Five fake Cubes with the rooms' house (six thermostats and a shutter contact
  each), three clients.
  While events were measured, every thermostat changed each second.
- The layouts took turns, five runs each, 20 s idle and 30 s of events a run.
- The machine was shared and loaded, its load average between 29 and 52.

## Numbers

Median of five runs (lowest to highest).

| Measure | one Cube's stream per client | a stream of each Cube per client | the stream of all Cubes per client |
|---|---|---|---|
| resident memory, idle (MB) | 35.5 (35.1 to 37.3) | 35.9 (35.4 to 36.1) | 35.8 (35.4 to 36.8) |
| resident memory, under events (MB) | 38.8 (38.4 to 38.9) | 39.4 (39.2 to 40.4) | 39.2 (38.7 to 39.4) |
| processor time, idle (ms/s) | 2.4 (1.9 to 3.1) | 2.7 (2.4 to 2.9) | 2.3 (2.2 to 2.5) |
| processor time, under events (ms/s) | 32.7 (31.0 to 36.1) | 42.8 (40.7 to 46.1) | 43.9 (38.0 to 46.4) |
| delay of an event, median (ms) | 4.1 (3.0 to 4.5) | 5.4 (4.7 to 6.1) | 5.7 (3.8 to 7.8) |
| delay of an event, 95th percentile (ms) | 25.4 (21.4 to 44.3) | 34.8 (21.7 to 39.2) | 25.8 (15.4 to 42.3) |
| a page's first reads (ms) | 44.0 (31.7 to 62.1) | 44.4 (42.4 to 63.9) | 42.7 (24.8 to 49.7) |
| events received by the clients | 632 (626 to 645) | 3150 (3123 to 3165) | 3165 (3123 to 3180) |

The middle column is not the plan's comparison:
it is what a page showing all Cubes would cost without the merged stream.
The merged stream costs about the same,
with one connection a client where five would be needed.

## What the load does to the numbers

- The delays and the reads spread by a factor of two or more between runs:
  they are waits for a processor as much as the server's work.
  Their differences between the layouts are within that spread.
- The processor time spreads by 15 to 20 %,
  so the factor 1.34 could be anything from about 1.05 to 1.5:
  the highest run of the merged stream against the lowest of today's is 1.5,
  below the limit.
- Memory and idle time barely move.
- The idle processor time is the polling of five Cubes, not the streams.
- The processor time under events includes a page's first reads,
  the rooms and devices of all five Cubes every 3 s, in every layout.
  They add the same work to each, which pulls the factor towards 1:
  in the review's own runs it was 1.28 with the reads and 1.41 without,
  and the memory's difference 0.9 to 1.0 MB;
  both are within the limits.

A quiet machine would give smaller numbers;
the comparison between the layouts is what counts.
A Pi 1 or a Pi Zero was not measured.

## To repeat

```sh
make stream-bench
```

See [tools/streambench](../../tools/streambench/README.md).
