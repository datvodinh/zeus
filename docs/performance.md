# Performance

How fast the paths people wait on are, how they are measured, and what a change did to them. The numbers are from
the Linux server (Core i5-14600K, NVMe, Postgres 18 in Docker with `synchronous_commit=on`), the real binaries, and
fake agents that answer at once, so they show what the system itself adds. A real model's own wait comes on top.

## Measure

```sh
mise run perf                                  # every speed test, one PERF line per number
cd e2e/go && PERF=1 go test -count=1 -v -run TestSpeedIngest ./perf    # one of them
PERF_EVENTS=100000 PERF=1 go test -count=1 -v -run TestSpeedOpenLongThread ./perf
```

The tests are `e2e/go/perf`. They are skipped unless `PERF=1`, so `mise run e2e:go` passes over them. Run them twice
and compare medians: a busy machine moves the small numbers by 10 to 30 percent.

| Test | What it times |
| --- | --- |
| `TestSpeedOpenLongThread` | A new device opening a long thread: `subscribe` from seq 0 until the answer, over a seeded thread (default 20,064 events: streamed thoughts and answers, tool calls with output). `open_thread.fold_print` is a fingerprint of the folded result; a change to replay must leave it the same |
| `TestSpeedIngest` | The broker taking in live output on the coordinator socket: one event per call (a streaming reply) and 200 per call (a burst) |
| `TestSpeedChatSend` | Your message: `chat.send` until it is back on the chat stream |
| `TestSpeedFirstWords` | Your message until the coordinator's first words: the wake, the host process starting, its tools connecting, the text streaming back |
| `TestSpeedStartThread` | Your message until the thread exists, and until its agent's first words on a paired machine |
| `TestSpeedStartup` | The broker from start until `/v1/health` answers, on a migrated database |

## Numbers

Baseline, `main` at `bc73ffa` (2026-11-30), medians of two runs. The small numbers depend on what else the server
is doing: an earlier round the same day gave 3.5 ms for one event and 6.3 ms for a chat message.

| Path | Baseline |
| --- | --- |
| Open a 20,064-event thread | 371 ms (20,064 events, 5.2 MB sent for 2,128 items on screen) |
| Open a 100,056-event thread | 1,855 ms (26.1 MB sent) |
| Take in one event | 1.8 ms (p95 3.3 ms) |
| Take in a burst of 200 events | 41 ms (5,000 events/s) |
| Send a chat message | 2.5 ms (p95 3.9 ms) |
| First words of a reply | 32 ms |
| Start a thread | 41 ms to the thread, 133 ms to its first words |
| Broker start | 52 ms |
| Web app, first load | 1,902,651 bytes of HTML, JS, CSS and wasm, uncompressed; nothing cached between visits |

## Web app download (2026-11-30)

The broker serves the web build gzipped and lets the browser keep the hashed files ([apps.md](apps.md#web-app)).
The page, the app's JS and CSS, the core's wasm and the live-screen chunk, as a browser asks for them:

| | Before | After |
| --- | --- | --- |
| First visit | 1,906,720 bytes | 493,679 bytes (3.9x less) |
| Later visits, same build | 1,906,720 bytes asked for again, each answered `304` after a round trip | the 468-byte page is checked; nothing else is asked for |

Brotli would take about another 90 kB off the first visit; it needs a compressor the Go standard library does not
have, so it is not used.

## Where the time is

- The system's own share of a turn is small: about 30 to 45 ms before a reply's first words and under 200 ms before a new
  thread's. What you wait for in practice is the model and the harness CLI starting (the coordinator starts its host
  process again for every wake, see [coordinator.md](coordinator.md)). Keeping that process warm between wakes is the
  one change left that a person would feel on every message; it is not built.
- A single write (one event, one chat message) is one Postgres commit with a disk flush: 2 to 6 ms. Turning the flush
  off would make it sub-millisecond and lose the last moments of a stream in a crash; it stays on.
- Opening a thread costs about 18 µs per stored event, and a stream stores every delta of every streamed message
  until retention compacts it after 30 days ([architecture.md](architecture.md#streams)).

## Changes

### Event log: one statement per append, folded replay (2026-11-30)

`eventlog.AppendMany` writes a batch in one statement instead of two round trips per event, and a `subscribe`
replay is folded ([architecture.md](architecture.md#streams)). Same server, same day, medians of two runs:

| Path | Before | After | |
| --- | --- | --- | --- |
| Take in a burst of 200 events | 41 ms (5,000 events/s) | 6.6 ms (31,000 events/s) | 6x |
| Open a 20,064-event thread | 371 ms, 20,064 events, 5.2 MB | 123 ms, 3,958 events, 2.1 MB | 3x |
| Open a 100,056-event thread | 1,855 ms, 26.1 MB | 532 ms, 19,742 events, 10.6 MB | 3.5x |
| Take in one event, send a chat message | 1.8 ms, 2.5 ms | 1.5 ms, 2.3 ms | within noise |

The folded result is the same (`open_thread.fold_print` `9791fe7c5d4ddcce` before and after, `ecfbd281488df8bb` at
100,056 events). How much a replay shrinks depends on the thread: streamed text that was later sent whole and items
that changed state many times shrink the most, a thread of one-off events not at all. What is left of the time is
reading the rows and each side encoding and decoding one frame per event.
