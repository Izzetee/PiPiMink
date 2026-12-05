# Design: graceful-shutdown

## Context

See proposal.md. `main.go` calls `server.Start(cfg)`; `Server.Start()` seeds defaults, loads models, starts the
benchmark scheduler goroutine (`for range ticker.C` in `cmd/server/models.go`) and calls
`http.ListenAndServe(":"+port, router)`. Telemetry is flushed by a `defer` that never runs on a signal.

## Goals / Non-Goals

**Goals:** in-flight requests finish on a rolling update; a bounded stop time; exit `0` on a normal stop; slow clients
cannot hold connections without sending headers.

**Non-Goals:** readiness signalling during shutdown, job resumption, connection draining for WebSockets (none exist).

## Decisions

- **D1 Shutdown sequence** (decided). `main` uses `signal.NotifyContext(ctx, SIGTERM, SIGINT)`; `server.Run(ctx)` owns an
  `http.Server{ReadHeaderTimeout: 10 * time.Second}`. On cancel: `Shutdown(ctx with SHUTDOWN_TIMEOUT)` (closes the
  listeners, then waits for active requests), `Close()` for stragglers with a log line that counts them, stop the
  scheduler (its loop selects on `ctx.Done()`), close the database, flush telemetry, return `nil` (exit `0`). Running
  background tag or benchmark jobs are abandoned; they can be re-run from the console. Default `25s` stays under the
  usual 30 s termination grace period.
- **D2 No not-ready phase** (decided). The former plan had `/readyz` answer `503` once shutdown began. `Shutdown` closes
  the listener at once and ends keep-alive connections after their current request, so no new probe request can reach
  the handler and the flag would be unobservable. A real not-ready phase needs a delay before `Shutdown`; container
  platforms offer that themselves (for example a pre-stop sleep), so `SETUP.md` documents it instead of a new setting.
  Removing scope beats a delay setting nobody asked for.

## Risks / Trade-offs

- [Requests during the platform's endpoint propagation are refused] → the platform's pre-stop delay (documented) covers
  it; without one, clients retry as today.
- [Abandoned background jobs] → accepted; they are re-runnable and their partial results are stored as today.

## Migration Plan

Deploy the new image; nothing to configure. Rollback: run the previous image.

## Review round 1

| Finding | Resolution |
| --- | --- |
| R8 readiness probe during drain contradicts `Shutdown` | fixed: readiness flag removed (D2), scenario "New connections refused while draining" |
| R9 split | fixed: this change is the lifecycle part of the former `k8s-readiness` |

## PR text

Title: `feat: graceful shutdown on SIGTERM with SHUTDOWN_TIMEOUT`

Body:

```markdown
## Description

OpenSpec change `graceful-shutdown`: on SIGTERM or SIGINT the server stops accepting connections, lets in-flight
requests finish within SHUTDOWN_TIMEOUT (default 25s), stops the benchmark scheduler, closes the database, flushes
telemetry and exits 0. Request headers must arrive within 10 seconds.

## Type of Change

- [x] New feature

## Impact

- Database schema: none
- HTTP API: none
- Environment variable names: SHUTDOWN_TIMEOUT (new)
- providers.json fields: none
- Docker image: none

## How Was This Tested?

go test -short ./cmd/server/... (in-flight request, timeout, refused new connection, slow client).
```
