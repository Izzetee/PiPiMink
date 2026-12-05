# Proposal: graceful-shutdown

## Why

The service stops abruptly on `SIGTERM`: `http.ListenAndServe` has no drain, the benchmark scheduler loop never stops,
the database is not closed and the telemetry flush in a `defer` never runs. Rolling updates and scale-down on a container
platform therefore cut in-flight chat requests off. The server also has no header-read timeout. This is the third of
three changes split from the former `k8s-readiness` plan.

## What Changes

- **Graceful shutdown**: on `SIGTERM` or `SIGINT` the service stops accepting connections, lets in-flight requests finish
  within `SHUTDOWN_TIMEOUT` (default `25s`), closes the rest, stops the benchmark scheduler, closes the database and
  flushes telemetry, then exits `0`.
- **Bounded header reads**: the HTTP server closes a connection whose request headers are not complete within 10
  seconds.
- Docs: `SETUP.md` (container-platform section) explains the termination grace period above `SHUTDOWN_TIMEOUT` and
  that the platform's own pre-stop delay, where it offers one, lets load balancers drop the instance before the signal;
  `.env.example` lists the new name.

## Capabilities

### New Capabilities

- `server-lifecycle`: start-up and shutdown behaviour of the service process.

### Modified Capabilities

None.

## Impact

- Code: `main.go` (signal context), `cmd/server/server.go` (`Run(ctx)` with an `http.Server`), `cmd/server/models.go`
  (scheduler stops on context cancel), tests in `cmd/server`, `SETUP.md`, `.env.example`, `README.md` (configuration
  table), `CHANGELOG.md`.
- Database schema: none. HTTP API: none. Environment variable names (new): `SHUTDOWN_TIMEOUT`. `providers.json` fields:
  none. Docker image: none (same entry point; the process now exits `0` on `SIGTERM`).
- Depends on `versioned-migrations` (both edit `main.go` and the start-up path).

## Out of scope

- A readiness flag that turns `/readyz` to `503` during shutdown: `http.Server.Shutdown` closes the listener first, so no
  probe could observe it (design D2).
- A built-in pre-stop delay; resuming abandoned background tag or benchmark jobs; any deployment.
