# Spec Delta: server-lifecycle

## Purpose

Defines how the PiPiMink process stops, so that rolling updates and scale-down on a container platform finish
in-flight requests instead of cutting them off.

## ADDED Requirements

### Requirement: Graceful shutdown

On `SIGTERM` or `SIGINT` the service SHALL stop accepting new connections, let in-flight requests finish for up to
`SHUTDOWN_TIMEOUT` (default `25s`), stop background schedulers, close the database and exit `0`.

#### Scenario: In-flight request completes

- **WHEN** a request that takes 2 seconds is in flight and the process receives `SIGTERM`
- **THEN** the request completes with its normal status and the process exits `0` afterwards

#### Scenario: Timeout reached

- **WHEN** a request is still running when `SHUTDOWN_TIMEOUT` expires
- **THEN** the process closes the remaining connections, logs how many were cut, and exits

### Requirement: Not ready while stopping

From the moment shutdown begins, `GET /readyz` SHALL answer `503` with `{"status":"unavailable"}` while `GET /healthz`
keeps answering `200` until the listener closes.

#### Scenario: Probe during shutdown

- **WHEN** shutdown has begun and in-flight requests are still draining
- **THEN** `/readyz` answers `503` and `/healthz` answers `200`

### Requirement: Bounded header reads

The HTTP server SHALL close a connection whose request headers are not complete within 10 seconds.

#### Scenario: Slow client

- **WHEN** a client opens a connection and sends no complete header for more than 10 seconds
- **THEN** the server closes the connection
